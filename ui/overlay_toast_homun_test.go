package ui_test

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// A stateful model of the built-in OverlayHost as package ui drives it:
// toasts shown from a tap, Probe.Do, Port.Post and a subtree's
// InvokeAction; custom overlays presented imperatively; a Dialog presented
// declaratively with Build.Present; every handle updated, dismissed and
// expired on a virtual clock while the root theme.Provide switches themes.
// Handles live in a stateful.Bundle while up and move to a second one when
// they go, so rules keep calling Update and Dismiss on dead handles too.

const (
	ovPropID   = "overlay_toast_bundle_stateful"
	ovW, ovH   = 640.0, 1400.0
	noticeCap  = 4 // live LayerNotice entries; all of them fit in ovH
	subThemeIx = 3 // index of the subtree's theme in ovThemes
)

// How a toast or overlay was put up, or updated.
const (
	viaDo = iota
	viaPost
	viaSubtree
	viaTap
)

// Who a handle's overlay takes its theme from.
const (
	originRoot = iota
	originSubtree
	originTap
)

// tapFollowsRootTheme enforces that a toast shown from a tap in the root's
// subtree follows a later switch of the root's reactive theme.Provide, as
// one shown from Probe.Do or Port.Post does.
const tapFollowsRootTheme = true

var (
	ovEpoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	toastDurations = [...]time.Duration{0, time.Second, 2 * time.Second, 5 * time.Second}
	ovDurations    = [...]time.Duration{0, time.Second, 2 * time.Second}
	clockSteps     = [...]time.Duration{300 * time.Millisecond, time.Second, 2 * time.Second, 5 * time.Second}
	ovLayers       = [...]ggui.OverlayLayer{ggui.LayerPopover, ggui.LayerSheet, ggui.LayerModal, ggui.LayerNotice}
	ovHeights      = [...]float64{24, 72}
	toastPositions = [...]ui.ToastPosition{ui.ToastBottomRight, ui.ToastTopRight, ui.ToastBottomLeft}
	toastDescs     = [...]string{"", "One line", "Line one\nLine two\nLine three"}
)

// ovThemes are the root's three themes (dark, light, and a roomy dark with
// three times the spacing) followed by the subtree's own theme.
var ovThemes = func() [4]*theme.Theme {
	p := theme.Preset{Base: theme.BaseZinc, Accent: theme.AccentBlue}
	dark, light, roomy := p.Dark(), p.Light(), p.Dark()
	roomy.Space *= 3
	sub := theme.Preset{Base: theme.BaseStone, Accent: theme.AccentAmber}.Light()
	sub.Space *= 2
	return [4]*theme.Theme{dark, light, roomy, sub}
}()

type themeSig struct {
	bg    string
	space float64
}

func sigOf(t theme.Theme) themeSig {
	r, g, b, _ := t.Bg.RGBA()
	return themeSig{fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8), t.Space}
}

var ovSigs = func() (sigs [4]themeSig) {
	for i, t := range ovThemes {
		sigs[i] = sigOf(*t.Resolve())
	}
	return sigs
}()

// ---- arguments ----

type toastArgs struct {
	Via       int // viaDo, viaPost, viaSubtree, viaTap
	Kind      int // 0 plain, 1 success, 2 error, 3 loading
	Dur       int // index into toastDurations; 3 is Toast's default
	Desc      int // index into toastDescs
	Action    bool
	Countdown bool
	Pos       int // index into toastPositions
}

type overlayArgs struct {
	Via    int // viaDo or viaSubtree
	Layer  int // index into ovLayers
	Height int // index into ovHeights
	Dur    int // index into ovDurations
}

type updateArgs struct {
	Via   int // viaDo, viaPost, or viaSubtree for a subtree's handle
	Toast toastArgs
	Over  overlayArgs
}

type updateRes struct {
	OK         bool
	OldCleanup int // cleanups of the replaced build right after Update
	OldDismiss int // OnDismiss runs of the replaced build right after Update
}

