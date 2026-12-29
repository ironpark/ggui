package ggui

import (
	"image"
	"math"
	"slices"

	"github.com/ironpark/ggui/region"
)

// rectToImageRect converts a logical Rect to a snapped integer image.Rectangle.
// Empty or inverted rects return the zero image.Rectangle.
func rectToImageRect(r Rect) image.Rectangle {
	if r.Empty() {
		return image.Rectangle{}
	}
	x0 := int(math.Floor(r.Origin.X))
	y0 := int(math.Floor(r.Origin.Y))
	x1 := int(math.Ceil(r.Origin.X + r.Size.W))
	y1 := int(math.Ceil(r.Origin.Y + r.Size.H))
	if x1 <= x0 || y1 <= y0 {
		return image.Rectangle{}
	}
	return image.Rect(x0, y0, x1, y1)
}

// snapDeviceRect converts a logical Rect to physical device pixels using one
// consistent floor/ceil rule so punched holes and native bounds align at
// fractional display scales without 1px seams.
func snapDeviceRect(r Rect, scale float64) image.Rectangle {
	if r.Empty() || !(scale > 0) {
		return image.Rectangle{}
	}
	x0 := int(math.Floor(r.Origin.X * scale))
	y0 := int(math.Floor(r.Origin.Y * scale))
	x1 := int(math.Ceil((r.Origin.X + r.Size.W) * scale))
	y1 := int(math.Ceil((r.Origin.Y + r.Size.H) * scale))
	if x1 <= x0 || y1 <= y0 {
		return image.Rectangle{}
	}
	return image.Rect(x0, y0, x1, y1)
}

// slotPixels is the size of a slot of bounds r in device pixels. It does not
// depend on where r lies, so that a view is not asked for another size as it
// scrolls.
func slotPixels(r Rect, scale float64) image.Point {
	return image.Pt(max(int(snapPx(r.Size.W*scale)), 1), max(int(snapPx(r.Size.H*scale)), 1))
}

// subtractRects returns a canonical, coalesced Y-X banded slice of pairwise-
// disjoint, non-empty rectangles covering exactly the points in base that lie
// outside every rect in occluders.
func subtractRects(base image.Rectangle, occluders []image.Rectangle) []image.Rectangle {
	if base.Empty() {
		return nil
	}
	var reg region.IntRegion
	reg.SubtractRects(base, occluders, nil)
	if reg.Empty() {
		return nil
	}
	return slices.Clone(reg.Rects())
}

// subtractRectsWith runs canonical Y-X banded subtraction reusing reg and
// scratch buffers (0 allocations when warm).
func subtractRectsWith(reg *region.IntRegion, scratch *region.IntScratch, base image.Rectangle, occluders []image.Rectangle) []image.Rectangle {
	reg.SubtractRects(base, occluders, scratch)
	return reg.Rects()
}

func pointInImageRects(pt Point, rects []image.Rectangle) bool {
	if len(rects) == 0 {
		return false
	}
	p := image.Pt(int(math.Floor(pt.X)), int(math.Floor(pt.Y)))
	for _, r := range rects {
		if p.In(r) {
			return true
		}
	}
	return false
}
