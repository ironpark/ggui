package chat

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const (
	shimmerPeriod   = 2 * time.Second
	shimmerBandHalf = 32.0 // half of the 64px band (16 bands * 4px)
	shimmerMargin   = 40.0 // sweep starts at -40 and ends at w+40
	shimmerMaxPxW   = 4096
	shimmerMaxPxH   = 1024
	shimmerMaxBytes = 4096
)

type shimmerKey struct {
	content   string
	truncated bool
	w, h      int
	scale     float64
	textScale float64
	themeID   uint64
	fontGen   uint64
	col       color.NRGBA
}

// shimmerState keeps compositor layer IDs and the cached highlight glyph
// sprite for one shimmering text slot so it offloads with zero per-frame GPU
// submissions when supported.
type shimmerState struct {
	ids       [4]uint64
	spriteID  uint64
	spriteVer uint64
	tag       string
	key       shimmerKey
	sprite    *image.RGBA
}

var (
	traceShimmerSlot      = ggui.NewSlot[*shimmerState]("chat trace shimmer state")
	attachmentShimmerSlot = ggui.NewSlot[*shimmerState]("chat attachment shimmer state")
)

func (s *shimmerState) releaseSprite() {
	s.sprite = nil
}

func (s *shimmerState) adoptIDs(dst *ggui.Canvas, r ggui.Rect, slot ggui.Slot[*shimmerState], tag string) {
	anchor := ggui.Anchor{Rect: r}
	if s.ids[0] == 0 {
		prev, _ := dst.Retained(anchor, slot)
		if prev != nil && prev.ids[0] != 0 && prev.tag == tag &&
			!dst.InternalOffloadSubmitted(prev.ids[0], widgetseal.Token{}) {
			// Move ownership out of prev so a still-living widget that moved to
			// another rect cannot share compositor layer or sprite IDs with s.
			*s = *prev
			*prev = shimmerState{}
		} else {
			for i := range s.ids {
				s.ids[i] = ggui.NextNativeLoopID()
			}
			s.spriteID = ggui.NextNativeLoopID()
			s.tag = tag
		}
	}
	dst.Retain(anchor, slot, s)
}

// paint moves a highlight across text already painted over r in base: a band
// of the glyphs, drawn again toward highlight, that crosses the line every
// two seconds. When the surface supports MotionLayer with ClipFade it hands
// the sweeping band to the OS compositor; otherwise it falls back to stepped
// GPU bands on loopStep.
func (s *shimmerState) paint(dst *ggui.Canvas, text *widget.TextWidget, r ggui.Rect, base, highlight color.Color, slot ggui.Slot[*shimmerState], tag string) {
	if r.Size.W <= 0 || r.Size.H <= 0 || text == nil {
		return
	}
	if s.offload(dst, text, r, highlight, slot, tag) {
		return
	}
	paintShimmer(dst, text, r, base, highlight)
}

