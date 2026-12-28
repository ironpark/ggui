package unicodeprop_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/unicodeprop"
)

var (
	benchMixedDoc = func() string {
		line := "The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👩‍👩‍👧 e\u0301\n"
		return strings.Repeat(line, (16<<10)/len(line))
	}()
	benchASCIIDoc = func() string {
		line := "The quick brown fox jumps over the lazy dog, 0123456789, again and again!\n"
		return strings.Repeat(line, (16<<10)/len(line))
	}()
	benchASCIIPara = strings.Repeat(
		"The quick brown fox jumps over the lazy dog, again and again -- wait: $1,234.56 (100%) well-known and/or [fast] 0123456789. ",
		12,
	)[:1024]
	benchMixedPara  = strings.Repeat("The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👍🏽 e\u0301 ", 30)
	benchKoreanPara = strings.Repeat("빠른 갈색 여우가 게으른 개를 뛰어넘습니다. 한글 텍스트 줄바꿈 벤치마크입니다. ", 20)
)

func BenchmarkLookup(b *testing.B) {
	runes := [64]rune{
		'a', 'Z', '0', ' ', '\n', '-', '(', ')', 'é', '—', '“', '”', '…', '한', '글', '中',
		'あ', 'ア', 'っ', '😀', '👩', '🏽', '\u200d', '💻', '🇰', '🇷', 'क', '\u094d', 'ष', 'א', 'م', '\u0301',
		'e', 't', 'o', 'i', 'n', 's', 'h', 'r', 'd', 'l', 'u', '.', ',', '!', '?', '$',
		'안', '녕', '하', '세', '요', '日', '本', '語', '❤', '\ufe0f', '\u20e3', '⌚', 0x20000, 0xE0100, '\u200b', '\u00a0',
	}
	b.ReportAllocs()
	var acc unicodeprop.Props
	i := 0
	for b.Loop() {
		acc ^= unicodeprop.Lookup(runes[i&63])
		i++
	}
	if acc == 0xFFFF {
		b.Fatal("unreachable")
	}
}

func BenchmarkGraphemeNext(b *testing.B) {
	b.Run("mixed_16KiB/old_grapheme", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := 0; i < len(benchMixedDoc); {
				i = grapheme.Next(benchMixedDoc, i)
			}
		}
	})
	b.Run("mixed_16KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := 0; i < len(benchMixedDoc); {
				i = unicodeprop.NextGrapheme(benchMixedDoc, i)
			}
		}
	})

	b.Run("ascii_16KiB/old_grapheme", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := 0; i < len(benchASCIIDoc); {
				i = grapheme.Next(benchASCIIDoc, i)
			}
		}
	})
	b.Run("ascii_16KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := 0; i < len(benchASCIIDoc); {
				i = unicodeprop.NextGrapheme(benchASCIIDoc, i)
			}
		}
	})

	// Cold cache-miss stepping: distinct edited lines (typical editor keystroke workload).
	coldLines := make([]string, 1024)
	for i := range coldLines {
		coldLines[i] = fmt.Sprintf("edit-%04d: 빠른 갈색 여우 — 素早い茶色の狐 👩🏽\u200d💻 🇰🇷 e\u0301", i)
	}
	b.Run("cold_line_step/old_grapheme", func(b *testing.B) {
		b.ReportAllocs()
		k := 0
		for b.Loop() {
			s := coldLines[k&1023]
			_ = grapheme.Next(s, 11) // step over first Korean cluster on uncached line
			k++
		}
	})
	b.Run("cold_line_step/new_unicodeprop", func(b *testing.B) {
		b.ReportAllocs()
		k := 0
		for b.Loop() {
			s := coldLines[k&1023]
			_ = unicodeprop.NextGrapheme(s, 11)
			k++
		}
	})
}

func BenchmarkGraphemePrev(b *testing.B) {
	b.Run("mixed_16KiB/old_grapheme", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := len(benchMixedDoc); i > 0; {
				i = grapheme.Prev(benchMixedDoc, i)
			}
		}
	})
	b.Run("mixed_16KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		for b.Loop() {
			for i := len(benchMixedDoc); i > 0; {
				i = unicodeprop.PrevGrapheme(benchMixedDoc, i)
			}
		}
	})

	coldLines := make([]string, 1024)
	for i := range coldLines {
		coldLines[i] = fmt.Sprintf("edit-%04d: 빠른 갈색 여우 — 素早い茶色の狐 👩🏽\u200d💻 🇰🇷 e\u0301", i)
	}
	b.Run("cold_line_step/old_grapheme", func(b *testing.B) {
		b.ReportAllocs()
		k := 0
		for b.Loop() {
			s := coldLines[k&1023]
			_ = grapheme.Prev(s, len(s))
			k++
		}
	})
	b.Run("cold_line_step/new_unicodeprop", func(b *testing.B) {
		b.ReportAllocs()
		k := 0
		for b.Loop() {
			s := coldLines[k&1023]
			_ = unicodeprop.PrevGrapheme(s, len(s))
			k++
		}
	})
}