func toastArgsGen(maxVia int) homun.Gen[toastArgs] {
	return homun.Custom(func(s *homun.Source) toastArgs {
		return toastArgs{
			Via:       s.Draw(gen.IntRange(0, maxVia)),
			Kind:      s.Draw(gen.IntRange(0, 3)),
			Dur:       s.Draw(gen.IntRange(0, len(toastDurations)-1)),
			Desc:      s.Draw(gen.IntRange(0, len(toastDescs)-1)),
			Action:    s.Draw(gen.Bool()),
			Countdown: s.Draw(gen.Bool()),
			Pos:       s.Draw(gen.IntRange(0, len(toastPositions)-1)),
		}
	})
}

func overlayArgsGen() homun.Gen[overlayArgs] {
	return homun.Custom(func(s *homun.Source) overlayArgs {
		via := viaDo
		if s.Draw(gen.Bool()) {
			via = viaSubtree
		}
		return overlayArgs{
			Via:    via,
			Layer:  s.Draw(gen.IntRange(0, len(ovLayers)-1)),
			Height: s.Draw(gen.IntRange(0, len(ovHeights)-1)),
			Dur:    s.Draw(gen.IntRange(0, len(ovDurations)-1)),
		}
	})
}

func (a toastArgs) duration() time.Duration {
	if a.Kind == 3 && a.Dur == 0 {
		return 0 // Loading with no Duration stays until dismissed
	}
	return toastDurations[a.Dur]
}

// ---- reference model ----

type ovRec struct {
	toast   bool
	origin  int
	pinned  int // the root theme at the tap, for originTap
	alive   bool
	gen     int
	layer   ggui.OverlayLayer
	expires time.Duration // since ovEpoch; 0 when it has no lifetime
	targs   toastArgs
	oargs   overlayArgs
}

type ovModel struct {
	Live, Dead stateful.Bundle[int]
	recs       map[int]ovRec
	nextID     int
	now        time.Duration
	theme      int
	dialogOpen bool
	dialogDism int
	actions    int
	updates    int

	updatedLive, updatedStale, expired, switchedWhileOpen bool
}

func newOvModel() ovModel { return ovModel{recs: map[int]ovRec{}} }

func (m ovModel) notices() int {
	n := 0
	for _, r := range m.recs {
		if r.alive && r.layer == ggui.LayerNotice {
			n++
		}
	}
	return n
}

func (m ovModel) live() int { return m.Live.Len() }

func (m *ovModel) kill(id int) {
	r := m.recs[id]
	r.alive = false
	m.recs[id] = r
	m.Live.Remove(id)
	m.Dead.Add(id)
}

func (m *ovModel) expiry(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	return m.now + d
}

func toastTitle(id, g int) string  { return fmt.Sprintf("N%d.%d", id, g) }
func actionLabel(id, g int) string { return fmt.Sprintf("Act %d.%d", id, g) }

// ---- system under test ----

type ovHandle struct {
	toast   ui.ToastHandle
	ov      ggui.OverlayHandle
	isToast bool
	tgen    int // a toast's current generation

	builds       int
	dismiss      []int // OnDismiss runs per build generation
	cleanup      []int // build-scope cleanups per generation
	sig          []themeSig
	closeFn      []func()
	staleBuilds  int
	staleDismiss int
}

func (h *ovHandle) active() bool {
	if h.isToast {
		return h.toast.Active()
	}
	return h.ov.Active()
}

type ovSUT struct {
	p            *ggui.Probe
	now          time.Time
	restoreClock func()
	themeState   *ggui.StateValue[*theme.Theme]
	open         *ggui.StateValue[bool]
	dialogDism   int
	subEnv       ggui.Env
	pending      *ui.ToastEntry
	tapped       ui.ToastHandle
	hs           map[int]*ovHandle
	nextID       int
	actions      int
	stacked      bool
	painted      []int // custom overlays in the order the last frame painted them
}

// frame runs a frame and records which custom overlays it painted, in order.
func (s *ovSUT) frame() {
	s.painted = s.painted[:0]
	s.p.Frame()
}

