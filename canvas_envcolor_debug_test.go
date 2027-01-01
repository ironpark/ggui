package ggui

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
)

// Exercise forwarding methods too, so diagnostics must point past them.
func canvasColorDraws(src *ggfx.Image) map[string]func(*Canvas, color.Color) {
	r := Rct(Pt(4, 4), Sz(20, 20))
	k := AllCorners(5)
	var path Path
	path.RoundRect(r, 3)
	gradient := func(v color.Color) Gradient {
		return LinearGradient(0, Stops(nil, color.Transparent, v)...)
	}
	return map[string]func(*Canvas, color.Color){
		"FillRect":              func(c *Canvas, v color.Color) { c.FillRect(r, v) },
		"FillRounded":           func(c *Canvas, v color.Color) { c.FillRounded(r, k, v) },
		"FillRoundRect":         func(c *Canvas, v color.Color) { c.FillRoundRect(r, 2, v) },
		"StrokeRounded":         func(c *Canvas, v color.Color) { c.StrokeRounded(r, k, 2, v) },
		"StrokeRoundRect":       func(c *Canvas, v color.Color) { c.StrokeRoundRect(r, 0, 2, v) },
		"StrokeLine":            func(c *Canvas, v color.Color) { c.StrokeLine(r.Origin, r.Center(), 2, v) },
		"FillCircle":            func(c *Canvas, v color.Color) { c.FillCircle(r.Center(), 8, v) },
		"StrokeCircle":          func(c *Canvas, v color.Color) { c.StrokeCircle(r.Center(), 8, 2, v) },
		"FillPath":              func(c *Canvas, v color.Color) { c.FillPath(&path, v) },
		"StrokePath":            func(c *Canvas, v color.Color) { c.StrokePath(&path, 2, v) },
		"StrokePathAt":          func(c *Canvas, v color.Color) { c.StrokePathAt(&path, Pt(1, 1), 2, v) },
		"FillPathGradient":      func(c *Canvas, v color.Color) { c.FillPathGradient(&path, r, color.Transparent, v) },
		"FillGradientRect":      func(c *Canvas, v color.Color) { c.FillGradientRect(r, gradient(v)) },
		"FillGradientRoundRect": func(c *Canvas, v color.Color) { c.FillGradientRoundRect(r, 2, gradient(v)) },
		"FillGradientRounded":   func(c *Canvas, v color.Color) { c.FillGradientRounded(r, k, gradient(v)) },
		"FillGradientPath":      func(c *Canvas, v color.Color) { c.FillGradientPath(&path, r, gradient(v)) },
		"DrawImage":             func(c *Canvas, v color.Color) { c.DrawImage(src, r, ImageOptions{Tint: v}) },
		"paintTextEffects": func(c *Canvas, v color.Color) {
			paintTextEffects(c, r, r, 0, gradient(v), 0, nil, ShadowStyle{}, nil, nil, nil)
		},
		"DrawText":      func(c *Canvas, v color.Color) { c.DrawText("x", nil, 14, r.Origin, v) },
		"DrawTextStyle": func(c *Canvas, v color.Color) { c.DrawTextStyle("x", TextStyle{Color: v}, r.Origin) },
		"DrawTextCells": func(c *Canvas, v color.Color) { c.DrawTextCells("x", TextStyle{Color: v}, r.Origin, 8) },
		"Shadow":        func(c *Canvas, v color.Color) { c.Shadow(r, 3, ShadowStyle{Color: v}) },
		"ShadowRounded": func(c *Canvas, v color.Color) { c.ShadowRounded(r, k, ShadowStyle{Color: v}) },
	}
}

type canvasToken struct{ color.Color }

func (canvasToken) Resolve(Env) color.Color { return color.White }

