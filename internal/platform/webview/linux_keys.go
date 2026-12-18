//go:build unix && !js

package webview

import (
	"strings"

	"github.com/ironpark/ggwd"
)

func linuxMods(m ggwd.Mods, buttons uint8) uint32 {
	bits := uint32(buttons) << 8
	if m.Ctrl {
		bits |= 1
	}
	if m.Shift {
		bits |= 2
	}
	if m.Alt {
		bits |= 4
	}
	if m.Meta {
		bits |= 8
	}
	return bits
}

func linuxKeysym(k ggwd.Key) (uint32, bool) {
	switch {
	case k >= ggwd.KeyA && k <= ggwd.KeyZ:
		return 'a' + uint32(k-ggwd.KeyA), true
	case k >= ggwd.KeyDigit0 && k <= ggwd.KeyDigit9:
		return '0' + uint32(k-ggwd.KeyDigit0), true
	case k >= ggwd.KeyF1 && k <= ggwd.KeyF24:
		return 0xffbe + uint32(k-ggwd.KeyF1), true
	case k >= ggwd.KeyNumpad0 && k <= ggwd.KeyNumpad9:
		return 0xffb0 + uint32(k-ggwd.KeyNumpad0), true
	}
	sym, ok := linuxSpecialKeys[k]
	return sym, ok
}

var linuxSpecialKeys = map[ggwd.Key]uint32{
	ggwd.KeyBackspace: 0xff08, ggwd.KeyTab: 0xff09, ggwd.KeyEnter: 0xff0d, ggwd.KeyEscape: 0xff1b, ggwd.KeyDelete: 0xffff,
	ggwd.KeyHome: 0xff50, ggwd.KeyArrowLeft: 0xff51, ggwd.KeyArrowUp: 0xff52, ggwd.KeyArrowRight: 0xff53, ggwd.KeyArrowDown: 0xff54,
	ggwd.KeyPageUp: 0xff55, ggwd.KeyPageDown: 0xff56, ggwd.KeyEnd: 0xff57, ggwd.KeyInsert: 0xff63,
	ggwd.KeyShiftLeft: 0xffe1, ggwd.KeyShiftRight: 0xffe2, ggwd.KeyControlLeft: 0xffe3, ggwd.KeyControlRight: 0xffe4,
	ggwd.KeyCapsLock: 0xffe5, ggwd.KeyAltLeft: 0xffe9, ggwd.KeyAltRight: 0xffea, ggwd.KeyMetaLeft: 0xffeb, ggwd.KeyMetaRight: 0xffec,
	ggwd.KeySpace: 32, ggwd.KeyMinus: 45, ggwd.KeyEqual: 61, ggwd.KeyQuote: 39, ggwd.KeySemicolon: 59, ggwd.KeyBackquote: 96,
	ggwd.KeyBracketLeft: 91, ggwd.KeyBracketRight: 93, ggwd.KeyBackslash: 92, ggwd.KeyComma: 44, ggwd.KeyPeriod: 46, ggwd.KeySlash: 47,
	ggwd.KeyNumpadEnter: 0xff8d, ggwd.KeyNumpadAdd: 0xffab, ggwd.KeyNumpadSubtract: 0xffad, ggwd.KeyNumpadMultiply: 0xffaa, ggwd.KeyNumpadDivide: 0xffaf, ggwd.KeyNumpadDecimal: 0xffae,
}

func linuxShiftedKeysym(sym uint32) uint32 {
	if sym >= 'a' && sym <= 'z' {
		return sym - 'a' + 'A'
	}
	const base = "1234567890-=[]\\;',./`"
	const shifted = "!@#$%^&*()_+{}|:\"<>?~"
	if i := strings.IndexRune(base, rune(sym)); i >= 0 {
		return uint32(shifted[i])
	}
	return sym
}
