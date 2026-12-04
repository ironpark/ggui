package hotkey

import "github.com/ironpark/ggwd"

type winKeyEntry struct {
	vk       uint32
	scancode uint32 // non-zero for layout-dependent keys resolved via MapVirtualKeyW(..., MAPVK_VSC_TO_VK_EX)
}

var windowsKeyTable = map[ggwd.Key]winKeyEntry{
	// Letters (PS/2 Set 1 scancodes + US VK fallback).
	ggwd.KeyA: {vk: 'A', scancode: 0x1E},
	ggwd.KeyB: {vk: 'B', scancode: 0x30},
	ggwd.KeyC: {vk: 'C', scancode: 0x2E},
	ggwd.KeyD: {vk: 'D', scancode: 0x20},
	ggwd.KeyE: {vk: 'E', scancode: 0x12},
	ggwd.KeyF: {vk: 'F', scancode: 0x21},
	ggwd.KeyG: {vk: 'G', scancode: 0x22},
	ggwd.KeyH: {vk: 'H', scancode: 0x23},
	ggwd.KeyI: {vk: 'I', scancode: 0x17},
	ggwd.KeyJ: {vk: 'J', scancode: 0x24},
	ggwd.KeyK: {vk: 'K', scancode: 0x25},
	ggwd.KeyL: {vk: 'L', scancode: 0x26},
	ggwd.KeyM: {vk: 'M', scancode: 0x32},
	ggwd.KeyN: {vk: 'N', scancode: 0x31},
	ggwd.KeyO: {vk: 'O', scancode: 0x18},
	ggwd.KeyP: {vk: 'P', scancode: 0x19},
	ggwd.KeyQ: {vk: 'Q', scancode: 0x10},
	ggwd.KeyR: {vk: 'R', scancode: 0x13},
	ggwd.KeyS: {vk: 'S', scancode: 0x1F},
	ggwd.KeyT: {vk: 'T', scancode: 0x14},
	ggwd.KeyU: {vk: 'U', scancode: 0x16},
	ggwd.KeyV: {vk: 'V', scancode: 0x2F},
	ggwd.KeyW: {vk: 'W', scancode: 0x11},
	ggwd.KeyX: {vk: 'X', scancode: 0x2D},
	ggwd.KeyY: {vk: 'Y', scancode: 0x15},
	ggwd.KeyZ: {vk: 'Z', scancode: 0x2C},

	// Digits.
	ggwd.KeyDigit0: {vk: '0', scancode: 0x0B},
	ggwd.KeyDigit1: {vk: '1', scancode: 0x02},
	ggwd.KeyDigit2: {vk: '2', scancode: 0x03},
	ggwd.KeyDigit3: {vk: '3', scancode: 0x04},
	ggwd.KeyDigit4: {vk: '4', scancode: 0x05},
	ggwd.KeyDigit5: {vk: '5', scancode: 0x06},
	ggwd.KeyDigit6: {vk: '6', scancode: 0x07},
	ggwd.KeyDigit7: {vk: '7', scancode: 0x08},
	ggwd.KeyDigit8: {vk: '8', scancode: 0x09},
	ggwd.KeyDigit9: {vk: '9', scancode: 0x0A},

	// Punctuation.
	ggwd.KeyMinus:         {vk: 0xBD, scancode: 0x0C}, // VK_OEM_MINUS
	ggwd.KeyEqual:         {vk: 0xBB, scancode: 0x0D}, // VK_OEM_PLUS
	ggwd.KeyBracketLeft:   {vk: 0xDB, scancode: 0x1A}, // VK_OEM_4
	ggwd.KeyBracketRight:  {vk: 0xDD, scancode: 0x1B}, // VK_OEM_6
	ggwd.KeyBackslash:     {vk: 0xDC, scancode: 0x2B}, // VK_OEM_5
	ggwd.KeyIntlBackslash: {vk: 0xE2, scancode: 0x56}, // VK_OEM_102
	ggwd.KeySemicolon:     {vk: 0xBA, scancode: 0x27}, // VK_OEM_1
	ggwd.KeyQuote:         {vk: 0xDE, scancode: 0x28}, // VK_OEM_7
	ggwd.KeyBackquote:     {vk: 0xC0, scancode: 0x29}, // VK_OEM_3
	ggwd.KeyComma:         {vk: 0xBC, scancode: 0x33}, // VK_OEM_COMMA
	ggwd.KeyPeriod:        {vk: 0xBE, scancode: 0x34}, // VK_OEM_PERIOD
	ggwd.KeySlash:         {vk: 0xBF, scancode: 0x35}, // VK_OEM_2

	// Layout-independent special / navigation keys (direct VK).
	ggwd.KeyBackspace:   {vk: 0x08}, // VK_BACK
	ggwd.KeyTab:         {vk: 0x09}, // VK_TAB
	ggwd.KeyEnter:       {vk: 0x0D}, // VK_RETURN
	ggwd.KeyPause:       {vk: 0x13}, // VK_PAUSE
	ggwd.KeyEscape:      {vk: 0x1B}, // VK_ESCAPE
	ggwd.KeySpace:       {vk: 0x20}, // VK_SPACE
	ggwd.KeyPageUp:      {vk: 0x21}, // VK_PRIOR
	ggwd.KeyPageDown:    {vk: 0x22}, // VK_NEXT
	ggwd.KeyEnd:         {vk: 0x23}, // VK_END
	ggwd.KeyHome:        {vk: 0x24}, // VK_HOME
	ggwd.KeyArrowLeft:   {vk: 0x25}, // VK_LEFT
	ggwd.KeyArrowUp:     {vk: 0x26}, // VK_UP
	ggwd.KeyArrowRight:  {vk: 0x27}, // VK_RIGHT
	ggwd.KeyArrowDown:   {vk: 0x28}, // VK_DOWN
	ggwd.KeyPrintScreen: {vk: 0x2C}, // VK_SNAPSHOT
	ggwd.KeyInsert:      {vk: 0x2D}, // VK_INSERT
	ggwd.KeyDelete:      {vk: 0x2E}, // VK_DELETE
	ggwd.KeyContextMenu: {vk: 0x5D}, // VK_APPS

	// Function keys (VK_F1..VK_F24).
	ggwd.KeyF1:  {vk: 0x70},
	ggwd.KeyF2:  {vk: 0x71},
	ggwd.KeyF3:  {vk: 0x72},
	ggwd.KeyF4:  {vk: 0x73},
	ggwd.KeyF5:  {vk: 0x74},
	ggwd.KeyF6:  {vk: 0x75},
	ggwd.KeyF7:  {vk: 0x76},
	ggwd.KeyF8:  {vk: 0x77},
	ggwd.KeyF9:  {vk: 0x78},
	ggwd.KeyF10: {vk: 0x79},
	ggwd.KeyF11: {vk: 0x7A},
	ggwd.KeyF12: {vk: 0x7B},
	ggwd.KeyF13: {vk: 0x7C},
	ggwd.KeyF14: {vk: 0x7D},
	ggwd.KeyF15: {vk: 0x7E},
	ggwd.KeyF16: {vk: 0x7F},
	ggwd.KeyF17: {vk: 0x80},
	ggwd.KeyF18: {vk: 0x81},
	ggwd.KeyF19: {vk: 0x82},
	ggwd.KeyF20: {vk: 0x83},
	ggwd.KeyF21: {vk: 0x84},
	ggwd.KeyF22: {vk: 0x85},
	ggwd.KeyF23: {vk: 0x86},
	ggwd.KeyF24: {vk: 0x87},

	// Numpad.
	ggwd.KeyNumpad0:        {vk: 0x60},
	ggwd.KeyNumpad1:        {vk: 0x61},
	ggwd.KeyNumpad2:        {vk: 0x62},
	ggwd.KeyNumpad3:        {vk: 0x63},
	ggwd.KeyNumpad4:        {vk: 0x64},
	ggwd.KeyNumpad5:        {vk: 0x65},
	ggwd.KeyNumpad6:        {vk: 0x66},
	ggwd.KeyNumpad7:        {vk: 0x67},
	ggwd.KeyNumpad8:        {vk: 0x68},
	ggwd.KeyNumpad9:        {vk: 0x69},
	ggwd.KeyNumpadMultiply: {vk: 0x6A},
	ggwd.KeyNumpadAdd:      {vk: 0x6B},
	ggwd.KeyNumpadSubtract: {vk: 0x6D},
	ggwd.KeyNumpadDecimal:  {vk: 0x6E},
	ggwd.KeyNumpadDivide:   {vk: 0x6F},
	ggwd.KeyNumpadEnter:    {vk: 0x0D},
}

func windowsKeyMapping(k ggwd.Key) (winKeyEntry, bool) {
	e, ok := windowsKeyTable[k]
	return e, ok
}
