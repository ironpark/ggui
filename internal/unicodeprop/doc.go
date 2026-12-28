// Package unicodeprop provides a zero-dependency, L1-resident Unicode property
// lookup engine together with direct single-pass UTF-8 implementations of
// UAX #29 extended grapheme cluster segmentation, UAX #14 line breaking, and
// emoji presentation classification.
//
// All code point properties are packed into a 16-bit [Props] value stored in a
// pointer-free, overlap-packed two-stage flat array trie generated directly
// from Unicode 17.0.0 data. [Lookup] resolves any BMP or SMP code point
// (U+0000..U+1FFFF) in two array loads with zero allocations and no locks.
//
// [NextGrapheme], [PrevGrapheme], [AppendGraphemeBounds], and
// [AppendLineBreaks] stream directly over UTF-8 strings without allocating
// intermediate rune slices, break-attribute buffers, or global caches.
package unicodeprop
