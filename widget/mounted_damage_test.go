package widget_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type damageScene struct {
	p                           *ggui.Probe
	card                        *widget.BoxWidget
	fill, alt, text, translated *ggui.StateValue[color.Color]
	radius, width, progress     *ggui.StateValue[float64]
	pad                         *ggui.StateValue[ggui.EdgeInsets]
	clicks                      *ggui.StateValue[int]
	open                        *ggui.StateValue[bool]
	mounts, cleanups            int
}

func newDamageScene() *damageScene {
	s := &damageScene{
		fill: ggui.State[color.Color](color.Black), alt: ggui.State[color.Color](color.White),
		text: ggui.State[color.Color](color.White), translated: ggui.State[color.Color](color.Black),
		radius: ggui.State(4.), width: ggui.State(80.), progress: ggui.State(0.25), pad: ggui.State(ggui.Insets(8)),
		clicks: ggui.State(0), open: ggui.State(false),
	}
	content := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
		s.mounts++
		m.OnCleanup(func() { s.cleanups++ })
		return &widthProbeNode{id: 1}
	})
	popup := widget.Popup(widget.Text("anchor"), ggui.If(s.open, func() ggui.Widget { return widget.Row(content, content) })).BindOpen(s.open).Animated(false)
	s.card = widget.Box(widget.Column(
		widget.Textf("n=%d", s.clicks).BindColor(s.text),
		widget.EmptyBox().BindWidth(s.width).Height(20).BindFill(s.fill),
	)).BindFill(s.fill).BindPadding(s.pad).BindRadius(s.radius)
	shifted := widget.Transform(widget.Transform(widget.EmptyBox().Size(24, 12).BindFill(s.translated)).Translate(4, 2)).Translate(-2, 3)
	s.p = ggui.NewProbe(widget.Column(
		widget.Tap(s.card, ggui.AddBy(s.clicks, 1)),
		shifted, ui.Progress(s.progress), popup,
	).Gap(8), ggui.Sz(240, 200)).Strict().SetReducedMotion(true)
	s.p.Frame()
	return s
}

type damageModel struct {
	open           bool
	mounts, clicks int
	binding        string
}
type damageAction struct {
	stateful.AlwaysPre[damageModel]
	op    string
	value int
}

