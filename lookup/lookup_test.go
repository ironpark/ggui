package lookup

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func TestActiveAreaAndFieldLookup(t *testing.T) {
	size := ggui.Sz(400, 200)
	tr := New(func(fn func()) { fn() })
	var area *widget.SelectionAreaWidget
	var looked []string

	wp := ggui.NewWindowProbe(func() ggui.Widget {
		rt := widget.RichText(widget.Span("hello lighthouse world")).Selectable()
		area = widget.SelectionArea(rt)
		return tr.ActiveArea(area)
	}, size)
	t.Cleanup(wp.Close)
	for range 3 {
		wp.Step(16 * time.Millisecond)
	}

	box, ok := area.Find("lighthouse", 0, 0)
	if !ok {
		t.Fatal("lighthouse not found")
	}
	area.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft})

	at := box.Center()
	tr.Down()
	wp.Press(at)
	wp.Step(16 * time.Millisecond)
	wp.Step(16 * time.Millisecond)
	tr.Force(ForceClick{
		Down: tr.CurrentDown(),
		At:   ggui.Pt(at.X/size.W, at.Y/size.H),
		Show: func(word string, _ ggui.Rect, _ ggui.Size) {
			looked = append(looked, word)
		},
	})
	for range 4 {
		wp.Step(16 * time.Millisecond)
	}
	wp.Release(at)
	wp.Step(16 * time.Millisecond)

	if !slices.Equal(looked, []string{"lighthouse"}) {
		t.Fatalf("looked up %q, want [lighthouse]", looked)
	}
}

func FuzzWordAround(f *testing.F) {
	f.Add("I don't know", 2, 5)
	f.Add("’tis the sailors’ rock’n’roll", 25, 26)
	f.Add("naïve café", 0, 6)
	f.Add("42", 0, 2)
	f.Fuzz(func(t *testing.T, text string, lo, hi int) {
		if !utf8.ValidString(text) || lo < 0 || hi > len(text) || lo >= hi || !utf8.ValidString(text[:lo]) || !utf8.ValidString(text[lo:hi]) {
			t.Skip()
		}
		from, to := wordAround(text, lo, hi)
		got := text[from:to]
		if got != "" && !strings.Contains(got, text[lo:hi]) {
			t.Errorf("wordAround(%q, %d, %d) = %q, without what was clicked", text, lo, hi, got)
		}
		if !utf8.ValidString(got) {
			t.Errorf("wordAround(%q, %d, %d) = %q, which splits a letter", text, lo, hi, got)
		}
	})
}

func TestWordAroundApostrophes(t *testing.T) {
	for _, tt := range []struct{ text, click, want string }{
		{"I don't know", "don", "don't"},
		{"I don't know", "t", "don't"},
		{"rock’n’roll", "n", "rock’n’roll"},
		{"the 'quoted' word", "quoted", "quoted"},
		{"the sailors' ship", "sailors", "sailors"},
		{"version 42", "42", ""},
	} {
		lo := strings.Index(tt.text, tt.click)
		if tt.click == "t" {
			lo = strings.Index(tt.text, "'t") + 1
		}
		from, to := wordAround(tt.text, lo, lo+len(tt.click))
		if got := tt.text[from:to]; got != tt.want {
			t.Errorf("clicking %q in %q looks up %q, want %q", tt.click, tt.text, got, tt.want)
		}
	}
}
