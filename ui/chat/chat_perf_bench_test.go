package chat_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func makeMessages(n int) []chat.MessageEntry {
	entries := make([]chat.MessageEntry, n)
	for i := range n {
		entries[i] = chat.MessageEntry{
			ID:      fmt.Sprintf("m-%d", i),
			Content: widget.Text(fmt.Sprintf("Message %d", i)).NoWrap(),
			Anchor:  i%10 == 0,
		}
	}
	return entries
}

func BenchmarkMessageScrollerPaintSurface(b *testing.B) {
	entries := makeMessages(2000)
	src := ggui.State(entries)
	sc := chat.MessageScroller(src).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return sc }, ggui.Sz(500, 400))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Trackpad(ggui.Pt(250, 200), ggui.Pt(0, 10))
		p.Step(16 * time.Millisecond)
	}
}

func BenchmarkMessageScrollerSave(b *testing.B) {
	entries := makeMessages(2000)
	src := ggui.State(entries)
	sc := chat.MessageScroller(src).Height(400)
	env := theme.Default().Apply(ggui.Env{})
	sc.Layout(ggui.Tight(ggui.Sz(500, 400)), env)
	b.ReportAllocs()
	for b.Loop() {
		_ = sc.Save()
	}
}

func BenchmarkMessageScrollerLayout(b *testing.B) {
	entries := makeMessages(500)
	src := ggui.State(entries)
	sc := chat.MessageScroller(src).Height(400)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(500, 400))
	sc.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		sc.Layout(cs, env)
	}
}

func BenchmarkMessageScrollerStreamTail2000(b *testing.B) {
	entries := makeMessages(2000)
	src := ggui.State(entries)
	sc := chat.MessageScroller(src).Height(400).AutoScroll(true).Animation(0)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(500, 400))
	sc.Layout(cs, env)
	wA := widget.Text("Streaming token chunk A").NoWrap()
	wB := widget.Text("Streaming token chunk B").NoWrap()
	bufA := append([]chat.MessageEntry(nil), entries...)
	bufB := append([]chat.MessageEntry(nil), entries...)
	bufA[len(bufA)-1].Content = wA
	bufB[len(bufB)-1].Content = wB
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if i&1 == 0 {
			ggui.RunAction(ggui.SetTo(src, bufA))
		} else {
			ggui.RunAction(ggui.SetTo(src, bufB))
		}
		sc.Layout(cs, env)
		i++
	}
}

func makeTraceSteps(n int) []chat.TraceStep {
	steps := make([]chat.TraceStep, n)
	for i := range n {
		steps[i] = chat.TraceStep{
			ID:          fmt.Sprintf("step-%d", i),
			Title:       fmt.Sprintf("Step %d", i),
			Description: fmt.Sprintf("Executing step %d", i),
			Status:      chat.TraceCompleted,
			Duration:    120 * time.Millisecond,
			Details:     widget.Text("Details content"),
		}
	}
	return steps
}

func BenchmarkTraceLayoutUnchanged(b *testing.B) {
	steps := ggui.State(makeTraceSteps(60))
	expanded := ggui.State(map[string]bool{"step-0": true})
	tr := chat.Trace().BindSteps(steps).BindExpanded(expanded)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(500, 800))
	tr.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		tr.Layout(cs, env)
	}
}

func BenchmarkBubbleLayout(b *testing.B) {
	bub := chat.Bubble(widget.Text("Hello world"))
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(400, 200))
	bub.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		bub.Layout(cs, env)
	}
}
