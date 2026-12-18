package webview

import "github.com/ironpark/ggwd"

// Win32 Virtual-Key codes (winuser.h) used by WebView2 AcceleratorKeyPressed.
const (
	vkBack      uint32 = 0x08
	vkTab       uint32 = 0x09
	vkReturn    uint32 = 0x0D
	vkShift     uint32 = 0x10
	vkControl   uint32 = 0x11
	vkMenu      uint32 = 0x12 // Alt
	vkPause     uint32 = 0x13
	vkCapital   uint32 = 0x14
	vkEscape    uint32 = 0x1B
	vkSpace     uint32 = 0x20
	vkPrior     uint32 = 0x21 // PageUp
	vkNext      uint32 = 0x22 // PageDown
	vkEnd       uint32 = 0x23
	vkHome      uint32 = 0x24
	vkLeft      uint32 = 0x25
	vkUp        uint32 = 0x26
	vkRight     uint32 = 0x27
	vkDown      uint32 = 0x28
	vkSnapshot  uint32 = 0x2C // PrintScreen
	vkInsert    uint32 = 0x2D
	vkDelete    uint32 = 0x2E
	vkLWin      uint32 = 0x5B
	vkRWin      uint32 = 0x5C
	vkApps      uint32 = 0x5D // ContextMenu
	vkNumpad0   uint32 = 0x60
	vkNumpad9   uint32 = 0x69
	vkMultiply  uint32 = 0x6A
	vkAdd       uint32 = 0x6B
	vkSubtract  uint32 = 0x6D
	vkDecimal   uint32 = 0x6E
	vkDivide    uint32 = 0x6F
	vkF1        uint32 = 0x70
	vkF24       uint32 = 0x87
	vkNumLock   uint32 = 0x90
	vkScroll    uint32 = 0x91
	vkLShift    uint32 = 0xA0
	vkRShift    uint32 = 0xA1
	vkLControl  uint32 = 0xA2
	vkRControl  uint32 = 0xA3
	vkLMenu     uint32 = 0xA4
	vkRMenu     uint32 = 0xA5
	vkOEM1      uint32 = 0xBA // ;:
	vkOEMPlus   uint32 = 0xBB // =+
	vkOEMComma  uint32 = 0xBC // ,<
	vkOEMMinus  uint32 = 0xBD // -_
	vkOEMPeriod uint32 = 0xBE // .>
	vkOEM2      uint32 = 0xBF // /?
	vkOEM3      uint32 = 0xC0 // `~
	vkOEM4      uint32 = 0xDB // [{
	vkOEM5      uint32 = 0xDC // \|
	vkOEM6      uint32 = 0xDD // ]}
	vkOEM7      uint32 = 0xDE // '"
	vkOEM102    uint32 = 0xE2 // IntlBackslash
)

// WebView2 COREWEBVIEW2_KEY_EVENT_KIND values (WebView2.h).
const (
	//lint:ignore U1000 used by windows.go on Windows builds
	wv2KeyEventKeyDown uint32 = 0
	//lint:ignore U1000 used by windows.go on Windows builds
	wv2KeyEventKeyUp uint32 = 1
	//lint:ignore U1000 used by windows.go on Windows builds
	wv2KeyEventSystemKeyDown uint32 = 2
	//lint:ignore U1000 used by windows.go on Windows builds
	wv2KeyEventSystemKeyUp uint32 = 3
)

