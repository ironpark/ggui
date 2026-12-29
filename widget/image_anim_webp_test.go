package widget

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget/internal/imgcache"
	"github.com/kolesa-team/go-webp/v2/encoder"
	"github.com/kolesa-team/go-webp/v2/webp"
)

type webpTestFrame struct {
	img       image.Image
	at        image.Point // must be even per WebP ANMF spec
	delayMs   int
	noBlend   bool
	disposeBg bool
	lossy     bool
}

func appendLE24(dst []byte, v int) []byte {
	return append(dst, byte(v), byte(v>>8), byte(v>>16))
}

func appendRIFFChunk(dst []byte, fourCC string, payload []byte) []byte {
	dst = append(dst, fourCC...)
	dst = binary.LittleEndian.AppendUint32(dst, uint32(len(payload)))
	dst = append(dst, payload...)
	if len(payload)&1 != 0 {
		dst = append(dst, 0)
	}
	return dst
}

// encodeWebPSubchunks encodes img as a single WebP frame and returns the raw
// [ALPH] + VP8/VP8L sub-chunks inside its RIFF container.
func encodeWebPSubchunks(t testing.TB, img image.Image, lossy bool) []byte {
	t.Helper()
	var opts *encoder.Options
	var err error
	if lossy {
		opts, err = encoder.NewLossyEncoderOptions(encoder.PresetDefault, 90)
	} else {
		opts, err = encoder.NewLosslessEncoderOptions(encoder.PresetDefault, 0)
	}
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, opts); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if len(raw) < 12 || string(raw[:4]) != "RIFF" || string(raw[8:12]) != "WEBP" {
		t.Fatalf("unexpected encoded webp header: %x", raw[:min(len(raw), 12)])
	}
	var out []byte
	for pos := 12; pos+8 <= len(raw); {
		tag := string(raw[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		end := pos + 8 + size
		padded := pos + 8 + ((size + 1) &^ 1)
		if end > len(raw) {
			break
		}
		switch tag {
		case "ALPH", "VP8 ", "VP8L":
			out = append(out, raw[pos:min(padded, len(raw))]...)
		}
		pos = padded
	}
	if len(out) == 0 {
		t.Fatal("no VP8/VP8L chunk found in encoded webp")
	}
	return out
}

func encodeWebPAnim(t testing.TB, canvasW, canvasH, loopCount int, frames ...webpTestFrame) []byte {
	t.Helper()
	var body []byte
	body = append(body, "WEBP"...)

	vp8x := make([]byte, 0, 10)
	vp8x = append(vp8x, 0x02|0x10, 0, 0, 0) // animation + alpha flags
	vp8x = appendLE24(vp8x, canvasW-1)
	vp8x = appendLE24(vp8x, canvasH-1)
	body = appendRIFFChunk(body, "VP8X", vp8x)

	anim := make([]byte, 6)
	binary.LittleEndian.PutUint16(anim[4:6], uint16(loopCount))
	body = appendRIFFChunk(body, "ANIM", anim)

	for _, fr := range frames {
		sz := fr.img.Bounds().Size()
		var p []byte
		p = appendLE24(p, fr.at.X/2)
		p = appendLE24(p, fr.at.Y/2)
		p = appendLE24(p, sz.X-1)
		p = appendLE24(p, sz.Y-1)
		p = appendLE24(p, fr.delayMs)
		var flags byte
		if fr.disposeBg {
			flags |= 0x01
		}
		if fr.noBlend {
			flags |= 0x02
		}
		p = append(p, flags)
		p = append(p, encodeWebPSubchunks(t, fr.img, fr.lossy)...)
		body = appendRIFFChunk(body, "ANMF", p)
	}

	out := make([]byte, 0, 8+len(body))
	out = append(out, "RIFF"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(body)))
	out = append(out, body...)
	return out
}

