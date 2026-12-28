package i18n

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestNoArgTranslationZeroAllocs(t *testing.T) {
	lang := ggui.State("ko-KR")
	loc := New(lang, ko, pt, ptBR, ru)

	// Warm the active langPlan once.
	if got := loc.S("New sandbox"); got != "새 샌드박스" {
		t.Fatalf("warmup S = %q", got)
	}

	msgHit := T("New sandbox")
	msgMiss := T("Untranslated label")
	msgCtxHit := T("Open").Context("verb")
	msgCtxFallback := T("Trash").Context("noun")

	cases := []struct {
		name string
		want string
		fn   func() string
	}{
		{"S/hit", "새 샌드박스", func() string { return loc.S("New sandbox") }},
		{"S/miss", "Untranslated label", func() string { return loc.S("Untranslated label") }},
		{"message(T)/hit", "새 샌드박스", func() string { return loc.message(msgHit) }},
		{"message(T)/miss", "Untranslated label", func() string { return loc.message(msgMiss) }},
		{"T_inline/hit", "새 샌드박스", func() string { return loc.message(T("New sandbox")) }},
		{"T_context/hit", "열기", func() string { return loc.message(msgCtxHit) }},
		{"T_context/fallback", "휴지통", func() string { return loc.message(msgCtxFallback) }},
	}

	for _, tc := range cases {
		if got := tc.fn(); got != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, got, tc.want)
		}
		if allocs := testing.AllocsPerRun(200, func() { _ = tc.fn() }); allocs != 0 {
			t.Errorf("%s allocated %.1f times/op, want 0", tc.name, allocs)
		}
	}

	// Verify fallback chain (pt-BR -> pt) is also zero-alloc once active.
	reactive.Set(lang, "pt-BR")
	if got := loc.S("New sandbox"); got != "Nova sandbox" {
		t.Fatalf("pt-BR fallback = %q", got)
	}
	if allocs := testing.AllocsPerRun(200, func() { _ = loc.message(T("New sandbox")) }); allocs != 0 {
		t.Errorf("pt-BR fallback T allocated %.1f times/op, want 0", allocs)
	}

	// Verify pluralOf allocates 0 on pre-normalized tags.
	if allocs := testing.AllocsPerRun(200, func() { _ = pluralOf("ru", 23) }); allocs != 0 {
		t.Errorf("pluralOf(\"ru\", 23) allocated %.1f times/op, want 0", allocs)
	}
}

func TestLangPlanConcurrentAccessAndEviction(t *testing.T) {
	t.Parallel()
	loc := New(ggui.State("ko"), ko, pt, ptBR, ru)
	tags := []string{"ko", "ko-KR", "pt-BR", "pt", "ru", "ar", "en-US", ""}
	// Also generate > maxCachedPlans synthetic tags to exercise bounded cache eviction.
	for i := range maxCachedPlans + 20 {
		tags = append(tags, fmt.Sprintf("ko-x-%d", i))
	}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				tag := tags[(id*31+i)%len(tags)]
				p := loc.plan(tag)
				if p.rawTag != tag {
					t.Errorf("plan.rawTag = %q, want %q", p.rawTag, tag)
				}
				if p.dir != Direction(tag) {
					t.Errorf("plan(%q).dir = %v, want %v", tag, p.dir, Direction(tag))
				}
				if p.isKo != (base(tag) == "ko") {
					t.Errorf("plan(%q).isKo = %v, want %v", tag, p.isKo, base(tag) == "ko")
				}
				if p.isKo {
					if got, ok := p.lookup("New sandbox", ""); !ok || got != "새 샌드박스" {
						t.Errorf("plan(%q).lookup = (%q, %v)", tag, got, ok)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}
