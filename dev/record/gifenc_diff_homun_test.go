package record

import (
	"bytes"
	"compress/lzw"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// gifAnimFrame describes one frame in a synthetic animation.
type gifAnimFrame struct {
	rect   image.Rectangle // dirty sub-rectangle (full image for frame 0)
	pix    []uint8         // RGB triples for rect, len == 3*rect.Dx()*rect.Dy()
	centis int
}

// gifAnimCase is a self-contained multi-frame animation input for differential testing.
type gifAnimCase struct {
	w, h     int
	pal      color.Palette
	dither   float64
	loop     int
	lossy    int
	frames   []gifAnimFrame
	mode     string
	hasFull  bool
	hasSame  bool
	hasDirty bool
}

func (c gifAnimCase) Clone() gifAnimCase {
	frames := make([]gifAnimFrame, len(c.frames))
	for i, f := range c.frames {
		frames[i] = gifAnimFrame{
			rect:   f.rect,
			pix:    slices.Clone(f.pix),
			centis: f.centis,
		}
	}
	return gifAnimCase{
		w:        c.w,
		h:        c.h,
		pal:      slices.Clone(c.pal),
		dither:   c.dither,
		loop:     c.loop,
		lossy:    c.lossy,
		frames:   frames,
		mode:     c.mode,
		hasFull:  c.hasFull,
		hasSame:  c.hasSame,
		hasDirty: c.hasDirty,
	}
}

type gifDecoded struct {
	w, h       int
	loopCount  int
	totalDelay int
	delays     []int
	frames     []*image.RGBA // composited canvas after each frame
}

// encodeGIFCase encodes c using frameEncoder at the given optimize level and lossy value.
func encodeGIFCase(c gifAnimCase, optLevel, lossy int) ([]byte, result, error) {
	var out bytes.Buffer
	size := image.Pt(c.w, c.h)
	g := newGIFWriter(&out, size, c.pal, c.loop)
	m := newMapper(c.pal, c.dither)
	e := &frameEncoder{
		g:      g,
		size:   size,
		screen: make([]byte, size.X*size.Y),
		level:  optLevel,
		slots:  1 << g.bits,
		npal:   len(c.pal),
	}
	if lossy > 0 {
		e.lossy = newNearness(c.pal, lossy)
	}
	res := result{w: size.X, h: size.Y}
	for k, f := range c.frames {
		n := f.rect.Dx() * f.rect.Dy()
		e.idx = grow(e.idx, n)
		i := 0
		for y := f.rect.Min.Y; y < f.rect.Max.Y; y++ {
			for x := f.rect.Min.X; x < f.rect.Max.X; x++ {
				e.idx[i] = m.index(f.pix[3*i], f.pix[3*i+1], f.pix[3*i+2], x, y)
				i++
			}
		}
		if err := e.frame(f.rect, f.centis, k == 0); err != nil {
			return nil, result{}, err
		}
		res.duration += time.Duration(f.centis) * 10 * time.Millisecond
	}
	if err := e.flush(); err != nil {
		return nil, result{}, err
	}
	res.frames = e.written
	if err := g.close(); err != nil {
		return nil, result{}, err
	}
	return out.Bytes(), res, nil
}

// decodeAndCompositeGIF decodes a GIF byte stream via stdlib image/gif.DecodeAll
// and composites every frame onto an RGBA canvas honoring GIF disposal and transparency.
func decodeAndCompositeGIF(data []byte) (gifDecoded, error) {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return gifDecoded{}, err
	}
	if len(g.Image) != len(g.Delay) {
		return gifDecoded{}, fmt.Errorf("frame count %d != delay count %d", len(g.Image), len(g.Delay))
	}
	w, h := g.Config.Width, g.Config.Height
	rect := image.Rect(0, 0, w, h)
	canvas := image.NewRGBA(rect)
	bg := image.NewRGBA(rect)
	if g.Config.ColorModel != nil {
		if p, ok := g.Config.ColorModel.(color.Palette); ok && int(g.BackgroundIndex) < len(p) {
			draw.Draw(bg, rect, &image.Uniform{C: p[g.BackgroundIndex]}, image.Point{}, draw.Src)
		}
	}
	var out gifDecoded
	out.w, out.h = w, h
	out.loopCount = g.LoopCount
	out.delays = slices.Clone(g.Delay)
	for i, f := range g.Image {
		var prev *image.RGBA
		disposal := byte(gif.DisposalNone)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			prev = image.NewRGBA(rect)
			copy(prev.Pix, canvas.Pix)
		}
		draw.Draw(canvas, f.Bounds(), f, f.Bounds().Min, draw.Over)
		snap := image.NewRGBA(rect)
		copy(snap.Pix, canvas.Pix)
		out.frames = append(out.frames, snap)
		out.totalDelay += g.Delay[i]
		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, f.Bounds(), bg, f.Bounds().Min, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, prev.Pix)
		}
	}
	return out, nil
}

// expandTimeline expands decoded frames into one RGBA snapshot per centisecond.
func expandTimeline(d gifDecoded) []*image.RGBA {
	out := make([]*image.RGBA, 0, d.totalDelay)
	for i, img := range d.frames {
		for range d.delays[i] {
			out = append(out, img)
		}
	}
	return out
}

func gifDecodedEqual(a, b gifDecoded) bool {
	if a.w != b.w || a.h != b.h || a.loopCount != b.loopCount || a.totalDelay != b.totalDelay {
		return false
	}
	ta, tb := expandTimeline(a), expandTimeline(b)
	if len(ta) != len(tb) {
		return false
	}
	for i := range ta {
		if !bytes.Equal(ta[i].Pix, tb[i].Pix) {
			return false
		}
	}
	return true
}

func makeDistinctPalette(n int, s *homun.Source) color.Palette {
	pal := make(color.Palette, n)
	seed := s.Draw(gen.Uint8())
	for i := range n {
		v := (i + int(seed)) & 0xff
		r := uint8((v*37 + 13) & 0xff)
		g := uint8((v*73 + 59) & 0xff)
		b := uint8((v*131 + 97) & 0xff)
		if n == 256 || n == 255 {
			// Guarantee 256 distinct RGB entries (bijection via 3-3-2 plus offset).
			r = uint8(((i >> 5) & 7) * 36)
			g = uint8(((i >> 2) & 7) * 36)
			b = uint8((i & 3) * 85)
		}
		pal[i] = color.RGBA{R: r, G: g, B: b, A: 0xff}
	}
	// Ensure exact length and distinct colors even for small palettes.
	if n < 255 {
		for i := range n {
			pal[i] = color.RGBA{
				R: uint8((i*53 + int(seed)) & 0xff),
				G: uint8((i*97 + int(seed)*3) & 0xff),
				B: uint8((i*193 + int(seed)*7) & 0xff),
				A: 0xff,
			}
		}
	}
	return pal
}