func encodeStillWebP(t testing.TB, img image.Image) []byte {
	t.Helper()
	opts, err := encoder.NewLosslessEncoderOptions(encoder.PresetDefault, 0)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, opts); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDecodeFramesComposesAnAnimatedWebP(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	halfGreen := color.NRGBA{G: 255, A: 128}
	halfBlue := color.NRGBA{B: 255, A: 128}
	// 4x2 canvas:
	// 0: solid red (50ms)
	// 1: half-green blended over left 2x2 (delay 0 -> clamped to 100ms), dispose none
	// 2: half-blue replacing right 2x2 (noBlend=true, 10ms -> clamped to 100ms), disposeBg=true
	// 3: 1x1 transparent over (2,0) (30ms) — right 2x2 stays cleared after frame 2's disposeBg
	data := encodeWebPAnim(t, 4, 2, 0,
		webpTestFrame{img: solidNRGBA(4, 2, red), delayMs: 50},
		webpTestFrame{img: solidNRGBA(2, 2, halfGreen), at: image.Pt(0, 0), delayMs: 0},
		webpTestFrame{img: solidNRGBA(2, 2, halfBlue), at: image.Pt(2, 0), delayMs: 10, noBlend: true, disposeBg: true},
		webpTestFrame{img: solidNRGBA(1, 1, color.NRGBA{}), at: image.Pt(2, 0), delayMs: 30},
	)
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 4, 2) {
		t.Fatalf("bounds %v, want 4x2", img.Bounds())
	}
	anim, ok := img.(*Animation)
	if !ok {
		t.Fatalf("got %T, want *Animation", img)
	}
	if _, ok := img.(imgcache.Keeper); !ok {
		t.Fatalf("%T does not implement imgcache.Keeper", img)
	}
	if anim.Size() != image.Pt(4, 2) || anim.Frames() != 4 || anim.Plays() != 0 {
		t.Fatalf("meta = size %v frames %d plays %d", anim.Size(), anim.Frames(), anim.Plays())
	}
	frames, delays, _ := played(t, img, 8)
	opaqueRed := color.RGBA{R: 255, A: 255}
	blendRG := color.RGBA{R: 127, G: 128, A: 255}
	replaceBlue := color.RGBA{B: 128, A: 128}
	want := [][2]color.RGBA{
		{opaqueRed, opaqueRed},
		{blendRG, opaqueRed},
		{blendRG, replaceBlue},
		{blendRG, {}},
	}
	wantDelays := []time.Duration{
		50 * time.Millisecond,
		100 * time.Millisecond,
		100 * time.Millisecond,
		30 * time.Millisecond,
	}
	if len(frames) != 8 {
		t.Fatalf("%d frames played, want 8", len(frames))
	}
	for i, f := range frames {
		w := want[i%4]
		if l, r := f.RGBAAt(0, 1), f.RGBAAt(3, 1); !nearly(l, w[0]) || !nearly(r, w[1]) {
			t.Errorf("frame %d: left %v right %v, want %v and %v", i, l, r, w[0], w[1])
		}
		if delays[i] != wantDelays[i%4] {
			t.Errorf("frame %d: delay %v, want %v", i, delays[i], wantDelays[i%4])
		}
	}
}

func TestDecodeFramesWebPLoopCountAndLossyAlpha(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 200}
	data := encodeWebPAnim(t, 8, 8, 2,
		webpTestFrame{img: solidNRGBA(8, 8, red), delayMs: 40, lossy: true},
		webpTestFrame{img: solidNRGBA(8, 8, green), delayMs: 40, lossy: true, noBlend: true},
	)
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	anim := img.(*Animation)
	if anim.Plays() != 2 {
		t.Fatalf("plays = %d, want 2", anim.Plays())
	}
	frames, _, last := played(t, img, 10)
	if len(frames) != 4 || last != 3 {
		t.Fatalf("frames=%d last=%d, want 4 and 3", len(frames), last)
	}
}

