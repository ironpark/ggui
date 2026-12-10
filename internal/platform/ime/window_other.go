//go:build js

package ime

import (
	"image"

	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/exp/textinput"
)

func WithWindow(*ggwd.Window) func()  { return func() {} }
func CloseWindow(*ggwd.Window)        {}
func WindowEnabled(*ggwd.Window) bool { return false }
func HandleEvent(ggwd.Event) bool     { return false }
func UpdateCaret(image.Rectangle)     {}
func SetCaret(image.Rectangle, bool)  {}
func Disable()                        { textinput.Disable() }
func Composing() bool                 { return false }
