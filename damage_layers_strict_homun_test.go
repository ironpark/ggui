package ggui_test

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
	"github.com/ironpark/svgx"
)

// TestDamageLayersStrictHomun runs an aggressive stateful differential campaign
// over ggui's incremental partial-paint, damage, compositing, overlay, and SVG
// offload engine. Every step drives a rich multi-layered scene through
// Probe.Strict() (full-frame vs partial/incremental draw-op, layout, hit, and
// semantics differential oracle) alongside a synchronized WindowProbe verifying
// Window.draw partial/contained/whole frames and SVG compositor offload safety.
func TestDamageLayersStrictHomun(t *testing.T) {
	homun.Check(t, propDamageLayersStrict,
		homun.WithPropID("damage_layers_strict_stateful"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(45),
	)
}

func FuzzDamageLayersStrictHomun(f *testing.F) {
	homun.Fuzz(f, propDamageLayersStrict,
		homun.WithPropID("damage_layers_strict_stateful"),
	)
}

const dlStaticSVGXML = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40">
  <rect x="4" y="4" width="32" height="32" rx="6" fill="currentColor"/>
  <circle cx="20" cy="20" r="8" fill="#ffffff"/>
</svg>`

const dlAnimSVGXML = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-10 -10 120 120">
  <circle cx="50" cy="50" r="42" fill="currentColor"/>
  <g transform="translate(50 50)">
    <animateTransform attributeName="transform" type="rotate" additive="sum" values="0;360" dur="1s" repeatCount="indefinite"/>
    <rect x="-4" y="-36" width="8" height="36" fill="#e84"/>
    <g id="dot">
      <animateTransform attributeName="transform" type="translate" values="0 -30;0 -20;0 -30" keyTimes="0;0.5;1" dur="500ms" repeatCount="indefinite"/>
      <animate attributeName="opacity" values="1;0.35;1" dur="500ms" repeatCount="indefinite"/>
      <circle r="6" fill="#8e4"/>
    </g>
  </g>
</svg>`

var (
	dlStaticDoc *svgx.Document
	dlAnimDoc   *svgx.Document
)

func init() {
	var err error
	dlStaticDoc, err = widget.ParseSVG([]byte(dlStaticSVGXML))
	if err != nil {
		panic(err)
	}
	dlAnimDoc, err = widget.ParseSVG([]byte(dlAnimSVGXML))
	if err != nil {
		panic(err)
	}
}

var dlPalette = []color.Color{
	color.NRGBA{R: 220, G: 60, B: 60, A: 255},
	color.NRGBA{R: 40, G: 160, B: 90, A: 255},
	color.NRGBA{R: 50, G: 110, B: 230, A: 255},
	color.NRGBA{R: 230, G: 165, B: 30, A: 255},
	color.NRGBA{R: 150, G: 70, B: 210, A: 220},
	color.NRGBA{R: 20, G: 170, B: 185, A: 140},
	nil, // transparent / no fill transition
}

var dlScales = []float64{1.0, 1.25, 1.5, 2.0, 3.0}

var dlLayers = []ggui.OverlayLayer{
	ggui.LayerPopover,
	ggui.LayerSheet,
	ggui.LayerModal,
	ggui.LayerNotice,
}

type dlItem struct {
	Key      string
	Height   float64
	Clip     bool
	Overflow bool
}

type dlMeasuredRec struct {
	size  *ggui.StateValue[ggui.Size]
	rect  ggui.Rect
	stamp int
}

type dlRowState struct {
	fill      *ggui.StateValue[color.Color]
	radius    *ggui.StateValue[float64]
	textColor *ggui.StateValue[color.Color]
	text      *ggui.StateValue[string]
	textSize  *ggui.StateValue[float64]
	overFill  *ggui.StateValue[color.Color]
}

type dlConfig struct {
	winW     float64
	winH     float64
	scale    float64
	useImage bool
}

type dlSUT struct {
	p   *ggui.Probe
	img *ggfx.Image
	wp  *ggui.WindowProbe

	winSize  ggui.Size
	scale    float64
	useImage bool
	frameNum int

	// Transform & overflow state
	tfAngle     *ggui.StateValue[float64]
	tfScale     *ggui.StateValue[float64]
	tfOffset    *ggui.StateValue[ggui.Point]
	tfClipOuter *ggui.StateValue[bool]
	tfFill      *ggui.StateValue[color.Color]
	tfRadius    *ggui.StateValue[float64]
	tfInnerFill *ggui.StateValue[color.Color]

	// Overlapping multi-damage stack + overflowing-parent-with-Transform traps
	ovBoxAFill      *ggui.StateValue[color.Color]
	ovBoxBFill      *ggui.StateValue[color.Color]
	ovBoxCFill      *ggui.StateValue[color.Color]
	farTargetFill   *ggui.StateValue[color.Color]
	farOverflowFill *ggui.StateValue[color.Color]

	// Nested Opacity state
	outerOpacity *ggui.StateValue[float64]
	innerOpacity *ggui.StateValue[float64]
	opFill       *ggui.StateValue[color.Color]
	opTextColor  *ggui.StateValue[color.Color]

	// Box Shadow / Blur / BackdropBlur / BorderRadius state
	boxFill         *ggui.StateValue[color.Color]
	boxRadius       *ggui.StateValue[float64]
	boxBorderColor  *ggui.StateValue[color.Color]
	boxOutlineColor *ggui.StateValue[color.Color]
	boxShadowMode   *ggui.StateValue[int]
	blurSigma       *ggui.StateValue[float64]
	backdropSigma   *ggui.StateValue[float64]
	backdropFill    *ggui.StateValue[color.Color]
	edgeBoxFill     *ggui.StateValue[color.Color]

	// Scroll + EachKeyed + Measured + If + View + Text state
	scrollCtrl  widget.ScrollController
	items       *ggui.StateValue[[]dlItem]
	rowStates   map[string]*dlRowState
	showDetails *ggui.StateValue[bool]
	viewMode    *ggui.StateValue[int]
	measured    []*dlMeasuredRec

	// SVG & WindowProbe offload state
	showSVG        *ggui.StateValue[bool]
	svgSize        *ggui.StateValue[float64]
	svgColor       *ggui.StateValue[color.Color]
	svgCover       *ggui.StateValue[bool]
	svgCtrl        *widget.SVGController
	wpShowSVG      *ggui.StateValue[bool]
	wpSVGSize      *ggui.StateValue[float64]
	wpSVGColor     *ggui.StateValue[color.Color]
	wpSVGCover     *ggui.StateValue[bool]
	wpBoxFill      *ggui.StateValue[color.Color]
	wpSVGCtrl      *widget.SVGController
	wpScrollCtrl   widget.ScrollController
	wpOffloadOn    bool
	wpCaps         ggui.MotionCaps
	wpLayers       []ggui.MotionLayer
	wpHookCalls    int
	wpLastFrame    ggui.WindowFrame
	wpTrackErr     string
	wpPartialSeen  bool
	wpContainSeen  bool
	wpOffloadSeen  bool
	wpCoveredSeen  bool
	wpBumpedGen    bool
	wpNearFill     *ggui.StateValue[color.Color]
	wpFrameSVGCtrl *widget.SVGController
	wpFrameSVGPrev time.Duration

	// Popover & OverlayHost handles
	popoverOpen *ggui.StateValue[bool]
	nextOvID    int
	overlays    map[int]ggui.OverlayHandle

	// Coverage counters
	partialFrames     int
	multiDamageFrames int
	overlayUpdates    int
	overlayLayerMoves int
	scaleChanges      int
	resizeCount       int
	emptyTextToggles  int
	opacityZeroToHalf int
	svgOffloadToggles int
}

type dlModel struct {
	Overlays       stateful.Bundle[int]
	OverlayLayers  map[int]ggui.OverlayLayer
	OverlayTimed   map[int]bool
	PopoverOpen    bool
	OuterOpacity   float64
	InnerOpacity   float64
	ShowSVG        bool
	SVGCover       bool
	OffloadEnabled bool
	Scale          float64
	WinSize        ggui.Size
	ItemCount      int
	NextItemSeq    int
	Steps          int
}

func newDLSUT(cfg dlConfig) *dlSUT {
	s := &dlSUT{
		winSize:        ggui.Sz(cfg.winW, cfg.winH),
		scale:          cfg.scale,
		useImage:       cfg.useImage,
		rowStates:      make(map[string]*dlRowState),
		overlays:       make(map[int]ggui.OverlayHandle),
		svgCtrl:        new(widget.SVGController),
		wpSVGCtrl:      new(widget.SVGController),
		wpFrameSVGCtrl: new(widget.SVGController),
		wpCaps:         ggui.MotionCaps{Tracks: true, Frames: true, ClipFade: true},
	}

	s.p = ggui.ProbeBuilder(func() ggui.Widget {
		s.tfAngle = ggui.State(0.0)
		s.tfScale = ggui.State(1.0)
		s.tfOffset = ggui.State(ggui.Pt(0, 0))
		s.tfClipOuter = ggui.State(false)
		s.tfFill = ggui.State[color.Color](dlPalette[0])
		s.tfRadius = ggui.State(4.0)
		s.tfInnerFill = ggui.State[color.Color](dlPalette[1])

		s.ovBoxAFill = ggui.State[color.Color](dlPalette[0])
		s.ovBoxBFill = ggui.State[color.Color](nil) // starts nil to exercise nil <-> color in overlapping partial damage
		s.ovBoxCFill = ggui.State[color.Color](dlPalette[2])
		s.farTargetFill = ggui.State[color.Color](dlPalette[3])
		s.farOverflowFill = ggui.State[color.Color](dlPalette[4])

		s.outerOpacity = ggui.State(1.0)
		s.innerOpacity = ggui.State(1.0)
		s.opFill = ggui.State[color.Color](dlPalette[2])
		s.opTextColor = ggui.State[color.Color](dlPalette[0])

		s.boxFill = ggui.State[color.Color](dlPalette[3])
		s.boxRadius = ggui.State(6.0)
		s.boxBorderColor = ggui.State[color.Color](dlPalette[1])
		s.boxOutlineColor = ggui.State[color.Color](dlPalette[2])
		s.boxShadowMode = ggui.State(1)
		s.blurSigma = ggui.State(0.0)
		s.backdropSigma = ggui.State(0.0)
		s.backdropFill = ggui.State[color.Color](dlPalette[5])
		s.edgeBoxFill = ggui.State[color.Color](dlPalette[4])

		s.showDetails = ggui.State(true)
		s.viewMode = ggui.State(0)

		initialItems := []dlItem{
			{Key: "r0", Height: 38, Clip: true, Overflow: false},
			{Key: "r1", Height: 44, Clip: false, Overflow: true},
			{Key: "r2", Height: 36, Clip: true, Overflow: false},
			{Key: "r3", Height: 46, Clip: false, Overflow: true},
			{Key: "r4", Height: 40, Clip: true, Overflow: false},
		}
		for i, it := range initialItems {
			s.ensureRowState(it.Key, i)
		}
		s.items = ggui.State(initialItems)

		s.showSVG = ggui.State(true)
		s.svgSize = ggui.State(44.0)
		s.svgColor = ggui.State[color.Color](dlPalette[2])
		s.svgCover = ggui.State(false)

		s.popoverOpen = ggui.State(false)

		return s.buildRoot()
	}, s.winSize).Strict()

	s.p.SetScale(s.scale)
	if s.useImage {
		s.syncImage()
	}

	// Synchronized WindowProbe dedicated to Window.draw damage.go & SVG offload.
	s.wp = ggui.NewWindowProbe(func() ggui.Widget {
		s.wpShowSVG = ggui.State(true)
		s.wpSVGSize = ggui.State(52.0)
		s.wpSVGColor = ggui.State[color.Color](dlPalette[2])
		s.wpSVGCover = ggui.State(false)
		s.wpBoxFill = ggui.State[color.Color](dlPalette[0])
		s.wpNearFill = ggui.State[color.Color](dlPalette[1])
		return s.buildWindowProbeRoot()
	}, ggui.Sz(280, 220))
	s.setWPOffload(true, s.wpCaps)

	// Initial baseline frames: step WindowProbe first so its initial setup
	// does not bump LayoutGen after Probe.Strict()'s baseline frame.
	s.wpLastFrame = s.wp.Step(0)
	if err := s.runFrame("init"); err != nil {
		panic(err)
	}
	return s
}

func (s *dlSUT) ensureRowState(key string, seed int) *dlRowState {
	if rs, ok := s.rowStates[key]; ok {
		return rs
	}
	rs := &dlRowState{
		fill:      ggui.State[color.Color](dlPalette[seed%len(dlPalette)]),
		radius:    ggui.State(float64((seed % 3) * 4)),
		textColor: ggui.State[color.Color](dlPalette[(seed+1)%(len(dlPalette)-1)]),
		text:      ggui.State(fmt.Sprintf("Row %s", key)),
		textSize:  ggui.State(12.0),
		overFill:  ggui.State[color.Color](dlPalette[(seed+2)%(len(dlPalette)-1)]),
	}
	s.rowStates[key] = rs
	return rs
}

func (s *dlSUT) syncImage() {
	if !s.useImage {
		return
	}
	pw := max(1, int(math.Ceil(s.winSize.W*s.scale)))
	ph := max(1, int(math.Ceil(s.winSize.H*s.scale)))
	if s.img != nil && s.img.Bounds().Dx() == pw && s.img.Bounds().Dy() == ph {
		return
	}
	if s.img != nil {
		s.p.RenderTo(nil)
		s.img.Deallocate()
	}
	s.img = ggfx.NewImage(pw, ph)
	s.p.RenderTo(s.img)
}

func (s *dlSUT) close() {
	if s.p != nil {
		s.p.RenderTo(nil)
		s.p.Close()
	}
	if s.img != nil {
		s.img.Deallocate()
		s.img = nil
	}
	if s.wp != nil {
		s.wp.Close()
	}
}

func (s *dlSUT) setWPOffload(enabled bool, caps ggui.MotionCaps) {
	s.wpOffloadOn = enabled
	s.wpCaps = caps
	if !enabled {
		s.wp.SetMotionHook(nil)
		s.wpLayers = nil
		return
	}
	s.wp.SetMotionHook(func(layers []ggui.MotionLayer) bool {
		s.wpHookCalls++
		if err := validateMotionLayers(layers); err != nil && s.wpTrackErr == "" {
			s.wpTrackErr = err.Error()
		}
		s.wpLayers = append(s.wpLayers[:0], layers...)
		return true
	})
	s.wp.SetMotionCaps(caps)
}

func (s *dlSUT) wrapMeasured(child ggui.Widget) ggui.Widget {
	sz := ggui.State(ggui.Size{})
	rec := &dlMeasuredRec{size: sz, stamp: -1}
	s.measured = append(s.measured, rec)
	inner := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		return ggui.MeasureWidget(child, c, env)
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		rec.rect = r
		rec.stamp = s.frameNum
		dst.Paint(child, r)
	})
	return widget.Measured(inner, sz)
}

