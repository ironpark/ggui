package harfbuzz

import "testing"

func TestDeleteGlyphsInplaceBeforePositionsAllocated(t *testing.T) {
	// Reproduces AAT morx + OpenType GPOS crash where morx inserts glyphs
	// (growing Info beyond Pos) and marks a glyph deleted before position()
	// calls clearPositions().
	b := NewBuffer()
	b.Info = []GlyphInfo{
		{Glyph: 10, Cluster: 0},
		{Glyph: 0xFFFF, Cluster: 1}, // AAT deleted glyph
		{Glyph: 20, Cluster: 1},     // inserted by morx
	}
	b.Pos = make([]GlyphPosition, 2) // pre-substitution length

	b.deleteGlyphsInplace(func(info *GlyphInfo) bool {
		return info.Glyph == 0xFFFF
	})

	if len(b.Info) != 2 {
		t.Fatalf("len(Info) = %d, want 2", len(b.Info))
	}
	if b.Info[0].Glyph != 10 || b.Info[1].Glyph != 20 {
		t.Fatalf("Info = %+v, want glyphs [10, 20]", b.Info)
	}
}

func TestDeleteGlyphsInplaceWithPositions(t *testing.T) {
	b := NewBuffer()
	b.Info = []GlyphInfo{
		{Glyph: 10, Cluster: 0},
		{Glyph: 0xFFFF, Cluster: 1},
		{Glyph: 20, Cluster: 2},
	}
	b.Pos = []GlyphPosition{
		{XAdvance: 100},
		{XAdvance: 200},
		{XAdvance: 300},
	}

	b.deleteGlyphsInplace(func(info *GlyphInfo) bool {
		return info.Glyph == 0xFFFF
	})

	if len(b.Info) != 2 || len(b.Pos) != 2 {
		t.Fatalf("lens = (%d, %d), want (2, 2)", len(b.Info), len(b.Pos))
	}
	if b.Pos[0].XAdvance != 100 || b.Pos[1].XAdvance != 300 {
		t.Fatalf("Pos = %+v, want XAdvance [100, 300]", b.Pos)
	}
}

func TestAGlyphAttachedBeforeTheBufferIsLeftWhereItIs(t *testing.T) {
	// A combining mark that starts its run, as the Arabic one in "ٌs" does
	// once a fallback font shapes it alone, is attached to the glyph before
	// it, and there is none. HarfBuzz's unsigned index wraps past the
	// buffer's length there and returns; a signed one indexed pos[-1].
	for _, attach := range []uint8{attachTypeMark, attachTypeCursive} {
		pos := []GlyphPosition{{XAdvance: 7, XOffset: 3, attachChain: -1, attachType: attach}}
		propagateAttachmentOffsets(pos, 0, LeftToRight)
		if pos[0].XOffset != 3 || pos[0].attachChain != 0 {
			t.Fatalf("attach type %d: the glyph is at %+v, want its offset kept and its chain cleared", attach, pos[0])
		}
	}
}

func TestReverseBeforePositionsAreAllocatedReversesTheGlyphs(t *testing.T) {
	// morx reverses the buffer for a right-to-left subtable after it has
	// inserted glyphs, as an AAT font does for the Bengali "ঢ়ূ": Info is
	// then longer than Pos, which is still what the text's length made it.
	b := NewBuffer()
	b.Info = []GlyphInfo{{Glyph: 1}, {Glyph: 2}, {Glyph: 3}}
	b.Pos = make([]GlyphPosition, 2)
	b.Reverse()
	if b.Info[0].Glyph != 3 || b.Info[1].Glyph != 2 || b.Info[2].Glyph != 1 {
		t.Fatalf("Info = %+v, want glyphs [3, 2, 1]", b.Info)
	}
	// With positions, they turn with their glyphs.
	b.Pos = []GlyphPosition{{XAdvance: 1}, {XAdvance: 2}, {XAdvance: 3}}
	b.Reverse()
	if b.Info[0].Glyph != 1 || b.Pos[0].XAdvance != 3 || b.Pos[2].XAdvance != 1 {
		t.Fatalf("Info = %+v, Pos = %+v, want both reversed", b.Info, b.Pos)
	}
}