func drawGIFAnimCase(s *homun.Source, includeSplit bool) gifAnimCase {
	mode := s.Draw(gen.OneOf("general", "pal255", "pal256_full", "pal256_spare", "pal2_tiny", "pal1"))
	var w, h, palN int
	switch mode {
	case "pal255":
		w = s.Draw(gen.IntRangeEdges(16, 24, 16, 17, 23))
		h = s.Draw(gen.IntRangeEdges(16, 24, 16, 17, 23))
		palN = 255
	case "pal256_full":
		w = s.Draw(gen.IntRangeEdges(16, 24, 16, 17, 23))
		h = s.Draw(gen.IntRangeEdges(16, 24, 16, 17, 23))
		palN = 256
	case "pal256_spare":
		w = s.Draw(gen.IntRangeEdges(3, 19, 3, 5, 11, 17))
		h = s.Draw(gen.IntRangeEdges(3, 19, 3, 5, 11, 17))
		palN = 256
	case "pal2_tiny":
		w = s.Draw(gen.IntRangeEdges(1, 7, 1, 2, 3, 5))
		h = s.Draw(gen.IntRangeEdges(1, 7, 1, 2, 3, 5))
		palN = 2
	case "pal1":
		w = s.Draw(gen.IntRangeEdges(1, 9, 1, 2, 3, 7))
		h = s.Draw(gen.IntRangeEdges(1, 9, 1, 2, 3, 7))
		palN = 1
	default:
		w = s.Draw(gen.IntRangeEdges(1, 23, 1, 2, 3, 5, 7, 13, 17, 23))
		h = s.Draw(gen.IntRangeEdges(1, 23, 1, 2, 3, 5, 7, 13, 17, 23))
		palN = s.Draw(gen.IntRangeEdges(2, 256, 2, 3, 4, 5, 15, 16, 17, 128, 254, 255, 256))
	}
	if includeSplit {
		// Ensure frames are large enough for two separated dirty corners.
		w = max(w, 24)
		h = max(h, 24)
	}
	pal := makeDistinctPalette(palN, s)
	var dither float64
	if s.Draw(gen.Bool()) {
		dither = s.Draw(gen.FloatRange(0.0, 1.0))
	}
	loop := s.Draw(gen.IntRangeEdges(0, 10, 0, 1, 2, 5))
	nFrames := s.Draw(gen.IntRange(1, 6))
	if includeSplit {
		nFrames = max(nFrames, 2)
	}
	full := image.Rect(0, 0, w, h)
	canvas := make([]uint8, 3*w*h)
	frames := make([]gifAnimFrame, 0, nFrames)

	pickColor := func(idx int) color.RGBA {
		return pal[idx%len(pal)].(color.RGBA)
	}

	var hasFull, hasSame, hasDirty bool
	for k := range nFrames {
		centis := s.Draw(gen.IntRangeEdges(1, 40, 1, 2, 3, 4, 10, 25))
		if includeSplit && k > 0 {
			centis = s.Draw(gen.IntRangeEdges(4, 20, 4, 5, 10))
		}
		if k == 0 {
			hasFull = true
			if mode == "pal256_full" {
				for i := range w * h {
					c := pickColor(i)
					canvas[3*i], canvas[3*i+1], canvas[3*i+2] = c.R, c.G, c.B
				}
			} else {
				fillMode := s.Draw(gen.OneOf("palette_pattern", "solid", "gradient"))
				switch fillMode {
				case "solid":
					c := pickColor(s.Draw(gen.Index(len(pal))))
					for i := range w * h {
						canvas[3*i], canvas[3*i+1], canvas[3*i+2] = c.R, c.G, c.B
					}
				case "gradient":
					r0, g0, b0 := s.Draw(gen.Uint8()), s.Draw(gen.Uint8()), s.Draw(gen.Uint8())
					for y := range h {
						for x := range w {
							i := y*w + x
							canvas[3*i] = r0 + uint8(x*17)
							canvas[3*i+1] = g0 + uint8(y*23)
							canvas[3*i+2] = b0 + uint8((x+y)*11)
						}
					}
				default:
					for i := range w * h {
						c := pickColor(s.Draw(gen.Index(len(pal))))
						canvas[3*i], canvas[3*i+1], canvas[3*i+2] = c.R, c.G, c.B
					}
				}
			}
			frames = append(frames, gifAnimFrame{
				rect:   full,
				pix:    slices.Clone(canvas),
				centis: centis,
			})
			continue
		}

		kind := s.Draw(gen.OneOf("same", "subrect", "full", "corners", "single_px"))
		if includeSplit && k == 1 {
			kind = "corners"
		}
		var rect image.Rectangle
		switch kind {
		case "same":
			hasSame = true
			rect = full
		case "single_px":
			hasDirty = true
			x := s.Draw(gen.Index(w))
			y := s.Draw(gen.Index(h))
			rect = image.Rect(x, y, x+1, y+1)
			c := pickColor(s.Draw(gen.Index(len(pal))))
			p := 3 * (y*w + x)
			canvas[p], canvas[p+1], canvas[p+2] = c.R, c.G, c.B
		case "corners":
			hasDirty = true
			rect = full
			// Paint two small opposite corners so Optimize(2) can split across empty middle bands.
			bw := min(2, w)
			bh := min(2, h)
			c1 := pickColor(s.Draw(gen.Index(len(pal))))
			c2 := pickColor(s.Draw(gen.Index(len(pal))))
			for y := range bh {
				for x := range bw {
					p := 3 * (y*w + x)
					canvas[p], canvas[p+1], canvas[p+2] = c1.R, c1.G, c1.B
				}
			}
			for y := h - bh; y < h; y++ {
				for x := w - bw; x < w; x++ {
					p := 3 * (y*w + x)
					canvas[p], canvas[p+1], canvas[p+2] = c2.R, c2.G, c2.B
				}
			}
		case "subrect":
			hasDirty = true
			x0 := s.Draw(gen.Index(w))
			y0 := s.Draw(gen.Index(h))
			x1 := s.Draw(gen.IntRange(x0+1, w))
			y1 := s.Draw(gen.IntRange(y0+1, h))
			rect = image.Rect(x0, y0, x1, y1)
			useAll := mode == "pal256_full" && rect.Dx()*rect.Dy() >= 256
			idx := 0
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					p := 3 * (y*w + x)
					if useAll {
						c := pickColor((idx + k*7) % 256)
						canvas[p], canvas[p+1], canvas[p+2] = c.R, c.G, c.B
						idx++
					} else if s.Draw(gen.Bool()) {
						// Leave half unchanged inside the dirty rect to stress transparent runs.
						c := pickColor(s.Draw(gen.Index(len(pal))))
						canvas[p], canvas[p+1], canvas[p+2] = c.R, c.G, c.B
					}
				}
			}
		default:
			hasFull = true
			rect = full
			if mode == "pal256_full" {
				for i := range w * h {
					c := pickColor((i + k*13) % 256)
					canvas[3*i], canvas[3*i+1], canvas[3*i+2] = c.R, c.G, c.B
				}
			} else {
				for y := range h {
					for x := range w {
						if s.Draw(gen.Chance(1, 3)) {
							c := pickColor(s.Draw(gen.Index(len(pal))))
							p := 3 * (y*w + x)
							canvas[p], canvas[p+1], canvas[p+2] = c.R, c.G, c.B
						}
					}
				}
			}
		}

		pix := make([]uint8, 3*rect.Dx()*rect.Dy())
		i := 0
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				p := 3 * (y*w + x)
				pix[3*i], pix[3*i+1], pix[3*i+2] = canvas[p], canvas[p+1], canvas[p+2]
				i++
			}
		}
		frames = append(frames, gifAnimFrame{rect: rect, pix: pix, centis: centis})
	}
	return gifAnimCase{
		w:        w,
		h:        h,
		pal:      pal,
		dither:   dither,
		loop:     loop,
		frames:   frames,
		mode:     mode,
		hasFull:  hasFull,
		hasSame:  hasSame,
		hasDirty: hasDirty,
	}
}

