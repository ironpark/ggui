package i18n_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

var (
	ko = &i18n.Catalog{Lang: "ko", Messages: map[string]string{"New sandbox": "새 샌드박스", "Quit": "종료"}}
	ja = &i18n.Catalog{Lang: "ja", Messages: map[string]string{"New sandbox": "新しいサンドボックス", "Quit": "終了"}}
	ar = &i18n.Catalog{Lang: "ar", Messages: map[string]string{"New sandbox": "صندوق جديد"}}
)

// shown reports whether p shows text.
func shown(p *ggui.Probe, text string) bool {
	if _, ok := p.Find(text); ok {
		return true
	}
	for _, n := range p.Semantics().All() {
		if n.Name == text || n.Value == text {
			return true
		}
	}
	return false
}

// TestATextFollowsTheLanguageWithoutARebuild shows a message under a
// Provide and under a Provide of another Localizer inside it: each shows
// its own language at once, and switching the outer language lays the
// text out again in it without building the tree again.
func TestATextFollowsTheLanguageWithoutARebuild(t *testing.T) {
	t.Parallel()
	lang := ggui.State("ko")
	preview := ggui.State("ja")
	builds := 0
	var env ggui.Env
	p := ggui.ProbeBuilder(func() ggui.Widget {
		builds++
		probe := ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size {
			env = e
			return ggui.Size{}
		}, func(*ggui.Canvas, ggui.Rect) {})
		return i18n.Provide(i18n.New(lang, ko, ja, ar), widget.Column(
			widget.TextOf(i18n.T("New sandbox")),
			probe,
			i18n.Provide(i18n.New(preview, ko, ja), widget.TextOf(i18n.T("Quit"))),
		))
	}, ggui.Sz(400, 200))
	defer p.Close()
	p.Frame()
	if !shown(p, "새 샌드박스") || !shown(p, "終了") {
		t.Fatalf("not each subtree in its own language:\n%s", p.Semantics())
	}
	if env.Language() != "ko" || env.Direction() != ggui.DirLTR {
		t.Errorf("Env language %q direction %v, want ko, left to right", env.Language(), env.Direction())
	}
	reactive.Set(lang, "ja")
	p.Frame()
	if !shown(p, "新しいサンドボックス") || shown(p, "새 샌드박스") {
		t.Errorf("the switch did not reach the text:\n%s", p.Semantics())
	}
	reactive.Set(lang, "ar")
	p.Frame()
	if !shown(p, "صندوق جديد") || env.Language() != "ar" || env.Direction() != ggui.DirRTL {
		t.Errorf("Arabic: language %q direction %v\n%s", env.Language(), env.Direction(), p.Semantics())
	}
	reactive.Set(lang, "")
	p.Frame()
	if !shown(p, "New sandbox") || env.Language() != "" || env.Direction() != ggui.DirLTR {
		t.Errorf("reset to source: language %q direction %v\n%s", env.Language(), env.Direction(), p.Semantics())
	}
	reactive.Set(preview, "ko")
	p.Frame()
	if !shown(p, "종료") {
		t.Errorf("the inner switch did not reach its text:\n%s", p.Semantics())
	}
	if builds != 1 {
		t.Errorf("the tree was built %d times; a switch should only lay it out again", builds)
	}
}

// TestProvideAndWatchTranslateEffectsAndTree provides a Localizer to the tree:
// a component effect reading via r.Get and a text under Provide both follow
// language switches, and Watch runs again on each switch.
func TestProvideAndWatchTranslateEffectsAndTree(t *testing.T) {
	t.Parallel()
	lang := ggui.State("ko")
	loc := i18n.New(lang, ko, ja)
	var title string
	var watched []string
	p := ggui.ProbeBuilder(func() ggui.Widget {
		i18n.Watch(loc, func(l *i18n.Localizer) { watched = append(watched, l.S("Quit")) })
		return i18n.Provide(loc, ggui.Component(func(b ggui.Build) ggui.Widget {
			b.Effect(func(r ggui.Read) ggui.Cleanup {
				title = r.Get(i18n.T("Quit"))
				return nil
			})
			return widget.TextOf(i18n.T("New sandbox"))
		}))
	}, ggui.Sz(400, 100))
	defer p.Close()
	p.Frame()
	if title != "종료" || !shown(p, "새 샌드박스") {
		t.Fatalf("installed: title %q\n%s", title, p.Semantics())
	}
	reactive.Set(lang, "ja")
	p.Frame()
	if title != "終了" || !shown(p, "新しいサンドボックス") {
		t.Errorf("after the switch: title %q\n%s", title, p.Semantics())
	}
	if len(watched) != 2 || watched[0] != "종료" || watched[1] != "終了" {
		t.Errorf("Watch saw %q, want 종료 then 終了", watched)
	}
}

