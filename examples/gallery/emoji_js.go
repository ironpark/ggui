package main

import (
	"log"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/fonts/webfont"
)

func setupEmojiFont(b ggui.Build) {
	font := ggui.Resource(func(ggui.Read) string {
		return "assets/NotoColorEmoji.ttf?v=15671215ab76"
	}, webfont.Load)
	b.Effect(func(r ggui.Read) ggui.Cleanup {
		state := r.Get(font)
		switch state.Status {
		case ggui.Ready:
			ggui.SetEmojiFont(state.Value)
		case ggui.Failed:
			log.Printf("load emoji font: %v", state.Err)
		}
		return nil
	})
}
