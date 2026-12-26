package ggui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

// probesOf makes a WindowProbe for each of the windows of one App, on the
// App's runtime and clock as a running App's windows are, and runs each to
// rest or through a few frames.
func probesOf(t testing.TB, size Size, builds ...Builder) (*App, []*WindowProbe) {
	t.Helper()
	cfg := Config{Width: int(size.W), Height: int(size.H)}
	a := New(cfg, builds[0])
	for _, b := range builds[1:] {
		if _, err := a.OpenWindow(cfg, b); err != nil {
			t.Fatal(err)
		}
	}
	var ps []*WindowProbe
	for _, w := range a.windows {
		w.isHeadless = true
		w.dialogs, w.clipboard = &platform.StubFilePicker{}, &platform.MemoryClipboard{}
		ps = append(ps, &WindowProbe{w: w, screen: ggfx.NewImage(int(size.W), int(size.H)), webOpaque: true})
	}
	a.main.world().frame.pinned = time.Unix(1000, 0)
	a.running = true
	t.Cleanup(func() {
		a.running = false
		a.Close()
		for _, p := range ps {
			p.screen.Deallocate()
		}
	})
	for range 3 {
		for _, p := range ps {
			stepIn(t, a, p, 16*time.Millisecond)
		}
	}
	return a, ps
}

// stepIn runs a frame of p's window as a's event loop does: the other
// windows then follow what it wrote.
func stepIn(t testing.TB, a *App, p *WindowProbe, d time.Duration) WindowFrame {
	t.Helper()
	fr := p.Step(d)
	if err := a.follow(p.w); err != nil {
		t.Fatal(err)
	}
	return fr
}

// shows is a widget that keeps in *seen what it last painted, which value
// reads: in its layout, or in its paint.
func shows(seen *float64, inLayout bool, value func(dst *Canvas, r Rect) float64) Widget {
	var laid float64
	return FromFuncs(func(c Constraints, _ Env) Size {
		if inLayout {
			laid = value(nil, Rect{})
		}
		return c.Constrain(Sz(40, 10))
	}, func(dst *Canvas, r Rect) {
		if inLayout {
			*seen = laid
		} else {
			*seen = value(dst, r)
		}
	})
}

// paintOnly reads src as a bound fill does: a paint within r reads it, and
// nothing else.
func paintOnly(dst *Canvas, r Rect, src Source[float64]) (v float64) {
	reactive.Measure(func(dep reactive.LayoutSource, _ uint64) { dst.RecordPaintRead(r, dep) }, func() { v = reactive.Get(src) })
	return v
}

