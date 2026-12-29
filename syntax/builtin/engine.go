package builtin

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/syntax"
	"github.com/ironpark/ggui/syntax/builtin/internal/tswasm"
	tsbase "github.com/ironpark/ggui/syntax/builtin/internal/tswasm/base"
)

var (
	// ErrStepLimit reports that a parse or query exceeded the engine's step budget.
	ErrStepLimit = errors.New("syntax/builtin: step limit exceeded")
	// ErrTimeout reports that a parse or query exceeded the engine's wall-clock timeout.
	ErrTimeout = errors.New("syntax/builtin: highlight timed out")
	// ErrTrap reports an unexpected Wasm runtime trap (e.g. out-of-bounds access).
	ErrTrap = errors.New("syntax/builtin: wasm trap")
	// ErrClosed reports that the engine has been closed.
	ErrClosed = errors.New("syntax/builtin: engine closed")
	// ErrUnknownLanguage reports an unrecognized language key or alias.
	ErrUnknownLanguage = errors.New("syntax/builtin: unknown language")
)

const (
	defaultStepBudget    uint64 = 250_000_000
	defaultTimeout              = 500 * time.Millisecond
	defaultMatchLimit    uint32 = 1 << 16
	defaultSyncThreshold        = 4096 // bytes; small snippets highlight on frame 1 (<0.5ms)
	maxInjectionDepth           = 2
)

// Option configures an Engine created by NewEngine.
type Option func(*engineConfig)

type engineConfig struct {
	workers       int
	stepBudget    uint64
	timeout       time.Duration
	matchLimit    uint32
	syncThreshold int
	post          func(func())
}

// WithWorkers sets the number of concurrent Wasm parser workers in the pool.
func WithWorkers(n int) Option {
	return func(c *engineConfig) {
		if n > 0 {
			c.workers = n
		}
	}
}

// WithStepBudget sets the deterministic wasm2go step limit per parse or query
// call (0 disables the step limit).
func WithStepBudget(steps uint64) Option {
	return func(c *engineConfig) { c.stepBudget = steps }
}

// WithTimeout sets the wall-clock timeout per parse or query call via
// Module.Interrupt (0 disables the timer).
func WithTimeout(d time.Duration) Option {
	return func(c *engineConfig) { c.timeout = d }
}

// WithMatchLimit sets the tree-sitter query cursor match cap.
func WithMatchLimit(limit uint32) Option {
	return func(c *engineConfig) {
		if limit > 0 {
			c.matchLimit = limit
		}
	}
}

// WithSyncThreshold sets the maximum source byte length that DocumentHighlighter
// highlights synchronously on the first call to avoid an unstyled frame flash.
// Pass 0 to force all highlighting onto background workers, or a negative value
// to always highlight synchronously.
func WithSyncThreshold(bytes int) Option {
	return func(c *engineConfig) { c.syncThreshold = bytes }
}

// WithPost overrides the UI-thread dispatcher used by AsyncHighlighter to bump
// Revision() after background parses complete. When nil, DocumentHighlighter
// captures the active ggui loop automatically.
func WithPost(post func(func())) Option {
	return func(c *engineConfig) { c.post = post }
}

// Engine executes tree-sitter parsing and query highlighting across a pool of
// isolated wasm2go Module instances. Engine implements syntax.Registry and is
// safe for concurrent use by multiple goroutines.
type Engine struct {
	cfg     engineConfig
	pool    chan *tsWorker
	all     []*tsWorker
	closeMu sync.Mutex
	closed  atomic.Bool
}

// NewEngine creates a built-in syntax highlighting engine. Call Close when an
// ephemeral engine is no longer needed; the shared Registry() lives for the
// process lifetime.
func NewEngine(opts ...Option) *Engine {
	cfg := engineConfig{
		workers:       min(max(runtime.NumCPU(), 1), 4),
		stepBudget:    defaultStepBudget,
		timeout:       defaultTimeout,
		matchLimit:    defaultMatchLimit,
		syncThreshold: defaultSyncThreshold,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	e := &Engine{
		cfg:  cfg,
		pool: make(chan *tsWorker, cfg.workers),
		all:  make([]*tsWorker, cfg.workers),
	}
	for i := range cfg.workers {
		w := &tsWorker{engine: e}
		e.all[i] = w
		e.pool <- w
	}
	return e
}

// Close releases all worker Wasm linear memory reservations.
func (e *Engine) Close() error {
	e.closeMu.Lock()
	defer e.closeMu.Unlock()
	if e.closed.Swap(true) {
		return nil
	}
	// Drain all workers currently idle and close them; in-flight workers will
	// release themselves upon return in releaseWorker.
	for range len(e.all) {
		select {
		case w := <-e.pool:
			w.reset()
		default:
			return nil
		}
	}
	return nil
}

// Open implements syntax.Registry.
func (e *Engine) Open(spec syntax.DocumentSpec) (syntax.Highlighter, syntax.LanguageMetadata, bool) {
	info, ok := Resolve(spec)
	if !ok || info.InternalOnly {
		return nil, syntax.LanguageMetadata{}, false
	}
	return newDocumentHighlighter(e, info), info.Meta, true
}

// Highlight synchronously parses and highlights all of src in the named
// language (or alias). It is safe for concurrent use and honors the engine's
// step budget and timeout.
func (e *Engine) Highlight(language, src string) ([]syntax.Span, error) {
	return e.HighlightRange(language, src, 0, len(src))
}

// HighlightRange synchronously parses src and returns normalized highlight
// spans overlapping [from, to).
func (e *Engine) HighlightRange(language, src string, from, to int) ([]syntax.Span, error) {
	info, ok := Resolve(syntax.DocumentSpec{Language: language})
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownLanguage, language)
	}
	return e.highlightWithLang(info.ID, []byte(src), from, to, 0)
}