func (s *dlSUT) buildRoot() ggui.Widget {
	// 1. Scrollable list with EachKeyed, Measured, View, If, Text, Clip/Overflow, and nested Opacity.
	list := widget.EachKeyed(s.items, func(it dlItem) string { return it.Key }, func(_ ggui.Build, key string, src ggui.Source[dlItem]) ggui.Widget {
		rs := s.ensureRowState(key, len(s.rowStates))
		return ggui.View(src, func(it dlItem) ggui.Widget {
			txt := widget.Text("").BindContent(rs.text).BindColor(rs.textColor).BindSize(rs.textSize)
			var content ggui.Widget = widget.Row(
				txt,
				ggui.If(s.showDetails, func() ggui.Widget {
					return widget.EmptyBox().Size(16, 12).BindFill(rs.overFill).Radius(3)
				}),
			).Gap(6).Align(widget.AlignCenter)

			if it.Overflow {
				// Unclipped overflowing badge drawn outside the row box via Transform.
				badge := widget.Transform(
					widget.EmptyBox().Size(22, 14).BindFill(rs.overFill).Radius(2),
				).Translate(18, -10).Scale(1.15)
				content = widget.Stack(content).Over(badge)
			}
			box := widget.Box(content).Height(it.Height).Pad(4).BindFill(rs.fill).BindRadius(rs.radius).Border(1, dlPalette[2])
			if it.Clip {
				box = box.Clip()
			}
			return s.wrapMeasured(box)
		})
	})

	nestedOpacityCard := widget.Opacity(
		widget.Box(
			widget.Opacity(
				widget.Column(
					widget.EmptyBox().Size(44, 18).BindFill(s.opFill).Radius(4),
					widget.Text("Fade").BindColor(s.opTextColor),
				).Gap(3),
				1.0,
			).BindOpacity(s.innerOpacity),
		).Pad(4).Fill(color.NRGBA{R: 30, G: 35, B: 45, A: 200}).Radius(6),
		1.0,
	).BindOpacity(s.outerOpacity)

	scrollCol := widget.Column(
		list,
		nestedOpacityCard,
	).Gap(6).Stretch()

	scrollArea := widget.Box(
		widget.Scroll(scrollCol).Controller(&s.scrollCtrl),
	).Height(130).Border(1, color.NRGBA{R: 90, G: 95, B: 110, A: 255}).Clip()

	// 2. Transform + Nested Transform + Overflowing Unclipped Child + Box Shadow / Blur.
	shadowBox := ggui.View(s.boxShadowMode, func(mode int) ggui.Widget {
		b := widget.Box(
			widget.Text("Card").BindColor(s.opTextColor),
		).Size(64, 40).Pad(4).
			BindFill(s.boxFill).
			BindRadius(s.boxRadius).
			Border(1.5, dlPalette[1]).
			BindBorderColor(s.boxBorderColor).
			Outline(1, dlPalette[2]).
			BindOutlineColor(s.boxOutlineColor)
		switch mode {
		case 1:
			b = b.Shadow(ggui.ShadowStyle{
				Offset: ggui.Pt(4, 6), Blur: 10, Spread: 2,
				Color: color.NRGBA{R: 0, G: 0, B: 0, A: 110},
			})
		case 2:
			// Wide offset shadow reaching past damageReach (48px).
			b = b.Shadow(ggui.ShadowStyle{
				Offset: ggui.Pt(64, 12), Blur: 16, Spread: 4,
				Color: color.NRGBA{R: 15, G: 20, B: 40, A: 130},
			})
		}
		return b
	})

	transformedInner := widget.Transform(
		widget.Opacity(
			widget.Column(
				widget.EmptyBox().Size(42, 24).BindFill(s.tfFill).BindRadius(s.tfRadius),
				widget.Transform(
					widget.EmptyBox().Size(28, 16).BindFill(s.tfInnerFill).Radius(3),
				).Translate(24, 10).Rotate(0.35),
			).Gap(4),
			1.0,
		).BindOpacity(s.innerOpacity),
	).BindRotate(s.tfAngle).BindScale(s.tfScale).BindOffset(s.tfOffset)

	tfContainer := ggui.View(s.tfClipOuter, func(clip bool) ggui.Widget {
		b := widget.Box(transformedInner).Size(64, 52).Pad(2).Fill(color.NRGBA{R: 235, G: 238, B: 245, A: 255})
		if clip {
			b = b.Clip()
		}
		return b
	})

	// 3. SVGWidget (static + animated) with dynamic resize, recolor, hide, and cover,
	// plus a sibling Paint-only box 8px from animSVG (< damageReach=48px) to test
	// partial damage next to an on-screen playing SVG.
	svgRegion := ggui.If(s.showSVG, func() ggui.Widget {
		return ggui.View(s.svgSize, func(sz float64) ggui.Widget {
			nearBox := widget.EmptyBox().Size(20, 20).BindFill(s.edgeBoxFill).Radius(2)
			animSVG := widget.SVG(dlAnimDoc).Size(sz, sz).BindColor(s.svgColor).Controller(s.svgCtrl).AutoPlay(true).Alt("anim icon").Key("dl-anim-svg")
			staticSVG := widget.SVG(dlStaticDoc).Size(sz, sz).BindColor(s.svgColor).Alt("static icon").Key("dl-static-svg")
			row := widget.Row(nearBox, animSVG, staticSVG).Gap(8)
			return widget.Stack(row).Over(
				ggui.If(s.svgCover, func() ggui.Widget {
					return widget.Align(widget.EmptyBox().Size(sz+8, sz+8).Fill(color.NRGBA{R: 40, G: 40, B: 60, A: 230})).At(0, 0)
				}),
			)
		})
	})

	// 4. Popover (Canvas.Overlay) + View-switched Blur + BackdropBlur floating badge.
	popover := ui.Popover("Pop", widget.Box(
		widget.Column(
			widget.Text("Popup").BindColor(s.opTextColor),
			widget.EmptyBox().Size(60, 18).BindFill(s.edgeBoxFill).Radius(4),
		).Gap(4),
	).Pad(6)).Width(110).BindOpen(s.popoverOpen)

	blurredZone := widget.Blur(
		widget.Row(shadowBox, tfContainer).Gap(10),
		0,
	).BindSigma(s.blurSigma)

	backdropPanel := widget.BackdropBlur(
		widget.Box(
			widget.Text("Glass").Size(11),
		).Size(70, 28).Pad(4).BindFill(s.backdropFill).Radius(8),
		0,
	).BindSigma(s.backdropSigma).Radius(8)

	dynamicView := ggui.View(s.viewMode, func(m int) ggui.Widget {
		if m%2 == 0 {
			return widget.Row(
				popover,
				widget.EmptyBox().Size(36, 22).BindFill(s.edgeBoxFill).BindRadius(s.boxRadius),
			).Gap(8)
		}
		return widget.Column(
			widget.EmptyBox().Size(44, 18).BindFill(s.edgeBoxFill).BindRadius(s.boxRadius),
			popover,
		).Gap(4)
	})

	// 5. Overlapping Paint-only stack (A overlaps B, B overlaps C) + unclipped
	// overflowing parent Box whose overflowing child holds a Transform landing far
	// (> damageReach=48px) over farTargetFill.
	overlapStack := widget.Stack(
		widget.EmptyBox().Size(110, 110),
	).Over(
		widget.Align(widget.EmptyBox().Size(65, 65).BindFill(s.ovBoxAFill).Radius(4)).At(0, 0),
	).Over(
		widget.Align(widget.EmptyBox().Size(65, 65).BindFill(s.ovBoxBFill).Radius(4)).At(0, 0),
		ggui.Insets(25, 0, 0, 25),
	).Over(
		widget.Align(widget.EmptyBox().Size(32, 32).BindFill(s.ovBoxCFill).Radius(2)).At(0, 0),
		ggui.Insets(72, 0, 0, 72),
	)

	// Unclipped 24x20 container whose child overflows 65px down (> damageReach=48px),
	// and that overflowing child is a Transform translating 110px right over farTarget!
	overflowChild := widget.Transform(
		widget.EmptyBox().Size(30, 18).BindFill(s.farOverflowFill).Radius(2),
	).Translate(110, 0)
	overflowTransformHost := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		ggui.MeasureWidget(overflowChild, ggui.Tight(ggui.Sz(30, 18)), env)
		return c.Constrain(ggui.Sz(24, 20))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillRect(r, color.NRGBA{R: 225, G: 228, B: 235, A: 255})
		dst.Paint(overflowChild, ggui.Rct(r.Origin.Add(ggui.Pt(0, 65)), ggui.Sz(30, 18)))
	})

	farTargetBox := widget.EmptyBox().Size(36, 24).BindFill(s.farTargetFill).Radius(3)

	mainCol := widget.Column(
		dynamicView,
		svgRegion,
		scrollArea,
		blurredZone,
	).Gap(6).Stretch()

	return widget.Box(
		widget.Stack(mainCol).
			Over(widget.Align(backdropPanel).At(0, 0), ggui.Insets(64, 0, 0, 120)).
			Over(widget.Align(overlapStack).At(0, 0), ggui.Insets(100, 0, 0, 110)).
			Over(widget.Align(overflowTransformHost).At(0, 0), ggui.Insets(10, 0, 0, 8)).
			Over(widget.Align(farTargetBox).At(0, 0), ggui.Insets(72, 0, 0, 114)),
	).Pad(6).Fill(color.NRGBA{R: 248, G: 249, B: 252, A: 255})
}

