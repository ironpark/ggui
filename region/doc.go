// Package region provides zero-dependency, pointer-free canonical Y-X banded
// 2D rectangle sets for exact damage tracking, clipping, native-view hole
// subtraction, and multi-rectangle containment queries.
//
// It offers two complementary region types sharing the same Pixman / Skia
// SkRegion canonical representation:
//
//   - [IntRegion]: integer half-open rectangles backed by a flat
//     []image.Rectangle slice, paired with [IntScratch] for zero-allocation
//     steady-state operations.
//   - [Region]: float64 half-open rectangles backed by a flat []Box slice
//     (matching bvh.Box's 32-byte field layout), paired with [Scratch] for
//     zero-allocation steady-state operations.
//
// # Canonical Y-X Banded Invariant
//
// Every region maintains a unique canonical partition of its 2D point set:
//
//  1. Every stored rectangle is strictly non-empty (MinX < MaxX and
//     MinY < MaxY, with finite coordinates for [Region]).
//  2. Rectangles are grouped into strictly ascending, non-overlapping Y-bands
//     [y0, y1) where all rectangles in a band share identical MinY and MaxY.
//  3. Within each Y-band, X-spans are strictly ascending and separated
//     (prev.MaxX < cur.MinX); overlapping or touching spans coalesce.
//  4. Vertically adjacent touching bands (prev.MaxY == cur.MinY) with
//     identical X-span lists coalesce into a single band.
//
// Because this canonical form is mathematically unique for any finite union of
// half-open axis-aligned rectangles, [IntRegion.Equal] and [Region.Equal] are
// exact slice comparisons, [IntRegion.Area] and [Region.Area] are exact
// disjoint sums, point queries run in O(log N), rectangle containment and
// overlap queries run in O(log N + k), and all set-algebra operations
// (Union, Subtract, Intersect, Xor) run via O(N + M) sweep-line merges.
package region