// One window's write reaches another that depends on it, however it does,
// and asks a frame of no other: neither one that shows what it showed nor,
// while the change goes on, one the pointer crosses.
func TestAWriteReachesTheWindowsThatDependOnIt(t *testing.T) {
	envLevel := NewEnvKey[float64]("level")
	runs := 0 // of the reading window's effect, in the cases it has one
	for name, reader := range map[string]func(sig *StateValue[float64], seen *float64) Widget{
		"layout": func(sig *StateValue[float64], seen *float64) Widget {
			return shows(seen, true, func(*Canvas, Rect) float64 { return reactive.Get(sig) })
		},
		"cached layout": func(sig *StateValue[float64], seen *float64) Widget {
			return Cached(Cached(shows(seen, true, func(*Canvas, Rect) float64 { return reactive.Get(sig) })))
		},
		"paint": func(sig *StateValue[float64], seen *float64) Widget {
			return shows(seen, false, func(*Canvas, Rect) float64 { return reactive.Get(sig) })
		},
		"paint alone": func(sig *StateValue[float64], seen *float64) Widget {
			return shows(seen, false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, sig) })
		},
		"derived": func(sig *StateValue[float64], seen *float64) Widget {
			twice := Derived(func(r Read) float64 { return r.Get(sig) * 2 })
			return shows(seen, false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, twice) / 2 })
		},
		"lifted": func(sig *StateValue[float64], seen *float64) Widget {
			lifted := NewLift(func(r Read, by float64) float64 { return r.Get(sig) * by }).Bind(1)
			return shows(seen, true, func(*Canvas, Rect) float64 { return reactive.Get(lifted) })
		},
		"rebuild": func(sig *StateValue[float64], seen *float64) Widget {
			return View(sig, func(v float64) Widget { return shows(seen, false, func(*Canvas, Rect) float64 { return v }) })
		},
		"environment": func(sig *StateValue[float64], seen *float64) Widget {
			return WithEnv(func(env Env) Env { return env.With(envLevel, reactive.Get(sig)) }, FromFuncs(func(c Constraints, env Env) Size {
				*seen, _ = env.Get(envLevel)
				return c.Constrain(Sz(40, 10))
			}, func(*Canvas, Rect) {}))
		},
		"paint, moving with no place": func(sig *StateValue[float64], seen *float64) Widget {
			return shows(seen, false, func(dst *Canvas, _ Rect) float64 {
				dst.Overlay(func(*Canvas) { Now() })
				return reactive.Get(sig)
			})
		},
		"effect": func(sig *StateValue[float64], seen *float64) Widget {
			return Component(func(Build) Widget {
				field := 0.0
				reactive.Watch(sig, func(v float64) { field, runs = v, runs+1 })
				return shows(seen, false, func(*Canvas, Rect) float64 { return field })
			})
		},
		"effect, a watch's": func(sig *StateValue[float64], seen *float64) Widget {
			return Component(func(b Build) Widget {
				field := 0.0
				b.Watch(sig, func(_ UI, v float64) Cleanup { field, runs = v, runs+1; return nil })
				return shows(seen, false, func(*Canvas, Rect) float64 { return field })
			})
		},
		"effect writing on": func(sig *StateValue[float64], seen *float64) Widget {
			return Component(func(Build) Widget {
				copied := State(0.0)
				reactive.Watch(sig, func(v float64) { reactive.Set(copied, v); runs++ })
				return shows(seen, false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, copied) })
			})
		},
		"overlay": func(sig *StateValue[float64], seen *float64) Widget {
			return FromFuncs(sized(40, 10).Layout, func(dst *Canvas, _ Rect) {
				dst.Overlay(func(*Canvas) { *seen = reactive.Get(sig) })
			})
		},
		// As a popup lays its content out where it is painted, and keeps it.
		"overlay, laid out": func(sig *StateValue[float64], seen *float64) Widget {
			content := Cached(Cached(shows(seen, true, func(*Canvas, Rect) float64 { return reactive.Get(sig) })))
			var at Env
			return FromFuncs(func(c Constraints, env Env) Size {
				at = env
				return c.Constrain(Sz(40, 10))
			}, func(dst *Canvas, _ Rect) {
				dst.Overlay(func(dst *Canvas) { dst.Paint(content, Rct(Pt(50, 50), MeasureWidget(content, Loose(Sz(90, 40)), at))) })
			})
		},
		"field and Invalidate": func(sig *StateValue[float64], seen *float64) Widget {
			return Component(func(Build) Widget {
				field, at := 0.0, Env{}
				reactive.UntrackDo(func() {
					reactive.Observe(func() {
						field = reactive.Get(sig)
						if at.rev != 0 {
							Invalidate(at)
						}
					})
				})
				return Cached(FromFuncs(func(c Constraints, env Env) Size {
					at, *seen = env, field
					return c.Constrain(Sz(40, 10))
				}, func(*Canvas, Rect) {}))
			})
		},
		"presented": func(sig *StateValue[float64], seen *float64) Widget {
			return Component(func(b Build) Widget {
				b.Present(State(true), NewOverlay(OverlaySpec{Build: func(func()) Widget {
					return shows(seen, true, func(*Canvas, Rect) float64 { return reactive.Get(sig) })
				}}))
				return sized(10, 10)
			})
		},
		"paint under the pointer": func(sig *StateValue[float64], seen *float64) Widget {
			return shows(seen, false, func(dst *Canvas, r Rect) float64 {
				if dst.PointerIn(r) {
					return reactive.Get(sig)
				}
				return -1
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			sig := State(0.0)
			var seen, own float64
			a, ps := probesOf(t, Sz(200, 100),
				func() Widget {
					return shows(&own, false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, sig) })
				},
				func() Widget { return reader(sig, &seen) },
				func() Widget { return Cached(sized(10, 10)) })
			writes, reads, still := ps[0], ps[1], ps[2]
			// The pointer comes to the reader in a frame painted in part.
			reads.Move(Pt(150, 50))
			reads.w.Repaint()
			stepIn(t, a, reads, 16*time.Millisecond)
			reads.Move(Pt(5, 5))
			stepIn(t, a, reads, 16*time.Millisecond)
			for i := range 4 {
				ran := runs
				reactive.Set(sig, float64(i+1))
				stepIn(t, a, writes, 16*time.Millisecond)
				if hasEffect := strings.HasPrefix(name, "effect"); hasEffect && runs != ran+1 {
					t.Fatalf("write %d ran the reading window's effect %d times, want once", i, runs-ran)
				}
				if reads.w.dirty.Load() == 0 {
					t.Fatalf("write %d asked no frame of the window that reads it", i)
				}
				stepIn(t, a, reads, 0)
				if own != float64(i+1) || seen != own {
					t.Fatalf("write %d: its window shows %v and the other %v", i, own, seen)
				}
				if still.w.dirty.Load() != 0 {
					t.Fatalf("write %d asked a frame of a window that does not read it", i)
				}
				if i == 2 {
					still.Move(Pt(150, 50))
				}
				if fr := stepIn(t, a, still, 0); fr.Painted != FrameSkipped {
					t.Fatalf("write %d had the still window painted %v", i, fr.Painted)
				}
			}
		})
	}
}