func gifOptimizeDiffGen(includeSplit bool) homun.Gen[gifAnimCase] {
	return homun.Custom(func(s *homun.Source) gifAnimCase {
		return drawGIFAnimCase(s, includeSplit)
	})
}

func checkGIFOptimizeDiff(t *homun.T, c gifAnimCase) error {
	t.CoverOneOf("mode", 5, c.mode, "general", "pal255", "pal256_full", "pal256_spare", "pal2_tiny", "pal1")
	t.CoverBool("dither", 10, 10, c.dither > 0)
	t.CoverBool("has_same", 10, 10, c.hasSame)
	t.CoverBool("has_dirty", 10, 10, c.hasDirty)
	t.Cover("odd_dims", 10, c.w%2 == 1 && c.h%2 == 1)

	b0, r0, err := encodeGIFCase(c.Clone(), 0, 0)
	if err != nil {
		return homun.WithFailureID("record_gif:opt0_encode_err", err)
	}
	b1, r1, err := encodeGIFCase(c.Clone(), 1, 0)
	if err != nil {
		return homun.WithFailureID("record_gif:opt1_encode_err", err)
	}
	if r0.duration != r1.duration || r0.w != r1.w || r0.h != r1.h {
		return homun.WithFailureID("record_gif:result_meta_mismatch",
			fmt.Errorf("meta mismatch: opt0=%+v opt1=%+v", r0, r1))
	}
	if len(b1) > len(b0) {
		return homun.WithFailureID("record_gif:opt1_larger_than_opt0",
			fmt.Errorf("opt1 size %d > opt0 size %d", len(b1), len(b0)))
	}
	d0, err := decodeAndCompositeGIF(b0)
	if err != nil {
		return homun.WithFailureID("record_gif:opt0_decode_err", err)
	}
	d1, err := decodeAndCompositeGIF(b1)
	if err != nil {
		return homun.WithFailureID("record_gif:opt1_decode_err", err)
	}
	if !gifDecodedEqual(d0, d1) {
		return homun.WithFailureID("record_gif:pixel_or_duration_mismatch",
			fmt.Errorf("opt0 vs opt1 mismatch: w=%d h=%d pal=%d dither=%g loop=%d delay=(%d vs %d) frames=(%d vs %d)",
				c.w, c.h, len(c.pal), c.dither, c.loop, d0.totalDelay, d1.totalDelay, len(d0.frames), len(d1.frames)))
	}
	return nil
}

func TestGIFOptimizeDiffHomun(t *testing.T) {
	homun.CheckDiff(t, homun.DiffSpec[gifAnimCase, gifDecoded]{
		Gen: gifOptimizeDiffGen(false),
		Reference: func(c gifAnimCase) (gifDecoded, error) {
			b, _, err := encodeGIFCase(c, 0, 0)
			if err != nil {
				return gifDecoded{}, err
			}
			return decodeAndCompositeGIF(b)
		},
		Candidate: func(c gifAnimCase) (gifDecoded, error) {
			b, _, err := encodeGIFCase(c, 1, 0)
			if err != nil {
				return gifDecoded{}, err
			}
			return decodeAndCompositeGIF(b)
		},
		Equal: gifDecodedEqual,
	}, homun.WithChecks(200), homun.WithPropID("record_gif_optimize_diff"))
}

func TestGIFOptimizeMetaHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		c := t.Draw("case", gifOptimizeDiffGen(false))
		if err := checkGIFOptimizeDiff(t, c); err != nil {
			t.Fatal(err)
		}
	}, homun.WithChecks(200), homun.WithStrictCoverage(), homun.WithPropID("record_gif_optimize_meta"))
}

func FuzzGIFOptimizeDiffHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		c := t.Draw("case", gifOptimizeDiffGen(false))
		if err := checkGIFOptimizeDiff(t, c); err != nil {
			t.Fatal(err)
		}
	}, homun.WithPropID("record_gif_optimize_meta"))
}

func checkGIFOptimize2AndLossy(t *homun.T, c gifAnimCase, lossy int) error {
	t.CoverBool("lossy_nonzero", 10, 10, lossy > 0)
	t.CoverOneOf("mode", 5, c.mode, "general", "pal255", "pal256_full", "pal256_spare", "pal2_tiny", "pal1")

	exactBytes, exactRes, err := encodeGIFCase(c.Clone(), 0, 0)
	if err != nil {
		return homun.WithFailureID("record_gif:exact_encode_err", err)
	}
	exactDec, err := decodeAndCompositeGIF(exactBytes)
	if err != nil {
		return homun.WithFailureID("record_gif:exact_decode_err", err)
	}
	exactTL := expandTimeline(exactDec)

	// Check Optimize(2) at lossy=0.
	opt2Bytes, opt2Res, err := encodeGIFCase(c.Clone(), 2, 0)
	if err != nil {
		return homun.WithFailureID("record_gif:opt2_encode_err", err)
	}
	if opt2Res.duration != exactRes.duration {
		return homun.WithFailureID("record_gif:opt2_duration_mismatch",
			fmt.Errorf("opt2 duration %v != exact %v", opt2Res.duration, exactRes.duration))
	}
	opt2Dec, err := decodeAndCompositeGIF(opt2Bytes)
	if err != nil {
		return homun.WithFailureID("record_gif:opt2_decode_err", err)
	}
	if opt2Dec.totalDelay != exactDec.totalDelay {
		return homun.WithFailureID("record_gif:opt2_total_delay_mismatch",
			fmt.Errorf("opt2 delay %d != exact %d", opt2Dec.totalDelay, exactDec.totalDelay))
	}
	opt2TL := expandTimeline(opt2Dec)
	lead := make([]bool, len(opt2TL))
	at := 0
	splits := 0
	for i, d := range opt2Dec.delays {
		if d == splitLead && i+1 < len(opt2Dec.delays) {
			for j := at; j < min(at+splitLead, len(lead)); j++ {
				lead[j] = true
			}
			splits++
		}
		at += d
	}
	t.Sometimes("opt2_split_fired", splits > 0)
	// Outside split lead windows, frames must match exact pixels.
	for i := range exactTL {
		if !lead[i] && !bytes.Equal(exactTL[i].Pix, opt2TL[i].Pix) {
			return homun.WithFailureID("record_gif:opt2_pixel_mismatch",
				fmt.Errorf("opt2 differs from exact at centis %d (splits=%d w=%d h=%d pal=%d)",
					i, splits, c.w, c.h, len(c.pal)))
		}
	}

	if lossy > 0 {
		limit := float64(lossy)/1000.0 + 1e-5
		for _, lvl := range []int{0, 1, 2} {
			lb, lr, err := encodeGIFCase(c.Clone(), lvl, lossy)
			if err != nil {
				return homun.WithFailureID("record_gif:lossy_encode_err", err)
			}
			if lr.duration != exactRes.duration {
				return homun.WithFailureID("record_gif:lossy_duration_mismatch",
					fmt.Errorf("level %d lossy %d duration %v != exact %v", lvl, lossy, lr.duration, exactRes.duration))
			}
			ld, err := decodeAndCompositeGIF(lb)
			if err != nil {
				return homun.WithFailureID("record_gif:lossy_decode_err", err)
			}
			if ld.totalDelay != exactDec.totalDelay {
				return homun.WithFailureID("record_gif:lossy_delay_mismatch",
					fmt.Errorf("level %d lossy %d delay %d != exact %d", lvl, lossy, ld.totalDelay, exactDec.totalDelay))
			}
			ltl := expandTimeline(ld)
			lLead := make([]bool, len(ltl))
			if lvl == 2 {
				pos := 0
				for i, d := range ld.delays {
					if d == splitLead && i+1 < len(ld.delays) {
						for j := pos; j < min(pos+splitLead, len(lLead)); j++ {
							lLead[j] = true
						}
					}
					pos += d
				}
			}
			for i := range exactTL {
				if lLead[i] {
					continue
				}
				ep, lp := exactTL[i].Pix, ltl[i].Pix
				for p := 0; p < len(ep); p += 4 {
					if ep[p] == lp[p] && ep[p+1] == lp[p+1] && ep[p+2] == lp[p+2] {
						continue
					}
					d := labDist(
						oklab(float64(ep[p]), float64(ep[p+1]), float64(ep[p+2])),
						oklab(float64(lp[p]), float64(lp[p+1]), float64(lp[p+2])),
					)
					if d > limit {
						return homun.WithFailureID("record_gif:lossy_error_exceeded",
							fmt.Errorf("level %d lossy %d centis %d px %d: dist %.6f > limit %.6f",
								lvl, lossy, i, p/4, d, limit))
					}
				}
			}
		}
	}
	return nil
}

