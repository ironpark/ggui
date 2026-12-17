package ggui

import (
	"image"
	"math"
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

// subtractRects returns a deterministic slice of pairwise-disjoint, non-empty
// rectangles covering exactly the points in base that lie outside every rect
// in occluders.
func subtractRects(base image.Rectangle, occluders []image.Rectangle) []image.Rectangle {
	if base.Empty() {
		return nil
	}
	cur := []image.Rectangle{base}
	var next []image.Rectangle
	for _, occ := range occluders {
		if occ.Empty() {
			continue
		}
		if !occ.Overlaps(base) {
			continue
		}
		next = next[:0]
		for _, r := range cur {
			inter := r.Intersect(occ)
			if inter.Empty() {
				next = append(next, r)
				continue
			}
			// Top band above inter (full width of r).
			if r.Min.Y < inter.Min.Y {
				next = append(next, image.Rect(r.Min.X, r.Min.Y, r.Max.X, inter.Min.Y))
			}
			// Bottom band below inter (full width of r).
			if inter.Max.Y < r.Max.Y {
				next = append(next, image.Rect(r.Min.X, inter.Max.Y, r.Max.X, r.Max.Y))
			}
			// Left band beside inter (height of inter).
			if r.Min.X < inter.Min.X {
				next = append(next, image.Rect(r.Min.X, inter.Min.Y, inter.Min.X, inter.Max.Y))
			}
			// Right band beside inter (height of inter).
			if inter.Max.X < r.Max.X {
				next = append(next, image.Rect(inter.Max.X, inter.Min.Y, r.Max.X, inter.Max.Y))
			}
		}
		cur, next = next, cur
		if len(cur) == 0 {
			return nil
		}
	}
	return cur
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