// What no signal tells of still has the other windows painted: the
// environment they share, the default font, and what a finished timeline's
// callback changed.
func TestWhatNoSignalTellsOfReachesEveryWindow(t *testing.T) {
	for name, change := range map[string]func(a *App, tl *TimelineValue) time.Duration{
		"environment": func(a *App, _ *TimelineValue) time.Duration {
			reactive.Update(a.main.world().environment(), func(e Env) Env { return e.With(ReducedMotionKey, true) })
			return 0
		},
		"font": func(a *App, _ *TimelineValue) time.Duration {
			a.main.world().bumpFontGen()
			return 0
		},
		"a done callback": func(_ *App, tl *TimelineValue) time.Duration {
			tl.Play()
			return 60 * time.Millisecond
		},
	} {
		t.Run(name, func(t *testing.T) {
			var tl *TimelineValue
			a, ps := probesOf(t, Sz(100, 100), func() Widget {
				tl = Timeline(50 * time.Millisecond).OnDone(func() {})
				return sized(10, 10)
			}, func() Widget { return Cached(sized(10, 10)) })
			d := change(a, tl)
			stepIn(t, a, ps[0], 0)
			stepIn(t, a, ps[0], d)
			if ps[1].w.dirty.Load() == 0 {
				t.Fatal("the other window was asked for no frame")
			}
			if fr := stepIn(t, a, ps[1], 0); fr.Painted != FrameWhole {
				t.Fatalf("the other window was painted %v, want whole", fr.Painted)
			}
		})
	}
}

