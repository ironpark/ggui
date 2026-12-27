// Package bvh provides cache-friendly, zero-allocation 2D bounding volume
// hierarchies for UI hit-testing, partial-repaint culling, and general 2D
// spatial indexing.
//
// It offers two complementary data structures:
//
//   - [OrderedIndex] and [Ordered]: an order-preserving 4-wide AABB tree built
//     bottom-up in O(N) without sorting. It preserves exact item index order so
//     point queries can traverse topmost-first (descending) and box queries can
//     traverse in exact paint order (ascending), with per-node bitmasks for
//     O(1) flag pruning and unskippable-item tracking.
//   - [Tree]: a generic dynamic and bulk-buildable 2D spatial BVH for unordered
//     2D scenes (node graphs, infinite canvases, collision detection, raycasts,
//     and nearest-neighbor search), backed by a pointer-free flat arena with
//     generational handles, fattened AABBs, and surface-area-guided rotations.
package bvh
