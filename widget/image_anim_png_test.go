package widget

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/ironpark/ggui/widget/internal/imgcache"
)

// apngFrame is a frame of an animated PNG a test makes.
type apngFrame struct {
	img      image.Image // its pixels, of one kind in all the frames of a file
	at       image.Point // where in the picture they go
	num, den uint16      // how long it is shown, as a fraction of a second
	dispose  byte        // 0 it stays, 1 it is cleared, 2 what was there is put back
	blend    byte        // 0 it replaces what is there, 1 it is drawn over it
}

// encodeAPNG is an animated PNG of the frames, shown through plays times,
// 0 for ever. The picture is of the size of still, which a reader that
// knows no animation sees and which is no frame, or without one of the
// size of the first frame, which is then that picture too.
func encodeAPNG(t testing.TB, plays uint32, still image.Image, frames ...apngFrame) []byte {
	t.Helper()
	// chunks are the chunks of img as a PNG: its header, what goes before
	// its pixels, and its pixels.
	chunks := func(img image.Image) (header, before []byte, data [][]byte) {
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		for p := b.Bytes()[8:]; len(p) >= 12; {
			n := int(binary.BigEndian.Uint32(p))
			switch kind, body := string(p[4:8]), p[8:8+n]; kind {
			case "IHDR":
				header = body
			case "IDAT":
				data = append(data, body)
			case "IEND":
			default:
				before = append(before, p[:12+n]...)
			}
			p = p[12+n:]
		}
		return header, before, data
	}
	out := []byte(pngSignature)
	chunk := func(kind string, body []byte) {
		out = binary.BigEndian.AppendUint32(out, uint32(len(body)))
		out = append(append(out, kind...), body...)
		out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[len(out)-len(body)-4:]))
	}
	whole := still
	if whole == nil {
		whole = frames[0].img
	}
	header, before, pixels := chunks(whole)
	chunk("IHDR", header)
	out = append(out, before...)
	chunk("acTL", binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, uint32(len(frames))), plays))
	if still != nil {
		for _, d := range pixels {
			chunk("IDAT", d)
		}
	}
	seq := uint32(0)
	for i, fr := range frames {
		size := fr.img.Bounds().Size()
		c := binary.BigEndian.AppendUint32(nil, seq)
		seq++
		for _, v := range []int{size.X, size.Y, fr.at.X, fr.at.Y} {
			c = binary.BigEndian.AppendUint32(c, uint32(v))
		}
		c = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(c, fr.num), fr.den)
		chunk("fcTL", append(c, fr.dispose, fr.blend))
		h, _, data := chunks(fr.img)
		if !bytes.Equal(h[8:], header[8:]) {
			t.Fatalf("frame %d is stored as % x, the picture as % x: the encoder stores an image with no clear pixel without alpha", i, h[8:], header[8:])
		}
		for _, d := range data {
			if i == 0 && still == nil {
				chunk("IDAT", d)
				continue
			}
			chunk("fdAT", append(binary.BigEndian.AppendUint32(nil, seq), d...))
			seq++
		}
	}
	chunk("IEND", nil)
	return out
}

// solidNRGBA is a wxh image of the color c.
func solidNRGBA(w, h int, c color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return m
}

// nearly reports whether got is want, give or take one in each channel:
// how a color drawn over another is rounded is the drawing's own matter.
func nearly(got, want color.RGBA) bool {
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
	return near(got.R, want.R) && near(got.G, want.G) && near(got.B, want.B) && near(got.A, want.A)
}

func TestDecodeFramesComposesAnAnimatedPNG(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	halfGreen, halfBlue := color.NRGBA{G: 255, A: 128}, color.NRGBA{B: 255, A: 128}
	// A 4x2 picture: red all over; then half-clear green drawn over the
	// left half, put back as it was; then half-clear blue in place of the
	// right half, cleared after; then one clear pixel drawn over, which
	// changes nothing.
	// One pixel of it is clear, or the encoder would store it without alpha.
	first := solidNRGBA(4, 2, red)
	first.SetNRGBA(1, 0, color.NRGBA{})
	data := encodeAPNG(t, 0, nil,
		apngFrame{img: first, num: 1, den: 2},
		apngFrame{img: solidNRGBA(2, 2, halfGreen), num: 5, dispose: 2, blend: 1},
		apngFrame{img: solidNRGBA(2, 2, halfBlue), at: image.Pt(2, 0), num: 0, den: 100, dispose: 1},
		apngFrame{img: solidNRGBA(1, 1, color.NRGBA{}), at: image.Pt(3, 1), num: 3, den: 100, blend: 1},
	)
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 4, 2) {
		t.Fatalf("bounds %v, want 4x2", img.Bounds())
	}
	if _, ok := img.(imgcache.Keeper); !ok {
		t.Fatalf("%T has nothing for the cache to keep, so it would not play", img)
	}
	opaqueRed := color.RGBA{R: 255, A: 255}
	frames, delays, _ := played(t, img, 8)
	want := [][2]color.RGBA{ // the left and the right half of each frame
		{opaqueRed, opaqueRed},
		{{R: 127, G: 128, A: 255}, opaqueRed}, // green over red
		{opaqueRed, {B: 128, A: 128}},         // blue alone, as textures have it
		{opaqueRed, {}},
	}
	wantDelays := []time.Duration{500 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond, 30 * time.Millisecond}
	if len(frames) != 8 {
		t.Fatalf("%d frames played, want 8: it plays for ever", len(frames))
	}
	for i, f := range frames {
		w := want[i%4]
		if l, r := f.RGBAAt(0, 1), f.RGBAAt(3, 1); !nearly(l, w[0]) || !nearly(r, w[1]) {
			t.Errorf("frame %d is %v on its left and %v on its right, want %v and %v", i, l, r, w[0], w[1])
		}
		if delays[i] != wantDelays[i%4] {
			t.Errorf("frame %d is shown for %v, want %v", i, delays[i], wantDelays[i%4])
		}
	}
}