func (e *Engine) acquireWorker() (*tsWorker, error) {
	if e.closed.Load() {
		return nil, ErrClosed
	}
	w := <-e.pool
	if e.closed.Load() {
		w.reset()
		e.pool <- w
		return nil, ErrClosed
	}
	return w, nil
}

func (e *Engine) releaseWorker(w *tsWorker) {
	if e.closed.Load() {
		w.reset()
	}
	e.pool <- w
}

func (e *Engine) highlightWithLang(langID LanguageID, src []byte, from, to, depth int) ([]syntax.Span, error) {
	if len(src) == 0 {
		return nil, nil
	}
	from = max(0, min(from, len(src)))
	to = max(from, min(to, len(src)))
	if from == to {
		return nil, nil
	}

	w, err := e.acquireWorker()
	if err != nil {
		return nil, err
	}
	spans, injs, err := w.highlightAndCollectInjections(langID, src, from, to, depth < maxInjectionDepth)
	e.releaseWorker(w)
	if err != nil {
		return nil, err
	}
	if len(injs) == 0 || depth >= maxInjectionDepth {
		return syntax.NormalizeSpans(spans, len(src)), nil
	}

	// Recursively highlight injected sub-ranges and overlay them onto outer spans.
	for _, inj := range injs {
		if inj.end <= inj.start || inj.start >= to || inj.end <= from {
			continue
		}
		target, ok := Resolve(syntax.DocumentSpec{Language: inj.language})
		if !ok || target.ID == langID {
			continue
		}
		subSrc := src[inj.start:inj.end]
		subFrom := max(0, from-inj.start)
		subTo := min(len(subSrc), to-inj.start)
		subSpans, subErr := e.highlightWithLang(target.ID, subSrc, subFrom, subTo, depth+1)
		if subErr != nil || len(subSpans) == 0 {
			continue
		}
		for i := range subSpans {
			subSpans[i].Start += inj.start
			subSpans[i].End += inj.start
		}
		spans = overlaySpans(spans, subSpans)
	}
	return syntax.NormalizeSpans(spans, len(src)), nil
}

// overlaySpans replaces any outer span bytes covered by inner spans with the
// inner spans (preserving outer spans outside inner ranges).
func overlaySpans(outer, inner []syntax.Span) []syntax.Span {
	if len(inner) == 0 {
		return outer
	}
	if len(outer) == 0 {
		return inner
	}
	out := make([]syntax.Span, 0, len(outer)+len(inner))
	j := 0
	for _, o := range outer {
		cur := o.Start
		for j < len(inner) && inner[j].End <= o.Start {
			j++
		}
		for k := j; k < len(inner) && inner[k].Start < o.End; k++ {
			in := inner[k]
			if in.Start > cur {
				out = append(out, syntax.Span{Start: cur, End: in.Start, Token: o.Token, Color: o.Color})
			}
			cur = max(cur, in.End)
		}
		if cur < o.End {
			out = append(out, syntax.Span{Start: cur, End: o.End, Token: o.Token, Color: o.Color})
		}
	}
	out = append(out, inner...)
	return out
}

type tsWorker struct {
	engine  *Engine
	mod     *tsbase.Module
	langs   [langCount]int32 // const TSLanguage*
	parsers [langCount]int32 // TSParser*
	hlQ     [langCount]*compiledQuery
	injQ    [langCount]*compiledQuery
	injInit [langCount]bool
}

func (w *tsWorker) ensureMod() *tsbase.Module {
	if w.mod == nil {
		m := tswasm.New()
		tswasm.Initialize(m)
		w.mod = m
	}
	return w.mod
}

func (w *tsWorker) reset() {
	if w.mod != nil {
		tswasm.ReleaseMemory(w.mod)
		w.mod = nil
	}
	w.langs = [langCount]int32{}
	w.parsers = [langCount]int32{}
	w.hlQ = [langCount]*compiledQuery{}
	w.injQ = [langCount]*compiledQuery{}
	w.injInit = [langCount]bool{}
}

