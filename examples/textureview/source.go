package main

import (
	"image"
	"math"
	"runtime"
	"sync"
	"time"

	"github.com/ironpark/ggui"
)

// source makes the pictures of a view on a goroutine of its own.
type source struct {
	view *ggui.TextureViewController
	done sync.WaitGroup

	mu     sync.Mutex
	change *sync.Cond // of what follows
	slot   ggui.TextureSlot
	closed bool
	x, y   float64 // the middle of the picture
	width  float64 // of the picture, in the plane
}

func newSource() *source {
	s := &source{x: -0.6, width: 3.4}
	s.change = sync.NewCond(&s.mu)
	s.view = ggui.NewTextureViewController(ggui.TextureViewConfig{
		Alt: "The Mandelbrot set",
		// Told on the UI goroutine what size to draw, and when to rest.
		OnSlot: func(slot ggui.TextureSlot) {
			s.mu.Lock()
			s.slot = slot
			s.mu.Unlock()
			s.change.Signal()
		},
	})
	s.done.Go(s.run)
	return s
}

func (s *source) close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.change.Signal()
	s.done.Wait()
	s.view.Close()
}

// pan moves the picture by parts of its width.
func (s *source) pan(dx, dy float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.x += dx * s.width
	s.y += dy * s.width
}

// zoom scales the picture by k around a point at parts of its width from the
// middle.
func (s *source) zoom(k, dx, dy float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k = min(max(s.width*k, 1e-12), 8) / s.width
	s.x += dx * s.width * (1 - k)
	s.y += dy * s.width * (1 - k)
	s.width *= k
}

func (s *source) run() {
	img := &image.RGBA{}
	for start := time.Now(); ; {
		s.mu.Lock()
		for !s.closed && (!s.slot.Visible || s.slot.Pixels.X == 0) {
			s.change.Wait()
		}
		size, x, y, width, closed := s.slot.Pixels, s.x, s.y, s.width, s.closed
		s.mu.Unlock()
		if closed {
			return
		}
		began := time.Now()
		if img.Rect.Size() != size {
			img = image.NewRGBA(image.Rectangle{Max: size})
		}
		draw(img, x, y, width, time.Since(start).Seconds())
		s.view.ShowPixels(img) // copied: img is drawn again next time
		time.Sleep(time.Second/30 - time.Since(began))
	}
}

// draw draws the set around x and y, width across.
func draw(img *image.RGBA, x, y, width, t float64) {
	size := img.Rect.Size()
	unit := width / float64(size.X)
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for w := range workers {
		wg.Go(func() {
			for py := w; py < size.Y; py += workers {
				row := img.Pix[py*img.Stride:]
				ci := y + (float64(py)-float64(size.Y)/2)*unit
				for px := range size.X {
					cr := x + (float64(px)-float64(size.X)/2)*unit
					r, g, b := shade(cr, ci, t)
					row[px*4], row[px*4+1], row[px*4+2], row[px*4+3] = r, g, b, 255
				}
			}
		})
	}
	wg.Wait()
}

func shade(cr, ci, t float64) (r, g, b uint8) {
	const most = 160
	var zr, zi float64
	for n := range most {
		rr, ii := zr*zr, zi*zi
		if rr+ii > 64 {
			// Smooth between the counts, so that the colors have no steps.
			v := float64(n) - math.Log2(math.Log2(rr+ii))
			wave := func(phase float64) uint8 { return uint8(127.5 + 127.5*math.Sin(v*0.15+phase-t)) }
			return wave(0), wave(1), wave(2)
		}
		zr, zi = rr-ii+cr, 2*zr*zi+ci
	}
	return 0, 0, 0
}