func TestDecodeFramesComposesAPalettedPNG(t *testing.T) {
	t.Parallel()
	// As a GIF's, with the one thing a GIF cannot do: a clear pixel that
	// takes the place of what is under it.
	frame := func(w, h int, index uint8) *image.Paletted {
		return gifFrame(image.Rect(0, 0, w, h), index)
	}
	data := encodeAPNG(t, 0, nil,
		apngFrame{img: frame(4, 2, 1), num: 1, den: 10},
		apngFrame{img: frame(2, 2, 0), num: 1, den: 10, blend: 1},                     // clear over the left: nothing
		apngFrame{img: frame(2, 2, 0), at: image.Pt(2, 0), num: 1, den: 10},           // clear in place of the right
		apngFrame{img: frame(1, 1, 2), at: image.Pt(3, 1), num: 1, den: 10, blend: 1}, // green over a corner of it
	)
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	frames, _, _ := played(t, img, 4)
	want := [][3]color.RGBA{ // the left, the top right and the bottom right of each frame
		{gifRed, gifRed, gifRed},
		{gifRed, gifRed, gifRed},
		{gifRed, gifClear, gifClear},
		{gifRed, gifClear, gifGreen},
	}
	if len(frames) != len(want) {
		t.Fatalf("%d frames played, want %d", len(frames), len(want))
	}
	for i, f := range frames {
		if got := [3]color.RGBA{f.RGBAAt(0, 1), f.RGBAAt(3, 0), f.RGBAAt(3, 1)}; got != want[i] {
			t.Errorf("frame %d is %v, want %v", i, got, want[i])
		}
	}
}