func TestDecodeStillAndFirstFrameWebP(t *testing.T) {
	t.Parallel()
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 255}

	// Still WebP decodes as static image, not *Animation.
	stillData := encodeStillWebP(t, solidNRGBA(6, 4, red))
	gotStill, err := DecodeFrames(stillData)
	if err != nil {
		t.Fatalf("DecodeFrames(still webp): %v", err)
	}
	if _, isAnim := gotStill.(*Animation); isAnim {
		t.Fatal("still webp decoded as *Animation")
	}
	if gotStill.Bounds().Size() != image.Pt(6, 4) {
		t.Fatalf("still bounds %v, want 6x4", gotStill.Bounds())
	}

	// Animated WebP passed to DecodeFirstFrame or decodeImage returns first frame.
	animData := encodeWebPAnim(t, 6, 4, 0,
		webpTestFrame{img: solidNRGBA(6, 4, red), delayMs: 50},
		webpTestFrame{img: solidNRGBA(6, 4, green), delayMs: 50},
	)
	first, err := DecodeFirstFrame(animData, 0)
	if err != nil {
		t.Fatalf("DecodeFirstFrame(anim webp): %v", err)
	}
	if got := color.RGBAModel.Convert(first.At(0, 0)); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first frame pixel = %v, want red", got)
	}
	if _, err := DecodeFirstFrame(animData, 10); err == nil {
		t.Fatal("expected pixel limit error from DecodeFirstFrame")
	}
	if _, err := decodeImage(animData); err != nil {
		t.Fatalf("decodeImage(anim webp): %v", err)
	}

	// Single-frame animated WebP falls back to still image.
	singleData := encodeWebPAnim(t, 4, 4, 0,
		webpTestFrame{img: solidNRGBA(4, 4, red), delayMs: 50},
	)
	gotSingle, err := DecodeFrames(singleData)
	if err != nil {
		t.Fatalf("DecodeFrames(single-frame webp): %v", err)
	}
	if _, isAnim := gotSingle.(*Animation); isAnim {
		t.Fatal("single-frame webp decoded as *Animation")
	}
}

func TestAsyncImagePlaysAnAnimatedWebP(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 255}
	data := encodeWebPAnim(t, 8, 8, 2,
		webpTestFrame{img: solidNRGBA(8, 8, red), delayMs: 50},
		webpTestFrame{img: solidNRGBA(8, 8, green), delayMs: 50, noBlend: true},
	)
	p, a, s, fr := playing(t, data, nil)
	steps := 0
	for ; !fr.Wake.IsZero() && steps < 20; steps++ {
		settle(t, s)
		if got := fr.Wake.Sub(fr.At); got != 50*time.Millisecond {
			t.Fatalf("step %d: next frame in %v, want 50ms", steps, got)
		}
		fr = p.Step(50 * time.Millisecond)
	}
	if steps != 3 || s.frames() != 4 {
		t.Fatalf("steps=%d frames=%d, want 3 and 4", steps, s.frames())
	}
	if a.Status() != ggui.Ready {
		t.Fatalf("status = %v, want Ready", a.Status())
	}
}

func TestAnimatedImageWidgetStreamsAndRespectsMotionAndKey(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 255}
	data := encodeWebPAnim(t, 16, 12, 0,
		webpTestFrame{img: solidNRGBA(16, 12, red), delayMs: 60},
		webpTestFrame{img: solidNRGBA(16, 12, green), delayMs: 60, noBlend: true},
	)
	img, err := DecodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	anim := img.(*Animation)

	// Playing AnimatedImage advances across rebuilds when keyed and renders semantics.
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return AnimatedImage(anim).Alt("clip.webp").Key("k1").Size(32, 24)
	}, ggui.Sz(120, 80))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleImage, "clip.webp"); !ok {
		t.Fatal("missing RoleImage semantics")
	}
	p.Advance(60 * time.Millisecond)
	p.Frame()
	p.Advance(60 * time.Millisecond)
	p.Frame()

	// Animated(false) stays on the first frame without panicking or scheduling wakes.
	ps := ggui.ProbeBuilder(func() ggui.Widget {
		return AnimatedImage(anim).Animated(false)
	}, ggui.Sz(120, 80))
	defer ps.Close()
	ps.Frame()
	ps.Advance(60 * time.Millisecond)
	ps.Frame()
}