func TestGIFOptimize2AndLossyHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		c := t.Draw("case", gifOptimizeDiffGen(true))
		lossy := 0
		if t.Draw("use_lossy", gen.Bool()) {
			lossy = t.Draw("lossy", gen.IntRangeEdges(1, 200, 1, 20, 40, 100, 200))
		}
		if err := checkGIFOptimize2AndLossy(t, c, lossy); err != nil {
			t.Fatal(err)
		}
	}, homun.WithChecks(120), homun.WithPropID("record_gif_opt2_lossy"))
}

func FuzzGIFOptimize2AndLossyHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		c := t.Draw("case", gifOptimizeDiffGen(true))
		lossy := 0
		if t.Draw("use_lossy", gen.Bool()) {
			lossy = t.Draw("lossy", gen.IntRangeEdges(1, 200, 1, 20, 40, 100, 200))
		}
		if err := checkGIFOptimize2AndLossy(t, c, lossy); err != nil {
			t.Fatal(err)
		}
	}, homun.WithPropID("record_gif_opt2_lossy"))
}

type lzwCase struct {
	lit     int
	clear   int
	want    []byte
	under   []byte
	useLoss bool
	lossyN  int
	pattern string
}

func drawLZWCase(s *homun.Source) lzwCase {
	lit := s.Draw(gen.IntRangeEdges(2, 8, 2, 3, 4, 7, 8))
	maxSym := 1 << lit
	clear := -1
	if s.Draw(gen.Bool()) {
		clear = s.Draw(gen.IntRangeEdges(0, maxSym-1, 0, 1, maxSym-1))
	}
	pattern := s.Draw(gen.OneOf("empty", "single", "repeat", "ramp_reset", "random_long", "mixed"))
	var n int
	switch pattern {
	case "empty":
		n = 0
	case "single":
		n = 1
	case "repeat":
		n = s.Draw(gen.IntRangeEdges(2, 5000, 2, 16, 256, 4095, 4096))
	case "ramp_reset":
		// Deterministic high-diversity pattern that crosses the 4095/4096 LZW table-full boundary.
		n = s.Draw(gen.IntRange(4200, 9000))
	case "random_long":
		n = s.Draw(gen.IntRange(4100, 8200))
	default:
		n = s.Draw(gen.IntRangeEdges(2, 1500, 2, 255, 256, 511, 512, 1024))
	}
	want := make([]byte, n)
	under := make([]byte, n)
	symLimit := maxSym
	if clear >= 0 && symLimit > 1 {
		symLimit = maxSym - 1
	}
	sym := func(v int) byte {
		v = ((v % symLimit) + symLimit) % symLimit
		if clear >= 0 && v >= clear {
			v++
		}
		return byte(v)
	}
	switch pattern {
	case "repeat":
		v := sym(s.Draw(gen.Index(symLimit)))
		for i := range n {
			want[i] = v
			if i%3 == 0 {
				under[i] = v
			} else {
				under[i] = sym(i)
			}
		}
	case "ramp_reset":
		// Mix primes and sliding stride to force many distinct strings -> repeated table resets.
		seed := s.Draw(gen.IntRange(0, 255))
		for i := range n {
			v := (i*7 + (i>>5)*13 + (i>>8)*31 + seed) ^ (i >> 3)
			want[i] = sym(v)
			if i&3 == 0 {
				under[i] = want[i]
			} else {
				under[i] = sym(v + 1)
			}
		}
	case "random_long":
		seed := uint64(s.Draw(gen.Uint32())) | 1
		x := seed
		for i := range n {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			want[i] = sym(int(x % uint64(symLimit)))
			if (x>>8)&1 == 0 {
				under[i] = want[i]
			} else {
				under[i] = sym(int((x >> 16) % uint64(symLimit)))
			}
		}
	default:
		for i := range n {
			want[i] = sym(s.Draw(gen.Index(symLimit)))
			if s.Draw(gen.Bool()) {
				under[i] = want[i]
			} else {
				under[i] = sym(s.Draw(gen.Index(symLimit)))
			}
		}
	}
	useLoss := n > 0 && s.Draw(gen.Chance(1, 3))
	lossyN := 0
	if useLoss {
		lossyN = s.Draw(gen.IntRangeEdges(1, 200, 1, 20, 60, 200))
	}
	return lzwCase{
		lit:     lit,
		clear:   clear,
		want:    want,
		under:   under,
		useLoss: useLoss,
		lossyN:  lossyN,
		pattern: pattern,
	}
}