func (s *shimmerState) offload(dst *ggui.Canvas, text *widget.TextWidget, r ggui.Rect, highlight color.Color, slot ggui.Slot[*shimmerState], tag string) bool {
	if !dst.SupportsOffload() || !dst.SupportsOffloadClipFade() {
		return false
	}
	content := text.String()
	if len(content) > shimmerMaxBytes {
		s.releaseSprite()
		return false
	}
	scale := dst.Scale()
	if !(scale > 0) || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return false
	}
	atMinX := int(math.Floor(r.Origin.X * scale))
	atMinY := int(math.Floor(r.Origin.Y * scale))
	atW := int(math.Ceil((r.Origin.X+r.Size.W)*scale)) - atMinX
	atH := int(math.Ceil((r.Origin.Y+r.Size.H)*scale)) - atMinY
	spriteW := int(math.Ceil(r.Size.W * scale))
	spriteH := int(math.Ceil(r.Size.H * scale))
	if atW <= 0 || atH <= 0 || spriteW <= 0 || spriteH <= 0 || spriteW > shimmerMaxPxW || spriteH > shimmerMaxPxH {
		return false
	}
	s.adoptIDs(dst, r, slot, tag)
	if !dst.CanOffload(r, s.ids[0]) {
		return false
	}

	col := color.NRGBAModel.Convert(highlight).(color.NRGBA)
	key := shimmerKey{
		content:   content,
		truncated: text.Truncated(),
		w:         spriteW,
		h:         spriteH,
		scale:     scale,
		textScale: dst.Env().TextScale(),
		themeID:   theme.Of(dst.Env()).ID(),
		fontGen:   ggui.InternalFontGeneration(widgetseal.Token{}),
		col:       col,
	}

	var sprite *image.RGBA
	resident := dst.SupportsResidentOffloadSprites()
	if s.spriteVer != 0 && s.key == key {
		if resident && dst.HasOffloadSprite(s.spriteID, s.spriteVer) {
			sprite = nil
		} else {
			if s.sprite == nil {
				s.sprite = text.Rasterize(r.Size, scale, col)
				if s.sprite == nil {
					return false
				}
			}
			sprite = s.sprite
		}
	} else {
		img := text.Rasterize(r.Size, scale, col)
		if img == nil {
			s.releaseSprite()
			return false
		}
		s.sprite = img
		s.key = key
		s.spriteVer++
		sprite = img
	}

	bandHalf := max(1, int(math.Round(shimmerBandHalf*scale)))
	bandW := 2 * bandHalf
	margin := int(math.Round(shimmerMargin * scale))
	sweep := float32(spriteW + 2*margin)
	bandX0 := -margin - bandHalf
	bandX1 := bandX0 + bandW
	dx := int(math.Round(r.Origin.X*scale)) - atMinX
	dy := int(math.Round(r.Origin.Y*scale)) - atMinY
	clipW := max(atW, dx+spriteW)
	clipH := max(atH, dy+spriteH)
	begin := ggui.FrameTime().Truncate(shimmerPeriod)

	var onUploaded func()
	if resident && sprite != nil {
		id, ver := s.spriteID, s.spriteVer
		onUploaded = func() {
			if s.spriteID == id && s.spriteVer == ver && s.sprite == sprite {
				s.releaseSprite()
			}
		}
	}
	return dst.Offload(r, ggui.OffloadSpec{
		ID:         s.ids[0],
		OnUploaded: onUploaded,
		Layers: []ggui.MotionLayer{
			{ID: s.ids[0]},
			{
				ID:     s.ids[1],
				Parent: s.ids[0],
				Frame:  image.Rect(0, 0, clipW, clipH),
				Clip:   image.Rect(0, 0, clipW, clipH),
				Tracks: []ggui.MotionTrack{{
					Property: ggui.MotionTranslateX,
					Values:   []float32{0, sweep},
					Times:    []float32{0, 1},
					Duration: shimmerPeriod,
					Repeat:   math.Inf(1),
					Begin:    begin,
				}},
			},
			{
				ID:       s.ids[2],
				Parent:   s.ids[1],
				Frame:    image.Rect(bandX0, 0, bandX1, clipH),
				ClipFade: ggui.MotionInsets{Left: float32(bandHalf), Right: float32(bandHalf)},
				Tracks: []ggui.MotionTrack{{
					Property: ggui.MotionOpacity,
					Values:   []float32{0.8},
				}},
			},
			{
				ID:     s.ids[3],
				Parent: s.ids[2],
				Frame:  image.Rect(dx-bandX0, dy, dx-bandX0+spriteW, dy+spriteH),
				Content: ggui.MotionContent{
					Kind:          ggui.MotionSprite,
					SpriteID:      s.spriteID,
					SpriteVersion: s.spriteVer,
					Sprite:        sprite,
				},
				Tracks: []ggui.MotionTrack{{
					Property: ggui.MotionTranslateX,
					Values:   []float32{0, -sweep},
					Times:    []float32{0, 1},
					Duration: shimmerPeriod,
					Repeat:   math.Inf(1),
					Begin:    begin,
				}},
			},
		},
	})
}

// paintShimmer moves a highlight across text already painted over r in
// base: a band of the glyphs, drawn again toward highlight, that crosses
// the line every two seconds. It leaves the text in base. The band steps
// on loopStep and asks for the frames it needs, so the caller paints it
// only while the text is in view and motion is wanted.
func paintShimmer(dst *ggui.Canvas, text *widget.TextWidget, r ggui.Rect, base, highlight color.Color) {
	const (
		bands = 16
		bandW = 4.0
	)
	phase := float64(ggui.Paced(loopStep).UnixMilli()%2000) / 2000
	center := (r.Size.W+80)*phase - 40
	for i := range bands {
		x := center + float64(i)*bandW - bands*bandW/2
		band := ggui.Rct(r.Origin.Add(ggui.Pt(x, 0.0)), ggui.Sz(bandW, r.Size.H)).Intersect(r)
		if band.Empty() {
			continue
		}
		strength := 1 - math.Abs(float64(i)-(bands-1)/2.0)/(bands/2)
		text.Color(mix(base, highlight, .8*strength))
		dst.Clip(band).Inert().Paint(text, r)
	}
	text.Color(base)
}
