package hotkey

import "github.com/ironpark/ggwd"

// darwinKeycodes maps ggwd.Key to macOS Carbon virtual keycodes (kVK_* from
// HIToolbox/Events.h).
var darwinKeycodes = map[ggwd.Key]uint32{
	// Letters (ANSI).
	ggwd.KeyA: 0x00,
	ggwd.KeyS: 0x01,
	ggwd.KeyD: 0x02,
	ggwd.KeyF: 0x03,
	ggwd.KeyH: 0x04,
	ggwd.KeyG: 0x05,
	ggwd.KeyZ: 0x06,
	ggwd.KeyX: 0x07,
	ggwd.KeyC: 0x08,
	ggwd.KeyV: 0x09,
	ggwd.KeyB: 0x0B,
	ggwd.KeyQ: 0x0C,
	ggwd.KeyW: 0x0D,
	ggwd.KeyE: 0x0E,
	ggwd.KeyR: 0x0F,
	ggwd.KeyY: 0x10,
	ggwd.KeyT: 0x11,
	ggwd.KeyO: 0x1F,
	ggwd.KeyU: 0x20,
	ggwd.KeyI: 0x22,
	ggwd.KeyP: 0x23,
	ggwd.KeyL: 0x25,
	ggwd.KeyJ: 0x26,
	ggwd.KeyK: 0x28,
	ggwd.KeyN: 0x2D,
	ggwd.KeyM: 0x2E,

	// Digits.
	ggwd.KeyDigit1: 0x12,
	ggwd.KeyDigit2: 0x13,
	ggwd.KeyDigit3: 0x14,
	ggwd.KeyDigit4: 0x15,
	ggwd.KeyDigit6: 0x16,
	ggwd.KeyDigit5: 0x17,
	ggwd.KeyDigit9: 0x19,
	ggwd.KeyDigit7: 0x1A,
	ggwd.KeyDigit8: 0x1C,
	ggwd.KeyDigit0: 0x1D,

	// Punctuation.
	ggwd.KeyEqual:         0x18,
	ggwd.KeyMinus:         0x1B,
	ggwd.KeyBracketRight:  0x1E,
	ggwd.KeyBracketLeft:   0x21,
	ggwd.KeyQuote:         0x27,
	ggwd.KeySemicolon:     0x29,
	ggwd.KeyBackslash:     0x2A,
	ggwd.KeyComma:         0x2B,
	ggwd.KeySlash:         0x2C,
	ggwd.KeyPeriod:        0x2F,
	ggwd.KeyBackquote:     0x32,
	ggwd.KeyIntlBackslash: 0x0A,

	// Editing / navigation / control.
	ggwd.KeyEnter:       0x24,
	ggwd.KeyTab:         0x30,
	ggwd.KeySpace:       0x31,
	ggwd.KeyBackspace:   0x33, // kVK_Delete
	ggwd.KeyEscape:      0x35,
	ggwd.KeyContextMenu: 0x6E,
	ggwd.KeyHome:        0x73,
	ggwd.KeyPageUp:      0x74,
	ggwd.KeyDelete:      0x75, // kVK_ForwardDelete
	ggwd.KeyEnd:         0x77,
	ggwd.KeyPageDown:    0x79,
	ggwd.KeyArrowLeft:   0x7B,
	ggwd.KeyArrowRight:  0x7C,
	ggwd.KeyArrowDown:   0x7D,
	ggwd.KeyArrowUp:     0x7E,

	// Function keys (F1..F20).
	ggwd.KeyF1:  0x7A,
	ggwd.KeyF2:  0x78,
	ggwd.KeyF3:  0x63,
	ggwd.KeyF4:  0x76,
	ggwd.KeyF5:  0x60,
	ggwd.KeyF6:  0x61,
	ggwd.KeyF7:  0x62,
	ggwd.KeyF8:  0x64,
	ggwd.KeyF9:  0x65,
	ggwd.KeyF10: 0x6D,
	ggwd.KeyF11: 0x67,
	ggwd.KeyF12: 0x6F,
	ggwd.KeyF13: 0x69,
	ggwd.KeyF14: 0x6B,
	ggwd.KeyF15: 0x71,
	ggwd.KeyF16: 0x6A,
	ggwd.KeyF17: 0x40,
	ggwd.KeyF18: 0x4F,
	ggwd.KeyF19: 0x50,
	ggwd.KeyF20: 0x5A,

	// Numpad.
	ggwd.KeyNumpadDecimal:  0x41,
	ggwd.KeyNumpadMultiply: 0x43,
	ggwd.KeyNumpadAdd:      0x45,
	ggwd.KeyNumpadDivide:   0x4B,
	ggwd.KeyNumpadEnter:    0x4C,
	ggwd.KeyNumpadSubtract: 0x4E,
	ggwd.KeyNumpadEqual:    0x51,
	ggwd.KeyNumpad0:        0x52,
	ggwd.KeyNumpad1:        0x53,
	ggwd.KeyNumpad2:        0x54,
	ggwd.KeyNumpad3:        0x55,
	ggwd.KeyNumpad4:        0x56,
	ggwd.KeyNumpad5:        0x57,
	ggwd.KeyNumpad6:        0x58,
	ggwd.KeyNumpad7:        0x59,
	ggwd.KeyNumpad8:        0x5B,
	ggwd.KeyNumpad9:        0x5C,
}

func darwinKeycode(k ggwd.Key) (uint32, bool) {
	code, ok := darwinKeycodes[k]
	return code, ok
}
