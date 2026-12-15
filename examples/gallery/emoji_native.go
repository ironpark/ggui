//go:build !js

package main

import "github.com/ironpark/ggui"

// setupEmojiFont leaves the platform's own color emoji font in place.
func setupEmojiFont(ggui.Build) {}