func newOvSUT() *ovSUT {
	s := &ovSUT{
		now:        ovEpoch,
		themeState: ggui.State(ovThemes[0]),
		open:       ggui.State(false),
		hs:         map[int]*ovHandle{0: {}, -1: {isToast: true}},
	}
	show := ui.Button("Show toast", func(u ggui.UI) {
		if s.pending != nil {
			s.tapped = s.pending.Show(u)
			s.pending = nil
		}
	})
	dialog := ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(s.open, ui.Dialog("Confirm", widget.Text("Body")).OnDismiss(func() { s.dialogDism++ }))
		return widget.EmptyBox().Size(10, 10)
	})
	leaf := ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
		s.subEnv = lc.Env()
		return c.Constrain(ggui.Sz(10, 10))
	}, nil)
	root := theme.Provide(s.themeState, widget.Column(show, dialog, theme.ProvideStatic(ovThemes[subThemeIx], leaf)))
	s.p = ggui.NewProbe(root, ggui.Sz(ovW, ovH))
	s.p.Do(func(ggui.UI) {
		s.restoreClock = ggui.SetClock(func() time.Time { return s.now })
	})
	s.frame()
	return s
}

func (s *ovSUT) close() {
	s.restoreClock()
	s.p.Close()
}

func (s *ovSUT) newHandle(isToast bool) (int, *ovHandle) {
	s.nextID++
	h := &ovHandle{isToast: isToast}
	s.hs[s.nextID] = h
	return s.nextID, h
}

// run runs fn with a UI the way via says, then lets a frame go by.
func (s *ovSUT) run(via int, fn ggui.Action) {
	switch via {
	case viaDo:
		s.p.Do(fn)
	case viaPost:
		s.p.Port().Post(fn)
	case viaSubtree:
		s.p.Do(func(ggui.UI) { ggui.InvokeAction(s.subEnv, fn) })
	default:
		panic(fmt.Sprintf("run: via %d", via))
	}
	s.frame()
}

func (s *ovSUT) toastEntry(id, g int, a toastArgs) ui.ToastEntry {
	e := ui.Toast(toastTitle(id, g), toastDescs[a.Desc]).Position(toastPositions[a.Pos])
	switch a.Kind {
	case 1:
		e = e.Success()
	case 2:
		e = e.Error()
	case 3:
		e = e.Loading()
	}
	switch {
	case a.Kind == 3 && a.Dur > 0:
		e = e.Duration(toastDurations[a.Dur]) // a loading notice given a lifetime
	case a.Kind != 3 && a.Dur != 3:
		e = e.Duration(toastDurations[a.Dur]) // 3 keeps Toast's five-second default
	}
	if a.Countdown {
		e = e.Countdown()
	}
	if a.Action {
		e = e.Action(actionLabel(id, g), func(ggui.UI) { s.actions++ })
	}
	return e
}

// customOverlay is generation g of handle h's overlay. It counts its builds,
// build-scope cleanups and OnDismiss runs, and records the theme it is laid
// out under.
func (s *ovSUT) customOverlay(id int, h *ovHandle, a overlayArgs) ggui.Overlay {
	g := len(h.dismiss)
	h.dismiss = append(h.dismiss, 0)
	h.cleanup = append(h.cleanup, 0)
	h.sig = append(h.sig, themeSig{})
	h.closeFn = append(h.closeFn, nil)
	return ggui.NewOverlay(ggui.OverlaySpec{
		Layer:     ovLayers[a.Layer],
		Duration:  ovDurations[a.Dur],
		OnDismiss: func() { h.dismiss[g]++ },
		Build: func(close func()) ggui.Widget {
			h.builds++
			h.closeFn[g] = close
			reactive.OnCleanup(func() { h.cleanup[g]++ })
			return ggui.Leaf(func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
				h.sig[g] = sigOf(theme.Of(lc.Env()))
				return c.Constrain(ggui.Sz(120, ovHeights[a.Height]))
			}, func(*ggui.Paint) { s.painted = append(s.painted, id) })
		},
	})
}

