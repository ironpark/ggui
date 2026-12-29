package builtin

import (
	"sort"
	"sync"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/syntax"
	tsbase "github.com/ironpark/ggui/syntax/builtin/internal/tswasm/base"
)

type tsbaseModuleAlias = tsbase.Module

var (
	_ syntax.Highlighter            = (*DocumentHighlighter)(nil)
	_ syntax.AsyncHighlighter       = (*DocumentHighlighter)(nil)
	_ syntax.IncrementalHighlighter = (*DocumentHighlighter)(nil)
)

// DocumentHighlighter highlights a single document or code snippet using
// Engine's worker pool. Short snippets (up to Engine's syncThreshold) highlight
// synchronously on the first call; larger documents parse asynchronously on a
// worker and notify subscribers through Revision().
type DocumentHighlighter struct {
	engine *Engine
	info   LanguageInfo
	rev    *ggui.StateValue[uint64]

	mu         sync.Mutex
	closed     bool
	parsedSrc  string
	spans      []syntax.Span
	inFlight   bool
	pending    bool
	pendingSrc string
	revCount   uint64
	post       func(func())
}

func newDocumentHighlighter(e *Engine, info LanguageInfo) *DocumentHighlighter {
	return &DocumentHighlighter{
		engine: e,
		info:   info,
		rev:    ggui.State(uint64(0)),
		post:   e.cfg.post,
	}
}

// Revision implements syntax.AsyncHighlighter.
func (h *DocumentHighlighter) Revision() ggui.Readable[uint64] { return h.rev }

// Close implements io.Closer.
func (h *DocumentHighlighter) Close() error {
	h.mu.Lock()
	h.closed = true
	h.pending = false
	h.mu.Unlock()
	return nil
}

// Edit implements syntax.IncrementalHighlighter by shifting cached spans
// immediately so edited text keeps coherent colors while the background
// re-parse runs.
func (h *DocumentHighlighter) Edit(startByte, oldEndByte, newEndByte int) {
	if startByte < 0 || oldEndByte < startByte || newEndByte < startByte {
		return
	}
	delta := newEndByte - oldEndByte
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.spans) == 0 {
		return
	}
	shifted := make([]syntax.Span, 0, len(h.spans))
	for _, s := range h.spans {
		switch {
		case s.End <= startByte:
			shifted = append(shifted, s)
		case s.Start >= oldEndByte:
			s.Start += delta
			s.End += delta
			if s.Start < s.End {
				shifted = append(shifted, s)
			}
		default:
			// Keep prefix before the edited region if any.
			if s.Start < startByte {
				shifted = append(shifted, syntax.Span{Start: s.Start, End: startByte, Token: s.Token, Color: s.Color})
			}
		}
	}
	h.spans = shifted
}

// Highlight implements syntax.Highlighter.
func (h *DocumentHighlighter) Highlight(src string, from, to int) []syntax.Span {
	if len(src) == 0 {
		return nil
	}
	from = max(0, min(from, len(src)))
	to = max(from, min(to, len(src)))
	if from == to {
		return nil
	}

	// Capture the active ggui UI loop (if any) on the calling UI goroutine so
	// async completions can safely bump h.rev on the UI thread.
	post := h.capturePost()

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	if h.parsedSrc == src {
		out := sliceOverlapping(h.spans, from, to)
		h.mu.Unlock()
		return out
	}

	// Fast synchronous path for small snippets (or when no UI loop exists to
	// schedule an async repaint).
	syncLimit := h.engine.cfg.syncThreshold
	runSync := syncLimit < 0 || (syncLimit > 0 && len(src) <= syncLimit) || post == nil
	if runSync {
		h.mu.Unlock()
		spans, err := h.engine.highlightWithLang(h.info.ID, []byte(src), 0, len(src), 0)
		if err != nil {
			h.mu.Lock()
			stale := sliceOverlapping(h.spans, from, to)
			h.mu.Unlock()
			return stale
		}
		h.mu.Lock()
		if !h.closed {
			h.parsedSrc = src
			h.spans = spans
		}
		out := sliceOverlapping(spans, from, to)
		h.mu.Unlock()
		return out
	}

	// Asynchronous worker path: coalesce rapid edits and return shifted stale
	// spans immediately without blocking the UI frame.
	h.pending = true
	h.pendingSrc = src
	stale := sliceOverlapping(h.spans, from, to)
	if !h.inFlight {
		h.inFlight = true
		go h.runAsyncLoop(post)
	}
	h.mu.Unlock()
	return stale
}

func (h *DocumentHighlighter) capturePost() func(func()) {
	h.mu.Lock()
	p := h.post
	h.mu.Unlock()
	if p != nil {
		return p
	}
	if loop, ok := reactive.RunningLoop().(interface{ Post(func()) }); ok {
		fn := loop.Post
		h.mu.Lock()
		if h.post == nil {
			h.post = fn
		}
		p = h.post
		h.mu.Unlock()
		return p
	}
	return nil
}

func (h *DocumentHighlighter) runAsyncLoop(post func(func())) {
	for {
		h.mu.Lock()
		if h.closed || !h.pending {
			h.inFlight = false
			h.mu.Unlock()
			return
		}
		src := h.pendingSrc
		h.pending = false
		h.mu.Unlock()

		spans, err := h.engine.highlightWithLang(h.info.ID, []byte(src), 0, len(src), 0)
		if err != nil {
			continue
		}

		h.mu.Lock()
		if h.closed {
			h.inFlight = false
			h.mu.Unlock()
			return
		}
		h.parsedSrc = src
		h.spans = spans
		h.revCount++
		nextRev := h.revCount
		h.mu.Unlock()

		post(func() {
			h.mu.Lock()
			closed := h.closed
			h.mu.Unlock()
			if !closed {
				reactive.Set(h.rev, nextRev)
			}
		})
	}
}

func sliceOverlapping(spans []syntax.Span, from, to int) []syntax.Span {
	if len(spans) == 0 || from >= to {
		return nil
	}
	lo := sort.Search(len(spans), func(i int) bool { return spans[i].End > from })
	if lo >= len(spans) || spans[lo].Start >= to {
		return nil
	}
	hi := lo
	for hi < len(spans) && spans[hi].Start < to {
		hi++
	}
	return spans[lo:hi]
}