func (s *dlSUT) buildWindowProbeRoot() ggui.Widget {
	// WindowProbe tree: Scroll (for FrameContained), Paint-only Box (for FramePartial),
	// and Animated SVG + cover toggle (for compositor offload + refusal + recovery).
	scrollContent := widget.Column(
		widget.EmptyBox().Size(90, 48).Fill(color.NRGBA{R: 210, G: 220, B: 240, A: 255}),
		widget.EmptyBox().Size(90, 48).Fill(color.NRGBA{R: 180, G: 210, B: 230, A: 255}),
		widget.EmptyBox().Size(90, 48).Fill(color.NRGBA{R: 150, G: 200, B: 220, A: 255}),
		widget.EmptyBox().Size(90, 48).Fill(color.NRGBA{R: 120, G: 190, B: 210, A: 255}),
	).Gap(4)

	svgStack := ggui.If(s.wpShowSVG, func() ggui.Widget {
		return ggui.View(s.wpSVGSize, func(sz float64) ggui.Widget {
			anim := widget.SVG(dlAnimDoc).Size(sz, sz).BindColor(s.wpSVGColor).Controller(s.wpSVGCtrl).AutoPlay(true).Key("wp-anim-svg")
			return widget.Stack(anim).Over(
				ggui.If(s.wpSVGCover, func() ggui.Widget {
					return widget.EmptyBox().Size(sz+6, sz+6).Fill(color.NRGBA{R: 20, G: 20, B: 30, A: 240})
				}),
			)
		})
	})

	// Frame-driven animated SVG (Speed(1.5) refuses compositor offload so it always
	// advances via playhead) placed 16px from wpNearFill (< damageReach=48px),
	// plus a pointer-reading widget exercising damage.go's notePointer/spill paths.
	frameSVG := widget.SVG(dlAnimDoc).Size(36, 36).Speed(1.5).Controller(s.wpFrameSVGCtrl).AutoPlay(true).Key("wp-frame-svg")
	pointerBox := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(ggui.Sz(36, 24))
	}, func(dst *ggui.Canvas, r ggui.Rect) {
		col := color.NRGBA{R: 180, G: 190, B: 210, A: 255}
		if dst.PointerIn(r) {
			col = color.NRGBA{R: 90, G: 140, B: 230, A: 255}
		}
		dst.FillRect(r, col)
	})

	return widget.Box(
		widget.Row(
			widget.Box(widget.Scroll(scrollContent).Controller(&s.wpScrollCtrl)).Size(96, 120).Clip(),
			widget.Column(
				widget.Row(
					widget.EmptyBox().Size(50, 30).BindFill(s.wpBoxFill).Radius(4),
					pointerBox,
				).Gap(6),
				svgStack,
				widget.Row(
					widget.EmptyBox().Size(32, 32).BindFill(s.wpNearFill).Radius(3),
					frameSVG,
				).Gap(16),
			).Gap(8),
		).Gap(10),
	).Pad(8).Fill(color.NRGBA{R: 250, G: 250, B: 252, A: 255})
}