// TestOfWithoutAProviderIsTheSourceLanguage reads a message in an Env
// no Localizer was provided in.
func TestOfWithoutAProviderIsTheSourceLanguage(t *testing.T) {
	t.Parallel()
	if got := i18n.T("Delete %s?", "x").In(ggui.Env{}); got != "Delete x?" {
		t.Errorf("In an empty Env = %q", got)
	}
	if i18n.Of(ggui.Env{}) == nil {
		t.Error("Of returned nil")
	}
}

func TestSinceAndSinceOfAdvanceWithProbeClockInTextf(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return base })()

	ts := ggui.State(base.Add(2 * time.Minute)) // future: "in 2 minutes"
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			ggui.Cached(widget.Textf("Past: %s", i18n.Since(base))),
			widget.Textf("Dynamic: %s", i18n.SinceOf(ts)),
		)
	}, ggui.Sz(400, 120))
	defer p.Close()

	p.Frame()
	if !shown(p, "Past: just now") || !shown(p, "Dynamic: in 2 minutes") {
		t.Fatalf("initial:\n%s", p.Semantics())
	}

	// Advancing by 1ms crosses "in 2 minutes" -> "in 1 minute", while Past stays "just now".
	p.Advance(time.Millisecond)
	if !shown(p, "Past: just now") || !shown(p, "Dynamic: in 1 minute") {
		t.Fatalf("after +1ms:\n%s", p.Semantics())
	}

	// Intermediate step (+30s) must not drop the pending wake for Past (at +1m).
	p.Advance(30 * time.Second)
	if !shown(p, "Past: just now") || !shown(p, "Dynamic: in 1 minute") {
		t.Fatalf("after +30s:\n%s", p.Semantics())
	}

	// Crossing +1m updates Past (even inside Cached!) and Dynamic ("in 1 minute" -> "just now").
	p.Advance(30 * time.Second)
	if !shown(p, "Past: 1 minute ago") || !shown(p, "Dynamic: just now") {
		t.Fatalf("after +1m:\n%s", p.Semantics())
	}

	// Crossing +2m advances Past to "2 minutes ago".
	p.Advance(time.Minute)
	if !shown(p, "Past: 2 minutes ago") || !shown(p, "Dynamic: just now") {
		t.Fatalf("after +2m:\n%s", p.Semantics())
	}

	// Crossing +58m reaches +1h -> Past becomes "1 hour ago" and Dynamic becomes "58 minutes ago".
	p.Advance(58 * time.Minute)
	if !shown(p, "Past: 1 hour ago") || !shown(p, "Dynamic: 58 minutes ago") {
		t.Fatalf("after +1h:\n%s", p.Semantics())
	}

	// Mutating the SinceOf source updates immediately.
	reactive.Set(ts, base.Add(60*time.Minute)) // equals current clock -> "just now"
	p.Frame()
	if !shown(p, "Dynamic: just now") {
		t.Fatalf("after ts.Set(now):\n%s", p.Semantics())
	}
}

func TestTextfSubtreeIsolationWithoutCurrentEnvLeakage(t *testing.T) {
	t.Parallel()
	shared := i18n.T("New sandbox")
	sharedFmt := ggui.Sprintf("[%s]", shared)
	langA := ggui.State("ko")
	langB := ggui.State("ja")
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.Column(
			i18n.Provide(i18n.New(langA, ko, ja), widget.Textf("A: %s", sharedFmt)),
			i18n.Provide(i18n.New(langB, ko, ja), widget.Textf("B: %s", sharedFmt)),
		)
	}, ggui.Sz(400, 120))
	defer p.Close()

	p.Frame()
	if !shown(p, "A: [새 샌드박스]") || !shown(p, "B: [新しいサンドボックス]") {
		t.Fatalf("initial subtrees:\n%s", p.Semantics())
	}
	reactive.Set(langA, "ja")
	reactive.Set(langB, "ko")
	p.Frame()
	if !shown(p, "A: [新しいサンドボックス]") || !shown(p, "B: [새 샌드박스]") {
		t.Fatalf("after swap:\n%s", p.Semantics())
	}
}