func checkLZWCase(t *homun.T, c lzwCase) error {
	t.CoverOneOf("pattern", 5, c.pattern, "empty", "single", "repeat", "ramp_reset", "random_long", "mixed")
	t.CoverBool("has_clear", 10, 10, c.clear >= 0)

	chosen := make([]byte, len(c.want))
	fc := frameCodes{
		want:   c.want,
		clear:  c.clear,
		chosen: chosen,
	}
	if c.clear >= 0 {
		fc.under = c.under
	}
	if c.useLoss {
		pal := make(color.Palette, 1<<c.lit)
		for i := range pal {
			pal[i] = color.RGBA{R: uint8((i * 37) & 0xff), G: uint8((i * 73) & 0xff), B: uint8((i * 131) & 0xff), A: 0xff}
		}
		nr := newNearness(pal, c.lossyN)
		if c.clear >= 0 {
			// Mirror spareIndex: ensure transparent index is never marked near any wanted index.
			for p := range 1 << c.lit {
				nr.near[p] = slices.DeleteFunc(nr.near[p], func(q byte) bool { return int(q) == c.clear })
			}
		}
		fc.lossy = nr
	}
	var e lzwEncoder
	var data bytes.Buffer
	if err := e.encode(&data, c.lit, fc); err != nil {
		return homun.WithFailureID("record_gif:lzw_encode_err", err)
	}
	raw := data.Bytes()

	// Decode via stdlib compress/lzw.
	rc := lzw.NewReader(bytes.NewReader(raw), lzw.LSB, c.lit)
	decoded, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		return homun.WithFailureID("record_gif:lzw_decode_err",
			fmt.Errorf("lit=%d n=%d clear=%d pattern=%s: %w", c.lit, len(c.want), c.clear, c.pattern, err))
	}
	if !bytes.Equal(decoded, chosen) {
		return homun.WithFailureID("record_gif:lzw_roundtrip_mismatch",
			fmt.Errorf("lit=%d n=%d clear=%d pattern=%s: decoded len %d != chosen len %d",
				c.lit, len(c.want), c.clear, c.pattern, len(decoded), len(chosen)))
	}

	// Verify pixel validity against want/under/lossy contract.
	for i, ch := range chosen {
		shown := ch
		if c.clear >= 0 && int(ch) == c.clear {
			shown = c.under[i]
		}
		if c.useLoss {
			if !fc.lossy.ok[shown][c.want[i]] {
				return homun.WithFailureID("record_gif:lzw_lossy_contract",
					fmt.Errorf("pixel %d: shown %d not near want %d", i, shown, c.want[i]))
			}
		} else if shown != c.want[i] {
			return homun.WithFailureID("record_gif:lzw_exact_contract",
				fmt.Errorf("pixel %d: shown %d != want %d (ch=%d clear=%d)", i, shown, c.want[i], ch, c.clear))
		}
	}

	// Also verify image/gif.DecodeAll accepts the encoded stream for non-empty frames.
	if len(c.want) > 0 {
		var gf bytes.Buffer
		pal := make(color.Palette, 1<<c.lit)
		for i := range pal {
			pal[i] = color.RGBA{R: uint8(i), A: 0xff}
		}
		gw := newGIFWriter(&gf, image.Pt(len(c.want), 1), pal, 1)
		if err := gw.frame(image.Rect(0, 0, len(c.want), 1), c.lit, raw, 10, -1); err != nil {
			return homun.WithFailureID("record_gif:lzw_gif_write_err", err)
		}
		if err := gw.close(); err != nil {
			return homun.WithFailureID("record_gif:lzw_gif_close_err", err)
		}
		g, err := gif.DecodeAll(bytes.NewReader(gf.Bytes()))
		if err != nil {
			return homun.WithFailureID("record_gif:lzw_gif_decode_err", err)
		}
		if !bytes.Equal(g.Image[0].Pix[:len(c.want)], chosen) {
			return homun.WithFailureID("record_gif:lzw_gif_pix_mismatch",
				fmt.Errorf("image/gif decoded differs from chosen (lit=%d n=%d)", c.lit, len(c.want)))
		}
	}
	return nil
}

type failingByteWriter struct {
	limit int
	n     int
}

func (w *failingByteWriter) WriteByte(byte) error {
	if w.n >= w.limit {
		return errors.New("boom")
	}
	w.n++
	return nil
}

func TestLZWEncoderHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		c := t.Draw("case", homun.Custom(drawLZWCase))
		t.Sometimes("lzw_table_full_input", len(c.want) >= 4100)
		if err := checkLZWCase(t, c); err != nil {
			t.Fatal(err)
		}
	}, homun.WithChecks(120), homun.WithStrictCoverage(), homun.WithPropID("record_gif_lzw"))

	// Writer error propagation.
	var e lzwEncoder
	fw := &failingByteWriter{limit: 3}
	err := e.encode(fw, 2, frameCodes{want: bytes.Repeat([]byte{0, 1, 2, 3}, 100), clear: -1, chosen: make([]byte, 400)})
	if err == nil {
		t.Fatal("expected writer error propagation from lzwEncoder.encode")
	}
}

func FuzzLZWEncoderHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		c := t.Draw("case", homun.Custom(drawLZWCase))
		if err := checkLZWCase(t, c); err != nil {
			t.Fatal(err)
		}
	}, homun.WithPropID("record_gif_lzw"))
}

// TestLZWEncoder4095Boundary deterministically stresses clear-code resets at 4094/4095/4096
// for every literal width lit in 2..8.
func TestLZWEncoder4095Boundary(t *testing.T) {
	for lit := 2; lit <= 8; lit++ {
		maxSym := 1 << lit
		want := make([]byte, 0, 16000)
		// Construct an aperiodic sequence that crosses the 4095 LZW reset boundary
		// at least twice for every lit width 2..8.
		x := uint64(0x9e3779b97f4a7c15) ^ uint64(lit)
		for len(want) < 32000 {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			want = append(want, byte(x%uint64(maxSym)))
		}
		// Sweep around multiple lengths including exact dictionary-reset boundaries.
		resetLengths := []int{len(want), 4094, 4095, 4096, 8192}
		// Detect exact input length where hi hits lzwMaxCode on EOF.
		{
			var sim lzwEncoder
			var sink bytes.Buffer
			sim.w, sim.lit = &sink, uint(lit)
			sim.reset()
			code := uint32(want[0])
			resets := 0
			for i := 1; i < len(want); i++ {
				p := want[i]
				if c, ok := sim.find(code, p); ok {
					code = c
					continue
				}
				key := code<<8 | uint32(p)
				code = uint32(p)
				if sim.hi+1 == lzwMaxCode {
					for d := -3; d <= 3; d++ {
						if nl := i + d; nl >= 1 && nl <= len(want) {
							resetLengths = append(resetLengths, nl)
						}
					}
					resets++
					if resets >= 2 {
						break
					}
				}
				if sim.incHi() {
					sim.insert(key)
				}
			}
			if resets == 0 {
				t.Fatalf("lit=%d test input did not trigger any 4095 table reset", lit)
			}
		}
		for _, n := range resetLengths {
			if n > len(want) {
				continue
			}
			sub := want[:n]
			chosen := make([]byte, n)
			var e lzwEncoder
			var buf bytes.Buffer
			if err := e.encode(&buf, lit, frameCodes{want: sub, clear: -1, chosen: chosen}); err != nil {
				t.Fatalf("lit=%d n=%d encode: %v", lit, n, err)
			}
			rc := lzw.NewReader(bytes.NewReader(buf.Bytes()), lzw.LSB, lit)
			got, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				t.Fatalf("lit=%d n=%d decode: %v", lit, n, err)
			}
			if !bytes.Equal(got, chosen) || !bytes.Equal(chosen, sub) {
				t.Fatalf("lit=%d n=%d mismatch (got %d want %d)", lit, n, len(got), n)
			}
		}
	}
}

func finite3(v [3]float64) bool {
	return !math.IsNaN(v[0]) && !math.IsInf(v[0], 0) &&
		!math.IsNaN(v[1]) && !math.IsInf(v[1], 0) &&
		!math.IsNaN(v[2]) && !math.IsInf(v[2], 0)
}