// staleOverlay is what Update offers a handle that has gone: it must never
// be built, and never dismissed.
func staleOverlay(h *ovHandle) ggui.Overlay {
	return ggui.NewOverlay(ggui.OverlaySpec{
		Layer:     ggui.LayerNotice,
		OnDismiss: func() { h.staleDismiss++ },
		Build: func(func()) ggui.Widget {
			h.staleBuilds++
			return widget.EmptyBox().Size(10, 10)
		},
	})
}

func (s *ovSUT) showToast(a toastArgs) int {
	id, h := s.newHandle(true)
	e := s.toastEntry(id, 0, a)
	if a.Via == viaTap {
		s.pending = &e
		s.p.Tap("Show toast")
		h.toast, s.tapped = s.tapped, ui.ToastHandle{}
		s.frame()
		return id
	}
	s.run(a.Via, func(u ggui.UI) { h.toast = e.Show(u) })
	return id
}

func (s *ovSUT) present(a overlayArgs) int {
	id, h := s.newHandle(false)
	o := s.customOverlay(id, h, a)
	s.run(a.Via, func(u ggui.UI) { h.ov = u.Present(o) })
	return id
}

func (s *ovSUT) update(id int, a updateArgs) updateRes {
	h := s.hs[id]
	var res updateRes
	if h.isToast {
		e := s.toastEntry(id, h.tgen+1, a.Toast)
		s.run(a.Via, func(u ggui.UI) { res.OK = h.toast.Update(u, e) })
		if res.OK {
			h.tgen++
		}
		return res
	}
	g := len(h.dismiss) - 1
	o := s.customOverlay(id, h, a.Over)
	s.run(a.Via, func(u ggui.UI) {
		res.OK = h.ov.Update(u, o)
		res.OldCleanup, res.OldDismiss = h.cleanup[g], h.dismiss[g]
	})
	return res
}

// updateDead offers a dead (or zero) handle new content; it reports what
// Update returned.
func (s *ovSUT) updateDead(id, via int) bool {
	h := s.hs[id]
	var ok bool
	s.run(via, func(u ggui.UI) {
		if h.isToast {
			ok = h.toast.Update(u, ui.Toast(fmt.Sprintf("Stale %d", id), "").Duration(0))
		} else {
			ok = h.ov.Update(u, staleOverlay(h))
		}
	})
	return ok
}

// ---- invariants ----

type calKey struct {
	kind, desc, theme int
	action            bool
}

var (
	calMu    sync.Mutex
	calCache = map[calKey]float64{}
)

// toastHeight is the card height a toast of a's shape has under theme ti,
// measured once on a probe of its own.
func toastHeight(a toastArgs, ti int) float64 {
	k := calKey{a.Kind, a.Desc, ti, a.Action}
	calMu.Lock()
	defer calMu.Unlock()
	if h, ok := calCache[k]; ok {
		return h
	}
	p := ggui.NewProbe(theme.ProvideStatic(ovThemes[ti], widget.EmptyBox().Size(ovW, ovH)), ggui.Sz(ovW, ovH))
	defer p.Close()
	a.Dur = 0 // persistent
	e := (&ovSUT{}).toastEntry(0, 0, a)
	p.Do(func(u ggui.UI) { e.Show(u) })
	p.Frame()
	n, ok := p.FindSemantics(ggui.RoleStatus, toastTitle(0, 0))
	if !ok {
		panic("toastHeight: calibration notice not shown")
	}
	calCache[k] = n.Full.Size.H
	return n.Full.Size.H
}

func (m ovModel) themeFor(r ovRec) int {
	switch {
	case r.origin == originSubtree:
		return subThemeIx
	case r.origin == originTap && !tapFollowsRootTheme:
		return r.pinned
	}
	return m.theme
}