func TestDecodeFramesLeavesOutThePictureThatIsNoFrame(t *testing.T) {
	t.Parallel()
	// The picture a reader that knows no animation sees is blue, and no
	// frame was announced before it: the animation is red, then green.
	red, green, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{G: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	data := encodeAPNG(t, 3, solidNRGBA(4, 2, blue),
		apngFrame{img: solidNRGBA(4, 2, red), num: 1, den: 10},
		apngFrame{img: solidNRGBA(4, 2, green), num: 1, den: 10},
	)
	still, err := decodeImage(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := color.RGBAModel.Convert(still.At(0, 0)); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("as a still image it is %v, want blue", got)
	}
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := color.RGBAModel.Convert(img.At(0, 0)); got != gifRed {
		t.Errorf("as an image it is %v, want its first frame's red", got)
	}
	// Three times through, and the last frame of the third stays.
	frames, _, last := played(t, img, 10)
	if len(frames) != 6 || last != 5 {
		t.Fatalf("%d frames played, the last said to be %d, want 6 and 5", len(frames), last)
	}
	for i, f := range frames {
		if got, want := f.RGBAAt(0, 0), []color.RGBA{gifRed, gifGreen}[i%2]; got != want {
			t.Errorf("frame %d is %v, want %v", i, got, want)
		}
	}
}

func TestDecodeFramesPlaysAsMuchOfABrokenPNGAsIsWhole(t *testing.T) {
	t.Parallel()
	c := color.NRGBA{R: 255, A: 255}
	frame := apngFrame{img: solidNRGBA(4, 2, c), num: 1, den: 10}
	good := encodeAPNG(t, 0, nil, frame, frame, frame, frame)

	// The third frame's pixels do not decode: the two before it play.
	f := parsePNG(good)
	if f == nil || len(f.frames) != 4 {
		t.Fatalf("parsed %+v, want four frames", f)
	}
	bad := bytes.Clone(good)
	f = parsePNG(bad)
	clear(f.frames[2].data[0])
	img, err := DecodeFrames(bad)
	if err != nil {
		t.Fatal(err)
	}
	if frames, _, _ := played(t, img, 7); len(frames) != 7 {
		t.Fatalf("%d frames played, want the two whole ones for ever", len(frames))
	}
	if d := newFrameDecoder(img.(*Animation).file); func() bool { d.next(); d.next(); d.next(); return d.n != 2 }() {
		t.Fatalf("it plays %d frames, want the 2 before the broken one", d.n)
	}

	// A frame that reaches past the picture ends the file where it is.
	past := encodeAPNG(t, 0, nil, frame, frame, apngFrame{img: solidNRGBA(4, 2, c), at: image.Pt(1, 0), num: 1}, frame)
	if f := parsePNG(past); f == nil || len(f.frames) != 2 {
		t.Fatalf("parsed %+v, want the two frames before the one past the picture", f)
	}

	// Cut short in the fourth frame, the three before it are whole.
	if f := parsePNG(good[:len(good)-20]); f == nil || len(f.frames) != 3 {
		t.Fatalf("parsed %+v, want the three frames before the cut", f)
	}
}

func TestParsePNG(t *testing.T) {
	t.Parallel()
	c := color.NRGBA{R: 255, A: 255}
	frame := apngFrame{img: solidNRGBA(4, 2, c), num: 1, den: 10}
	var still bytes.Buffer
	if err := png.Encode(&still, solidNRGBA(4, 2, c)); err != nil {
		t.Fatal(err)
	}
	two := encodeAPNG(t, 0, nil, frame, frame)
	// The animation announced after the pixels have begun is none.
	late := bytes.Clone(two)
	i, j := bytes.Index(late, []byte("acTL"))-4, bytes.Index(late, []byte("fcTL"))-4
	k := bytes.Index(late, []byte("fdAT")) - 4 - 38 // before the second frame's fcTL
	moved := append(append(append(append([]byte{}, late[:i]...), late[j:k]...), late[i:j]...), late[k:]...)
	for _, tc := range []struct {
		name   string
		data   []byte
		frames int
	}{
		{"nothing", nil, 0},
		{"a GIF", solidGIF(t, 2, 2, 0, 10, 10), 0},
		{"a still PNG", still.Bytes(), 0},
		{"one frame", encodeAPNG(t, 0, nil, frame), 0},
		{"one frame beside the still picture", encodeAPNG(t, 0, solidNRGBA(4, 2, c), frame), 0},
		{"two frames", two, 2},
		{"two frames beside the still picture", encodeAPNG(t, 0, solidNRGBA(4, 2, c), frame, frame), 2},
		{"announced too late", moved, 0},
		{"cut in its header", two[:20], 0},
	} {
		got := 0
		if f := parsePNG(tc.data); f != nil {
			got = len(f.frames)
		}
		if got != tc.frames {
			t.Errorf("%s: %d frames, want %d", tc.name, got, tc.frames)
		}
	}
	// A first frame smaller than the picture cannot be the picture.
	small := encodeAPNG(t, 0, solidNRGBA(4, 2, c), apngFrame{img: solidNRGBA(2, 2, c), num: 1}, frame, frame)
	if f := parsePNG(small); f == nil || len(f.frames) != 3 || f.frames[0].at != image.Rect(0, 0, 2, 2) {
		t.Errorf("a small first frame after the still picture: parsed %+v, want its three frames", f)
	}
}

func TestDecodeFramesLeavesAHugePNGStill(t *testing.T) {
	t.Parallel()
	frame := apngFrame{img: image.NewGray(image.Rect(0, 0, 2, 2)), num: 1, den: 10}
	// A picture of 8000x8000 of which the frames draw four pixels.
	data := encodeAPNG(t, 0, image.NewGray(image.Rect(0, 0, 8000, 8000)), frame, frame)
	if f := parsePNG(data); f == nil || f.size != image.Pt(8000, 8000) || len(f.frames) != 2 {
		t.Fatalf("parsed %+v, want two frames in a picture of 8000x8000", f)
	}
	if a := newAnimation(parseAnimation(data)); a != nil {
		t.Fatal("it came back animated")
	}
}

func TestAsyncImagePlaysAnAnimatedPNG(t *testing.T) {
	c := color.NRGBA{R: 255, A: 255}
	frame := apngFrame{img: solidNRGBA(40, 20, c), num: 1, den: 10}
	// Twice through its three frames, and the last stays.
	p, _, s, fr := playing(t, encodeAPNG(t, 2, nil, frame, frame, frame), nil)
	steps := 0
	for ; !fr.Wake.IsZero() && steps < 20; steps++ {
		settle(t, s)
		if got := fr.Wake.Sub(fr.At); got != 100*time.Millisecond {
			t.Fatalf("the next frame is asked for in %v, want the file's tenth of a second", got)
		}
		fr = p.Step(fr.Wake.Sub(fr.At))
	}
	if steps != 5 || s.frames() != 6 {
		t.Fatalf("%d frames after the first showed %d in all, want 5 and 6", steps, s.frames())
	}
}