func checkPaletteOklabScale(t *homun.T) error {
	// 1. Oklab roundtrip & metric invariants.
	r := t.Draw("r", gen.FloatRange(0.0, 255.0))
	g := t.Draw("g", gen.FloatRange(0.0, 255.0))
	b := t.Draw("b", gen.FloatRange(0.0, 255.0))
	lab := oklab(r, g, b)
	if !finite3(lab) {
		return homun.WithFailureID("record_gif:oklab_nonfinite", fmt.Errorf("oklab(%g,%g,%g)=%v", r, g, b, lab))
	}
	back := fromOklab(lab)
	if !finite3(back) {
		return homun.WithFailureID("record_gif:fromoklab_nonfinite", fmt.Errorf("fromOklab(%v)=%v", lab, back))
	}
	if math.Abs(back[0]-r) > 0.5 || math.Abs(back[1]-g) > 0.5 || math.Abs(back[2]-b) > 0.5 {
		return homun.WithFailureID("record_gif:oklab_roundtrip",
			fmt.Errorf("roundtrip (%g,%g,%g) -> %v -> %v", r, g, b, lab, back))
	}
	// Exact integer path matches table path.
	ri, gi, bi := t.Draw("ri", gen.Uint8()), t.Draw("gi", gen.Uint8()), t.Draw("bi", gen.Uint8())
	labI := oklab(float64(ri), float64(gi), float64(bi))
	if !finite3(labI) {
		return homun.WithFailureID("record_gif:oklab_int_nonfinite", fmt.Errorf("oklab(%d,%d,%d)=%v", ri, gi, bi, labI))
	}
	if d := labDist(labI, labI); d != 0 || math.IsNaN(d) {
		return homun.WithFailureID("record_gif:labdist_self", fmt.Errorf("labDist self = %g", d))
	}
	if math.Abs(labDist(lab, labI)-labDist(labI, lab)) > 1e-12 {
		return homun.WithFailureID("record_gif:labdist_asym", fmt.Errorf("labDist asymmetric"))
	}

	// 2. Palette invariants: single color, <= k colors, > k colors, determinism.
	palMode := t.Draw("pal_mode", gen.OneOf("empty", "single", "few", "many"))
	k := t.Draw("k", gen.IntRangeEdges(2, 256, 2, 3, 4, 16, 64, 255, 256))
	t.CoverOneOf("pal_mode", 10, palMode, "empty", "single", "few", "many")

	h1 := new(histogram)
	h2 := new(histogram)
	var pixels []color.RGBA
	switch palMode {
	case "single":
		c := color.RGBA{R: ri, G: gi, B: bi, A: 0xff}
		for range 8 {
			pixels = append(pixels, c)
		}
	case "few":
		n := t.Draw("few_n", gen.IntRange(1, min(k, 16)))
		for i := range n {
			pixels = append(pixels, color.RGBA{
				R: uint8(ri + uint8(i*17)),
				G: uint8(gi + uint8(i*31)),
				B: uint8(bi + uint8(i*47)),
				A: 0xff,
			})
		}
	case "many":
		n := max(k+t.Draw("extra", gen.IntRange(1, 60)), 10)
		n = min(n, 320)
		for i := range n {
			pixels = append(pixels, color.RGBA{
				R: uint8((int(ri) + i*29) & 0xff),
				G: uint8((int(gi) + i*61) & 0xff),
				B: uint8((int(bi) + i*97) & 0xff),
				A: 0xff,
			})
		}
	}
	if len(pixels) > 0 {
		img1 := image.NewRGBA(image.Rect(0, 0, len(pixels), 1))
		img2 := image.NewRGBA(image.Rect(0, 0, len(pixels), 1))
		for i, c := range pixels {
			img1.SetRGBA(i, 0, c)
			img2.SetRGBA(len(pixels)-1-i, 0, c)
		}
		h1.add(img1, img1.Rect)
		h2.add(img2, img2.Rect)
	}
	p1 := h1.palette(k)
	p2 := h2.palette(k)
	if len(p1) == 0 || len(p1) > k {
		return homun.WithFailureID("record_gif:palette_len", fmt.Errorf("mode=%s k=%d len=%d", palMode, k, len(p1)))
	}
	if len(p1) != len(p2) {
		return homun.WithFailureID("record_gif:palette_nondet", fmt.Errorf("len %d != %d", len(p1), len(p2)))
	}
	seen := make(map[color.Color]bool, len(p1))
	for i := range p1 {
		if p1[i] != p2[i] {
			return homun.WithFailureID("record_gif:palette_nondet", fmt.Errorf("idx %d: %v != %v", i, p1[i], p2[i]))
		}
		if seen[p1[i]] {
			return homun.WithFailureID("record_gif:palette_dup", fmt.Errorf("duplicate color %v", p1[i]))
		}
		seen[p1[i]] = true
		_, _, _, a := p1[i].RGBA()
		if a != 0xffff {
			return homun.WithFailureID("record_gif:palette_alpha", fmt.Errorf("non-opaque color %v", p1[i]))
		}
	}

	// Verify mapper & newNearness invariants.
	dither := t.Draw("dither", gen.FloatRange(0.0, 1.0))
	m := newMapper(p1, dither)
	idx := m.index(ri, gi, bi, t.Draw("mx", gen.IntRange(0, 31)), t.Draw("my", gen.IntRange(0, 31)))
	if int(idx) >= len(p1) {
		return homun.WithFailureID("record_gif:mapper_oob", fmt.Errorf("idx %d >= len %d", idx, len(p1)))
	}
	lossyN := t.Draw("lossy_n", gen.IntRangeEdges(0, 200, 0, 1, 20, 200))
	if lossyN > 0 {
		nr := newNearness(p1, lossyN)
		limit := float64(lossyN)/1000.0 + 1e-12
		for bi := range p1 {
			if !nr.ok[bi][bi] {
				return homun.WithFailureID("record_gif:nearness_self", fmt.Errorf("ok[%d][%d] false", bi, bi))
			}
			if len(nr.near[bi]) > maxNear {
				return homun.WithFailureID("record_gif:nearness_cap", fmt.Errorf("len(near[%d])=%d > %d", bi, len(nr.near[bi]), maxNear))
			}
			prevD := -1.0
			for _, q := range nr.near[bi] {
				if int(q) == bi || int(q) >= len(p1) {
					return homun.WithFailureID("record_gif:nearness_idx", fmt.Errorf("invalid near[%d] entry %d", bi, q))
				}
				d := labDist(oklabOf(p1[q]), oklabOf(p1[bi]))
				if d > limit || d+1e-12 < prevD {
					return homun.WithFailureID("record_gif:nearness_dist_order",
						fmt.Errorf("near[%d] q=%d d=%g prevD=%g limit=%g", bi, q, d, prevD, limit))
				}
				prevD = d
			}
		}
	}

	// 3. Scaler invariants: 1x1, non-square, odd sizes, weights finite & sum to 1, solid color preserved.
	sw := t.Draw("sw", gen.IntRangeEdges(1, 37, 1, 2, 3, 7, 16, 37))
	sh := t.Draw("sh", gen.IntRangeEdges(1, 37, 1, 2, 3, 7, 16, 37))
	dw := t.Draw("dw", gen.IntRangeEdges(0, sw+2, 0, 1, max(sw-1, 0), sw))
	sc := newScaler(sw, sh, dw)
	t.CoverBool("scaler_active", 10, 10, sc != nil)
	if dw <= 0 || dw >= sw {
		if sc != nil {
			return homun.WithFailureID("record_gif:scaler_expected_nil", fmt.Errorf("sw=%d sh=%d dw=%d", sw, sh, dw))
		}
		return nil
	}
	if sc == nil || sc.dw != dw || sc.dh < 1 {
		return homun.WithFailureID("record_gif:scaler_dims", fmt.Errorf("sw=%d sh=%d dw=%d sc=%v", sw, sh, dw, sc))
	}
	for axis, tapList := range [][]taps{sc.xs, sc.ys} {
		for i, tp := range tapList {
			var sum float64
			for _, wt := range tp.w {
				if math.IsNaN(float64(wt)) || math.IsInf(float64(wt), 0) || wt < 0 {
					return homun.WithFailureID("record_gif:scaler_weight",
						fmt.Errorf("axis=%d i=%d bad weight %g (sw=%d sh=%d dw=%d)", axis, i, wt, sw, sh, dw))
				}
				sum += float64(wt)
			}
			if math.Abs(sum-1.0) > 1e-4 {
				return homun.WithFailureID("record_gif:scaler_weight_sum",
					fmt.Errorf("axis=%d i=%d sum=%g (sw=%d sh=%d dw=%d)", axis, i, sum, sw, sh, dw))
			}
		}
	}
	solid := image.NewRGBA(image.Rect(0, 0, sw, sh))
	scCol := color.RGBA{R: ri, G: gi, B: bi, A: 0xff}
	for y := range sh {
		for x := range sw {
			solid.SetRGBA(x, y, scCol)
		}
	}
	out := sc.scale(solid)
	if out.Rect.Dx() != sc.dw || out.Rect.Dy() != sc.dh {
		return homun.WithFailureID("record_gif:scaler_out_rect", fmt.Errorf("got %v want %dx%d", out.Rect, sc.dw, sc.dh))
	}
	for y := range sc.dh {
		for x := range sc.dw {
			got := out.RGBAAt(x, y)
			if got != scCol {
				return homun.WithFailureID("record_gif:scaler_solid_drift",
					fmt.Errorf("sw=%d sh=%d dw=%d at (%d,%d): got %v want %v", sw, sh, dw, x, y, got, scCol))
			}
		}
	}
	return nil
}

func TestPaletteOklabScaleHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		if err := checkPaletteOklabScale(t); err != nil {
			t.Fatal(err)
		}
	}, homun.WithChecks(300), homun.WithStrictCoverage(), homun.WithPropID("record_gif_pal_oklab_scale"))
}

func FuzzPaletteOklabScaleHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		if err := checkPaletteOklabScale(t); err != nil {
			t.Fatal(err)
		}
	}, homun.WithPropID("record_gif_pal_oklab_scale"))
}

// TestGIFSinkPipelineHomun exercises the full gifSink pipeline (pacer, scaler,
// changed, histogram, spool, encode) comparing Optimize(0) vs Optimize(1).
func TestGIFSinkPipelineHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		w := t.Draw("w", gen.IntRangeEdges(1, 21, 1, 2, 3, 7, 13, 21))
		h := t.Draw("h", gen.IntRangeEdges(1, 21, 1, 2, 3, 7, 13, 21))
		drawnFPS := t.Draw("drawn_fps", gen.IntRangeEdges(1, 60, 1, 10, 15, 30, 50, 60))
		outFPS := t.Draw("out_fps", gen.IntRangeEdges(0, 60, 0, 1, 10, 20, 50, 60))
		scaleW := t.Draw("scale_w", gen.IntRangeEdges(0, w, 0, 1, w/2, w))
		colors := t.Draw("colors", gen.IntRangeEdges(2, 256, 2, 3, 16, 255, 256))
		dither := 0.0
		if t.Draw("use_dither", gen.Bool()) {
			dither = t.Draw("dither", gen.FloatRange(0.0, 1.0))
		}
		nFrames := t.Draw("n_frames", gen.IntRange(1, 8))
		t.CoverBool("scaled", 10, 10, scaleW > 0 && scaleW < w)
		t.CoverBool("odd_dims", 10, 10, w%2 == 1 && h%2 == 1)

		imgs := make([]*image.RGBA, nFrames)
		cur := image.NewRGBA(image.Rect(0, 0, w, h))
		r0, g0, b0 := t.Draw("r0", gen.Uint8()), t.Draw("g0", gen.Uint8()), t.Draw("b0", gen.Uint8())
		for i := 0; i < len(cur.Pix); i += 4 {
			cur.Pix[i], cur.Pix[i+1], cur.Pix[i+2], cur.Pix[i+3] = r0, g0, b0, 0xff
		}
		for k := range nFrames {
			if k > 0 && t.Draw("change", gen.Bool()) {
				x0 := t.Draw("x0", gen.Index(w))
				y0 := t.Draw("y0", gen.Index(h))
				x1 := t.Draw("x1", gen.IntRange(x0+1, w))
				y1 := t.Draw("y1", gen.IntRange(y0+1, h))
				c := color.RGBA{
					R: t.Draw("cr", gen.Uint8()),
					G: t.Draw("cg", gen.Uint8()),
					B: t.Draw("cb", gen.Uint8()),
					A: 0xff,
				}
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						cur.SetRGBA(x, y, c)
					}
				}
			}
			cp := image.NewRGBA(cur.Rect)
			copy(cp.Pix, cur.Pix)
			imgs[k] = cp
		}

		run := func(opt int) (gifDecoded, []byte, error) {
			o := resolve([]Option{FPS(outFPS), Width(scaleW), Colors(colors), Dither(dither), Optimize(opt)})
			s, err := newGIFSink(w, h, o, drawnFPS)
			if err != nil {
				return gifDecoded{}, nil, err
			}
			defer s.close()
			for _, img := range imgs {
				if err := s.add(img); err != nil {
					return gifDecoded{}, nil, err
				}
			}
			var buf bytes.Buffer
			if _, err := s.encode(&buf, o); err != nil {
				return gifDecoded{}, nil, err
			}
			dec, err := decodeAndCompositeGIF(buf.Bytes())
			return dec, buf.Bytes(), err
		}
		d0, b0Out, err := run(0)
		if err != nil {
			t.Fatal(homun.WithFailureID("record_gif:sink_opt0_err", err))
		}
		d1, b1Out, err := run(1)
		if err != nil {
			t.Fatal(homun.WithFailureID("record_gif:sink_opt1_err", err))
		}
		if len(b1Out) > len(b0Out) {
			t.Fatal(homun.WithFailureID("record_gif:sink_opt1_larger",
				fmt.Errorf("opt1=%d > opt0=%d", len(b1Out), len(b0Out))))
		}
		if !gifDecodedEqual(d0, d1) {
			t.Fatal(homun.WithFailureID("record_gif:sink_diff",
				fmt.Errorf("sink opt0 vs opt1 mismatch: w=%d h=%d scaleW=%d colors=%d delay=(%d vs %d)",
					w, h, scaleW, colors, d0.totalDelay, d1.totalDelay)))
		}
	}, homun.WithChecks(80), homun.WithStrictCoverage(), homun.WithPropID("record_gif_sink_pipeline"))
}

