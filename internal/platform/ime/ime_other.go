//go:build js

// Package ime adapts ggfx's event-based desktop IME. The browser
// keeps exp/textinput's backend, which composes in a hidden text area.
package ime

import "github.com/ironpark/ggwd/exp/textinput"

// Rebase syncs the active session and hidden textarea with new surrounding text.
func Rebase(c *Composer, before, after string) { textinput.Rebase(c, before, after) }

type (
	Composer       = textinput.Composer
	SessionOptions = textinput.SessionOptions
	Composition    = textinput.Composition
	Commit         = textinput.Commit
)
