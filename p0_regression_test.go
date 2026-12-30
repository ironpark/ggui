package ggui

import (
	"math"
	"sync"
	"testing"
)

func TestEnvWithSameConcurrentNoRace(t *testing.T) {
	t.Parallel()
	type customVal struct {
		items []int
	}
	key := NewEnvKeyFunc("p0-custom-same", func(a, b customVal) bool {
		if len(a.items) != len(b.items) {
			return false
		}
		for i := range a.items {
			if a.items[i] != b.items[i] {
				return false
			}
		}
		return true
	})

	var base Env
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				v := customVal{items: []int{(id + i) % 16, i % 4}}
				e := base.With(key, v)
				got, ok := e.Get(key)
				if !ok || len(got.items) != 2 || got.items[0] != v.items[0] || got.items[1] != v.items[1] {
					t.Errorf("unexpected env value: got=%+v want=%+v ok=%v", got, v, ok)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestHashRectSlotNormalizesNegZero(t *testing.T) {
	t.Parallel()
	negZero := math.Copysign(0, -1)
	pos := hashRectSlot(Rct(Pt(0.0, 0.0), Sz(10.0, 20.0)), 3)
	neg := hashRectSlot(Rct(Pt(negZero, negZero), Sz(10.0, 20.0)), 3)
	if pos != neg {
		t.Fatalf("hashRectSlot mismatch for -0.0 vs +0.0: %#x != %#x", neg, pos)
	}
}

func TestWebViewMarkerConcurrentNoRace(t *testing.T) {
	t.Parallel()
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				_ = WebView(nil)
			}
		}()
	}
	wg.Wait()
	p := webViewMarked.Load()
	if p == nil || *p != webViewMarker {
		t.Fatalf("webViewMarked = %v, want %q", p, webViewMarker)
	}
}
