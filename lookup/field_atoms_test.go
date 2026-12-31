package lookup

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// A word after an atom is where the editor shows it, not where the value has
// it, and one that is an atom is selected with all of the atom.
func TestFieldLookupBesideAnAtom(t *testing.T) {
	for _, word := range []string{"lighthouse", "june"} {
		size := ggui.Sz(400, 100)
		tr := New(func(fn func()) { fn() })
		const value = "<@12345678901234567890> lighthouse"
		input := widget.TextInput(ggui.State(value)).Atoms(func(s string) []widget.TextAtom {
			return []widget.TextAtom{{Start: 0, End: strings.Index(s, " "), Text: "@june"}}
		})
		wp := ggui.NewWindowProbe(func() ggui.Widget { return tr.ActiveField(input, input) }, size)
		for range 3 {
			wp.Step(16 * time.Millisecond)
		}
		var at ggui.Point
		ggui.SetAccessibilityDetail(true)
		said := input.Describe()
		ggui.SetAccessibilityDetail(false)
		mid := strings.Index(said.Value, word) + len(word)/2
		for _, run := range said.Runs {
			for _, s := range run.Stops {
				if s.Byte == mid {
					at = ggui.Pt(run.Rect.Origin.X+s.X, run.Rect.Center().Y)
				}
			}
		}
		var looked []string
		tr.Down()
		wp.Press(at)
		for range 2 {
			wp.Step(16 * time.Millisecond)
		}
		tr.Force(ForceClick{
			Down: tr.CurrentDown(),
			At:   ggui.Pt(at.X/size.W, at.Y/size.H),
			Show: func(w string, _ ggui.Rect, _ ggui.Size) { looked = append(looked, w) },
		})
		for range 4 {
			wp.Step(16 * time.Millisecond)
		}
		st := input.EditingState()
		if got := st.Text[min(st.Anchor, st.Caret):max(st.Anchor, st.Caret)]; !strings.Contains(got, word) || word == "lighthouse" && got != word {
			t.Errorf("%q is selected for %q", got, word)
		}
		if !slices.Equal(looked, []string{word}) {
			t.Errorf("looked up %q, want %q", looked, word)
		}
		wp.Close()
	}
}
