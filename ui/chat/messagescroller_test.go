package chat_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/widget"
)

// buttonTranscript is n 80px rows ten apart, each holding a button named
// "Row i", so a test can focus or reveal a row.
func buttonTranscript(n int) []chat.MessageEntry {
	out := make([]chat.MessageEntry, n)
	for i := range out {
		name := fmt.Sprintf("Row %d", i)
		out[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.Box(ui.Button(name, func(ggui.UI) {})).Height(80)}
	}
	return out
}

func TestMessageScrollerKeyboardScrollsAndClamps(t *testing.T) {
	t.Parallel()
	// Six 80px rows ten apart are 530 tall: 330 past a 200px viewport.
	s := chat.MessageScroller(ggui.State(transcript(6))).Height(200).Gap(10).Animation(0).Name("Chat")
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	chatNode, ok := p.Semantics().Find(ggui.RoleGroup, "Chat")
	if !ok {
		t.Fatalf("no group named Chat:\n%s", p.Semantics())
	}
	p.PerformAction(chatNode.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	for _, step := range []struct {
		key  ggui.KeyboardKey
		want float64
	}{
		{ggui.KeyHome, 0},
		{ggui.KeyArrowUp, 0},
		{ggui.KeyArrowDown, 40},
		{ggui.KeyPageDown, 220},
		{ggui.KeyPageDown, 330},
		{ggui.KeyArrowUp, 290},
		{ggui.KeyPageUp, 110},
		{ggui.KeyEnd, 330},
	} {
		p.Type(ggui.Mods{}, step.key)
		if got := s.Position(); got != step.want {
			t.Fatalf("after %v the transcript is at %v, want %v", step.key, got, step.want)
		}
	}
	if s.ConsumesKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyEnter}) || !s.ConsumesKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyPageUp}) {
		t.Fatal("the scroller consumes Enter or leaves PageUp to its parent")
	}
}

func TestMessageScrollerScrollMarginOffsetsMessageTargets(t *testing.T) {
	t.Parallel()
	s := chat.MessageScroller(ggui.State(transcript(8))).Height(200).Gap(10).Animation(0).ScrollMargin(20).Opening(chat.ScrollStart)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	s.ScrollToMessage("3", chat.ScrollAlignStart)
	p.Frame()
	// Row 3 starts at 270; the margin keeps 20px above it.
	if got := s.Position(); got != 250 {
		t.Fatalf("ScrollToMessage start with a 20px margin went to %v, want 250", got)
	}
	s.ScrollToMessage("5", chat.ScrollAlignEnd)
	p.Frame()
	// Row 5 ends at 530; its bottom sits 20px above the viewport's.
	if got := s.Position(); got != 530-200+20 {
		t.Fatalf("ScrollToMessage end with a 20px margin went to %v, want 350", got)
	}
	s.ScrollMargin(-5)
	s.ScrollToMessage("1", chat.ScrollAlignStart)
	p.Frame()
	if got := s.Position(); got != 90 {
		t.Fatalf("a negative margin was not treated as none: %v, want 90", got)
	}
}

func TestMessageScrollerNewAnchorLeavesAPeekOfThePreviousMessage(t *testing.T) {
	t.Parallel()
	rows := ggui.State(transcript(3))
	s := chat.MessageScroller(rows).Height(200).Gap(10).Animation(0).PreviousPeek(30)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	more := append(transcript(3), chat.MessageEntry{ID: "q", Anchor: true, Content: widget.Box(widget.Text("question")).Height(80)})
	reactive.Set(rows, more)
	p.Frame()
	// The new anchor starts at 270; 30px of the message before it stay in view.
	if got := s.Position(); got != 240 {
		t.Fatalf("a new anchor scrolled to %v, want 240", got)
	}
	if got := s.Visibility().CurrentAnchorID; got != "q" {
		t.Fatalf("current anchor is %q, want q", got)
	}
}