// A window minimized or covered while another writes runs no frame, and shows
// the write once it is back.
func TestAWindowBackOnScreenShowsWhatWasWrittenMeanwhile(t *testing.T) {
	sig := State(0.0)
	var seen float64
	a, ps := probesOf(t, Sz(100, 100), func() Widget { return sized(10, 10) },
		func() Widget {
			return shows(&seen, false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, sig) })
		})
	writes, away := ps[0], ps[1]
	reactive.Set(away.w.state, WindowMinimized)
	for i := range 3 {
		reactive.Set(sig, float64(i+1))
		stepIn(t, a, writes, 16*time.Millisecond)
	}
	// A frame that writes nothing leaves what came before it owed.
	writes.w.Repaint()
	stepIn(t, a, writes, 16*time.Millisecond)
	reactive.Set(away.w.state, WindowNormal)
	if stepIn(t, a, away, 0); seen != 3 {
		t.Fatalf("the window shows %v, want what was written last", seen)
	}
}

// Work posted to a window or to the App is settled before the frame that
// shows it, which paints what painting whole would: in part for a write that
// paints alone read, whole for one that laid something out.
func TestPostedWorkPaintsWhatItReaches(t *testing.T) {
	for _, tc := range []struct {
		name string
		work func(fill, width *StateValue[float64])
		want FramePaint
	}{
		{"nothing", func(_, _ *StateValue[float64]) {}, FrameSkipped},
		{"a paint", func(fill, _ *StateValue[float64]) { reactive.Set(fill, 200) }, FramePartial},
		{"a layout", func(_, width *StateValue[float64]) { reactive.Set(width, 90) }, FrameWhole},
		{"a paint and a layout", func(fill, width *StateValue[float64]) { reactive.Set(fill, 200); reactive.Set(width, 90) }, FrameWhole},
		{"a layout asked for", func(_, _ *StateValue[float64]) { reactive.RequestLayout() }, FrameWhole},
	} {
		for _, toApp := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, to the App %v", tc.name, toApp), func(t *testing.T) {
				fill, width := State(20.0), State(40.0)
				var filled, laid float64
				a, ps := probesOf(t, Sz(200, 100), func() Widget {
					return FromFuncs(func(c Constraints, _ Env) Size {
						laid = reactive.Get(width)
						return c.Constrain(c.Max())
					}, func(dst *Canvas, r Rect) {
						filled = paintOnly(dst, Rct(Pt(20, 20), Sz(laid, 30)), fill)
					})
				})
				post := ps[0].w.Post
				if toApp {
					post = a.Post
				}
				post(func() { tc.work(fill, width) })
				if err := a.drain(); err != nil {
					t.Fatal(err)
				}
				if fr := stepIn(t, a, ps[0], 16*time.Millisecond); fr.Painted != tc.want {
					t.Errorf("painted %v, want %v", fr.Painted, tc.want)
				}
				if filled != reactive.Get(fill) || laid != reactive.Get(width) {
					t.Errorf("shows %v and %v, want %v and %v", filled, laid, reactive.Get(fill), reactive.Get(width))
				}
			})
		}
	}
}

