//go:build js

// Package ime drives the platform's input method for ggui's text widgets.
// The browser keeps exp/textinput's backend, which composes in a hidden text
// area; the desktop build drives ggwd's ordered IME events directly.
package ime

import "github.com/ironpark/ggwd/exp/textinput"

// Rebase syncs the active session and hidden textarea with new surrounding text.
func Rebase(c *Composer, before, after string) { textinput.Rebase(c, before, after) }

// Disable ends text input for frames where no editable widget remains
// focused in scope.
func Disable() { textinput.Disable() }

type (
	Composer       = textinput.Composer
	SessionOptions = textinput.SessionOptions
	Composition    = textinput.Composition
	Commit         = textinput.Commit
)
