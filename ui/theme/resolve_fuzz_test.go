package theme_test

import (
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func decodeThemeLength(tag, val byte) layout.Length {
	switch tag % 4 {
	case 0:
		return layout.Auto
	case 1:
		return layout.Px(0)
	case 2:
		return layout.Px(math.NaN())
	default:
		return layout.Px(float64(val % 32))
	}
}

func TestThemeImmutabilityAndResolvePBT(t *testing.T) {
	homun.Check(t, checkThemeResolve, homun.WithChecks(60))
}

func FuzzThemeResolveAndClockJump(f *testing.F) {
	f.Add([]byte{1, 1, 0, 2, 1, 0, 3, 12, 0, 1, 1, 0, 1, 1, 1, 2, 1, 3, 1, 4, 1, 5})
	homun.Fuzz(f, checkThemeResolve)
}

var resolveToken = ggui.NewEnvKey[int]("resolve property token")

func checkThemeResolve(t *homun.T) {
	data := t.Draw("theme and clock", gen.Bytes(12, 26))
	t.Cover("dark", 10, data[0]&1 != 0)
	t.Cover("reduced motion", 10, data[9]&1 != 0)
	base := theme.Default()
	if data[0]&1 != 0 {
		base = theme.Dark()
	}
	rad := decodeThemeLength(data[1], data[2])
	radLg := decodeThemeLength(data[3], data[4])
	radSm := decodeThemeLength(data[5], data[6])
	space := decodeThemeLength(data[7], data[8])

	t.Cover("explicit zero radius", 5, data[1]%4 == 1 || data[3]%4 == 1 || data[5]%4 == 1)
	t.Cover("nonfinite length", 5, data[1]%4 == 2 || data[3]%4 == 2 || data[5]%4 == 2)
	value := int(data[2])
	first := base.Set(resolveToken, value)
	second := first.Set(resolveToken, value+1)
	parent := first.Apply(ggui.Env{})
	child := parent.With(resolveToken, value+2)
	copyTheme := theme.Of(child)
	copyTheme.Radius += 100
	if !theme.Of(parent).Equal(first.Resolve()) || !theme.Of(child).Equal(first.Resolve()) {
		t.Fatal("mutating value copy changed inherited theme")
	}
	if _, ok := base.Get(resolveToken); ok {
		t.Fatal("Set changed base")
	}
	if v, ok := first.Get(resolveToken); !ok || v != value {
		t.Fatal("Set changed prior token")
	}
	if v, ok := second.Resolve().Get(resolveToken); !ok || v != value+1 {
		t.Fatal("resolved token lost")
	}
	if v, ok := child.Get(resolveToken); !ok || v != value+2 {
		t.Fatal("With lost token")
	}
	if _, ok := parent.Get(resolveToken); ok {
		t.Fatal("With changed parent")
	}
	derived := base.Derive(func(tk *theme.Tokens) {
		tk.Radius = rad
		tk.RadiusLg = radLg
		tk.RadiusSm = radSm
		tk.Space = space
	})

	// Invariant 1: Resolve is strictly idempotent.
	r1 := derived.Resolve()
	r2 := r1.Resolve()
	if !r1.Equal(r2) {
		t.Fatalf("Theme.Resolve not idempotent: r1=%+v r2=%+v", r1, r2)
	}

	// Invariant 2: explicit Px(0) RadiusLg is preserved (never clobbered by defaults).
	if radLg.IsSet() && radLg.Value() == 0 && r1.RadiusLg != 0 {
		t.Fatalf("explicit RadiusLg=Px(0) clobbered to %v", r1.RadiusLg)
	}
	if radSm.IsSet() && radSm.Value() == 0 && r1.RadiusSm != 0 {
		t.Fatalf("explicit RadiusSm=Px(0) clobbered to %v", r1.RadiusSm)
	}
	if rad.IsSet() && rad.Value() == 0 && r1.Radius != 0 {
		t.Fatalf("explicit Radius=Px(0) clobbered to %v", r1.Radius)
	}

	// Invariant 3: base theme remains completely immutable after Derive.
	if data[0]&1 != 0 {
		if !base.Equal(theme.Dark()) {
			t.Fatal("base Dark theme mutated by Derive")
		}
	} else if !base.Equal(theme.Default()) {
		t.Fatal("base Default theme mutated by Derive")
	}

	// Invariant 4: Timeline + Tween + Spring under extreme dt jumps & reduced motion.
	reduced := data[9]&1 != 0

	var tw *ggui.TweenValue[float64]
	var sp *ggui.SpringValue[float64]
	var tl *ggui.TimelineValue
	callbacks := 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		tw = ggui.Tween(0, 100*time.Millisecond)
		sp = ggui.Spring(0)
		tl = ggui.Timeline(50 * time.Millisecond).Repeat(-1).OnDone(func() {
			callbacks++
		})
		tl.Play()
		return ggui.Empty()
	}, ggui.Sz(40, 40)).SetReducedMotion(reduced)
	defer p.AssertCleanClose(t.TB())
	p.Frame()

	reactive.Set(tw, 100)
	reactive.Set(sp, 100)
	if reduced {
		if reactive.Peek(tw) != 100 || reactive.Peek(sp) != 100 {
			t.Fatalf("reduced motion did not snap immediately: tw=%v sp=%v", reactive.Peek(tw), reactive.Peek(sp))
		}
	}

	for _, b := range data[10:] {
		var dt time.Duration
		switch b % 6 {
		case 0:
			dt = 0
		case 1:
			dt = 16 * time.Millisecond
		case 2:
			dt = 24 * time.Hour // huge jump
		case 3:
			dt = -5 * time.Second // negative clock jump
		case 4:
			dt = time.Nanosecond
		case 5:
			reactive.Set(tw, float64(b))
			reactive.Set(sp, float64(b))
			dt = 50 * time.Millisecond
		}
		p.Advance(dt)
		vTw, vSp, vTl := reactive.Peek(tw), reactive.Peek(sp), reactive.Peek(tl)
		if math.IsNaN(vTw) || math.IsInf(vTw, 0) ||
			math.IsNaN(vSp) || math.IsInf(vSp, 0) ||
			math.IsNaN(vTl) || math.IsInf(vTl, 0) {
			t.Fatalf("non-finite animation values after dt=%v: tw=%v sp=%v tl=%v", dt, vTw, vSp, vTl)
		}
	}
	// Infinite repeat under huge dt jumps must stay O(1) bounded in callbacks.
	if callbacks > len(data)*2+4 {
		t.Fatalf("callback storm under huge dt jumps: callbacks=%d", callbacks)
	}
}