func (a damageAction) String() string { return fmt.Sprintf("%s(%d)", a.op, a.value) }
func (a damageAction) Invoke(s *damageScene) stateful.Observation[damageModel] {
	p := s.p
	before := p.LayoutCount()
	col := color.NRGBA{R: uint8(a.value), G: 100, B: 220, A: 255}
	change := func(sig *ggui.StateValue[color.Color]) {
		next := col
		if p.Read(sig) == next {
			next.G++
		}
		p.Set(sig, color.Color(next))
	}
	width := float64(45 + a.value%90)
	if width == p.Read(s.width) {
		width++
	}
	pad := ggui.Insets(float64(a.value%12 + 1))
	if pad == p.Read(s.pad) {
		pad = ggui.Insets(13)
	}
	switch a.op {
	case "fill":
		change(s.fill)
	case "alt":
		change(s.alt)
	case "text":
		change(s.text)
		p.Set(s.radius, float64(a.value%12))
	case "translate":
		change(s.translated)
	case "width":
		p.Set(s.width, width)
	case "padding":
		p.Set(s.pad, pad)
	case "mixed", "progress":
		change(s.text)
		change(s.translated)
		v := float64(a.value) / 255
		if v == p.Read(s.progress) {
			v = 1 - v
		}
		p.Set(s.progress, v)
		if a.op == "mixed" {
			p.Set(s.width, width)
			p.Set(s.pad, pad)
		}
	// Pair a binding switch with unrelated damage to catch stale partial paints.
	case "constant":
		p.Do(func(ggui.UI) { s.card.Fill(col) })
		change(s.translated)
	case "rebind":
		p.Do(func(ggui.UI) { s.card.BindFill(s.alt) })
		change(s.translated)
	case "click":
		p.Click(ggui.Pt(20, 20))
	case "popup":
		p.Set(s.open, !p.Read(s.open))
	}
	var staleProgress bool
	switch a.op {
	case "advance":
		p.Advance(16 * time.Millisecond)
	case "progress", "mixed":
		// Semantics drives a frame itself.
		sem, ok := p.Semantics().Find(ggui.RoleProgress, "")
		staleProgress = !ok || sem.Node.Now != p.Read(s.progress)
	default:
		p.Frame()
	}
	layouts := p.LayoutCount() - before
	damage := p.LastPaintDamage()
	return stateful.Observe("frame", func(m *damageModel) error {
		switch a.op {
		case "width", "padding", "mixed":
			if layouts == 0 {
				return fmt.Errorf("%s skipped layout", a.op)
			}
		case "fill", "alt", "text", "translate":
			if layouts != 0 {
				return fmt.Errorf("%s triggered %d layouts", a.op, layouts)
			}
			if !m.open && len(damage) == 0 {
				return fmt.Errorf("%s missing partial damage", a.op)
			}
		case "constant", "rebind":
			if len(damage) > 0 {
				covered := false
				for _, d := range damage {
					covered = covered || d.Contains(ggui.Pt(20, 20))
				}
				if !covered {
					return fmt.Errorf("setter missed card: %v", damage)
				}
			}
			m.binding = "constant"
			if a.op == "rebind" {
				m.binding = "alt"
			}
		case "click":
			m.clicks++
		case "popup":
			m.open = !m.open
			if m.open {
				m.mounts += 2
			}
		}
		if staleProgress {
			return fmt.Errorf("stale progress")
		}
		return nil
	})
}

func damageConfig() stateful.Config[*damageScene, damageModel] {
	return stateful.Config[*damageScene, damageModel]{
		MaxSteps: 20, NewSUT: newDamageScene,
		NewModel: func() damageModel { return damageModel{binding: "fill"} },
		Actions: []stateful.ActionSpec[*damageScene, damageModel]{
			stateful.Spec[*damageScene, damageModel]("frame", 1, func(m damageModel) homun.Gen[damageAction] {
				ops := []string{"fill", "text", "translate", "width", "padding", "mixed", "progress", "popup", "advance"}
				if !m.open {
					ops = append(ops, "click")
				}
				if m.binding != "constant" {
					ops = append(ops, "constant")
				}
				if m.binding != "alt" {
					ops = append(ops, "rebind")
				} else {
					ops = append(ops, "alt", "alt")
				}
				return homun.Custom(func(s *homun.Source) damageAction {
					return damageAction{op: s.Draw(gen.OneOf(ops...)), value: s.Draw(gen.IntRange(0, 255))}
				})
			}),
		},
		CheckInvariant: func(s *damageScene, m damageModel) error {
			live := 0
			if m.open {
				live = 2
			}
			if s.mounts != m.mounts || s.cleanups != m.mounts-live || s.p.Read(s.open) != m.open {
				return fmt.Errorf("popup mounts/cleanups %d/%d want %d/%d", s.mounts, s.cleanups, m.mounts, m.mounts-live)
			}
			if got := s.p.Read(s.clicks); got != m.clicks {
				return fmt.Errorf("clicks %d want %d", got, m.clicks)
			}
			return nil
		},
		CloseSUT: func(s *damageScene) {
			s.p.Close()
			if s.mounts != s.cleanups || s.p.LiveComputations() != 0 {
				panic("leaked popup or computation")
			}
		},
	}
}
func TestMountedSettersAndDamageStateful(t *testing.T) {
	stateful.Run(t, damageConfig(), homun.WithChecks(40))
}
func FuzzMountedSettersAndDamage(f *testing.F) { homun.Fuzz(f, stateful.Property(damageConfig())) }
