package hotkey

import "github.com/ironpark/ggwd"

// x11Keysyms maps ggwd.Key to standard X11 KeySym values (keysymdef.h).
var x11Keysyms = map[ggwd.Key]uint32{
	// Letters (XK_a..XK_z).
	ggwd.KeyA: 'a',
	ggwd.KeyB: 'b',
	ggwd.KeyC: 'c',
	ggwd.KeyD: 'd',
	ggwd.KeyE: 'e',
	ggwd.KeyF: 'f',
	ggwd.KeyG: 'g',
	ggwd.KeyH: 'h',
	ggwd.KeyI: 'i',
	ggwd.KeyJ: 'j',
	ggwd.KeyK: 'k',
	ggwd.KeyL: 'l',
	ggwd.KeyM: 'm',
	ggwd.KeyN: 'n',
	ggwd.KeyO: 'o',
	ggwd.KeyP: 'p',
	ggwd.KeyQ: 'q',
	ggwd.KeyR: 'r',
	ggwd.KeyS: 's',
	ggwd.KeyT: 't',
	ggwd.KeyU: 'u',
	ggwd.KeyV: 'v',
	ggwd.KeyW: 'w',
	ggwd.KeyX: 'x',
	ggwd.KeyY: 'y',
	ggwd.KeyZ: 'z',

	// Digits (XK_0..XK_9).
	ggwd.KeyDigit0: '0',
	ggwd.KeyDigit1: '1',
	ggwd.KeyDigit2: '2',
	ggwd.KeyDigit3: '3',
	ggwd.KeyDigit4: '4',
	ggwd.KeyDigit5: '5',
	ggwd.KeyDigit6: '6',
	ggwd.KeyDigit7: '7',
	ggwd.KeyDigit8: '8',
	ggwd.KeyDigit9: '9',

	// Punctuation.
	ggwd.KeySpace:         0x0020,
	ggwd.KeyMinus:         0x002d,
	ggwd.KeyEqual:         0x003d,
	ggwd.KeyBracketLeft:   0x005b,
	ggwd.KeyBracketRight:  0x005d,
	ggwd.KeyBackslash:     0x005c,
	ggwd.KeyIntlBackslash: 0x003c, // XK_less
	ggwd.KeySemicolon:     0x003b,
	ggwd.KeyQuote:         0x0027,
	ggwd.KeyBackquote:     0x0060,
	ggwd.KeyComma:         0x002c,
	ggwd.KeyPeriod:        0x002e,
	ggwd.KeySlash:         0x002f,

	// Editing / navigation / control.
	ggwd.KeyBackspace:   0xff08, // XK_BackSpace
	ggwd.KeyTab:         0xff09, // XK_Tab
	ggwd.KeyEnter:       0xff0d, // XK_Return
	ggwd.KeyPause:       0xff13, // XK_Pause
	ggwd.KeyEscape:      0xff1b, // XK_Escape
	ggwd.KeyHome:        0xff50, // XK_Home
	ggwd.KeyArrowLeft:   0xff51, // XK_Left
	ggwd.KeyArrowUp:     0xff52, // XK_Up
	ggwd.KeyArrowRight:  0xff53, // XK_Right
	ggwd.KeyArrowDown:   0xff54, // XK_Down
	ggwd.KeyPageUp:      0xff55, // XK_Page_Up
	ggwd.KeyPageDown:    0xff56, // XK_Page_Down
	ggwd.KeyEnd:         0xff57, // XK_End
	ggwd.KeyPrintScreen: 0xff61, // XK_Print
	ggwd.KeyInsert:      0xff63, // XK_Insert
	ggwd.KeyContextMenu: 0xff67, // XK_Menu
	ggwd.KeyDelete:      0xffff, // XK_Delete

	// Function keys (XK_F1..XK_F24).
	ggwd.KeyF1:  0xffbe,
	ggwd.KeyF2:  0xffbf,
	ggwd.KeyF3:  0xffc0,
	ggwd.KeyF4:  0xffc1,
	ggwd.KeyF5:  0xffc2,
	ggwd.KeyF6:  0xffc3,
	ggwd.KeyF7:  0xffc4,
	ggwd.KeyF8:  0xffc5,
	ggwd.KeyF9:  0xffc6,
	ggwd.KeyF10: 0xffc7,
	ggwd.KeyF11: 0xffc8,
	ggwd.KeyF12: 0xffc9,
	ggwd.KeyF13: 0xffca,
	ggwd.KeyF14: 0xffcb,
	ggwd.KeyF15: 0xffcc,
	ggwd.KeyF16: 0xffcd,
	ggwd.KeyF17: 0xffce,
	ggwd.KeyF18: 0xffcf,
	ggwd.KeyF19: 0xffd0,
	ggwd.KeyF20: 0xffd1,
	ggwd.KeyF21: 0xffd2,
	ggwd.KeyF22: 0xffd3,
	ggwd.KeyF23: 0xffd4,
	ggwd.KeyF24: 0xffd5,

	// Numpad.
	ggwd.KeyNumpadEnter:    0xff8d, // XK_KP_Enter
	ggwd.KeyNumpadMultiply: 0xffaa, // XK_KP_Multiply
	ggwd.KeyNumpadAdd:      0xffab, // XK_KP_Add
	ggwd.KeyNumpadSubtract: 0xffad, // XK_KP_Subtract
	ggwd.KeyNumpadDecimal:  0xffae, // XK_KP_Decimal
	ggwd.KeyNumpadDivide:   0xffaf, // XK_KP_Divide
	ggwd.KeyNumpad0:        0xffb0, // XK_KP_0
	ggwd.KeyNumpad1:        0xffb1, // XK_KP_1
	ggwd.KeyNumpad2:        0xffb2, // XK_KP_2
	ggwd.KeyNumpad3:        0xffb3, // XK_KP_3
	ggwd.KeyNumpad4:        0xffb4, // XK_KP_4
	ggwd.KeyNumpad5:        0xffb5, // XK_KP_5
	ggwd.KeyNumpad6:        0xffb6, // XK_KP_6
	ggwd.KeyNumpad7:        0xffb7, // XK_KP_7
	ggwd.KeyNumpad8:        0xffb8, // XK_KP_8
	ggwd.KeyNumpad9:        0xffb9, // XK_KP_9
	ggwd.KeyNumpadEqual:    0xffbd, // XK_KP_Equal
}

func x11Keysym(k ggwd.Key) (uint32, bool) {
	sym, ok := x11Keysyms[k]
	return sym, ok
}