// TestHistogramBinsAndEdgeCases exercises histogram binning past maxExact and
// direct edge inputs on oklab/scale/palette.
func TestHistogramBinsAndEdgeCases(t *testing.T) {
	// Cross maxExact (131072) to verify bins path produces valid deterministic palette.
	const w, h = 512, 260 // 133,120 distinct colors > maxExact (131,072)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			n := y*w + x
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(n & 0xff),
				G: uint8((n >> 8) & 0xff),
				B: uint8((n >> 16) & 0xff),
				A: 0xff,
			})
		}
	}
	hist := new(histogram)
	hist.add(img, img.Rect)
	if hist.bins == nil || hist.exact != nil {
		t.Fatalf("expected histogram to switch to bins past maxExact")
	}
	pal := hist.palette(256)
	if len(pal) == 0 || len(pal) > 256 {
		t.Fatalf("unexpected palette len %d from binned histogram", len(pal))
	}

	// Single-color palette and scaler edge cases (sh==0, dw==0, dw>=sw).
	if sc := newScaler(10, 0, 5); sc != nil {
		for _, tp := range sc.ys {
			for _, wt := range tp.w {
				if math.IsNaN(float64(wt)) || math.IsInf(float64(wt), 0) {
					t.Fatalf("non-finite weight for sh=0: %g", wt)
				}
			}
		}
	}
	if sc := newScaler(0, 10, 5); sc != nil {
		t.Fatalf("expected nil scaler for sw=0")
	}
	// Skewed histogram hitting anchorShare and Lloyd refine with fixed anchors.
	skew := new(histogram)
	simg := image.NewRGBA(image.Rect(0, 0, 64, 16)) // 1024 pixels
	anchor := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	for y := range 16 {
		for x := range 64 {
			if y < 8 {
				simg.SetRGBA(x, y, anchor)
			} else {
				simg.SetRGBA(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 16), B: uint8((x + y) * 3), A: 0xff})
			}
		}
	}
	skew.add(simg, simg.Rect)
	sp := skew.palette(8)
	if len(sp) == 0 || len(sp) > 8 {
		t.Fatalf("unexpected skewed palette len %d", len(sp))
	}
	if sp[sp.Index(anchor)] != color.Color(anchor) {
		t.Fatalf("expected dominant anchor color %v to be preserved exactly, got %v", anchor, sp[sp.Index(anchor)])
	}
	// Verify extreme finite/Inf inputs to oklab and finite inputs to fromOklab produce no NaN/Inf.
	for _, v := range []float64{-1e9, -1, 0, 127.5, 255, 256, 1e9, math.Inf(-1), math.Inf(1)} {
		if !finite3(oklab(v, v, v)) {
			t.Fatalf("oklab(%g) produced non-finite value", v)
		}
	}
	for _, v := range []float64{-1e9, -1, 0, 0.5, 1, 1e9} {
		if !finite3(fromOklab([3]float64{v, v, v})) {
			t.Fatalf("fromOklab(%g) produced non-finite value", v)
		}
	}
}

func checkGIFDelayAndLoopOverflow(t *homun.T) {
	d0 := t.Draw("d0", gen.IntRangeEdges(1, 65535, 1, 32767, 32768, 40000, 65535))
	d1 := t.Draw("d1", gen.IntRangeEdges(1, 65535, 1, 32767, 32768, 40000, 65535))
	loop := t.Draw("loop", gen.IntRangeEdges(0, 100000, 0, 1, 2, 65535, 65536, 65537, 100000))
	pal := color.Palette{color.RGBA{R: 0xff, A: 0xff}, color.RGBA{B: 0xff, A: 0xff}}
	c := gifAnimCase{
		w:    2,
		h:    2,
		pal:  pal,
		loop: loop,
		frames: []gifAnimFrame{
			{rect: image.Rect(0, 0, 2, 2), pix: []uint8{255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0}, centis: d0},
			{rect: image.Rect(0, 0, 2, 2), pix: []uint8{255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0}, centis: d1},
		},
	}
	b0, r0, err := encodeGIFCase(c.Clone(), 0, 0)
	if err != nil {
		t.Fatal(homun.WithFailureID("record_gif:overflow_opt0_err", err))
	}
	b1, r1, err := encodeGIFCase(c.Clone(), 1, 0)
	if err != nil {
		t.Fatal(homun.WithFailureID("record_gif:overflow_opt1_err", err))
	}
	dec0, err := decodeAndCompositeGIF(b0)
	if err != nil {
		t.Fatal(homun.WithFailureID("record_gif:overflow_dec0_err", err))
	}
	dec1, err := decodeAndCompositeGIF(b1)
	if err != nil {
		t.Fatal(homun.WithFailureID("record_gif:overflow_dec1_err", err))
	}
	if r0.duration != r1.duration || dec0.totalDelay != d0+d1 || dec1.totalDelay != d0+d1 || !gifDecodedEqual(dec0, dec1) {
		t.Fatal(homun.WithFailureID("record_gif:delay_overflow",
			fmt.Errorf("d0=%d d1=%d want=%d dec0=%d dec1=%d", d0, d1, d0+d1, dec0.totalDelay, dec1.totalDelay)))
	}
	wantLoop := -1
	if loop != 1 {
		wantLoop = min(max(loop-1, 0), 0xffff)
	}
	if dec0.loopCount != wantLoop || dec1.loopCount != wantLoop {
		t.Fatal(homun.WithFailureID("record_gif:loop_wrap_infinite",
			fmt.Errorf("loop=%d got loopCount=(%d,%d) want=%d", loop, dec0.loopCount, dec1.loopCount, wantLoop)))
	}
}

// TestGIFDelayAndLoopOverflowHomun mines delay coalescing > 0xffff (opt0 vs opt1)
// and NETSCAPE2.0 loop count > 65536 wraparound.
func TestGIFDelayAndLoopOverflowHomun(t *testing.T) {
	homun.Check(t, checkGIFDelayAndLoopOverflow, homun.WithChecks(200), homun.WithPropID("record_gif_delay_loop_overflow"))
}

// TestGIFDelayOverflowReplay pins the shrunk counterexample for coalesced delay > 0xffff.
func TestGIFDelayOverflowReplay(t *testing.T) {
	homun.Replay(t, "v1:609e37f3:3:a7f0cddd5e307e0c:00feff0300", checkGIFDelayAndLoopOverflow,
		homun.WithPropID("record_gif_delay_loop_overflow"))
}

// TestGIFLoopOverflowReplay pins the shrunk counterexample for NETSCAPE2.0 loop > 65536 wraparound.
func TestGIFLoopOverflowReplay(t *testing.T) {
	homun.Replay(t, "v1:609e37f3:3:a7f0cddd5e307e0c:0000818004", checkGIFDelayAndLoopOverflow,
		homun.WithPropID("record_gif_delay_loop_overflow"))
}

// TestPacerInvariantsHomun verifies pacer pacing, centisecond monotonicity, and exact total duration.
func TestPacerInvariantsHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		drawn := t.Draw("drawn", gen.IntRangeEdges(1, 240, 1, 15, 30, 50, 60, 120))
		out := t.Draw("out", gen.IntRangeEdges(0, 240, 0, 1, 10, 15, 30, 50, 60))
		secs := t.Draw("secs", gen.IntRange(1, 5))
		p := newPacer(drawn, out)
		kept := 0
		total := 0
		for range drawn * secs {
			if p.next() {
				k := p.k - 1
				d := p.centis(k+1) - p.centis(k)
				if d < 0 {
					t.Fatal(homun.WithFailureID("record_gif:pacer_negative_delay", fmt.Errorf("delay=%d", d)))
				}
				if p.out <= 50 && d < 2 {
					t.Fatal(homun.WithFailureID("record_gif:pacer_too_short", fmt.Errorf("out=%d delay=%d", p.out, d)))
				}
				total += d
				kept++
			}
		}
		if kept != p.out*secs {
			t.Fatal(homun.WithFailureID("record_gif:pacer_count", fmt.Errorf("kept=%d want=%d", kept, p.out*secs)))
		}
		if total != 100*secs {
			t.Fatal(homun.WithFailureID("record_gif:pacer_duration", fmt.Errorf("total=%d want=%d", total, 100*secs)))
		}
	}, homun.WithChecks(200), homun.WithPropID("record_gif_pacer"))
}
