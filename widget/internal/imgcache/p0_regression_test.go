package imgcache

import (
	"context"
	"image"
	"sync"
	"testing"
	"time"
)

func TestLoaderPanicTransitionsToFailedAndReleasesSemaphore(t *testing.T) {
	t.Parallel()
	c := New[int](1<<20, func(img image.Image) (int, int64) {
		b := img.Bounds()
		return 1, int64(b.Dx() * b.Dy() * 4)
	}, func(int) {})

	done := make(chan struct{}, 1)
	var h Handle[int]
	k := Key{Src: "panic-src", W: 16, H: 16}
	h.Acquire(c, k, func(context.Context, string) (image.Image, error) {
		panic("boom in image decoder")
	}, Waiter{
		Post: func(fn func()) {
			fn()
		},
		Notify: func() {
			select {
			case done <- struct{}{}:
			default:
			}
		},
	})
	defer h.Release()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("waiter was never notified after panicking loader")
	}

	st, _, err, ok := h.Get(c, k)
	if !ok || st != Failed || err == nil {
		t.Fatalf("Get after panic = (%v, %v, %v), want (Failed, non-nil err, true)", st, err, ok)
	}

	// Verify semaphore slots were not leaked: run more concurrent loads than cap(c.sem).
	n := cap(c.sem) + 2
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			var hh Handle[int]
			defer hh.Release()
			ch := make(chan struct{}, 1)
			kk := Key{Src: "ok-" + string(rune('a'+idx)), W: 4, H: 4}
			hh.Acquire(c, kk, func(context.Context, string) (image.Image, error) {
				return image.NewRGBA(image.Rect(0, 0, 4, 4)), nil
			}, Waiter{
				Post: func(fn func()) { fn() },
				Notify: func() {
					select {
					case ch <- struct{}{}:
					default:
					}
				},
			})
			select {
			case <-ch:
			case <-time.After(2 * time.Second):
				t.Errorf("load %d stalled (semaphore leaked)", idx)
			}
		}(i)
	}
	wg.Wait()
}