// What an effect keeps in a field shows with the write it ran for, though
// all that reads the signal is a paint elsewhere in the window: whether the
// write came posted, from an animation's step or on its own.
func TestAnEffectsFieldShowsBesideAPaintOnlyWrite(t *testing.T) {
	for _, kind := range []string{"posted", "posted, painted by nothing", "stepped", "stepped, painted by nothing", "written"} {
		for effect, keep := range map[string]func(b Build, src Source[float64], set func(float64)){
			"watch": func(b Build, src Source[float64], set func(float64)) {
				b.Watch(src, func(_ UI, v float64) Cleanup { set(v); return nil })
			},
			"effect": func(b Build, src Source[float64], set func(float64)) {
				b.Effect(func(r Read) Cleanup { set(r.Get(src)); return nil })
			},
		} {
			t.Run(kind+"/"+effect, func(t *testing.T) {
				sig := State(0.0)
				var tw *TweenValue[float64]
				var seen, filled float64
				a, ps := probesOf(t, Sz(200, 100), func() Widget {
					return Component(func(b Build) Widget {
						var src Source[float64] = sig
						at := Rct(Pt(100, 50), Sz(40, 30))
						if strings.HasPrefix(kind, "stepped") {
							tw = Tween(0.0, 48*time.Millisecond)
							src = tw
						}
						if strings.HasSuffix(kind, "nothing") {
							at.Size = Size{}
						}
						field := 0.0
						keep(b, src, func(v float64) { field = v })
						mark := shows(&seen, false, func(*Canvas, Rect) float64 { return field })
						return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(c.Max()) }, func(dst *Canvas, _ Rect) {
							filled = paintOnly(dst, at, src)
							dst.Paint(mark, Rct(Pt(0, 0), Sz(20, 20)))
						})
					})
				})
				switch {
				case strings.HasPrefix(kind, "posted"):
					ps[0].w.Post(func() { reactive.Set(sig, 5) })
					if err := a.drain(); err != nil {
						t.Fatal(err)
					}
				case kind == "written":
					reactive.Set(sig, 5)
				default:
					reactive.Set(tw, 5)
				}
				for i := range 6 {
					stepIn(t, a, ps[0], 16*time.Millisecond)
					if seen != filled {
						t.Fatalf("frame %d shows %v beside %v", i, seen, filled)
					}
				}
				if seen != 5 {
					t.Fatalf("shows %v, want 5", seen)
				}
			})
		}
	}
}

// A FocusRef focused from one window's handler moves the focus in the window
// its widget stands in, with nothing written that the window reads.
func TestAFocusRefFocusesInTheWindowItsWidgetStandsIn(t *testing.T) {
	var ref FocusRef
	field := &focusLog{}
	a, ps := probesOf(t, Sz(100, 100), func() Widget { return sized(10, 10) }, func() Widget {
		return ref.Attach(FromFuncs(sized(40, 10).Layout, func(dst *Canvas, r Rect) { dst.HitKey(r, field) }))
	})
	stepIn(t, a, ps[0], 16*time.Millisecond) // the window the call is from
	ref.Focus()
	if ps[1].w.dirty.Load() == 0 {
		t.Fatal("the widget's window was asked for no frame")
	}
	if stepIn(t, a, ps[1], 0); !field.focused {
		t.Error("the widget was not focused")
	}
	ps[1].w.Close()
	stepIn(t, a, ps[0], 16*time.Millisecond)
	ref.Focus()
	if ps[0].w.dirty.Load() == 0 {
		t.Error("with the widget's window closed, the caller's was asked for no frame")
	}
}

type focusLog struct{ focused bool }

func (l *focusLog) HandleKey(e KeyEvent) {
	switch e.Kind {
	case KeyFocus:
		l.focused = true
	case KeyBlur:
		l.focused = false
	}
}

// A window that moves where no region says keeps the frames it asked for,
// though what another wrote does not reach it.
func TestAWindowMovingWithNoPlaceKeepsItsFramesBesideAnother(t *testing.T) {
	sig, painted := State(0.0), 0
	a, ps := probesOf(t, Sz(100, 100),
		func() Widget {
			return shows(new(float64), false, func(dst *Canvas, r Rect) float64 { return paintOnly(dst, r, sig) })
		},
		func() Widget {
			return FromFuncs(sized(40, 10).Layout, func(dst *Canvas, _ Rect) {
				dst.Overlay(func(*Canvas) { painted++; Now() })
			})
		})
	for i := range 4 {
		reactive.Set(sig, float64(i+1))
		stepIn(t, a, ps[0], 16*time.Millisecond)
		before := painted
		if fr := stepIn(t, a, ps[1], 0); painted == before || !fr.Next {
			t.Fatalf("frame %d was painted %v, asking for the next %v", i, fr.Painted, fr.Next)
		}
	}
}

