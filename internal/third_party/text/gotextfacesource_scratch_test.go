package text

import (
	"bytes"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestGoTextFaceSourceTrimsOversizedShapingScratch(t *testing.T) {
	src, err := NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face := &GoTextFace{Source: src, Size: 16}

	// Shape a huge mixed-direction line so runes, glyphsBuf, outputsBuf,
	// shaper.buf, seg, and bidiPara all grow well past 4096.
	huge := strings.Repeat("hello 12345 ", 2000) + strings.Repeat("\u05d0\u05d1 ", 1000)
	v := src.outputCacheValue(huge, face)
	if len(v.runs) == 0 {
		t.Fatal("expected shaped runs for huge string")
	}

	const maxCap = 4096
	if cap(src.runes) > maxCap {
		t.Fatalf("src.runes retained cap=%d > %d", cap(src.runes), maxCap)
	}
	if cap(src.glyphsBuf) > maxCap {
		t.Fatalf("src.glyphsBuf retained cap=%d > %d", cap(src.glyphsBuf), maxCap)
	}
	if cap(src.outputsBuf) > maxCap {
		t.Fatalf("src.outputsBuf retained cap=%d > %d", cap(src.outputsBuf), maxCap)
	}
	if cap(src.bidiLevelsBuf) > maxCap || cap(src.visualOrderBuf) > maxCap || cap(src.inputsBuf) > maxCap {
		t.Fatalf("bidi scratch buffers retained cap=(%d,%d,%d) > %d",
			cap(src.bidiLevelsBuf), cap(src.visualOrderBuf), cap(src.inputsBuf), maxCap)
	}

	// Normal shaping continues to work accurately afterward and reuses scratch.
	small := "Hello, world!"
	v1 := src.outputCacheValue(small, face)
	if v1.totalAdvance() <= 0 {
		t.Fatalf("unexpected non-positive advance %v after scratch trim", v1.totalAdvance())
	}
}
