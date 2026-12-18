//go:build darwin && !ios

package webview

import "github.com/ironpark/ggwd"

// NSEventModifierFlags bits matching AppKit.
const (
	nsEventModifierFlagShift   = 1 << 17
	nsEventModifierFlagControl = 1 << 18
	nsEventModifierFlagOption  = 1 << 19
	nsEventModifierFlagCommand = 1 << 20
)

// macKeyTable maps macOS virtual key codes (NSEvent.keyCode) to ggwd.Key,
// matching ggwd/internal/glfw/cocoa_init_darwin.go 1:1. It is a map rather
// than an array because ggwd.KeyA is the zero Key: a key code missing from the
// table (0x3F, Fn) must read as absent, not as KeyA.
var macKeyTable = map[uint16]ggwd.Key{
	0x00: ggwd.KeyA,
	0x01: ggwd.KeyS,
	0x02: ggwd.KeyD,
	0x03: ggwd.KeyF,
	0x04: ggwd.KeyH,
	0x05: ggwd.KeyG,
	0x06: ggwd.KeyZ,
	0x07: ggwd.KeyX,
	0x08: ggwd.KeyC,
	0x09: ggwd.KeyV,
	0x0A: ggwd.KeyIntlBackslash,
	0x0B: ggwd.KeyB,
	0x0C: ggwd.KeyQ,
	0x0D: ggwd.KeyW,
	0x0E: ggwd.KeyE,
	0x0F: ggwd.KeyR,
	0x10: ggwd.KeyY,
	0x11: ggwd.KeyT,
	0x12: ggwd.KeyDigit1,
	0x13: ggwd.KeyDigit2,
	0x14: ggwd.KeyDigit3,
	0x15: ggwd.KeyDigit4,
	0x16: ggwd.KeyDigit6,
	0x17: ggwd.KeyDigit5,
	0x18: ggwd.KeyEqual,
	0x19: ggwd.KeyDigit9,
	0x1A: ggwd.KeyDigit7,
	0x1B: ggwd.KeyMinus,
	0x1C: ggwd.KeyDigit8,
	0x1D: ggwd.KeyDigit0,
	0x1E: ggwd.KeyBracketRight,
	0x1F: ggwd.KeyO,
	0x20: ggwd.KeyU,
	0x21: ggwd.KeyBracketLeft,
	0x22: ggwd.KeyI,
	0x23: ggwd.KeyP,
	0x24: ggwd.KeyEnter,
	0x25: ggwd.KeyL,
	0x26: ggwd.KeyJ,
	0x27: ggwd.KeyQuote,
	0x28: ggwd.KeyK,
	0x29: ggwd.KeySemicolon,
	0x2A: ggwd.KeyBackslash,
	0x2B: ggwd.KeyComma,
	0x2C: ggwd.KeySlash,
	0x2D: ggwd.KeyN,
	0x2E: ggwd.KeyM,
	0x2F: ggwd.KeyPeriod,
	0x30: ggwd.KeyTab,
	0x31: ggwd.KeySpace,
	0x32: ggwd.KeyBackquote,
	0x33: ggwd.KeyBackspace,
	0x35: ggwd.KeyEscape,
	0x36: ggwd.KeyMetaRight,
	0x37: ggwd.KeyMetaLeft,
	0x38: ggwd.KeyShiftLeft,
	0x39: ggwd.KeyCapsLock,
	0x3A: ggwd.KeyAltLeft,
	0x3B: ggwd.KeyControlLeft,
	0x3C: ggwd.KeyShiftRight,
	0x3D: ggwd.KeyAltRight,
	0x3E: ggwd.KeyControlRight,
	0x40: ggwd.KeyF17,
	0x41: ggwd.KeyNumpadDecimal,
	0x43: ggwd.KeyNumpadMultiply,
	0x45: ggwd.KeyNumpadAdd,
	0x47: ggwd.KeyNumLock,
	0x4B: ggwd.KeyNumpadDivide,
	0x4C: ggwd.KeyNumpadEnter,
	0x4E: ggwd.KeyNumpadSubtract,
	0x4F: ggwd.KeyF18,
	0x50: ggwd.KeyF19,
	0x51: ggwd.KeyNumpadEqual,
	0x52: ggwd.KeyNumpad0,
	0x53: ggwd.KeyNumpad1,
	0x54: ggwd.KeyNumpad2,
	0x55: ggwd.KeyNumpad3,
	0x56: ggwd.KeyNumpad4,
	0x57: ggwd.KeyNumpad5,
	0x58: ggwd.KeyNumpad6,
	0x59: ggwd.KeyNumpad7,
	0x5A: ggwd.KeyF20,
	0x5B: ggwd.KeyNumpad8,
	0x5C: ggwd.KeyNumpad9,
	0x60: ggwd.KeyF5,
	0x61: ggwd.KeyF6,
	0x62: ggwd.KeyF7,
	0x63: ggwd.KeyF3,
	0x64: ggwd.KeyF8,
	0x65: ggwd.KeyF9,
	0x67: ggwd.KeyF11,
	0x69: ggwd.KeyPrintScreen,
	0x6A: ggwd.KeyF16,
	0x6B: ggwd.KeyF14,
	0x6D: ggwd.KeyF10,
	0x6E: ggwd.KeyContextMenu,
	0x6F: ggwd.KeyF12,
	0x71: ggwd.KeyF15,
	0x72: ggwd.KeyInsert,
	0x73: ggwd.KeyHome,
	0x74: ggwd.KeyPageUp,
	0x75: ggwd.KeyDelete,
	0x76: ggwd.KeyF4,
	0x77: ggwd.KeyEnd,
	0x78: ggwd.KeyF2,
	0x79: ggwd.KeyPageDown,
	0x7A: ggwd.KeyF1,
	0x7B: ggwd.KeyArrowLeft,
	0x7C: ggwd.KeyArrowRight,
	0x7D: ggwd.KeyArrowDown,
	0x7E: ggwd.KeyArrowUp,
}

// translateCocoaKey returns the ggwd.Key for an NSEvent keyCode, and false
// for a key code ggwd does not name.
func translateCocoaKey(keyCode uint16) (ggwd.Key, bool) {
	k, ok := macKeyTable[keyCode]
	return k, ok
}

func translateCocoaMods(flags uintptr) ggwd.Mods {
	return ggwd.Mods{
		Shift: flags&nsEventModifierFlagShift != 0,
		Ctrl:  flags&nsEventModifierFlagControl != 0,
		Alt:   flags&nsEventModifierFlagOption != 0,
		Meta:  flags&nsEventModifierFlagCommand != 0,
	}
}