func (w *tsWorker) callWithin(fn func()) (err error) {
	m := w.ensureMod()
	if limit := w.engine.cfg.stepBudget; limit > 0 {
		m.SetStepLimit(limit)
	} else {
		m.SetStepLimit(0)
	}
	var timer *time.Timer
	var timedOut atomic.Bool
	if d := w.engine.cfg.timeout; d > 0 {
		timer = time.AfterFunc(d, func() {
			timedOut.Store(true)
			m.Interrupt()
		})
	}
	defer func() {
		if timer != nil {
			timer.Stop()
		}
		if r := recover(); r != nil {
			// Any trap or interruption may leave C heap/parser state midway
			// through an allocation; discard and recreate the instance cleanly.
			w.reset()
			if rerr, ok := r.(error); ok {
				switch {
				case errors.Is(rerr, tsbase.ErrStepLimit):
					err = ErrStepLimit
				case errors.Is(rerr, tsbase.ErrInterrupted):
					if timedOut.Load() {
						err = ErrTimeout
					} else {
						err = ErrTimeout
					}
				default:
					err = fmt.Errorf("%w: %v", ErrTrap, rerr)
				}
			} else {
				err = fmt.Errorf("%w: %v", ErrTrap, r)
			}
			return
		}
		// Clear any step limit left on the module when the call finished cleanly.
		m.SetStepLimit(0)
	}()
	fn()
	return nil
}

func (w *tsWorker) allocCopy(b []byte) int32 {
	m := w.mod
	if len(b) == 0 {
		return tswasm.ShimMalloc(m, 1)
	}
	ptr := tswasm.ShimMalloc(m, int32(len(b)))
	if ptr == 0 {
		panic(errors.New("malloc returned null"))
	}
	copy(tswasm.Memory(m)[ptr:int(ptr)+len(b)], b)
	return ptr
}

func (w *tsWorker) readUint32(ptr int32) uint32 {
	mem := tswasm.Memory(w.mod)
	return binary.LittleEndian.Uint32(mem[ptr : ptr+4])
}

func (w *tsWorker) readString(ptr int32, n uint32) string {
	if ptr == 0 || n == 0 {
		return ""
	}
	mem := tswasm.Memory(w.mod)
	return string(mem[ptr : int(ptr)+int(n)])
}

func (w *tsWorker) ensureLanguage(id LanguageID) (langPtr, parserPtr int32, hl *compiledQuery, err error) {
	if w.parsers[id] != 0 && w.hlQ[id] != nil {
		return w.langs[id], w.parsers[id], w.hlQ[id], nil
	}
	m := w.mod
	lp := tswasm.ShimLang(m, int32(id))
	if lp == 0 {
		return 0, 0, nil, fmt.Errorf("%w: id=%d", ErrUnknownLanguage, id)
	}
	pp := tswasm.ShimParserNew(m, lp)
	if pp == 0 {
		return 0, 0, nil, fmt.Errorf("syntax/builtin: failed to create parser for %s", catalog[id].Key)
	}
	scm, ok := readQueryFile(catalog[id].Key, "highlights.scm")
	if !ok {
		tswasm.ShimParserDelete(m, pp)
		return 0, 0, nil, fmt.Errorf("syntax/builtin: missing highlights.scm for %s", catalog[id].Key)
	}
	q, qerr := w.compileQuery(lp, scm)
	if qerr != nil {
		tswasm.ShimParserDelete(m, pp)
		return 0, 0, nil, fmt.Errorf("syntax/builtin: compile %s highlights: %w", catalog[id].Key, qerr)
	}
	w.langs[id] = lp
	w.parsers[id] = pp
	w.hlQ[id] = q
	return lp, pp, q, nil
}

func (w *tsWorker) ensureInjections(id LanguageID, langPtr int32) *compiledQuery {
	if w.injInit[id] {
		return w.injQ[id]
	}
	w.injInit[id] = true
	scm, ok := readQueryFile(catalog[id].Key, "injections.scm")
	if !ok {
		return nil
	}
	q, err := w.compileQuery(langPtr, scm)
	if err != nil {
		return nil
	}
	w.injQ[id] = q
	return q
}

func (w *tsWorker) highlightAndCollectInjections(id LanguageID, src []byte, from, to int, wantInjections bool) ([]syntax.Span, []injectionRange, error) {
	var (
		spans []syntax.Span
		injs  []injectionRange
		opErr error
	)
	callErr := w.callWithin(func() {
		langPtr, parserPtr, hlQ, err := w.ensureLanguage(id)
		if err != nil {
			opErr = err
			return
		}
		m := w.mod
		srcPtr := w.allocCopy(src)
		defer tswasm.ShimFree(m, srcPtr)

		treePtr := tswasm.ShimParse(m, parserPtr, 0, srcPtr, int32(len(src)))
		if treePtr == 0 {
			opErr = errors.New("syntax/builtin: parse returned null")
			return
		}
		defer tswasm.ShimTreeDelete(m, treePtr)

		caps := w.runCaptures(hlQ, treePtr, src, from, to)
		spans = resolveSpans(caps, hlQ.tokens)

		if wantInjections {
			if injQ := w.ensureInjections(id, langPtr); injQ != nil {
				injs = w.extractInjections(injQ, treePtr, src, from, to)
			}
		}
	})
	if callErr != nil {
		return nil, nil, callErr
	}
	if opErr != nil {
		return nil, nil, opErr
	}
	return spans, injs, nil
}
