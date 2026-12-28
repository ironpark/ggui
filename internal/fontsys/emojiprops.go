package fontsys

// Text is classified here by Unicode's emoji properties, backed by
// internal/unicodeprop's flat O(1) Unicode 17.0 property trie, so the text
// renderer can hand an emoji grapheme to the emoji font and leave everything
// else to the text face.

import "github.com/ironpark/ggui/internal/unicodeprop"

// MayHoldEmoji reports whether s may hold a grapheme IsEmojiCluster takes for an
// emoji, cheaply, so that text without one needs no cluster walk.
func MayHoldEmoji(s string) bool {
	return unicodeprop.MayHoldEmoji(s)
}

// IsEmojiCluster reports whether the grapheme cluster s renders as an emoji: a
// keycap sequence, an emoji-capable code point with the emoji variation
// selector, or a code point that presents as emoji by default. U+FE0E asks
// for text presentation and wins.
func IsEmojiCluster(s string) bool {
	return unicodeprop.IsEmojiCluster(s)
}