func TestCanvasEnvColor(t *testing.T) {
	// Even a token with a transparent fallback must be resolved first.
	var token color.Color = canvasToken{color.Transparent}
	src := ggfx.NewImage(2, 2)
	defer src.Deallocate()
	draws := canvasColorDraws(src)
	draws["DrawTextStyle/empty"] = func(c *Canvas, v color.Color) { c.DrawTextStyle("", TextStyle{Color: v}, Point{}) }
	draws["DrawTextCells/empty"] = func(c *Canvas, v color.Color) { c.DrawTextCells("", TextStyle{Color: v}, Point{}, 8) }
	draws["StrokePathStyle/nil"] = func(c *Canvas, v color.Color) { c.StrokePathStyle(nil, StrokeStyle{Width: 1}, v) }
	draws["StrokePathStyleAt/invalid"] = func(c *Canvas, v color.Color) { c.StrokePathStyleAt(&Path{}, Point{}, StrokeStyle{}, v) }
	draws["FillGradientPath/late"] = func(c *Canvas, v color.Color) {
		c.FillGradientPath(nil, Rect{}, LinearGradient(0, Stops(color.Black, v)...))
	}
	draws["DrawImage/nil"] = func(c *Canvas, v color.Color) { c.DrawImage(nil, Rect{}, ImageOptions{Tint: v}) }
	for name, draw := range draws {
		t.Run(name, func(t *testing.T) {
			var c Canvas
			draw(&c, ResolveColor(token, Env{}))
			if reactive.Debug {
				defer func() {
					msg := fmt.Sprint(recover())
					if !strings.Contains(msg, "unresolved EnvColor") || !strings.Contains(msg, "canvas_envcolor_debug_test.go:") {
						t.Fatalf("expected EnvColor panic with call site, got %q", msg)
					}
				}()
			}
			draw(&c, token)
		})
	}
}

func TestCanvasTransparentDraws(t *testing.T) {
	src := ggfx.NewImage(2, 2)
	defer src.Deallocate()
	img := ggfx.NewImage(32, 32)
	defer img.Deallocate()
	for _, target := range []*ggfx.Image{nil, img} {
		c := &Canvas{Image: target}
		f := c.fs()
		f.strict.reset(true)
		f.partial = true
		f.scopes = []paintScope{{}}
		for name, draw := range canvasColorDraws(src) {
			draw(c, color.NRGBA{R: 255})
			if len(f.strict.draws) != 0 || !f.scopes[0].bounds.Empty() {
				t.Fatalf("%s recorded a transparent draw (image=%v)", name, target != nil)
			}
		}
		c.RecordStrictText(Rect{}, nil, "nil")
		c.RecordStrictText(Rect{}, color.Transparent, "transparent")
		c.FillRect(Rect{Size: Sz(2, 2)}, nil)
		c.FillRect(Rect{Size: Sz(2, 2)}, color.RGBA{A: 1})
		if len(f.strict.draws) != 1 || f.strict.draws[0].kind != strictDrawFillRect {
			t.Fatalf("want only the visible fill, got %+v", f.strict.draws)
		}
	}
}

// Probe has no compositor. Arm a real watch and paint into an empty
// scope so the root and child layout rects cannot hide missing drew calls.
func WatchLoopForTest(c *Canvas, watch Rect, child Widget, box Rect) (bool, Rect) {
	f := c.fs()
	i := len(f.loopWatches)
	f.addLoopWatch(loopWatch{id: 1, rect: watch, armed: true})
	f.openScope(c, Rect{}, 0)
	defer f.closeScope(child, 0)
	child.(rawWidget).Paint(c, box)
	return f.loopWatches[i].covered, f.scopes[len(f.scopes)-1].bounds
}

func TestLoopCoverLeavesCaretAndNativeSlotAlone(t *testing.T) {
	var c Canvas
	r := Rect{Size: Sz(20, 20)}
	f := c.fs()
	f.nativeSlots = []paintedNativeSlot{{clip: r}}
	c.ReportCaret(r)
	f.addLoopWatch(loopWatch{id: 1, rect: r, armed: true})
	c.NoteLoopCover(r, color.Transparent)
	if f.loopWatches[0].covered {
		t.Fatal("transparent color covered loop")
	}
	c.NoteLoopCover(r, nil)
	if !f.loopWatches[0].covered || f.caretOccluded || len(f.nativeSlots[0].occluders) != 0 {
		t.Fatal("nil color must cover only the loop")
	}
	c.FillRect(r, color.Black)
	if !f.caretOccluded || !f.nativeSlots[0].fullyOccluded {
		t.Fatal("visible fill must also cover the caret and native slot")
	}
}