// translateWin32VirtualKey maps a Windows VK_* code to a ggwd.Key.
// Returns (key, true) on match and (0, false) for unmapped codes; callers MUST
// check ok because ggwd.KeyA == 0 is a valid key.
func translateWin32VirtualKey(vk uint32) (ggwd.Key, bool) {
	if vk >= 'A' && vk <= 'Z' {
		return ggwd.KeyA + ggwd.Key(vk-'A'), true
	}
	if vk >= '0' && vk <= '9' {
		return ggwd.KeyDigit0 + ggwd.Key(vk-'0'), true
	}
	if vk >= vkF1 && vk <= vkF24 {
		return ggwd.KeyF1 + ggwd.Key(vk-vkF1), true
	}
	if vk >= vkNumpad0 && vk <= vkNumpad9 {
		return ggwd.KeyNumpad0 + ggwd.Key(vk-vkNumpad0), true
	}
	switch vk {
	case vkBack:
		return ggwd.KeyBackspace, true
	case vkTab:
		return ggwd.KeyTab, true
	case vkReturn:
		return ggwd.KeyEnter, true
	case vkPause:
		return ggwd.KeyPause, true
	case vkCapital:
		return ggwd.KeyCapsLock, true
	case vkEscape:
		return ggwd.KeyEscape, true
	case vkSpace:
		return ggwd.KeySpace, true
	case vkPrior:
		return ggwd.KeyPageUp, true
	case vkNext:
		return ggwd.KeyPageDown, true
	case vkEnd:
		return ggwd.KeyEnd, true
	case vkHome:
		return ggwd.KeyHome, true
	case vkLeft:
		return ggwd.KeyArrowLeft, true
	case vkUp:
		return ggwd.KeyArrowUp, true
	case vkRight:
		return ggwd.KeyArrowRight, true
	case vkDown:
		return ggwd.KeyArrowDown, true
	case vkSnapshot:
		return ggwd.KeyPrintScreen, true
	case vkInsert:
		return ggwd.KeyInsert, true
	case vkDelete:
		return ggwd.KeyDelete, true
	case vkLWin:
		return ggwd.KeyMetaLeft, true
	case vkRWin:
		return ggwd.KeyMetaRight, true
	case vkApps:
		return ggwd.KeyContextMenu, true
	case vkMultiply:
		return ggwd.KeyNumpadMultiply, true
	case vkAdd:
		return ggwd.KeyNumpadAdd, true
	case vkSubtract:
		return ggwd.KeyNumpadSubtract, true
	case vkDecimal:
		return ggwd.KeyNumpadDecimal, true
	case vkDivide:
		return ggwd.KeyNumpadDivide, true
	case vkNumLock:
		return ggwd.KeyNumLock, true
	case vkScroll:
		return ggwd.KeyScrollLock, true
	case vkShift, vkLShift:
		return ggwd.KeyShiftLeft, true
	case vkRShift:
		return ggwd.KeyShiftRight, true
	case vkControl, vkLControl:
		return ggwd.KeyControlLeft, true
	case vkRControl:
		return ggwd.KeyControlRight, true
	case vkMenu, vkLMenu:
		return ggwd.KeyAltLeft, true
	case vkRMenu:
		return ggwd.KeyAltRight, true
	case vkOEM1:
		return ggwd.KeySemicolon, true
	case vkOEMPlus:
		return ggwd.KeyEqual, true
	case vkOEMComma:
		return ggwd.KeyComma, true
	case vkOEMMinus:
		return ggwd.KeyMinus, true
	case vkOEMPeriod:
		return ggwd.KeyPeriod, true
	case vkOEM2:
		return ggwd.KeySlash, true
	case vkOEM3:
		return ggwd.KeyBackquote, true
	case vkOEM4:
		return ggwd.KeyBracketLeft, true
	case vkOEM5:
		return ggwd.KeyBackslash, true
	case vkOEM6:
		return ggwd.KeyBracketRight, true
	case vkOEM7:
		return ggwd.KeyQuote, true
	case vkOEM102:
		return ggwd.KeyIntlBackslash, true
	}
	return 0, false
}

// isWV2KeyDownEvent reports whether kind is a WebView2 key-down or
// system-key-down accelerator event.
//
//lint:ignore U1000 used by windows.go on Windows builds
func isWV2KeyDownEvent(kind uint32) bool {
	return kind == wv2KeyEventKeyDown || kind == wv2KeyEventSystemKeyDown
}
