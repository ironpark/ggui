package ui

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestWashedPillChipAndShortcutInput(t *testing.T) {
	w := Washed(widget.Text("hi"), color.NRGBA{R: 100, G: 150, B: 220, A: 255}, 6)
	p := ggui.NewProbe(widget.Column(w, Pill("OK", color.NRGBA{G: 200, A: 255}), Chip("abc1234")), ggui.Sz(240, 120))
	p.Frame()
	if _, _, _, a := w.Tint().RGBA(); a == 0 {
		t.Fatal("expected non-zero wash tint")
	}

	recording := false
	var gotKey ggui.KeyEvent
	resetCount := 0
	cancelCount := 0
	box := widget.Box(widget.Text("Cmd+K")).Pad(4, 8)
	si := ShortcutInput(box).
		Name("Quick open").
		Value("Cmd+K").
		RecordingFunc(func() bool { return recording }).
		OnToggle(func() { recording = !recording }).
		OnCancel(func() { recording = false; cancelCount++ }).
		OnReset(func() { resetCount++ }).
		OnKey(func(ev ggui.KeyEvent) { gotKey = ev; recording = false })

	sp := ggui.NewProbe(si, ggui.Sz(200, 40))
	sp.Frame()
	node, ok := sp.Find("Quick open")
	if !ok {
		t.Fatal("ShortcutInput semantics node not found")
	}
	sp.Click(node.Rect.Center())
	sp.Frame()
	if !recording {
		t.Fatal("expected recording after click")
	}
	if !si.ClaimsChord(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyTab}) {
		t.Fatal("expected ClaimsChord while recording")
	}
	si.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyK, Mods: ggui.Mods{Meta: true}})
	if gotKey.Key != ggui.KeyK || !gotKey.Mods.Meta {
		t.Fatalf("unexpected captured key: %+v", gotKey)
	}
	recording = true
	si.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyBackspace})
	if resetCount != 1 || cancelCount == 0 {
		t.Fatalf("expected reset and cancel on Backspace, got reset=%d cancel=%d", resetCount, cancelCount)
	}
}

func TestTabEaseLifecycle(t *testing.T) {
	te := NewTabEase().Duration(100 * time.Millisecond)
	slots := te.Plan([]string{"a", "b"}, nil, nil, map[string]string{"a": "g1", "b": "g1"}, true)
	if len(slots) != 2 || slots[0].ID != "a" || slots[1].ID != "b" {
		t.Fatalf("unexpected initial slots: %+v", slots)
	}
	te.Cell("a", widget.Text("A"), widget.Text("A"))
	te.Cell("b", widget.Text("B"), widget.Text("B"))
	te.Replace("b", "c")
	slots = te.Plan([]string{"a", "c"}, nil, nil, map[string]string{"a": "g1", "c": "g1"}, true)
	if len(slots) != 2 || slots[1].ID != "c" || !te.Settled("c") {
		t.Fatalf("expected replaced tab c settled at slot 1, got %+v settled=%v", slots, te.Settled("c"))
	}
}
