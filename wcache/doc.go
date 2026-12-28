// Package wcache provides a zero-dependency, flat-arena, weighted, pin-aware
// S3-FIFO cache eviction engine.
//
// It is designed as a shared cache core for GPU textures, rasterized SVG
// surfaces, decoded images, and shaped text caches without per-entry heap
// allocations or GC pointer-chasing overhead:
//
//   - Flat Arena Storage: entries reside in a contiguous slice indexed by
//     [Handle] (uint32, 0 = invalid) with an intrusive uint32 free list.
//   - Weighted S3-FIFO Eviction: newly inserted entries enter a small
//     probation ring (~10% of budget) and promote to a CLOCK-style main ring
//     (~90% of budget) when accessed; entries evicted from probation record
//     only their 64-bit hash (via [hash/maphash.Comparable]) in a pointer-free
//     ghost filter so re-accessed keys bypass probation and one-hit scan bursts
//     cannot evict the hot working set.
//   - Zero-Alloc Hit Path: [Cache.Get] and [Cache.Touch] perform a saturating
//     2-bit frequency increment and timestamp stamp without pointer relinks or
//     allocations.
//   - Reference-Counted Pinning: entries with refs > 0 ([Cache.PutPinned],
//     [Cache.Pin], [Cache.GetOrPin]) are never evicted and are skipped off the
//     eviction rings in O(1) amortized time.
//   - Intrusive Owner Chains: entries sharing a non-zero uint64 owner ID are
//     linked through flat uint32 arena indices, supporting O(1) amortized
//     per-owner capping (MaxPerOwner) and O(owned) bulk removal
//     ([Cache.DeleteOwner], [Cache.DeleteUnpinnedOwner]).
//   - Logical Tick & In-Flight Protection: optional [Cache.SetTick],
//     Config.MinEvictAge, and [Cache.EvictOlderThan] protect recently accessed
//     entries (such as in-flight GPU frames) and sweep aged entries without
//     allocating.
//
// Cache is not safe for concurrent use without external synchronization.
package wcache