func (s *dlSUT) runFrame(label string) (err error) {
	s.frameNum++
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s: frame %d panicked: %v", label, s.frameNum, r)
		}
	}()
	before := s.p.LayoutCount()
	s.p.Frame()
	if s.p.LayoutCount() != before {
		s.wpBumpedGen = false
	}
	if diags := s.p.Diagnostics(); len(diags) > 0 {
		return fmt.Errorf("%s: unexpected diagnostics: %s", label, diags[0].String())
	}
	if dmg := s.p.LastPaintDamage(); len(dmg) > 0 {
		s.partialFrames++
		if len(dmg) > 1 {
			s.multiDamageFrames++
		}
	}
	for i, m := range s.measured {
		if m.stamp != s.frameNum {
			continue
		}
		got := s.p.Read(m.size)
		if !isFiniteF(got.W) || !isFiniteF(got.H) || got.W < 0 || got.H < 0 {
			return fmt.Errorf("%s: Measured[%d] non-finite/negative size %+v", label, i, got)
		}
		if got != m.rect.Size {
			return fmt.Errorf("%s: Measured[%d] reported %+v, painted at %+v", label, i, got, m.rect.Size)
		}
	}
	return nil
}

func (s *dlSUT) stepWP(dt time.Duration, label string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s: WindowProbe panicked: %v", label, r)
		}
	}()
	prevFrameT := s.wpFrameSVGCtrl.Time()
	prevPlaying := s.wpFrameSVGCtrl.Playing()
	fr := s.wp.Step(dt)
	s.wpLastFrame = fr
	s.wpBumpedGen = true
	if prevPlaying && dt >= 34*time.Millisecond && fr.Painted != ggui.FrameSkipped {
		curFrameT := s.wpFrameSVGCtrl.Time()
		if curFrameT == prevFrameT {
			return fmt.Errorf("%s: on-screen animated SVG playhead stalled at %v across %v step (painted=%v)", label, curFrameT, dt, fr.Painted)
		}
	}
	s.wpFrameSVGPrev = s.wpFrameSVGCtrl.Time()
	if s.wpTrackErr != "" {
		return fmt.Errorf("%s: invalid offloaded MotionLayer: %s", label, s.wpTrackErr)
	}
	switch fr.Painted {
	case ggui.FramePartial:
		s.wpPartialSeen = true
		if len(fr.Damage) == 0 {
			return fmt.Errorf("%s: WindowProbe FramePartial reported empty Damage", label)
		}
		for _, d := range fr.Damage {
			if !isFiniteRect(d) || d.Empty() {
				return fmt.Errorf("%s: WindowProbe FramePartial invalid Damage rect %+v", label, d)
			}
		}
	case ggui.FrameContained:
		s.wpContainSeen = true
		if len(fr.Damage) == 0 {
			return fmt.Errorf("%s: WindowProbe FrameContained reported empty Damage", label)
		}
	}
	if !s.wpOffloadOn && len(s.wpLayers) > 0 {
		return fmt.Errorf("%s: offload disabled but %d layers published", label, len(s.wpLayers))
	}
	if s.wpOffloadOn && len(s.wpLayers) > 0 {
		s.wpOffloadSeen = true
	}
	return nil
}

func validateMotionLayers(layers []ggui.MotionLayer) error {
	seen := make(map[uint64]bool, len(layers))
	for _, l := range layers {
		if l.ID == 0 {
			return errors.New("layer with zero ID")
		}
		if seen[l.ID] {
			return fmt.Errorf("duplicate layer ID %d", l.ID)
		}
		seen[l.ID] = true
		if l.Parent != 0 && !seen[l.Parent] {
			return fmt.Errorf("layer %d references missing/later parent %d", l.ID, l.Parent)
		}
		if l.Frame.Dx() < 0 || l.Frame.Dy() < 0 {
			return fmt.Errorf("layer %d negative frame %v", l.ID, l.Frame)
		}
		for _, tr := range l.Tracks {
			n := len(tr.Values)
			if n == 0 {
				return fmt.Errorf("layer %d track %v has no values", l.ID, tr.Property)
			}
			for _, v := range tr.Values {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					return fmt.Errorf("layer %d track %v has non-finite value %v", l.ID, tr.Property, v)
				}
			}
			if n > 1 {
				if tr.Duration <= 0 {
					return fmt.Errorf("layer %d track %v non-positive duration %v", l.ID, tr.Property, tr.Duration)
				}
				if tr.Times != nil && (len(tr.Times) != n || tr.Times[0] != 0 || tr.Times[n-1] != 1 || !slices.IsSorted(tr.Times)) {
					return fmt.Errorf("layer %d track %v malformed times %v", l.ID, tr.Property, tr.Times)
				}
				if tr.Eases != nil && len(tr.Eases) != n-1 {
					return fmt.Errorf("layer %d track %v ease count %d != %d", l.ID, tr.Property, len(tr.Eases), n-1)
				}
			}
		}
	}
	return nil
}