func checkOv(s *ovSUT, m ovModel) error {
	if s.actions != m.actions {
		return fmt.Errorf("toast actions ran %d times, want %d", s.actions, m.actions)
	}
	// The declarative dialog.
	if got := reactive.Peek(s.open); got != m.dialogOpen {
		return fmt.Errorf("dialog binding = %v, want %v", got, m.dialogOpen)
	}
	if _, ok := s.p.FindSemantics(ggui.RoleDialog, "Confirm"); ok != m.dialogOpen {
		return fmt.Errorf("dialog shown = %v, want %v", ok, m.dialogOpen)
	}
	if s.dialogDism != m.dialogDism {
		return fmt.Errorf("dialog OnDismiss ran %d times, want %d", s.dialogDism, m.dialogDism)
	}
	// The zero handles never refer to anything.
	if s.hs[0].active() || s.hs[-1].active() {
		return fmt.Errorf("a zero handle reports Active")
	}

	wantToasts := map[string]ovRec{}
	for _, id := range slices.Sorted(maps.Keys(m.recs)) {
		r := m.recs[id]
		h := s.hs[id]
		if got := h.active(); got != r.alive {
			return fmt.Errorf("handle %d Active = %v, want %v (%+v)", id, got, r.alive, r)
		}
		if h.staleBuilds != 0 || h.staleDismiss != 0 {
			return fmt.Errorf("handle %d: an Update on its dead handle built %d times, dismissed %d times", id, h.staleBuilds, h.staleDismiss)
		}
		if r.toast {
			if r.alive {
				wantToasts[toastTitle(id, r.gen)] = r
			}
			continue
		}
		if h.builds != r.gen+1 || len(h.dismiss) != r.gen+1 {
			return fmt.Errorf("overlay %d built %d times over %d generations, want %d", id, h.builds, len(h.dismiss), r.gen+1)
		}
		for g := 0; g < r.gen; g++ {
			if h.dismiss[g] != 0 {
				return fmt.Errorf("overlay %d: replaced generation %d ran OnDismiss %d times, want 0", id, g, h.dismiss[g])
			}
			if h.cleanup[g] != 1 {
				return fmt.Errorf("overlay %d: replaced generation %d cleaned up %d times, want 1", id, g, h.cleanup[g])
			}
		}
		want := 0
		if !r.alive {
			want = 1
		}
		if h.dismiss[r.gen] != want || h.cleanup[r.gen] != want {
			return fmt.Errorf("overlay %d (alive=%v): current generation OnDismiss %d, cleanups %d, want %d each", id, r.alive, h.dismiss[r.gen], h.cleanup[r.gen], want)
		}
		if r.alive {
			if got, want := h.sig[r.gen], ovSigs[m.themeFor(r)]; got != want {
				return fmt.Errorf("overlay %d (origin %d) laid out under theme %+v, want %+v (theme %d)", id, r.origin, got, want, m.themeFor(r))
			}
		}
	}

	// Custom overlays paint by layer, then in the order they were first
	// presented, whatever Update did to them since.
	if len(s.painted) > 0 {
		var want []int
		for id, r := range m.recs {
			if r.alive && !r.toast {
				want = append(want, id)
			}
		}
		slices.SortFunc(want, func(a, b int) int {
			if c := cmp.Compare(m.recs[a].layer, m.recs[b].layer); c != 0 {
				return c
			}
			return cmp.Compare(a, b)
		})
		var got []int // a frame may paint more than once: keep each first time
		for _, id := range s.painted {
			if !slices.Contains(got, id) {
				got = append(got, id)
			}
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("custom overlays painted in order %v, want %v (by layer, then first presented)", s.painted, want)
		}
	}

	// Every live toast is up, under its title of the current generation,
	// at the height its theme gives it; nothing else is.
	byPos := map[int][]ggui.Rect{}
	seen := map[string]bool{}
	for _, n := range s.p.Semantics().Nodes(ggui.RoleStatus) {
		r, ok := wantToasts[n.Name]
		if !ok {
			return fmt.Errorf("notice %q is shown, but no live toast has that title; want %v", n.Name, slices.Sorted(maps.Keys(wantToasts)))
		}
		seen[n.Name] = true
		ti := m.themeFor(r)
		if want := toastHeight(r.targs, ti); n.Full.Size.H != want {
			return fmt.Errorf("notice %q (origin %d) is %v high, want %v under theme %d", n.Name, r.origin, n.Full.Size.H, want, ti)
		}
		for _, other := range byPos[r.targs.Pos] {
			if other.Overlaps(n.Full) {
				return fmt.Errorf("notice %q at %v overlaps another at %v in position %d", n.Name, n.Full, other, r.targs.Pos)
			}
		}
		byPos[r.targs.Pos] = append(byPos[r.targs.Pos], n.Full)
		if len(byPos[r.targs.Pos]) >= 2 {
			s.stacked = true
		}
	}
	for title := range wantToasts {
		if !seen[title] {
			return fmt.Errorf("live toast %q is not shown", title)
		}
	}
	return nil
}