// A signal written as one window paints, that an effect of another keeps in a
// field, reaches the other though no flush has run the effect yet.
func TestAWriteMadeInAPaintReachesAnotherWindowsEffect(t *testing.T) {
	sig, wrote := State(0.0), State(0.0)
	var seen float64
	a, ps := probesOf(t, Sz(100, 100),
		func() Widget {
			return FromFuncs(sized(40, 10).Layout, func(*Canvas, Rect) { reactive.Set(wrote, reactive.Get(sig)) })
		},
		func() Widget {
			return Component(func(b Build) Widget {
				field := 0.0
				b.Watch(wrote, func(_ UI, v float64) Cleanup { field = v; return nil })
				return shows(&seen, false, func(*Canvas, Rect) float64 { return field })
			})
		})
	reactive.Set(sig, 3)
	stepIn(t, a, ps[0], 16*time.Millisecond)
	if ps[1].w.dirty.Load() == 0 {
		t.Fatal("the other window was asked for no frame")
	}
	if stepIn(t, a, ps[1], 0); seen != 3 {
		t.Errorf("the other window shows %v, want 3", seen)
	}
}

// handedTo hands every pointer event to a func.
type handedTo func(PointerEvent)

func (f handedTo) HandlePointer(ev PointerEvent) bool { f(ev); return true }

// What a handler changes shows in every window with no Repaint, kept in a
// signal or not, as it does in the window it ran in. An animation that a
// window reads nothing of still leaves that window alone.
func TestWhatAHandlerChangesShowsInEveryWindow(t *testing.T) {
	plain, unrelated := 0, State(0)
	add := func() { plain++ }
	for name, tc := range map[string]struct {
		on  func(PointerEvent)
		act func(a *App, p *WindowProbe)
	}{
		"a click": {
			func(ev PointerEvent) {
				if ev.Kind == PointerDown {
					add()
				}
			},
			func(_ *App, p *WindowProbe) { p.Press(Pt(20, 20)) },
		},
		"a drag that writes a signal": {
			func(ev PointerEvent) {
				if ev.Kind == PointerDrag {
					add()
					reactive.Set(unrelated, plain)
				}
			},
			func(a *App, p *WindowProbe) {
				p.Press(Pt(20, 20))
				stepIn(t, a, p, 16*time.Millisecond)
				p.Move(Pt(24, 24))
			},
		},
		"a menu item":       {nil, func(a *App, p *WindowProbe) { p.w.post(a.handling(add)) }},
		"a global shortcut": {nil, func(a *App, _ *WindowProbe) { a.postHandler(add) }},
	} {
		t.Run(name, func(t *testing.T) {
			plain = 0
			var here, there int
			draws := func(seen *int) Widget {
				return FromFuncs(sized(40, 40).Layout, func(*Canvas, Rect) { *seen = plain })
			}
			a, ps := probesOf(t, Sz(600, 400), func() Widget {
				mark := draws(&here)
				return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(c.Max()) }, func(dst *Canvas, _ Rect) {
					if tc.on != nil {
						dst.HitPointer(Rct(Pt(0, 0), Sz(40, 40)), handedTo(tc.on))
					}
					dst.Paint(mark, Rct(Pt(500, 300), Sz(40, 40)))
				})
			}, func() Widget { return Cached(draws(&there)) })
			ps[0].Move(Pt(20, 20))
			stepIn(t, a, ps[0], 16*time.Millisecond)
			stepIn(t, a, ps[1], 0)
			for i := range 3 {
				tc.act(a, ps[0])
				if err := a.drain(); err != nil {
					t.Fatal(err)
				}
				stepIn(t, a, ps[0], 16*time.Millisecond)
				stepIn(t, a, ps[1], 0)
				if plain != i+1 || here != plain || there != plain {
					t.Fatalf("changed to %d, its window shows %d and the other %d", plain, here, there)
				}
				ps[0].Release(Pt(20, 20))
				ps[0].Move(Pt(20, 20))
				stepIn(t, a, ps[0], 16*time.Millisecond)
				stepIn(t, a, ps[1], 0)
			}
		})
	}
}