func isFiniteF(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func isFiniteRect(r ggui.Rect) bool {
	return isFiniteF(r.Origin.X) && isFiniteF(r.Origin.Y) && isFiniteF(r.Size.W) && isFiniteF(r.Size.H) && r.Size.W >= 0 && r.Size.H >= 0
}

// --- Action argument structs ---

type dlPaintArgs struct {
	target    int // 0..10 single target, 11 multi-target
	colorIdx  int
	radiusVal float64
	rowIdx    int
	alsoWP    bool
}

type dlTransformArgs struct {
	angleIdx int
	scaleIdx int
	dx, dy   float64
	clipOut  bool
}

type dlOpacityArgs struct {
	outerIdx int // 0 -> 0.0, 1 -> 0.5, 2 -> 1.0
	innerIdx int // 0 -> 0.0, 1 -> 0.4, 2 -> 1.0
}

type dlEffectsArgs struct {
	shadowMode  int
	blurIdx     int
	backdropIdx int
}

type dlScrollArgs struct {
	mode      int // 0: +1px, 1: -1px, 2: jump top, 3: jump mid, 4: jump bottom, 5: wheel pixels
	mutateRow bool
	colorIdx  int
}

type dlListArgs struct {
	op     int // 0: reverse, 1: rotate, 2: swap, 3: add, 4: remove, 5: toggle empty text, 6: resize text, 7: toggle If, 8: switch View
	rowIdx int
}

type dlOverlayOpenArgs struct {
	kind     int // 0: Dialog, 1: Toast, 2: Custom LayerPopover, 3: Custom LayerSheet, 4: Custom LayerModal+BackdropBlur, 5: Custom LayerNotice
	colorIdx int
}

type dlOverlayUpdateArgs struct {
	layerIdx int
	modal    bool
	scrim    bool
	colorIdx int
}

type dlOverlayDismissArgs struct {
	viaEscape  bool
	paintAfter bool
	colorIdx   int
}

type dlSVGArgs struct {
	op       int // 0: toggle show, 1: resize, 2: recolor, 3: toggle cover, 4: toggle offload hook, 5: toggle caps, 6: controller action, 7: RepaintRect partial
	sizeIdx  int
	colorIdx int
	capsMask int
}

type dlResizeScaleArgs struct {
	doResize   bool
	doScale    bool
	winW, winH float64
	scaleIdx   int
	paintAfter bool
	colorIdx   int
}

type dlTimePointerArgs struct {
	dtMs    int
	movePtr bool
	px, py  float64
}

func makeCustomOverlay(layer ggui.OverlayLayer, modal, scrim bool, col color.Color, title string) ggui.Overlay {
	if col == nil {
		col = dlPalette[0]
	}
	var sc color.Color
	if scrim {
		sc = color.NRGBA{R: 0, G: 0, B: 0, A: 90}
	}
	return ggui.NewOverlay(ggui.OverlaySpec{
		Layer:          layer,
		Modal:          modal,
		TrapFocus:      modal,
		Scrim:          sc,
		DismissOnEsc:   true,
		DismissOnScrim: modal,
		Build: func(close func()) ggui.Widget {
			card := widget.Box(
				widget.Column(
					widget.Text(title),
					widget.EmptyBox().Size(56, 20).Fill(col).Radius(4),
				).Gap(4),
			).Pad(8).Fill(color.NRGBA{R: 255, G: 255, B: 255, A: 245}).Radius(8).Shadow(ggui.ShadowStyle{
				Offset: ggui.Pt(0, 4), Blur: 12, Spread: 1, Color: color.NRGBA{R: 0, G: 0, B: 0, A: 90},
			})
			if layer == ggui.LayerModal {
				return widget.BackdropBlur(card, 6).Radius(8)
			}
			return card
		},
	})
}

func propDamageLayersStrict(t *homun.T) {
	cfg := dlConfig{
		winW:     t.Draw("win_w", gen.OneOf(240.0, 300.0, 360.0)),
		winH:     t.Draw("win_h", gen.OneOf(240.0, 300.0, 360.0)),
		scale:    t.Draw("scale", gen.OneOf(1.0, 1.5, 2.0)),
		useImage: t.Draw("use_image", gen.Bool()),
	}

	var sutRef *dlSUT

	paintOnlyGen := homun.Custom(func(s *homun.Source) dlPaintArgs {
		return dlPaintArgs{
			target:    s.Draw(gen.IntRange(0, 14)),
			colorIdx:  s.Draw(gen.IntRange(0, len(dlPalette)-1)),
			radiusVal: s.Draw(gen.OneOf(0.0, 2.0, 8.0, 14.0)),
			rowIdx:    s.Draw(gen.IntRange(0, 6)),
			alsoWP:    s.Draw(gen.Weighted(gen.Weight(3, gen.Const(false)), gen.Weight(1, gen.Const(true)))),
		}
	})

	paintOnlyRule := stateful.StaticRule("PaintOnly", 10, paintOnlyGen,
		func(s *dlSUT, a dlPaintArgs) error {
			col := dlPalette[a.colorIdx]
			items := s.p.Read(s.items)
			pickRow := func(idx int) *dlRowState {
				if len(items) == 0 {
					return nil
				}
				return s.rowStates[items[idx%len(items)].Key]
			}
			beforeLayout := s.p.LayoutCount()
			popoverActive := s.p.Read(s.popoverOpen)
			overlaysActive := false
			for _, h := range s.overlays {
				if h.Active() {
					overlaysActive = true
					break
				}
			}

			switch a.target {
			case 0:
				s.p.Set(s.boxFill, col)
				s.p.Set(s.boxBorderColor, dlPalette[(a.colorIdx+1)%len(dlPalette)])
			case 1:
				s.p.Set(s.boxRadius, a.radiusVal)
				s.p.Set(s.boxOutlineColor, col)
			case 2:
				// Single-region partial damage 8px from animSVG (< damageReach=48px).
				s.p.Set(s.edgeBoxFill, col)
			case 3:
				s.p.Set(s.tfFill, col)
			case 4:
				s.p.Set(s.tfRadius, a.radiusVal)
			case 5:
				s.p.Set(s.tfInnerFill, col)
			case 6:
				s.p.Set(s.opFill, col)
			case 7:
				if col == nil {
					col = dlPalette[0]
				}
				s.p.Set(s.opTextColor, col)
			case 8:
				s.p.Set(s.backdropFill, col)
			case 9:
				if rs := pickRow(a.rowIdx); rs != nil {
					s.p.Set(rs.fill, col)
					s.p.Set(rs.radius, a.radiusVal)
					if col != nil {
						s.p.Set(rs.textColor, col)
					}
				}
			case 10:
				// Multi-region simultaneous paint-only mutation across layers.
				s.p.Set(s.boxFill, col)
				s.p.Set(s.edgeBoxFill, dlPalette[(a.colorIdx+2)%len(dlPalette)])
				s.p.Set(s.tfFill, dlPalette[(a.colorIdx+3)%len(dlPalette)])
				s.p.Set(s.opFill, dlPalette[(a.colorIdx+4)%len(dlPalette)])
				if rs := pickRow(a.rowIdx); rs != nil {
					s.p.Set(rs.fill, dlPalette[(a.colorIdx+1)%len(dlPalette)])
				}
			case 11:
				// Overlapping boxes A & B simultaneously (including nil <-> color).
				s.p.Set(s.ovBoxAFill, dlPalette[a.colorIdx])
				s.p.Set(s.ovBoxBFill, dlPalette[(a.colorIdx+1)%len(dlPalette)])
			case 12:
				// Overlapping box C (touches B's far corner only).
				s.p.Set(s.ovBoxCFill, dlPalette[a.colorIdx])
			case 13:
				// Far target box sitting under the overflowing-parent Transform child.
				s.p.Set(s.farTargetFill, dlPalette[a.colorIdx])
			case 14:
				// Mutate the overflowing-parent Transform child itself.
				s.p.Set(s.farOverflowFill, dlPalette[a.colorIdx])
			}

			wpBumped := s.wpBumpedGen
			if err := s.runFrame("PaintOnly"); err != nil {
				return err
			}
			// If no overlays/popover were active and the companion WindowProbe did not
			// bump the goroutine's shared LayoutGen, a pure Paint-only change must NOT re-run Layout!
			if !overlaysActive && !popoverActive && !wpBumped && s.p.LayoutCount() != beforeLayout {
				return fmt.Errorf("PaintOnly triggered unexpected layout (%d -> %d)", beforeLayout, s.p.LayoutCount())
			}
			if a.alsoWP {
				wpCol := col
				if wpCol == nil {
					wpCol = dlPalette[0]
				}
				s.wp.Window().Post(func() {
					if a.target%2 == 0 {
						ggui.RunAction(ggui.SetTo(s.wpBoxFill, wpCol))
					} else {
						ggui.RunAction(ggui.SetTo(s.wpNearFill, wpCol))
					}
				})
				s.wpBumpedGen = true
				if err := s.stepWP(16*time.Millisecond, "PaintOnly-WP"); err != nil {
					return err
				}
			}
			return nil
		},
		func(m *dlModel, _ dlPaintArgs, err error) error {
			m.Steps++
			return err
		},
	)

	transformGen := homun.Custom(func(s *homun.Source) dlTransformArgs {
		return dlTransformArgs{
			angleIdx: s.Draw(gen.IntRange(0, 4)),
			scaleIdx: s.Draw(gen.IntRange(0, 4)),
			dx:       s.Draw(gen.OneOf(-80.0, -20.0, 0.0, 35.0, 110.0)),
			dy:       s.Draw(gen.OneOf(-70.0, -15.0, 0.0, 25.0, 90.0)),
			clipOut:  s.Draw(gen.Bool()),
		}
	})

	transformRule := stateful.StaticRule("Transform", 5, transformGen,
		func(s *dlSUT, a dlTransformArgs) error {
			angles := []float64{0, math.Pi / 6, -math.Pi / 4, math.Pi / 2, math.Pi}
			scales := []float64{0.0, 0.5, 1.0, 1.4, 2.0}
			s.p.Set(s.tfAngle, angles[a.angleIdx])
			s.p.Set(s.tfScale, scales[a.scaleIdx])
			s.p.Set(s.tfOffset, ggui.Pt(a.dx, a.dy))
			s.p.Set(s.tfClipOuter, a.clipOut)
			return s.runFrame("Transform")
		},
		func(m *dlModel, _ dlTransformArgs, err error) error {
			m.Steps++
			return err
		},
	)

	opacityGen := homun.Custom(func(s *homun.Source) dlOpacityArgs {
		return dlOpacityArgs{
			outerIdx: s.Draw(gen.IntRange(0, 2)),
			innerIdx: s.Draw(gen.IntRange(0, 2)),
		}
	})

	opacityRule := stateful.StaticRule("Opacity", 5, opacityGen,
		func(s *dlSUT, a dlOpacityArgs) error {
			outers := []float64{0.0, 0.5, 1.0}
			inners := []float64{0.0, 0.4, 1.0}
			prevOuter := s.p.Read(s.outerOpacity)
			nextOuter := outers[a.outerIdx]
			if prevOuter == 0 && nextOuter > 0 && nextOuter < 1 {
				s.opacityZeroToHalf++
			}
			s.p.Set(s.outerOpacity, nextOuter)
			s.p.Set(s.innerOpacity, inners[a.innerIdx])
			return s.runFrame("Opacity")
		},
		func(m *dlModel, a dlOpacityArgs, err error) error {
			outers := []float64{0.0, 0.5, 1.0}
			inners := []float64{0.0, 0.4, 1.0}
			m.OuterOpacity = outers[a.outerIdx]
			m.InnerOpacity = inners[a.innerIdx]
			m.Steps++
			return err
		},
	)

	effectsGen := homun.Custom(func(s *homun.Source) dlEffectsArgs {
		return dlEffectsArgs{
			shadowMode:  s.Draw(gen.IntRange(0, 2)),
			blurIdx:     s.Draw(gen.IntRange(0, 2)),
			backdropIdx: s.Draw(gen.IntRange(0, 2)),
		}
	})

	effectsRule := stateful.StaticRule("Effects", 5, effectsGen,
		func(s *dlSUT, a dlEffectsArgs) error {
			blurs := []float64{0, 4, 18}
			backdrops := []float64{0, 6, 12}
			s.p.Set(s.boxShadowMode, a.shadowMode)
			s.p.Set(s.blurSigma, blurs[a.blurIdx])
			s.p.Set(s.backdropSigma, backdrops[a.backdropIdx])
			return s.runFrame("Effects")
		},
		func(m *dlModel, _ dlEffectsArgs, err error) error {
			m.Steps++
			return err
		},
	)

	scrollGen := homun.Custom(func(s *homun.Source) dlScrollArgs {
		return dlScrollArgs{
			mode:      s.Draw(gen.IntRange(0, 5)),
			mutateRow: s.Draw(gen.Bool()),
			colorIdx:  s.Draw(gen.IntRange(0, len(dlPalette)-1)),
		}
	})

	scrollRule := stateful.StaticRule("Scroll", 6, scrollGen,
		func(s *dlSUT, a dlScrollArgs) error {
			cur := s.scrollCtrl.Offset()
			maxOff := s.scrollCtrl.MaxOffset()
			switch a.mode {
			case 0:
				s.scrollCtrl.JumpTo(cur + 1)
			case 1:
				s.scrollCtrl.JumpTo(max(0, cur-1))
			case 2:
				s.scrollCtrl.JumpTo(0)
			case 3:
				s.scrollCtrl.JumpTo(maxOff / 2)
			case 4:
				s.scrollCtrl.JumpTo(maxOff)
			case 5:
				s.p.ScrollPixels(ggui.Pt(60, 80), ggui.Pt(0, 23), ggui.Mods{})
			}
			if err := s.runFrame("Scroll"); err != nil {
				return err
			}
			if a.mutateRow {
				items := s.p.Read(s.items)
				if len(items) > 0 {
					rs := s.rowStates[items[0].Key]
					s.p.Set(rs.fill, dlPalette[a.colorIdx])
					if err := s.runFrame("Scroll+PaintRow"); err != nil {
						return err
					}
				}
			}
			// Also scroll WindowProbe to exercise FrameContained.
			delta := 14.0
			if a.mode%2 == 1 {
				delta = -14.0
			}
			s.wp.Trackpad(ggui.Pt(40, 50), ggui.Pt(0, delta))
			return s.stepWP(16*time.Millisecond, "Scroll-WP")
		},
		func(m *dlModel, _ dlScrollArgs, err error) error {
			m.Steps++
			return err
		},
	)

	listGen := homun.Custom(func(s *homun.Source) dlListArgs {
		return dlListArgs{
			op:     s.Draw(gen.IntRange(0, 8)),
			rowIdx: s.Draw(gen.IntRange(0, 7)),
		}
	})

	listRule := stateful.StaticRule("ListAndText", 5, listGen,
		func(s *dlSUT, a dlListArgs) error {
			cur := slices.Clone(s.p.Read(s.items))
			switch a.op {
			case 0: // reverse
				slices.Reverse(cur)
				s.p.Set(s.items, cur)
			case 1: // rotate left
				if len(cur) > 1 {
					cur = append(cur[1:], cur[0])
					s.p.Set(s.items, cur)
				}
			case 2: // swap two
				if len(cur) > 1 {
					i := a.rowIdx % len(cur)
					j := (i + 1) % len(cur)
					cur[i], cur[j] = cur[j], cur[i]
					s.p.Set(s.items, cur)
				}
			case 3: // add item
				if len(cur) < 8 {
					k := fmt.Sprintf("n%d", len(s.rowStates))
					s.ensureRowState(k, len(s.rowStates))
					cur = append(cur, dlItem{Key: k, Height: 34 + float64((a.rowIdx%3)*8), Clip: a.rowIdx%2 == 0, Overflow: a.rowIdx%2 == 1})
					s.p.Set(s.items, cur)
				}
			case 4: // remove item
				if len(cur) > 1 {
					i := a.rowIdx % len(cur)
					cur = slices.Delete(cur, i, i+1)
					s.p.Set(s.items, cur)
				}
			case 5: // empty <-> non-empty text transition
				if len(cur) > 0 {
					rs := s.rowStates[cur[a.rowIdx%len(cur)].Key]
					if s.p.Read(rs.text) == "" {
						s.p.Set(rs.text, "Restored text")
					} else {
						s.p.Set(rs.text, "")
					}
					s.emptyTextToggles++
				}
			case 6: // resize text
				if len(cur) > 0 {
					rs := s.rowStates[cur[a.rowIdx%len(cur)].Key]
					if s.p.Read(rs.textSize) < 14 {
						s.p.Set(rs.textSize, 17.0)
					} else {
						s.p.Set(rs.textSize, 10.0)
					}
				}
			case 7: // toggle If
				s.p.Set(s.showDetails, !s.p.Read(s.showDetails))
			case 8: // switch View
				s.p.Set(s.viewMode, s.p.Read(s.viewMode)+1)
			}
			return s.runFrame("ListAndText")
		},
		func(m *dlModel, _ dlListArgs, err error) error {
			m.Steps++
			return err
		},
	)

	openOverlayGen := homun.Custom(func(s *homun.Source) dlOverlayOpenArgs {
		return dlOverlayOpenArgs{
			kind:     s.Draw(gen.IntRange(0, 5)),
			colorIdx: s.Draw(gen.IntRange(0, len(dlPalette)-2)),
		}
	})

	type openOverlayRes struct {
		id    int
		layer ggui.OverlayLayer
		timed bool
		err   error
	}

	openOverlayRule := stateful.Rule("OpenOverlay", 5,
		func(_ dlModel) homun.Gen[dlOverlayOpenArgs] { return openOverlayGen },
		func(s *dlSUT, a dlOverlayOpenArgs) openOverlayRes {
			s.nextOvID++
			id := s.nextOvID
			col := dlPalette[a.colorIdx]
			var ov ggui.Overlay
			var layer ggui.OverlayLayer
			var timed bool
			switch a.kind {
			case 0:
				layer = ggui.LayerModal
				ov = ui.Dialog(fmt.Sprintf("Dialog %d", id),
					widget.Box(widget.Text("Body")).Pad(6).Fill(col).Radius(4),
				).Width(180)
			case 1:
				layer = ggui.LayerNotice
				timed = true
				ov = ui.Toast(fmt.Sprintf("Toast %d", id), "Notice detail").Duration(150 * time.Millisecond).Overlay()
			case 2:
				layer = ggui.LayerPopover
				ov = makeCustomOverlay(layer, false, false, col, fmt.Sprintf("PopOv %d", id))
			case 3:
				layer = ggui.LayerSheet
				ov = makeCustomOverlay(layer, true, true, col, fmt.Sprintf("Sheet %d", id))
			case 4:
				layer = ggui.LayerModal
				ov = makeCustomOverlay(layer, true, true, col, fmt.Sprintf("GlassModal %d", id))
			case 5:
				layer = ggui.LayerNotice
				ov = makeCustomOverlay(layer, false, false, col, fmt.Sprintf("Notice %d", id))
			}
			var handle ggui.OverlayHandle
			s.p.Do(func(u ggui.UI) {
				handle = u.Present(ov)
			})
			s.overlays[id] = handle
			err := s.runFrame("OpenOverlay")
			return openOverlayRes{id: id, layer: layer, timed: timed, err: err}
		},
		func(m *dlModel, _ dlOverlayOpenArgs, res openOverlayRes) error {
			m.Steps++
			if res.err != nil {
				return res.err
			}
			m.Overlays.Add(res.id)
			m.OverlayLayers[res.id] = res.layer
			m.OverlayTimed[res.id] = res.timed
			return nil
		},
		stateful.RuleOpts[dlModel, dlOverlayOpenArgs]{
			Pre: func(m dlModel, _ dlOverlayOpenArgs) bool { return m.Overlays.Len() < 4 },
		},
	)

	updateOverlayGen := homun.Custom(func(s *homun.Source) dlOverlayUpdateArgs {
		return dlOverlayUpdateArgs{
			layerIdx: s.Draw(gen.IntRange(0, len(dlLayers)-1)),
			modal:    s.Draw(gen.Bool()),
			scrim:    s.Draw(gen.Bool()),
			colorIdx: s.Draw(gen.IntRange(0, len(dlPalette)-2)),
		}
	})

	updateOverlayRule := stateful.BundleRule("UpdateOverlay", 5,
		func(m dlModel) stateful.Bundle[int] { return m.Overlays },
		func(_ int, _ dlModel) homun.Gen[dlOverlayUpdateArgs] { return updateOverlayGen },
		func(s *dlSUT, id int, a dlOverlayUpdateArgs) error {
			h, ok := s.overlays[id]
			if !ok || !h.Active() {
				return nil
			}
			nextLayer := dlLayers[a.layerIdx]
			ov := makeCustomOverlay(nextLayer, a.modal, a.scrim, dlPalette[a.colorIdx], fmt.Sprintf("Updated %d L%d", id, nextLayer))
			var updated bool
			s.p.Do(func(u ggui.UI) {
				updated = h.Update(u, ov)
			})
			if updated {
				s.overlayUpdates++
			}
			return s.runFrame("UpdateOverlay")
		},
		func(m *dlModel, id int, a dlOverlayUpdateArgs, err error) error {
			m.Steps++
			if err != nil {
				return err
			}
			nextLayer := dlLayers[a.layerIdx]
			if prev, ok := m.OverlayLayers[id]; ok && prev != nextLayer {
				sutRef.overlayLayerMoves++
			}
			m.OverlayLayers[id] = nextLayer
			m.OverlayTimed[id] = false
			return nil
		},
	)

	dismissOverlayGen := homun.Custom(func(s *homun.Source) dlOverlayDismissArgs {
		return dlOverlayDismissArgs{
			viaEscape:  s.Draw(gen.Bool()),
			paintAfter: s.Draw(gen.Bool()),
			colorIdx:   s.Draw(gen.IntRange(0, len(dlPalette)-1)),
		}
	})

	dismissOverlayRule := stateful.BundleRule("DismissOverlay", 5,
		func(m dlModel) stateful.Bundle[int] { return m.Overlays },
		func(_ int, _ dlModel) homun.Gen[dlOverlayDismissArgs] { return dismissOverlayGen },
		func(s *dlSUT, id int, a dlOverlayDismissArgs) error {
			h, ok := s.overlays[id]
			if ok && h.Active() {
				if a.viaEscape {
					// Escape dismisses topmost Esc-dismissible overlay; then dismiss target if still up.
					s.p.Key("escape")
				}
				if h.Active() {
					s.p.Do(func(ggui.UI) { h.Dismiss() })
				}
			}
			delete(s.overlays, id)
			if err := s.runFrame("DismissOverlay"); err != nil {
				return err
			}
			if a.paintAfter {
				// Immediately follow overlay dismissal with a Paint-only update to verify
				// backdrop & damaged underlying region repaint cleanly.
				s.p.Set(s.boxFill, dlPalette[a.colorIdx])
				return s.runFrame("DismissOverlay+Paint")
			}
			return nil
		},
		func(m *dlModel, id int, _ dlOverlayDismissArgs, err error) error {
			m.Steps++
			m.Overlays.Remove(id)
			delete(m.OverlayLayers, id)
			delete(m.OverlayTimed, id)
			return err
		},
	)

	togglePopoverRule := stateful.StaticRule("TogglePopover", 4, gen.Bool(),
		func(s *dlSUT, paintAfter bool) error {
			s.p.Set(s.popoverOpen, !s.p.Read(s.popoverOpen))
			if err := s.runFrame("TogglePopover"); err != nil {
				return err
			}
			if paintAfter {
				s.p.Set(s.edgeBoxFill, dlPalette[s.frameNum%len(dlPalette)])
				return s.runFrame("TogglePopover+Paint")
			}
			return nil
		},
		func(m *dlModel, _ bool, err error) error {
			m.PopoverOpen = !m.PopoverOpen
			m.Steps++
			return err
		},
	)

	svgGen := homun.Custom(func(s *homun.Source) dlSVGArgs {
		return dlSVGArgs{
			op:       s.Draw(gen.IntRange(0, 7)),
			sizeIdx:  s.Draw(gen.IntRange(0, 2)),
			colorIdx: s.Draw(gen.IntRange(0, len(dlPalette)-2)),
			capsMask: s.Draw(gen.IntRange(0, 7)),
		}
	})

	svgRule := stateful.StaticRule("SVGAndOffload", 6, svgGen,
		func(s *dlSUT, a dlSVGArgs) error {
			sizes := []float64{24, 48, 84}
			col := dlPalette[a.colorIdx]
			switch a.op {
			case 0: // toggle show/hide SVG
				next := !s.p.Read(s.showSVG)
				s.p.Set(s.showSVG, next)
				s.wp.Window().Post(func() { ggui.RunAction(ggui.SetTo(s.wpShowSVG, next)) })
			case 1: // resize SVG
				sz := sizes[a.sizeIdx]
				s.p.Set(s.svgSize, sz)
				s.wp.Window().Post(func() { ggui.RunAction(ggui.SetTo(s.wpSVGSize, sz)) })
			case 2: // recolor SVG
				s.p.Set(s.svgColor, col)
				s.wp.Window().Post(func() { ggui.RunAction(ggui.SetTo(s.wpSVGColor, col)) })
			case 3: // cover/uncover SVG to force offload refusal & recovery
				next := !s.p.Read(s.svgCover)
				s.p.Set(s.svgCover, next)
				s.wp.Window().Post(func() { ggui.RunAction(ggui.SetTo(s.wpSVGCover, next)) })
				if next {
					s.wpCoveredSeen = true
				}
			case 4: // toggle offload hook on/off
				s.setWPOffload(!s.wpOffloadOn, s.wpCaps)
				s.svgOffloadToggles++
				s.wp.Window().Repaint()
			case 5: // toggle MotionCaps bits
				caps := ggui.MotionCaps{
					Tracks:   a.capsMask&1 != 0,
					Frames:   a.capsMask&2 != 0,
					ClipFade: a.capsMask&4 != 0,
				}
				s.setWPOffload(true, caps)
				s.svgOffloadToggles++
				s.wp.Window().Repaint()
			case 6: // SVGController transport & node override
				switch a.sizeIdx {
				case 0:
					s.svgCtrl.Pause()
					s.wpSVGCtrl.Pause()
				case 1:
					s.svgCtrl.Play()
					s.wpSVGCtrl.Play()
					s.svgCtrl.ResetNodes()
					s.wpSVGCtrl.ResetNodes()
				case 2:
					s.svgCtrl.Seek(250 * time.Millisecond)
					s.svgCtrl.Node("dot").Fill(col)
					s.wpSVGCtrl.Node("dot").Fill(col)
				}
			case 7: // RepaintRect partial damage on WindowProbe (overlapping or beside SVG)
				if a.sizeIdx == 0 {
					s.wp.Window().RepaintRect(ggui.Rct(ggui.Pt(108, 45), ggui.Sz(64, 64)))
				} else {
					s.wp.Window().RepaintRect(ggui.Rct(ggui.Pt(112, 8), ggui.Sz(40, 24)))
				}
			}
			if err := s.runFrame("SVGAndOffload"); err != nil {
				return err
			}
			if err := s.stepWP(16*time.Millisecond, "SVGAndOffload-WP"); err != nil {
				return err
			}
			// If covered on WindowProbe, step once more so any retry/fallback settles and verify
			// zero active offload layers remain when hidden or covered!
			if a.op == 0 || a.op == 3 {
				if err := s.stepWP(16*time.Millisecond, "SVGAndOffload-WP-settle"); err != nil {
					return err
				}
			}
			return nil
		},
		func(m *dlModel, a dlSVGArgs, err error) error {
			m.Steps++
			switch a.op {
			case 0:
				m.ShowSVG = !m.ShowSVG
			case 3:
				m.SVGCover = !m.SVGCover
			case 4:
				m.OffloadEnabled = !m.OffloadEnabled
			case 5:
				m.OffloadEnabled = true
			}
			if err != nil {
				return err
			}
			// Verify offload visibility invariant on WindowProbe:
			// When SVG is hidden OR covered, no ghost offload layers may remain active!
			if (!m.ShowSVG || m.SVGCover) && len(sutRef.wpLayers) > 0 {
				return fmt.Errorf("SVG hidden=%v covered=%v but %d compositor offload layers remain active", !m.ShowSVG, m.SVGCover, len(sutRef.wpLayers))
			}
			return nil
		},
	)

	resizeScaleGen := homun.Custom(func(s *homun.Source) dlResizeScaleArgs {
		return dlResizeScaleArgs{
			doResize:   s.Draw(gen.Bool()),
			doScale:    s.Draw(gen.Bool()),
			winW:       s.Draw(gen.OneOf(160.0, 240.0, 340.0, 460.0)),
			winH:       s.Draw(gen.OneOf(180.0, 260.0, 340.0, 420.0)),
			scaleIdx:   s.Draw(gen.IntRange(0, len(dlScales)-1)),
			paintAfter: s.Draw(gen.Bool()),
			colorIdx:   s.Draw(gen.IntRange(0, len(dlPalette)-1)),
		}
	})

	resizeScaleRule := stateful.StaticRule("ResizeAndScale", 4, resizeScaleGen,
		func(s *dlSUT, a dlResizeScaleArgs) error {
			if !a.doResize && !a.doScale {
				a.doScale = true
			}
			if a.doResize {
				s.winSize = ggui.Sz(a.winW, a.winH)
				s.p.Resize(s.winSize)
				s.resizeCount++
			}
			if a.doScale {
				s.scale = dlScales[a.scaleIdx]
				s.p.SetScale(s.scale)
				s.scaleChanges++
			}
			s.syncImage()
			if err := s.runFrame("ResizeAndScale"); err != nil {
				return err
			}
			if a.paintAfter {
				s.p.Set(s.boxFill, dlPalette[a.colorIdx])
				s.p.Set(s.tfFill, dlPalette[(a.colorIdx+1)%len(dlPalette)])
				return s.runFrame("ResizeAndScale+Paint")
			}
			return nil
		},
		func(m *dlModel, a dlResizeScaleArgs, err error) error {
			m.Steps++
			if a.doResize {
				m.WinSize = ggui.Sz(a.winW, a.winH)
			}
			if a.doScale {
				m.Scale = dlScales[a.scaleIdx]
			}
			return err
		},
	)

	timePtrGen := homun.Custom(func(s *homun.Source) dlTimePointerArgs {
		return dlTimePointerArgs{
			dtMs:    s.Draw(gen.OneOf(16, 50, 160)),
			movePtr: s.Draw(gen.Bool()),
			px:      s.Draw(gen.FloatRange(0.0, 320.0)),
			py:      s.Draw(gen.FloatRange(0.0, 320.0)),
		}
	})

	timePtrRule := stateful.StaticRule("AdvanceAndPointer", 4, timePtrGen,
		func(s *dlSUT, a dlTimePointerArgs) error {
			dt := time.Duration(a.dtMs) * time.Millisecond
			if a.movePtr {
				s.p.Move(ggui.Pt(a.px, a.py))
				s.wp.Move(ggui.Pt(min(a.px, 270), min(a.py, 210)))
			}
			// Advance Probe clock (driving animations and Toast expiry) under strict oracle.
			svgWasPlaying := s.p.Read(s.showSVG) && s.svgCtrl.Playing()
			svgPrevT := s.svgCtrl.Time()
			var err error
			func() {
				s.frameNum++
				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf("Advance(%v) panicked: %v", dt, r)
					}
				}()
				s.p.Advance(dt)
			}()
			if err != nil {
				return err
			}
			if svgWasPlaying && dt >= 40*time.Millisecond && s.svgCtrl.Playing() && s.svgCtrl.Time() == svgPrevT {
				return fmt.Errorf("Advance(%v): on-screen animated SVG playhead stalled at %v", dt, svgPrevT)
			}
			if diags := s.p.Diagnostics(); len(diags) > 0 {
				return fmt.Errorf("Advance unexpected diagnostic: %s", diags[0].String())
			}
			return s.stepWP(dt, "Advance-WP")
		},
		func(m *dlModel, _ dlTimePointerArgs, err error) error {
			m.Steps++
			// Prune any timed overlays that expired during Advance from our live handle bundle.
			if sutRef != nil {
				for id, h := range sutRef.overlays {
					if !h.Active() {
						m.Overlays.Remove(id)
						delete(m.OverlayLayers, id)
						delete(m.OverlayTimed, id)
						delete(sutRef.overlays, id)
					}
				}
			}
			return err
		},
	)

	stateful.Property(stateful.Config[*dlSUT, dlModel]{
		NewSUT: func() *dlSUT {
			sutRef = newDLSUT(cfg)
			return sutRef
		},
		CloseSUT: func(s *dlSUT) {
			s.close()
			if live := s.p.LiveComputations(); live != 0 {
				// Report leaked computations as a property failure.
				t.Fatalf("Probe leaked %d live computations after Close", live)
			}
		},
		NewModel: func() dlModel {
			return dlModel{
				OverlayLayers:  make(map[int]ggui.OverlayLayer),
				OverlayTimed:   make(map[int]bool),
				OuterOpacity:   1.0,
				InnerOpacity:   1.0,
				ShowSVG:        true,
				OffloadEnabled: true,
				Scale:          cfg.scale,
				WinSize:        ggui.Sz(cfg.winW, cfg.winH),
				ItemCount:      5,
			}
		},
		MaxSteps: 16,
		Actions: []stateful.ActionSpec[*dlSUT, dlModel]{
			paintOnlyRule,
			transformRule,
			opacityRule,
			effectsRule,
			scrollRule,
			listRule,
			openOverlayRule,
			updateOverlayRule,
			dismissOverlayRule,
			togglePopoverRule,
			svgRule,
			resizeScaleRule,
			timePtrRule,
		},
		CheckInvariant: func(s *dlSUT, _ dlModel) error {
			if diags := s.p.Diagnostics(); len(diags) > 0 {
				var msgs []string
				for _, d := range diags {
					msgs = append(msgs, d.String())
				}
				return fmt.Errorf("unexpected diagnostics: %s", strings.Join(msgs, "; "))
			}
			return nil
		},
		AfterStep: func(t *homun.T, s *dlSUT, m dlModel) {
			score := float64(s.partialFrames*3 + s.multiDamageFrames*6 + s.overlayUpdates*4 + s.overlayLayerMoves*6 + m.Overlays.Len()*3)
			t.TargetNamed("compositing_depth", score)
		},
	})(t)

	if sutRef != nil {
		t.Cover("partial_paint_engaged", 35, sutRef.partialFrames > 0)
		t.Cover("multi_damage_partial", 10, sutRef.multiDamageFrames > 0)
		t.Cover("overlay_update_in_place", 5, sutRef.overlayUpdates > 0)
		t.Cover("svg_offload_active", 35, sutRef.wpOffloadSeen)
		t.Cover("wp_partial_or_contained", 20, sutRef.wpPartialSeen || sutRef.wpContainSeen)
		t.Cover("scale_or_resize_interleaved", 15, sutRef.scaleChanges > 0 || sutRef.resizeCount > 0)
		t.Classify("use_image", sutRef.useImage)
		t.Classify("overlay_layer_moved", sutRef.overlayLayerMoves > 0)
		t.Classify("empty_text_toggled", sutRef.emptyTextToggles > 0)
		t.Classify("opacity_zero_to_half", sutRef.opacityZeroToHalf > 0)
		t.Classify("svg_covered_refusal", sutRef.wpCoveredSeen)
	}
}