// ---- rules ----

func ovActions() []stateful.ActionSpec[*ovSUT, ovModel] {
	none := gen.Const(struct{}{})
	live := func(m ovModel) stateful.Bundle[int] { return m.Live }
	dead := func(m ovModel) stateful.Bundle[int] { return m.Dead }

	return []stateful.ActionSpec[*ovSUT, ovModel]{
		stateful.Rule("ShowToast", 4,
			func(m ovModel) homun.Gen[toastArgs] {
				maxVia := viaTap
				if m.dialogOpen {
					maxVia = viaSubtree // the dialog's scrim takes the tap
				}
				return toastArgsGen(maxVia)
			},
			func(s *ovSUT, a toastArgs) int { return s.showToast(a) },
			func(m *ovModel, a toastArgs, id int) error {
				m.nextID++
				if id != m.nextID {
					return fmt.Errorf("handle id %d, want %d", id, m.nextID)
				}
				origin := originRoot
				switch a.Via {
				case viaSubtree:
					origin = originSubtree
				case viaTap:
					origin = originTap
				}
				m.recs[id] = ovRec{toast: true, origin: origin, pinned: m.theme, alive: true, layer: ggui.LayerNotice, expires: m.expiry(a.duration()), targs: a}
				m.Live.Add(id)
				return nil
			},
			stateful.RuleOpts[ovModel, toastArgs]{Pre: func(m ovModel, a toastArgs) bool {
				return m.notices() < noticeCap && !(a.Via == viaTap && m.dialogOpen)
			}}),

		stateful.Rule("PresentOverlay", 3,
			func(ovModel) homun.Gen[overlayArgs] { return overlayArgsGen() },
			func(s *ovSUT, a overlayArgs) int { return s.present(a) },
			func(m *ovModel, a overlayArgs, id int) error {
				m.nextID++
				if id != m.nextID {
					return fmt.Errorf("handle id %d, want %d", id, m.nextID)
				}
				origin := originRoot
				if a.Via == viaSubtree {
					origin = originSubtree
				}
				m.recs[id] = ovRec{origin: origin, alive: true, layer: ovLayers[a.Layer], expires: m.expiry(ovDurations[a.Dur]), oargs: a}
				m.Live.Add(id)
				return nil
			},
			stateful.RuleOpts[ovModel, overlayArgs]{Pre: func(m ovModel, a overlayArgs) bool {
				return ovLayers[a.Layer] != ggui.LayerNotice || m.notices() < noticeCap
			}}),

		stateful.BundleRule("UpdateLive", 6, live,
			func(id int, m ovModel) homun.Gen[updateArgs] {
				r := m.recs[id]
				maxVia := viaPost
				if r.origin == originSubtree {
					maxVia = viaSubtree
				}
				return homun.Custom(func(s *homun.Source) updateArgs {
					a := updateArgs{Via: s.Draw(gen.IntRange(0, maxVia))}
					if r.toast {
						a.Toast = s.Draw(toastArgsGen(viaDo))
					} else {
						a.Over = s.Draw(overlayArgsGen())
					}
					return a
				})
			},
			func(s *ovSUT, id int, a updateArgs) updateRes {
				return s.update(id, a)
			},
			func(m *ovModel, id int, a updateArgs, res updateRes) error {
				r := m.recs[id]
				if !res.OK {
					return fmt.Errorf("Update on live handle %d reported false", id)
				}
				if !r.toast && (res.OldCleanup != 1 || res.OldDismiss != 0) {
					return fmt.Errorf("Update on overlay %d: replaced build cleaned up %d times and ran OnDismiss %d times at once, want 1 and 0", id, res.OldCleanup, res.OldDismiss)
				}
				r.gen++
				if r.toast {
					a.Toast.Via = r.targs.Via
					r.targs = a.Toast
					r.expires = m.expiry(a.Toast.duration())
				} else {
					r.oargs = a.Over
					r.layer = ovLayers[a.Over.Layer]
					r.expires = m.expiry(ovDurations[a.Over.Dur])
				}
				m.recs[id] = r
				m.updates++
				m.updatedLive = true
				return nil
			},
			stateful.BundleRuleOpts[ovModel, int, updateArgs]{Pre: func(m ovModel, id int, a updateArgs) bool {
				r := m.recs[id]
				if r.toast || r.layer == ggui.LayerNotice || ovLayers[a.Over.Layer] != ggui.LayerNotice {
					return true
				}
				return m.notices() < noticeCap
			}}),

		// 0 dismisses through the handle; 1 through the toast's close button
		// or the overlay's close function; 2 through the toast's action.
		stateful.BundleRule("DismissLive", 3, live,
			func(id int, m ovModel) homun.Gen[int] {
				r := m.recs[id]
				if r.toast && r.targs.Action {
					return gen.IntRange(0, 2)
				}
				return gen.IntRange(0, 1)
			},
			func(s *ovSUT, id int, how int) struct{} {
				h := s.hs[id]
				switch {
				case how == 0 && h.isToast:
					h.toast.Dismiss()
				case how == 0:
					h.ov.Dismiss()
				case !h.isToast:
					h.closeFn[len(h.closeFn)-1]()
				case how == 1:
					s.p.Tap("Dismiss " + toastTitle(id, h.tgen))
				default:
					s.p.Tap(actionLabel(id, h.tgen))
				}
				s.frame()
				return struct{}{}
			},
			func(m *ovModel, id int, how int, _ struct{}) error {
				if how == 2 {
					m.actions++
				}
				m.kill(id)
				return nil
			},
			stateful.BundleRuleOpts[ovModel, int, int]{Format: func(id int, how int) string {
				return fmt.Sprintf("DismissLive(%d, %s)", id, [...]string{"handle", "close", "action"}[how])
			}}),

		stateful.BundleRule("UpdateDead", 2, dead,
			func(int, ovModel) homun.Gen[int] { return gen.IntRange(viaDo, viaPost) },
			func(s *ovSUT, id int, via int) bool { return s.updateDead(id, via) },
			func(m *ovModel, id int, _ int, ok bool) error {
				if ok {
					return fmt.Errorf("Update on dead handle %d reported true", id)
				}
				m.updatedStale = true
				return nil
			}),

		stateful.BundleRule("DismissDead", 1, dead, nil,
			func(s *ovSUT, id int, _ struct{}) struct{} {
				h := s.hs[id]
				h.toast.Dismiss()
				h.ov.Dismiss()
				h.ov.Dismiss()
				s.frame()
				return struct{}{}
			},
			func(*ovModel, int, struct{}, struct{}) error { return nil }),

		// A dead handle, or failing that a zero one (0 overlay, -1 toast).
		stateful.Rule("UpdateDeadOrZero", 1,
			func(m ovModel) homun.Gen[int] { return m.Dead.GenOr(0.5, gen.IntRange(-1, 0)) },
			func(s *ovSUT, id int) bool { return s.updateDead(id, viaDo) },
			func(m *ovModel, id int, ok bool) error {
				if ok {
					return fmt.Errorf("Update on dead or zero handle %d reported true", id)
				}
				m.updatedStale = true
				return nil
			}),

		stateful.Rule("ToggleDialog", 2,
			func(m ovModel) homun.Gen[bool] { return gen.Const(!m.dialogOpen) },
			func(s *ovSUT, open bool) struct{} {
				s.p.Set(s.open, open)
				s.frame()
				return struct{}{}
			},
			func(m *ovModel, open bool, _ struct{}) error {
				m.dialogOpen = open // closing through the binding runs no OnDismiss
				return nil
			}),

		stateful.StaticRule("Escape", 2, none,
			func(s *ovSUT, _ struct{}) struct{} {
				s.p.Key("escape")
				s.frame()
				return struct{}{}
			},
			func(m *ovModel, _ struct{}, _ struct{}) error {
				if m.dialogOpen {
					m.dialogOpen = false
					m.dialogDism++
				}
				return nil
			}),

		stateful.StaticRule("AdvanceClock", 3, gen.IntRange(0, len(clockSteps)-1),
			func(s *ovSUT, i int) struct{} {
				s.now = s.now.Add(clockSteps[i])
				s.frame()
				return struct{}{}
			},
			func(m *ovModel, i int, _ struct{}) error {
				m.now += clockSteps[i]
				for _, id := range m.Live.Items() {
					if r := m.recs[id]; r.expires > 0 && m.now >= r.expires {
						m.kill(id)
						m.expired = true
					}
				}
				return nil
			},
			stateful.RuleOpts[ovModel, int]{Format: func(i int) string { return fmt.Sprintf("AdvanceClock(%v)", clockSteps[i]) }}),

		stateful.StaticRule("SwitchTheme", 3, gen.IntRange(0, 2),
			func(s *ovSUT, i int) struct{} {
				s.p.Set(s.themeState, ovThemes[i])
				s.frame()
				return struct{}{}
			},
			func(m *ovModel, i int, _ struct{}) error {
				if i != m.theme && m.live() > 0 {
					m.switchedWhileOpen = true
				}
				m.theme = i
				return nil
			}),
	}
}

