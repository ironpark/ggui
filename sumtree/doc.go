// Package sumtree provides cache-friendly, zero-dependency augmented B+Trees
// for UI virtualization, text editing, line-layout indexing, and hierarchical
// tree views.
//
// It offers four focused data structures:
//
//   - [ExtentTree]: a pointer-free, sparse RLE + dense 32-slot variable-height
//     prefix-sum and marker B+Tree. Unmeasured rows are run-length encoded
//     inline in child handles (1,000,000 unmeasured rows use < 1 KB of memory),
//     estimate and gap are folded analytically in O(1), and parent summaries are
//     recomputed bottom-up on every mutation for zero floating-point drift.
//   - [Rope]: a persistent Copy-on-Write UTF-8 text B+Tree with 256–1024 byte
//     leaf chunks that never split UTF-8 rune boundaries or CRLF pairs. Every
//     node aggregates byte length, hard line-break count (matching UAX #14 hard
//     breaks), and UTF-16 code-unit length, with O(1) structural-sharing Clone
//     for undo/redo snapshots.
//   - [LineTree]: a pointer-free augmented visual-line B+Tree storing relative
//     per-hard-line metrics (byte length, visual line count, max width, opaque
//     handle) with O(log L) splices, updates, and byte/visual-line lookups and
//     zero O(L) tail-offset shifts.
//   - [VisTree]: a pointer-free order-statistic visible-span B+Tree over sorted
//     disjoint half-open pre-order node ranges [Lo, Hi), supporting O(log V)
//     rank/select queries and O(log V + detached) collapse/expand range
//     detachment and re-insertion that preserves nested collapsed state.
package sumtree