// TestDamageSVGPartialOffloadHomun stresses non-strict partial-paint interaction
// with animated SVGWidget playheads (where Probe.Strict's second unclipped
// reference pass cannot mask transient damage-clip side effects) alongside
// WindowProbe damage/offload transitions.
func TestDamageSVGPartialOffloadHomun(t *testing.T) {
	homun.Check(t, propDamageSVGPartialOffload,
		homun.WithPropID("damage_svg_partial_offload"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(45),
	)
}

func propDamageSVGPartialOffload(t *homun.T) {
	type svgSUT struct {
		p       *ggui.Probe
		nearCol *ggui.StateValue[color.Color]
		ctrl    *widget.SVGController
		partial int
	}
	type svgModel struct {
		elapsed time.Duration
	}

	var sutRef *svgSUT
	stateful.Property(stateful.Config[*svgSUT, svgModel]{
		NewSUT: func() *svgSUT {
			ctrl := new(widget.SVGController)
			var near *ggui.StateValue[color.Color]
			p := ggui.ProbeBuilder(func() ggui.Widget {
				near = ggui.State[color.Color](dlPalette[0])
				// Place nearBox 8px from animSVG (< damageReach=48px) so a partial
				// paint of nearBox visits animSVG with a transient damage clip that
				// misses animSVG's rect.
				return widget.Box(
					widget.Row(
						widget.EmptyBox().Size(24, 24).BindFill(near).Radius(2),
						widget.SVG(dlAnimDoc).Size(44, 44).Controller(ctrl).AutoPlay(true).Key("partial-svg"),
					).Gap(8),
				).Pad(8).Fill(color.White)
			}, ggui.Sz(220, 120))
			p.Advance(0) // pin clock and anchor playhead
			sutRef = &svgSUT{p: p, nearCol: near, ctrl: ctrl}
			return sutRef
		},
		CloseSUT: func(s *svgSUT) {
			s.p.Close()
		},
		NewModel: func() svgModel { return svgModel{} },
		MaxSteps: 10,
		Actions: []stateful.ActionSpec[*svgSUT, svgModel]{
			stateful.StaticRule("PartialSiblingFill", 5, gen.IntRange(0, len(dlPalette)-2),
				func(s *svgSUT, idx int) error {
					s.p.Set(s.nearCol, dlPalette[idx])
					s.p.Advance(16 * time.Millisecond)
					if len(s.p.LastPaintDamage()) > 0 {
						s.partial++
					}
					return nil
				},
				func(_ *svgModel, _ int, err error) error { return err },
			),
			stateful.StaticRule("AdvanceClock", 5, gen.OneOf(50, 100, 150),
				func(s *svgSUT, dtMs int) error {
					dt := time.Duration(dtMs) * time.Millisecond
					before := s.ctrl.Time()
					s.p.Advance(dt)
					after := s.ctrl.Time()
					if after == before {
						return fmt.Errorf("on-screen animated SVG playhead stalled at %v across Advance(%v) after %d partial sibling paints", before, dt, s.partial)
					}
					return nil
				},
				func(m *svgModel, dtMs int, err error) error {
					m.elapsed += time.Duration(dtMs) * time.Millisecond
					return err
				},
			),
		},
	})(t)

	if sutRef != nil {
		t.Cover("svg_sibling_partial_paint", 30, sutRef.partial > 0)
	}
}

// TestDamageLayersStrictRegressions pins every shrunk homun replay token mined
// during the damage/compositing/offload campaign as a permanent regression guard.
func TestDamageLayersStrictRegressions(t *testing.T) {
	t.Run("probe_strict_retained_motion_snapshot", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:7:56e0b0c0a03f5dd2:00000000010900",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("probe_strict_dialog_trap_focus_ordering", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:11:24c9899174633e33:0000000001090001060000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("overflow_ancestor_transform_partial_skip", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:11:437687390f6d2925:0000000001000d00000000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("overlapping_nil_to_fill_partial_vis_merge", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:18:6962864bafe4c11a:0000000001000b0000000001000c00000000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("svg_partial_damage_clip_playhead_stall", func(t *testing.T) {
		homun.Replay(t, "v1:96355d55:6:a0e54444ee937f00:010000010100",
			propDamageSVGPartialOffload, homun.WithPropID("damage_svg_partial_offload"))
	})
	t.Run("popup_track_focus_before_anchor_semantics", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:15:9549c8594f99d64f:000000000109000106000001050000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("off_window_paint_dep_after_partial_paint", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:18:6962864bafe4c11a:000000000100000000000001000600000000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
	t.Run("clipped_in_window_paint_dep_repeated", func(t *testing.T) {
		homun.Replay(t, "v1:fe01effe:18:6962864bafe4c11a:000200000100060000000001000600000000",
			propDamageLayersStrict, homun.WithPropID("damage_layers_strict_stateful"))
	})
}
