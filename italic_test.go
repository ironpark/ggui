package ggui

import (
	"os"
	"testing"

	"github.com/ironpark/ggui/internal/third_party/text"
	"golang.org/x/image/font/gofont/goregular"
)

// Text styled Italic is set in its font's italic: the one WithItalic gave
// it, inherited from an ancestor's style; a font with none stays upright,
// an italic styled Italic again stays itself, and ItalicNormal explicitly
// clears an inherited italic.
func TestItalicTextTakesItsFontsItalic(t *testing.T) {
	upright, italic := wrapFont(builtinFont().f), wrapFont(builtinFont().f)
	upright.WithItalic(italic)
	st := TextStyle{Font: upright}.Merge(TextStyle{Italic: ItalicOn})
	if got := st.resolved().Font; got != italic {
		t.Fatalf("italic text is set in %p, not the italic %p", got, italic)
	}
	if got := st.resolved().resolved().Font; got != italic {
		t.Fatalf("resolved twice, it is set in %p", got)
	}
	if st.Merge(TextStyle{}).Italic != ItalicOn {
		t.Fatal("a descendant's style lost the italic")
	}
	normal := st.Merge(TextStyle{Italic: ItalicNormal})
	if normal.Italic != ItalicNormal || normal.resolved().Font != upright {
		t.Fatalf("ItalicNormal did not clear inherited italic: style=%+v font=%p want %p", normal, normal.resolved().Font, upright)
	}
	if (TextStyle{Font: upright}).Equal(st) {
		t.Fatal("italic text draws the same as upright")
	}
	plain := wrapFont(builtinFont().f)
	if got := (TextStyle{Font: plain, Italic: ItalicOn}).resolved().Font; got != plain {
		t.Fatalf("a font with no italic is set in %p", got)
	}
	if sans, _ := systemUIFonts(); sans != nil {
		if i, _ := systemItalicFonts(); i != nil && sans.italicFace() != i {
			t.Fatal("the interface font's italic is not the system's")
		}
	}
}

// A font given as its own italic draws upright text as well, so its
// fallbacks do not lean; those of an italic of its own do.
func TestFontThatIsItsOwnItalicDoesNotLean(t *testing.T) {
	cjk, err := os.ReadFile("assets/testdata/cjk-vf-subset.otf")
	if err != nil {
		t.Fatal(err)
	}
	font := func() *Font { return MustFont(goregular.TTF).Fallback(MustFont(cjk)) }
	width := func(f *Font) int {
		gs := text.AppendLazyGlyphs(nil, "\ud55c", f.face(48, WeightRegular), nil)
		if len(gs) != 1 || gs[0].ImageBounds.Empty() {
			t.Fatalf("%d glyphs", len(gs))
		}
		return gs[0].ImageBounds.Dx()
	}
	plain, self, italic := font(), font(), font()
	self.WithItalic(self)
	plain.WithItalic(italic)
	if a, b := width(plain), width(self); a != b {
		t.Fatalf("a fallback's glyph is %d wide, and %d in a font that is its own italic", a, b)
	}
	if a, b := width(plain), width(italic); b <= a {
		t.Fatalf("a fallback's glyph is %d wide, and %d in an italic, want it leaning", a, b)
	}
}
