package imgcache

import (
	"context"
	"image"
	"testing"
	"time"
)

// reel is a Keeper for the tests: a 32x16 picture that keeps the word
// "reel" with its entry, at a cost of 1000 bytes.
type reel struct{ *image.RGBA }

func newReel() *reel { return &reel{image.NewRGBA(image.Rect(0, 0, 32, 16))} }

func (r *reel) Keep() (image.Image, any, int64) { return r.RGBA, "reel", 1000 }

// loaded acquires k on h, loading img, and pumps u until it is ready.
func loaded(t *testing.T, c *Cache[*tex], h *Handle[*tex], k Key, img image.Image, u *ui) {
	t.Helper()
	h.Acquire(c, k, func(context.Context, string) (image.Image, error) { return img, nil }, Waiter{Post: u.post, Notify: func() {}})
	for deadline := time.Now().Add(time.Second); ; time.Sleep(time.Millisecond) {
		u.pump()
		if st, _, _, _ := h.Get(c, k); st == Ready {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%v never loaded", k)
		}
	}
}

func TestWhatAnImageKeepsStaysWithItsEntry(t *testing.T) {
	t.Parallel()
	c, freed := newCache(1 << 20)
	var u ui
	var h Handle[*tex]
	k := Max("reel", 8)
	loaded(t, c, &h, k, newReel(), &u)
	// Its still image is what is scaled and uploaded.
	if _, tx, _, _ := h.Get(c, k); tx.w != 8 || tx.h != 4 {
		t.Fatalf("texture %dx%d, want the still scaled to 8x4", tx.w, tx.h)
	}
	if got := h.Source(); got != image.Pt(32, 16) {
		t.Fatalf("source %v, want 32x16", got)
	}
	var got any
	h.Shared(c, k, func(kept any) (any, func()) { got = kept; return 1, nil })
	if got != "reel" {
		t.Fatalf("the entry keeps %v, want what the image had to keep", got)
	}
	// Keeping it counts: the texture alone would fit the limit.
	c.SetLimit(8*4*4 + 999)
	h.Release()
	if len(*freed) != 1 || c.Len() != 0 {
		t.Fatalf("%d textures freed, %d entries left: want the entry dropped for what it keeps", len(*freed), c.Len())
	}
}

func TestSharedIsOneForAllHoldersUntilTheLastLetsGo(t *testing.T) {
	t.Parallel()
	c, _ := newCache(1 << 20)
	var u ui
	var a, b Handle[*tex]
	k := Key{Src: "reel"}
	loaded(t, c, &a, k, newReel(), &u)
	loaded(t, c, &b, k, newReel(), &u)
	made, closed := 0, 0
	share := func(any) (any, func()) {
		made++
		return made, func() { closed++ }
	}
	if va, vb := a.Shared(c, k, share), b.Shared(c, k, share); va != 1 || vb != 1 || made != 1 {
		t.Fatalf("holders got %v and %v of %d made, want the one value", va, vb, made)
	}
	a.Release()
	if closed != 0 {
		t.Fatal("closed while a holder is left")
	}
	if v := b.Shared(c, k, share); v != 1 {
		t.Fatalf("the holder left got %v, want the value made first", v)
	}
	b.Release()
	if closed != 1 {
		t.Fatalf("closed %d times once nothing holds the entry, want once", closed)
	}
	// The entry is idle, not gone: who takes it next has another made.
	if b.Acquire(c, k, nil, Waiter{}); b.Shared(c, k, share) != 2 || made != 2 {
		t.Fatalf("made %d, want a second for the next holder", made)
	}
	// What it holds for another key, or does not hold, has none.
	if v := b.Shared(c, Max("reel", 8), share); v != nil {
		t.Fatalf("another key gave %v", v)
	}
	if v := a.Shared(c, k, share); v != nil {
		t.Fatalf("a handle holding nothing gave %v", v)
	}
}

func TestAStillImageSharesNothing(t *testing.T) {
	t.Parallel()
	c, _ := newCache(1 << 20)
	var u ui
	var h Handle[*tex]
	k := Key{Src: "still"}
	loaded(t, c, &h, k, image.NewRGBA(image.Rect(0, 0, 4, 4)), &u)
	if v := h.Shared(c, k, func(any) (any, func()) { t.Fatal("made for a still image"); return nil, nil }); v != nil {
		t.Fatalf("a still image shared %v", v)
	}
}