func TestMessageScrollerEdgeThresholdAndVisibilityCallback(t *testing.T) {
	t.Parallel()
	var seen []chat.TranscriptVisibility
	s := chat.MessageScroller(ggui.State(transcript(6))).Height(200).Gap(10).Animation(0).
		Opening(chat.ScrollStart).EdgeThreshold(50).OnVisibility(func(v chat.TranscriptVisibility) { seen = append(seen, v) })
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if len(seen) != 1 || !slices.Equal(seen[0].VisibleMessageIDs, []string{"0", "1", "2"}) || seen[0].CanScrollStart || !seen[0].CanScrollEnd {
		t.Fatalf("first visibility = %+v, want rows 0-2 and only CanScrollEnd", seen)
	}
	s.ScrollToMessage("0", chat.ScrollAlignStart)
	p.Frame()
	p.Frame()
	if len(seen) != 1 {
		t.Fatalf("OnVisibility ran again with nothing changed: %+v", seen)
	}
	chatNode, _ := p.Semantics().Find(ggui.RoleGroup, "Conversation")
	p.PerformAction(chatNode.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	p.Type(ggui.Mods{}, ggui.KeyArrowDown)
	p.Frame() // visibility is measured where rows paint
	if v := s.Visibility(); v.CanScrollStart {
		t.Fatalf("40px from the start is within a 50px threshold, but CanScrollStart is set: %+v", v)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown)
	p.Frame()
	if v := s.Visibility(); !v.CanScrollStart {
		t.Fatalf("80px from the start is past a 50px threshold, but CanScrollStart is clear: %+v", v)
	}
	if last := seen[len(seen)-1]; !last.CanScrollStart {
		t.Fatalf("OnVisibility missed the change: %+v", last)
	}
}

func TestMessageScrollerRevealsARowScrolledIntoView(t *testing.T) {
	t.Parallel()
	s := chat.MessageScroller(ggui.State(buttonTranscript(6))).Height(200).Gap(10).Animation(0)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if got := s.Position(); got != 330 {
		t.Fatalf("opened at %v, want the end (330)", got)
	}
	row, ok := p.Semantics().Find(ggui.RoleButton, "Row 1")
	if !ok {
		t.Fatalf("row 1 is not in the tree:\n%s", p.Semantics())
	}
	p.PerformAction(row.ID, ggui.SemanticsAction{Kind: ggui.ActionScrollIntoView})
	p.Frame()
	if got := s.Position(); got > 90 || got+200 < 170 {
		t.Fatalf("revealing row 1 (90..170) left the transcript at %v", got)
	}
}

// Focus that the keyboard moves to a field under the transcript asks every
// Revealer to show it. The transcript does not hold it, and stays at its
// end, following.
func TestMessageScrollerLeavesWhatIsUnderItAlone(t *testing.T) {
	t.Parallel()
	rows := ggui.State(transcript(6))
	s := chat.MessageScroller(rows).Height(200).Gap(10).AutoScroll(true).Animation(0)
	p := ggui.NewProbe(widget.Column(s, widget.AutoFocus(ui.Button("Under", func(ggui.UI) {}))).Stretch(), ggui.Sz(300, 260))
	defer p.Close()
	p.Frame()
	p.Frame()
	if !p.Focused() {
		t.Fatal("the button under the transcript did not take focus")
	}
	if got := s.Position(); got != 330 {
		t.Fatalf("the transcript is at %v with focus under it, want its end (330)", got)
	}
	p.Set(rows, transcript(7))
	p.Frame()
	if got := s.Position(); got != 420 {
		t.Errorf("the transcript is at %v after another message, want its new end (420)", got)
	}
}

// Scrolled away from its end, a transcript has rows as far down as the field
// under it. Focus that moves there leaves the reader where they are.
func TestMessageScrollerStaysScrolledAsFocusMovesUnderIt(t *testing.T) {
	t.Parallel()
	s := chat.MessageScroller(ggui.State(transcript(6))).Height(200).Gap(10).AutoScroll(true).Animation(0)
	p := ggui.NewProbe(widget.Column(s, widget.AutoFocus(ui.Button("Under", func(ggui.UI) {}))).Stretch(), ggui.Sz(300, 260))
	defer p.Close()
	s.Restore(chat.TranscriptPosition{MessageID: "1", Offset: 20})
	p.Frame()
	p.Frame()
	if !p.Focused() {
		t.Fatal("the button under the transcript did not take focus")
	}
	if got := s.Position(); got != 110 {
		t.Errorf("the transcript is at %v with focus under it, want where it was restored to (110)", got)
	}
}

func TestMessageScrollerEdgeButtonEasesInAndOut(t *testing.T) {
	t.Parallel()
	// Six 80px rows a default 24 apart are 600 tall: 400 past a 200px viewport.
	s := chat.MessageScroller(ggui.State(transcript(6))).Height(200).Opening(chat.ScrollStart).Animation(0)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	if _, ok := p.Find("Scroll to start"); ok {
		t.Fatal("a transcript at its start offers to scroll to the start")
	}
	end, ok := p.Find("Scroll to end")
	if !ok {
		t.Fatal("no scroll-to-end button while the transcript has more below")
	}
	if end.Rect.Size != ggui.Sz(28, 28) || math.Abs(end.Rect.Origin.Y+28-(200-16)) > .5 {
		t.Fatalf("the button is at %v, want a 28px square 16px off the bottom", end.Rect)
	}
	p.Tap("Scroll to end")
	p.Advance(16 * time.Millisecond)
	if got := s.Position(); got != 400 {
		t.Fatalf("the transcript is at %v after scroll to end, want 400", got)
	}
	if _, ok := p.Find("Scroll to end"); ok {
		t.Fatal("the scroll-to-end button easing out still takes input")
	}
	p.Advance(30 * time.Millisecond)
	start, ok := p.Find("Scroll to start")
	if !ok || start.Rect.Origin.Y >= 16-.5 {
		t.Fatalf("the scroll-to-start button easing in is at %v (found %v), want above its place", start.Rect, ok)
	}
	p.Advance(400 * time.Millisecond)
	if start, _ = p.Find("Scroll to start"); math.Abs(start.Rect.Origin.Y-16) > .5 {
		t.Fatalf("the settled scroll-to-start button is at %v, want 16px off the top", start.Rect)
	}
}

// StartButton(false) and EndButton(false) leave an edge's button out, and
// the transcript still says which edges it can scroll to.
func TestMessageScrollerLeavesOutAnEdgeButton(t *testing.T) {
	t.Parallel()
	s := chat.MessageScroller(ggui.State(transcript(6))).Height(200).Opening(chat.ScrollStart).Animation(0).StartButton(false)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	s.ScrollToMessage("3", chat.ScrollAlignStart)
	p.Advance(600 * time.Millisecond)
	if v := s.Visibility(); !v.CanScrollStart || !v.CanScrollEnd {
		t.Fatalf("in the middle of the transcript Visibility is %+v, want both edges to scroll to", v)
	}
	if _, ok := p.Find("Scroll to start"); ok {
		t.Fatal("StartButton(false) left the scroll-to-start button in")
	}
	if _, ok := p.Find("Scroll to end"); !ok {
		t.Fatal("StartButton(false) took the scroll-to-end button out too")
	}
	s.StartButton(true).EndButton(false)
	p.Frame() // the buttons begin to ease in and out
	p.Advance(600 * time.Millisecond)
	if _, ok := p.Find("Scroll to start"); !ok {
		t.Fatal("StartButton(true) did not bring the scroll-to-start button back")
	}
	if _, ok := p.Find("Scroll to end"); ok {
		t.Fatal("EndButton(false) left the scroll-to-end button in")
	}
}

func TestMessageScrollerIncrementalStreamingAndResize(t *testing.T) {
	t.Parallel()
	entries := make([]chat.MessageEntry, 400)
	for i := range entries {
		entries[i] = chat.MessageEntry{
			ID:      fmt.Sprintf("msg-%d", i),
			Content: widget.Text(fmt.Sprintf("Message %d with enough text to wrap cleanly when resized narrower", i)),
			Anchor:  i%50 == 0,
		}
	}
	src := ggui.State(entries)
	sc := chat.MessageScroller(src).Height(200).Gap(8).AutoScroll(true).Animation(0)
	box := widget.Box(sc).Width(480)
	p := ggui.NewWindowProbe(func() ggui.Widget { return box }, ggui.Sz(480, 200))
	defer p.Close()
	p.Step(0)

	// Tail-replace streaming token on the last message.
	next := slices.Clone(entries)
	next[len(next)-1].Content = widget.Text("Updated streaming token " + fmt.Sprintf("%080d", 1))
	reactive.Set(src, next)
	p.Step(0)
	vis := sc.Visibility()
	if !slices.Contains(vis.VisibleMessageIDs, "msg-399") {
		t.Fatalf("tail replace lost msg-399 from visible: %v", vis.VisibleMessageIDs)
	}

	// Tail-append a new anchor message.
	next = append(slices.Clone(next), chat.MessageEntry{
		ID:      "msg-400",
		Content: widget.Text("Brand new turn"),
		Anchor:  true,
	})
	reactive.Set(src, next)
	p.Step(0)
	if got := sc.Visibility().CurrentAnchorID; got != "msg-400" {
		t.Fatalf("tail append anchor = %q, want msg-400", got)
	}

	// Resize narrower: lazy measureGen re-measures visible rows without NaN/negative position.
	box.Width(160)
	p.Step(0)
	if math.IsNaN(sc.Position()) || sc.Position() < 0 {
		t.Fatalf("invalid offset after resize: %v", sc.Position())
	}

	// Pure history prepend preserves reading position when scrolled away from end.
	sc.ScrollToMessage("msg-100", chat.ScrollAlignStart)
	p.Step(0)
	before := sc.Save()
	if before.MessageID != "msg-100" {
		t.Fatalf("expected msg-100, got %+v", before)
	}
	prepended := append([]chat.MessageEntry{
		{ID: "older-0", Content: widget.Box(widget.Text("Older 0")).Height(120)},
		{ID: "older-1", Content: widget.Box(widget.Text("Older 1")).Height(90), Anchor: true},
	}, next...)
	reactive.Set(src, prepended)
	p.Step(0)
	after := sc.Save()
	if after.MessageID != "msg-100" || math.Abs(after.Offset-before.Offset) > 1e-6 {
		t.Fatalf("prepend shifted reading position: before=%+v after=%+v", before, after)
	}
}

// The buffers kept for each row grow by steps of their own as messages are
// added, so a list put in place of another has to find room in every one.
func TestMessageScrollerReplacesAListThatGrew(t *testing.T) {
	t.Parallel()
	list := func(prefix string, n int) []chat.MessageEntry {
		out := make([]chat.MessageEntry, n)
		for i := range out {
			out[i] = chat.MessageEntry{ID: fmt.Sprint(prefix, i), Content: widget.EmptyBox().Height(20)}
		}
		return out
	}
	for first := 1; first <= 10; first++ {
		for grown := first + 1; grown <= 12; grown++ {
			for next := grown + 1; next <= grown+6; next++ {
				rows := ggui.State(list("a", first))
				s := chat.MessageScroller(rows).Height(200).Gap(0).Animation(0)
				p := ggui.NewProbe(s, ggui.Sz(300, 200))
				p.Frame()
				p.Do(func(u ggui.UI) { u.Set(rows, list("a", grown)) })
				p.Frame()
				p.Do(func(u ggui.UI) { u.Set(rows, list("b", next)) })
				p.Frame()
				p.Close()
			}
		}
	}
}

// ScrollToEnd is called for a message as it arrives, before the transcript
// has laid it out, and still ends below it.
func TestMessageScrollerScrollsToAnEndThatMoves(t *testing.T) {
	t.Parallel()
	rows := ggui.State(transcript(30))
	s := chat.MessageScroller(rows).Height(200).Gap(10).AutoScroll(true)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Do(func(u ggui.UI) {
		s.ScrollToMessage("0", chat.ScrollAlignStart)
	})
	p.Settle(time.Second)
	p.Do(func(u ggui.UI) {
		s.ScrollToEnd()
		u.Set(rows, transcript(33))
	})
	p.Settle(time.Second)
	// 33 rows of 80, ten apart, in a viewport of 200.
	if got, want := s.Position(), 33*90.0-10-200; got != want {
		t.Errorf("at %v, the end is at %v", got, want)
	}
}

// Rows are of a height of their own, and those out of sight are measured
// late: neither the end nor the row being read moves for it.
func TestMessageScrollerHoldsItsPlaceAsRowsAreMeasured(t *testing.T) {
	t.Parallel()
	list := func(n int) []chat.MessageEntry {
		out := make([]chat.MessageEntry, n, n+1)
		for i := range out {
			out[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.EmptyBox().Height(float64(40 + 10*(i%7)))}
		}
		// What the heights not known yet are taken for.
		return append(out, chat.MessageEntry{ID: "end", Content: widget.EmptyBox().Height(16)})
	}
	total := func(n int) (sum float64) {
		for i := range n {
			sum += float64(40 + 10*(i%7))
		}
		return sum + 16
	}
	rows := ggui.State(list(100))
	s := chat.MessageScroller(rows).Height(200).Gap(0).AutoScroll(true).Animation(0)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Settle(time.Second)
	if got, want := s.Position(), total(100)-200; got != want {
		t.Errorf("opened at %v, the end is at %v", got, want)
	}
	p.Do(func(u ggui.UI) { u.Set(rows, list(101)) })
	p.Settle(time.Second)
	if got, want := s.Position(), total(101)-200; got != want {
		t.Errorf("after a message at %v, the end is at %v", got, want)
	}
	p.Do(func(ggui.UI) { s.ScrollToMessage("50", chat.ScrollAlignStart) })
	p.Settle(time.Second)
	before := s.Save()
	p.Do(func(u ggui.UI) { u.Set(rows, list(102)) })
	p.Settle(time.Second)
	if after := s.Save(); after != before {
		t.Errorf("a message moved the reader from %+v to %+v", before, after)
	}
}

// A message asked for is where the scroller goes, though it opened at the end
// and follows it: only ScrollToEnd heads for an end that moves.
func TestMessageScrollerGoesToTheMessageAskedForWhileFollowing(t *testing.T) {
	t.Parallel()
	t.Run("before the first layout", func(t *testing.T) {
		t.Parallel()
		s := chat.MessageScroller(ggui.State(transcript(30))).Height(200).Gap(10).AutoScroll(true)
		p := ggui.NewWindowProbe(func() ggui.Widget { return s }, ggui.Sz(300, 200))
		defer p.Close()
		s.ScrollToMessage("3", chat.ScrollAlignStart)
		for range 5 {
			p.Step(100 * time.Millisecond)
		}
		if got := s.Position(); got != 270 {
			t.Errorf("at %v, message 3 is at 270", got)
		}
		if s.Save().Following {
			t.Error("still follows the end after going to a message")
		}
	})
	t.Run("with an anchor arriving", func(t *testing.T) {
		t.Parallel()
		rows := ggui.State(transcript(30))
		s := chat.MessageScroller(rows).Height(200).Gap(10).AutoScroll(true)
		p := ggui.NewProbe(s, ggui.Sz(300, 200))
		defer p.Close()
		p.Frame()
		p.Do(func(u ggui.UI) {
			s.ScrollToMessage("3", chat.ScrollAlignStart)
			u.Set(rows, append(transcript(30), chat.MessageEntry{ID: "q", Anchor: true, Content: widget.EmptyBox().Height(80)}))
		})
		p.Settle(time.Second)
		if got := s.Position(); got != 270 {
			t.Errorf("at %v, message 3 is at 270", got)
		}
	})
}

// ScrollToEnd reaches the end there is when it arrives, whether or not the
// scroller goes on following it.
func TestMessageScrollerScrollsToAMovingEndWithoutAutoScroll(t *testing.T) {
	t.Parallel()
	rows := ggui.State(transcript(30))
	s := chat.MessageScroller(rows).Height(200).Gap(10).Opening(chat.ScrollStart)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	p.Do(func(u ggui.UI) {
		s.ScrollToEnd()
		u.Set(rows, transcript(33))
	})
	p.Settle(time.Second)
	end := 33*90.0 - 10 - 200
	if got := s.Position(); got != end {
		t.Errorf("at %v, the end is at %v", got, end)
	}
	p.Do(func(u ggui.UI) { u.Set(rows, transcript(34)) })
	p.Settle(time.Second)
	if got := s.Position(); got != end {
		t.Errorf("followed a later message from %v to %v without AutoScroll", end, got)
	}
}

// The rows out of sight are measured before a move is aimed, and one under
// way keeps to where it was going as they change size.
func TestMessageScrollerMovesPastRowsMeasuredLate(t *testing.T) {
	t.Parallel()
	list := func(n int, h float64) []chat.MessageEntry {
		out := make([]chat.MessageEntry, n)
		for i := range out {
			out[i] = chat.MessageEntry{ID: fmt.Sprint(i), Content: widget.EmptyBox().Height(h + float64(10*(i%7)))}
		}
		return out
	}
	start := func(i int, h float64) (sum float64) {
		for j := range i {
			sum += h + float64(10*(j%7))
		}
		return sum
	}
	t.Run("to a message before the first layout", func(t *testing.T) {
		t.Parallel()
		s := chat.MessageScroller(ggui.State(list(100, 40))).Height(200).Gap(0)
		p := ggui.NewProbe(s, ggui.Sz(300, 200))
		defer p.Close()
		s.ScrollToMessage("50", chat.ScrollAlignStart)
		p.Settle(time.Second)
		if got, want := s.Position(), start(50, 40); got != want {
			t.Errorf("at %v, message 50 is at %v", got, want)
		}
	})
	t.Run("to the start as the rows grow", func(t *testing.T) {
		t.Parallel()
		rows := ggui.State(list(100, 40))
		s := chat.MessageScroller(rows).Height(200).Gap(0)
		p := ggui.NewProbe(s, ggui.Sz(300, 200))
		defer p.Close()
		p.Frame()
		p.Do(func(u ggui.UI) {
			s.ScrollToStart()
			u.Set(rows, list(100, 60))
		})
		p.Settle(time.Second)
		if got := s.Position(); got != 0 {
			t.Errorf("stopped at %v on the way to the start", got)
		}
	})
}

// A new anchor keeps the room it needs below it when the rows before it are
// measured after the layout.
func TestMessageScrollerAnchorKeepsItsRoomAsRowsAreMeasured(t *testing.T) {
	t.Parallel()
	for _, auto := range []bool{false, true} {
		t.Run(fmt.Sprint("AutoScroll ", auto), func(t *testing.T) {
			t.Parallel()
			rows := ggui.State(transcript(40))
			s := chat.MessageScroller(rows).Height(200).Gap(10).Animation(0).PreviousPeek(30).AutoScroll(auto)
			p := ggui.NewProbe(s, ggui.Sz(300, 200))
			defer p.Close()
			p.Frame()
			// Every row's content is new, so all are measured again.
			p.Do(func(u ggui.UI) {
				u.Set(rows, append(transcript(40), chat.MessageEntry{ID: "q", Anchor: true, Content: widget.EmptyBox().Height(80)}))
			})
			for range 2 {
				p.Frame()
				if got := s.Position(); got != 40*90-30 {
					t.Fatalf("a new anchor scrolled to %v, want %v", got, 40*90-30)
				}
			}
		})
	}
}

// A nil Canvas paints nothing, which is what a layout test wants.
func TestMessageScrollerPaintsWithoutACanvas(t *testing.T) {
	t.Parallel()
	s := chat.MessageScroller(ggui.State(transcript(30))).Height(200)
	p := ggui.NewProbe(s, ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()
	s.Paint(nil, ggui.Rct(ggui.Point{}, ggui.Sz(300, 200)))
}

func TestMessageScrollerRetainsSelectionAcrossCulling(t *testing.T) {
	rows := transcript(30)
	text := widget.RichText(widget.Span("one two three")).Selectable()
	rows[0].Content = text
	s := chat.MessageScroller(ggui.State(rows)).Opening(chat.ScrollStart).Height(120).Gap(0).Animation(0).StartButton(false).EndButton(false)
	p := ggui.NewWindowProbe(func() ggui.Widget { return s }, ggui.Sz(280, 120))
	defer p.Close()
	p.Step(0)
	p.Press(ggui.Pt(0.5, 10))
	p.Step(0)
	p.Move(ggui.Pt(25, 10))
	p.Step(0)
	if text.SelectedText() == "" || text.SelectedText() == "one two three" {
		t.Fatalf("missing initial selection: %q", text.SelectedText())
	}
	p.Window().Post(s.ScrollToEnd)
	p.Step(0)
	if s.Position() < 120 {
		t.Fatal("did not scroll out")
	}
	p.Step(0)
	p.Window().Post(s.ScrollToStart)
	p.Step(0)
	at := ggui.Pt(200, 10)
	p.Move(at)
	p.Step(0)
	p.Release(at)
	p.Step(0)
	if text.SelectedText() != "one two three" {
		t.Fatalf("selection after return: %q", text.SelectedText())
	}
}

func TestRebuiltMessageScrollerKeepsRowPress(t *testing.T) {
	for _, replace := range []bool{false, true} {
		rebuild := ggui.State(false)
		builds, taps := 0, 0
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ggui.View(rebuild, func(changed bool) ggui.Widget {
				builds++
				id := "first"
				if changed && replace {
					id = "second"
				}
				row := widget.Tap(widget.EmptyBox().Size(240, 40), func(ggui.UI) { taps++ })
				return chat.MessageScroller(ggui.Const([]chat.MessageEntry{{ID: id, Content: row}})).Opening(chat.ScrollStart).Height(80)
			})
		}, ggui.Sz(240, 80))
		defer p.Close()
		p.Step(0)
		at := ggui.Pt(15, 15)
		p.Press(at)
		p.Step(0)
		p.Window().Post(func() { ggui.RunAction(ggui.SetTo(rebuild, true)) })
		p.Step(0)
		p.Release(at)
		p.Step(0)
		want := 1
		if replace {
			want = 0
		}
		if builds != 2 || taps != want {
			t.Errorf("replace=%v builds=%d taps=%d want=%d", replace, builds, taps, want)
		}
	}
}
