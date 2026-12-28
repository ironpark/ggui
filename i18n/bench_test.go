package i18n

import (
	"testing"

	"github.com/ironpark/ggui"
)

func BenchmarkLocalizer(b *testing.B) {
	lang := ggui.State("ko-KR")
	loc := New(lang, ko, pt, ptBR, ru)

	b.Run("S/no_args/hit", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := loc.S("New sandbox"); got != "새 샌드박스" {
				b.Fatalf("got %q", got)
			}
		}
	})

	b.Run("S/no_args/miss", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := loc.S("Untranslated label"); got != "Untranslated label" {
				b.Fatalf("got %q", got)
			}
		}
	})

	msgHit := T("New sandbox")
	b.Run("message/T_no_args/hit", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := loc.message(msgHit); got != "새 샌드박스" {
				b.Fatalf("got %q", got)
			}
		}
	})

	msgCtx := T("Open").Context("verb")
	b.Run("message/T_context/hit", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := loc.message(msgCtx); got != "열기" {
				b.Fatalf("got %q", got)
			}
		}
	})

	msgCtxFallback := T("Trash").Context("noun")
	b.Run("message/T_context/fallback", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := loc.message(msgCtxFallback); got != "휴지통" {
				b.Fatalf("got %q", got)
			}
		}
	})

	langRu := ggui.State("ru-RU")
	locRu := New(langRu, ru)
	b.Run("N/plural/ru", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := locRu.N(23, "%d file", "%d files"); got != "23 файла" {
				b.Fatalf("got %q", got)
			}
		}
	})
}