func BenchmarkGraphemeBounds(b *testing.B) {
	b.Run("mixed_16KiB/old_grapheme", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		dst := make([]int, 0, len(benchMixedDoc)+1)
		for b.Loop() {
			dst = grapheme.AppendBounds(dst[:0], benchMixedDoc)
		}
	})
	b.Run("mixed_16KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedDoc)))
		b.ReportAllocs()
		dst := make([]int, 0, len(benchMixedDoc)+1)
		for b.Loop() {
			dst = unicodeprop.AppendGraphemeBounds(dst[:0], benchMixedDoc)
		}
	})

	b.Run("ascii_16KiB/old_grapheme", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIDoc)))
		b.ReportAllocs()
		dst := make([]int, 0, len(benchASCIIDoc)+1)
		for b.Loop() {
			dst = grapheme.AppendBounds(dst[:0], benchASCIIDoc)
		}
	})
	b.Run("ascii_16KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIDoc)))
		b.ReportAllocs()
		dst := make([]int, 0, len(benchASCIIDoc)+1)
		for b.Loop() {
			dst = unicodeprop.AppendGraphemeBounds(dst[:0], benchASCIIDoc)
		}
	})
}

func BenchmarkLineBreaks(b *testing.B) {
	b.Run("ascii_1KiB/old_segmenter_ref", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIPara)))
		b.ReportAllocs()
		for b.Loop() {
			_ = findLineBreaksRef(benchASCIIPara, true)
		}
	})
	b.Run("ascii_1KiB/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchASCIIPara)))
		b.ReportAllocs()
		dst := make([]int, 0, 512)
		for b.Loop() {
			dst = unicodeprop.AppendLineBreaks(dst[:0], benchASCIIPara, true)
		}
	})

	b.Run("mixed/old_segmenter_ref", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedPara)))
		b.ReportAllocs()
		for b.Loop() {
			_ = findLineBreaksRef(benchMixedPara, true)
		}
	})
	b.Run("mixed/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchMixedPara)))
		b.ReportAllocs()
		dst := make([]int, 0, 1024)
		for b.Loop() {
			dst = unicodeprop.AppendLineBreaks(dst[:0], benchMixedPara, true)
		}
	})

	b.Run("korean_keepAll/old_segmenter_ref", func(b *testing.B) {
		b.SetBytes(int64(len(benchKoreanPara)))
		b.ReportAllocs()
		for b.Loop() {
			_ = findLineBreaksRef(benchKoreanPara, true)
		}
	})
	b.Run("korean_keepAll/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(benchKoreanPara)))
		b.ReportAllocs()
		dst := make([]int, 0, 1024)
		for b.Loop() {
			dst = unicodeprop.AppendLineBreaks(dst[:0], benchKoreanPara, true)
		}
	})
}

func BenchmarkMayHoldEmoji(b *testing.B) {
	punctHeavy := strings.Repeat("The quick brown fox — “quoted” ‘text’ … without emoji! ", 4)
	hangulCJK := "빠른 갈색 여우가 게으른 개를 뛰어넘습니다. 素早い茶色の狐が怠惰な犬を飛び越えます。敏捷的棕色狐狸跳过了懒惰的狗。"

	b.Run("punct_0xE2/old_fontsys", func(b *testing.B) {
		b.SetBytes(int64(len(punctHeavy)))
		b.ReportAllocs()
		for b.Loop() {
			if fontsys.MayHoldEmoji(punctHeavy) {
				b.Fatal("unexpected")
			}
		}
	})
	b.Run("punct_0xE2/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(punctHeavy)))
		b.ReportAllocs()
		for b.Loop() {
			if unicodeprop.MayHoldEmoji(punctHeavy) {
				b.Fatal("unexpected")
			}
		}
	})

	b.Run("hangul_cjk/old_fontsys", func(b *testing.B) {
		b.SetBytes(int64(len(hangulCJK)))
		b.ReportAllocs()
		for b.Loop() {
			if fontsys.MayHoldEmoji(hangulCJK) {
				b.Fatal("unexpected")
			}
		}
	})
	b.Run("hangul_cjk/new_unicodeprop", func(b *testing.B) {
		b.SetBytes(int64(len(hangulCJK)))
		b.ReportAllocs()
		for b.Loop() {
			if unicodeprop.MayHoldEmoji(hangulCJK) {
				b.Fatal("unexpected")
			}
		}
	})
}

func BenchmarkIsEmojiCluster(b *testing.B) {
	samples := []string{"😀", "❤\ufe0f", "❤\ufe0e", "1\ufe0f\u20e3", "👩🏽\u200d💻", "한", "—", "©\ufe0f"}
	b.Run("old_fontsys", func(b *testing.B) {
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			for _, s := range samples {
				if fontsys.IsEmojiCluster(s) {
					n++
				}
			}
		}
		if n == 0 {
			b.Fatal("unreachable")
		}
	})
	b.Run("new_unicodeprop", func(b *testing.B) {
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			for _, s := range samples {
				if unicodeprop.IsEmojiCluster(s) {
					n++
				}
			}
		}
		if n == 0 {
			b.Fatal("unreachable")
		}
	})
}