// ---- property ----

func overlayToastProperty(t *homun.T) {
	var sut *ovSUT
	var last ovModel
	cfg := stateful.Config[*ovSUT, ovModel]{
		MaxSteps:       30,
		NewSUT:         func() *ovSUT { sut = newOvSUT(); return sut },
		CloseSUT:       func(s *ovSUT) { s.close() },
		NewModel:       newOvModel,
		Actions:        ovActions(),
		CheckInvariant: checkOv,
		AfterStep: func(t *homun.T, _ *ovSUT, m ovModel) {
			last = m
			t.Target(float64(m.live()*4 + m.updates))
		},
	}
	stateful.Property(cfg)(t)

	// Final snapshot: every handle still up goes down through its handle,
	// each final build's OnDismiss runs exactly once, and nothing stays up.
	m := last
	if m.recs == nil {
		m = newOvModel()
	}
	for _, id := range m.Live.Items() {
		h := sut.hs[id]
		h.toast.Dismiss()
		h.ov.Dismiss()
		m.kill(id)
	}
	if m.dialogOpen {
		sut.p.Set(sut.open, false)
		m.dialogOpen = false
	}
	sut.frame()
	for _, id := range m.Dead.Items() { // idempotent on every dead handle
		sut.hs[id].toast.Dismiss()
		sut.hs[id].ov.Dismiss()
	}
	sut.frame()
	if err := checkOv(sut, m); err != nil {
		t.Fatalf("final snapshot: %v", err)
	}
	for _, n := range sut.p.Semantics().Nodes(ggui.RoleStatus) {
		t.Fatalf("final snapshot: notice %q still shown", n.Name)
	}

	t.Cover("updated_live", 20, last.updatedLive)
	t.Cover("updated_stale_returns_false", 20, last.updatedStale)
	t.Cover("expired_by_clock", 10, last.expired)
	t.Cover("stacked_notices_non_overlapping", 5, sut.stacked)
	t.Cover("theme_switched_while_open", 10, last.switchedWhileOpen)
}

// SetClock rebinds the probe's clock, so neither test runs in parallel.
func TestOverlayToastBundleStatefulHomun(t *testing.T) {
	homun.Check(t, overlayToastProperty, homun.WithPropID(ovPropID), homun.WithChecks(60))
}

func FuzzOverlayToastBundleStatefulHomun(f *testing.F) {
	homun.Fuzz(f, overlayToastProperty, homun.WithPropID(ovPropID))
}
