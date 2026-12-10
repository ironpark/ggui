//go:build windows

package nativemenu

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/ironpark/ggwd"

	"github.com/ironpark/ggui/internal/platform/remotedisplay"
	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/image/draw"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// A tray is a notification-area icon of shell32, owned by one hidden
// window of the package's own that receives its clicks. The window lives
// on the main thread, whose message loop is ggwd's, so its procedure runs
// there, as AppKit's actions do on macOS. A tray's menu is a popup menu
// built when it opens, from the items SetTray was given and the states
// SetEnabled and SetChecked have set since; there is no menu bar.

var (
	dllGdi32 = windows.NewLazySystemDLL("gdi32.dll")

	procRegisterClassExW       = win32.User32.NewProc("RegisterClassExW")
	procCreateWindowExW        = win32.User32.NewProc("CreateWindowExW")
	procDefWindowProcW         = win32.User32.NewProc("DefWindowProcW")
	procRegisterWindowMessageW = win32.User32.NewProc("RegisterWindowMessageW")
	procCreatePopupMenu        = win32.User32.NewProc("CreatePopupMenu")
	procAppendMenuW            = win32.User32.NewProc("AppendMenuW")
	procTrackPopupMenuEx       = win32.User32.NewProc("TrackPopupMenuEx")
	procDestroyMenu            = win32.User32.NewProc("DestroyMenu")
	procSetForegroundWindow    = win32.User32.NewProc("SetForegroundWindow")
	procPostMessageW           = win32.User32.NewProc("PostMessageW")
	procGetCursorPos           = win32.User32.NewProc("GetCursorPos")
	procGetSystemMetrics       = win32.User32.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi = win32.User32.NewProc("GetSystemMetricsForDpi")
	procCreateIconIndirect     = win32.User32.NewProc("CreateIconIndirect")
	procDestroyIcon            = win32.User32.NewProc("DestroyIcon")
	procLoadIconW              = win32.User32.NewProc("LoadIconW")
	procCreateDIBSection       = dllGdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = dllGdi32.NewProc("CreateBitmap")
	procDeleteObject           = dllGdi32.NewProc("DeleteObject")
	procShellNotifyIconW       = win32.Shell32.NewProc("Shell_NotifyIconW")
	procExtractIconExW         = win32.Shell32.NewProc("ExtractIconExW")
	procGetModuleHandleW       = win32.Kernel32.NewProc("GetModuleHandleW")
)

// Shell_NotifyIconW messages and flags, from shellapi.h.
const (
	nimAdd        = 0
	nimModify     = 1
	nimDelete     = 2
	nimSetVersion = 4

	nifMessage  = 0x01
	nifIcon     = 0x02
	nifTip      = 0x04
	nifShowTip  = 0x80
	nifVersion4 = 4

	ninSelect    = 0x400 // WM_USER
	ninKeySelect = 0x401
)

// Window messages, from winuser.h.
const (
	wmNull          = 0x0000
	wmSettingChange = 0x001A
	wmContextMenu   = 0x007B
	wmLButtonUp     = 0x0202
	wmRButtonUp     = 0x0205
	wmDpiChanged    = 0x02E0
	wmApp           = 0x8000

	// wmTray is the message the shell sends the window about its icons.
	wmTray = wmApp + 1
)

// Menu flags, from winuser.h.
const (
	mfString    = 0x0000
	mfGrayed    = 0x0001
	mfChecked   = 0x0008
	mfPopup     = 0x0010
	mfSeparator = 0x0800

	tpmRightAlign  = 0x0008
	tpmBottomAlign = 0x0020
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100
	tpmRightButton = 0x0002

	smCxSmIcon          = 49
	smMenuDropAlignment = 40

	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
	idiApplication = 32512
	dibRGBColors   = 0
	biRGB          = 0
)

// notifyIconData is NOTIFYICONDATAW, laid out as the shell reads it.
type notifyIconData struct {
	size            uint32
	wnd             windows.HWND
	id              uint32
	flags           uint32
	callbackMessage uint32
	icon            windows.Handle
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	version         uint32 // a union with uTimeout
	infoTitle       [64]uint16
	infoFlags       uint32
	guidItem        windows.GUID
	balloonIcon     windows.Handle
}

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   windows.Handle
	icon       windows.Handle
	cursor     windows.Handle
	background windows.Handle
	menuName   *uint16
	className  *uint16
	iconSm     windows.Handle
}

type bitmapInfoHeader struct {
	size          uint32
	width         int32
	height        int32
	planes        uint16
	bitCount      uint16
	compression   uint32
	sizeImage     uint32
	xPelsPerMeter int32
	yPelsPerMeter int32
	clrUsed       uint32
	clrImportant  uint32
}

type iconInfo struct {
	icon    int32 // BOOL
	xHot    uint32
	yHot    uint32
	mask    windows.Handle
	bmColor windows.Handle
}

type point struct {
	x, y int32
}

// logTrayError writes Win32 tray failures to stderr (replaceable in tests).
var logTrayError = func(op string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "ggui: tray: %s failed: %v\n", op, err)
		return
	}
	fmt.Fprintf(os.Stderr, "ggui: tray: %s failed\n", op)
}

var (
	mu       sync.Mutex
	onSelect func(id int)
	enabled  = map[int]bool{} // states set since a tray was given its menu
	checked  = map[int]bool{}

	// traysMu guards trays, hwnd, and lastLight* so RemoveTray during
	// shutdown can safely run off the main thread without racing wndProc.
	traysMu        sync.Mutex
	hwnd           windows.HWND
	taskbarCreated uint32
	fallbackIcon   windows.Handle
	trays          = map[int]*trayIcon{} // by the caller's key
	lastLightKnown bool
	lastLight      bool
)

type trayEntry struct {
	key int
	s   *trayIcon
}

// trayIcon is one tray as the shell shows it.
type trayIcon struct {
	cfg   Tray
	icon  windows.Handle // the icon made from cfg.Icon; zero when shared
	added bool           // whether the shell has it
	v4    bool           // whether NIM_SETVERSION(NOTIFYICON_VERSION_4) succeeded
}

// Supported reports whether the platform shows Set's menus: Windows has no
// app menu bar of its own.
func Supported() bool { return false }

// TraySupported reports whether the platform shows SetTray's icons. On Windows
// this is true both locally and when ggui dev's viewer shows the app: in a
// remote app, tray icons are forwarded to the viewer over ggwd's remote tray
// channel.
func TraySupported() bool { return true }

// OnSelect sets the function called with an action's id when it is chosen,
// in a menu or by a tray's click. It runs on the main thread locally, or on
// the remote event reader in a remote app, and must hand the work on.
func OnSelect(selected func(id int)) {
	mu.Lock()
	onSelect = selected
	mu.Unlock()
	if remotedisplay.On() {
		ggwd.SetRemoteMenuHandler(selected)
	}
}

// Set does nothing: Windows has no app menu bar.
func Set([]Item) {}

// SetEnabled enables or disables the action with the id in the tray menus
// built from now on.
func SetEnabled(id int, on bool) {
	if remotedisplay.On() {
		ggwd.SetRemoteMenuItemEnabled(id, on)
		return
	}
	mu.Lock()
	enabled[id] = on
	mu.Unlock()
}

// SetChecked puts a check mark by the action with the id in the tray menus
// built from now on, or takes it away.
func SetChecked(id int, on bool) {
	if remotedisplay.On() {
		ggwd.SetRemoteMenuItemChecked(id, on)
		return
	}
	mu.Lock()
	checked[id] = on
	mu.Unlock()
}

// SetTray shows t in the notification area as the icon named key, making
// it or replacing what it showed. It needs a running app.
func SetTray(key int, t Tray) {
	if remotedisplay.On() {
		ggwd.SetRemoteTray(key, toRemoteTray(t))
		return
	}
	ggwd.RunOnMainThread(func() {
		if !ensureWindow() {
			return
		}
		traysMu.Lock()
		s := trays[key]
		if s == nil {
			s = &trayIcon{}
			trays[key] = s
		}
		oldMenu := s.cfg.Menu
		s.cfg = t
		traysMu.Unlock()
		forgetStates(oldMenu)
		install(key, s)
	})
}

// RemoveTray takes the icon named key out of the notification area. As the
// app ends, when the main thread no longer runs calls, it removes the icon
// where it is called: the shell takes the call from any thread, and an
// icon left behind would stay in the tray until the pointer passes over it.
func RemoveTray(key int) {
	if remotedisplay.On() {
		ggwd.RemoveRemoteTray(key)
		return
	}
	ran := false
	ggwd.RunOnMainThread(func() { ran = true; removeTray(key) })
	if !ran {
		removeTray(key)
	}
}

func removeTray(key int) {
	traysMu.Lock()
	s := trays[key]
	if s == nil {
		traysMu.Unlock()
		return
	}
	delete(trays, key)
	oldMenu := s.cfg.Menu
	wasAdded := s.added
	oldIcon := s.icon
	s.added = false
	s.icon = 0
	w := hwnd
	traysMu.Unlock()
	forgetStates(oldMenu)
	if wasAdded && w != 0 {
		nid := notifyIconData{wnd: w, id: uint32(key)}
		nid.size = uint32(unsafe.Sizeof(nid))
		notify(nimDelete, &nid)
	}
	if oldIcon != 0 {
		procDestroyIcon.Call(uintptr(oldIcon))
	}
}

// ContextSupported reports whether native popup menus are available.
func ContextSupported() bool { return false }

// Popup does nothing: context menus are drawn by ggui on Windows.
func Popup(uintptr, float64, float64, []Item) int { return 0 }

// forgetStates drops the states set for the actions of entries, whose menu
// is going away.
func forgetStates(entries []Item) {
	mu.Lock()
	defer mu.Unlock()
	var walk func([]Item)
	walk = func(entries []Item) {
		for _, e := range entries {
			delete(enabled, e.ID)
			delete(checked, e.ID)
			walk(e.Items)
		}
	}
	walk(entries)
}

// ensureWindow makes the hidden window the icons belong to. It is a
// top-level window rather than a message-only one, which would miss the
// TaskbarCreated broadcast that says Explorer restarted and lost them. It
// runs on the main thread.
func ensureWindow() bool {
	if hwnd != 0 {
		return true
	}
	instance, _, _ := procGetModuleHandleW.Call(0)
	class, _ := windows.UTF16PtrFromString("GguiTrayWindow")
	wc := wndClassEx{
		wndProc:   windows.NewCallback(wndProc),
		instance:  windows.Handle(instance),
		className: class,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 && err != windows.ERROR_CLASS_ALREADY_EXISTS {
		logTrayError("RegisterClassExW", nonZeroWinErr(err))
	}
	h, _, err := procCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(class)),
		wsPopup, 0, 0, 0, 0, 0, 0, instance, 0)
	if h == 0 {
		logTrayError("CreateWindowExW", nonZeroWinErr(err))
		return false
	}
	name, _ := windows.UTF16PtrFromString("TaskbarCreated")
	m, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(name)))
	traysMu.Lock()
	hwnd = windows.HWND(h)
	taskbarCreated = uint32(m)
	traysMu.Unlock()
	return true
}

// install hands the shell s's icon and tooltip, adding the icon when the
// shell does not have it. It runs on the main thread.
func install(key int, s *trayIcon) {
	installAtDPI(key, s, 0)
}

// installAtDPI rebuilds s's icon for dpi (or the tray window's current DPI
// when dpi is zero) and updates the shell notification icon.
func installAtDPI(key int, s *trayIcon, dpi uint32) {
	traysMu.Lock()
	if trays[key] != s {
		traysMu.Unlock()
		return
	}
	cfg := s.cfg
	added := s.added
	v4 := s.v4
	w := hwnd
	traysMu.Unlock()

	var light bool
	if cfg.Template && len(cfg.Icon) > 0 {
		light = lightTaskbar()
		traysMu.Lock()
		lastLight, lastLightKnown = light, true
		traysMu.Unlock()
	}
	newIcon := makeIcon(cfg.Icon, cfg.Template, light, trayIconSize(dpi))
	icon := newIcon
	if icon == 0 {
		icon = appIcon()
	}
	nid := notifyIconData{
		wnd:             w,
		id:              uint32(key),
		flags:           nifMessage | nifIcon | nifTip | nifShowTip,
		callbackMessage: wmTray,
		icon:            icon,
	}
	nid.size = uint32(unsafe.Sizeof(nid))
	copyUTF16Z(nid.tip[:], composeTrayTooltip(cfg.Tooltip, cfg.Title))
	if !added || !notify(nimModify, &nid) {
		var addErr error
		added, addErr = notifyWithErr(nimAdd, &nid)
		if !added {
			v4 = false
			logTrayError("Shell_NotifyIconW(NIM_ADD)", addErr)
		} else {
			nid.version = nifVersion4
			var verErr error
			v4, verErr = notifyWithErr(nimSetVersion, &nid)
			if !v4 {
				logTrayError("Shell_NotifyIconW(NIM_SETVERSION)", verErr)
			}
		}
	}
	var old windows.Handle
	removed := false
	traysMu.Lock()
	if trays[key] == s {
		old = s.icon
		s.icon = newIcon
		s.added = added
		s.v4 = v4
	} else {
		removed = true
		old = newIcon
	}
	traysMu.Unlock()
	if removed && added && w != 0 {
		del := notifyIconData{wnd: w, id: uint32(key)}
		del.size = uint32(unsafe.Sizeof(del))
		notify(nimDelete, &del)
	}
	if old != 0 {
		procDestroyIcon.Call(uintptr(old))
	}
}

func notify(msg uintptr, nid *notifyIconData) bool {
	ok, _ := notifyWithErr(msg, nid)
	return ok
}

func notifyWithErr(msg uintptr, nid *notifyIconData) (bool, error) {
	r, _, err := procShellNotifyIconW.Call(msg, uintptr(unsafe.Pointer(nid)))
	if r != 0 {
		return true, nil
	}
	return false, nonZeroWinErr(err)
}

func nonZeroWinErr(err error) error {
	if err == nil || err == windows.ERROR_SUCCESS {
		return nil
	}
	return err
}

// composeTrayTooltip combines Tooltip and Title for the Windows notification
// area, which has no separate text slot beside the icon. When both are set and
// distinct, it produces "Tooltip — Title".
func composeTrayTooltip(tooltip, title string) string {
	tooltip = strings.TrimSpace(tooltip)
	title = strings.TrimSpace(title)
	switch {
	case tooltip == "":
		return title
	case title == "" || tooltip == title:
		return tooltip
	default:
		return tooltip + " — " + title
	}
}

// copyUTF16Z encodes s into dst as a NUL-terminated UTF-16 string without
// leaving a trailing lone high surrogate when truncated.
func copyUTF16Z(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	u16 := windows.StringToUTF16(s)
	// Strip the trailing NUL from StringToUTF16 before bounding.
	if len(u16) > 0 && u16[len(u16)-1] == 0 {
		u16 = u16[:len(u16)-1]
	}
	maxUnits := len(dst) - 1
	if len(u16) > maxUnits {
		u16 = u16[:maxUnits]
		if n := len(u16); n > 0 && u16[n-1] >= 0xD800 && u16[n-1] <= 0xDBFF {
			u16 = u16[:n-1]
		}
	}
	n := copy(dst, u16)
	dst[n] = 0
}

type trayMessage struct {
	key           int
	event         uint32
	x, y          int32
	legacyFormat  bool
	needCursorPos bool
}

// decodeTrayMessage unpacks a wmTray callback message in either
// NOTIFYICON_VERSION_4 layout (HIWORD(lparam)=id, LOWORD(lparam)=event,
// wparam=(x,y)) or legacy shell layout (wparam=id, lparam=mouse message).
func decodeTrayMessage(wparam, lparam uintptr) trayMessage {
	event := uint32(lparam & 0xFFFF)
	if keyHi := int((lparam >> 16) & 0xFFFF); keyHi != 0 {
		x := int32(int16(wparam & 0xFFFF))
		y := int32(int16((wparam >> 16) & 0xFFFF))
		return trayMessage{
			key:           keyHi,
			event:         event,
			x:             x,
			y:             y,
			needCursorPos: x == 0 && y == 0,
		}
	}
	return trayMessage{
		key:           int(wparam),
		event:         event,
		legacyFormat:  true,
		needCursorPos: true,
	}
}

type trayAction int

const (
	trayActionNone trayAction = iota
	trayActionClick
	trayActionMenu
)

// resolveTrayAction decides whether a tray notification invokes ClickID, opens
// the popup Menu, or is ignored. Left-click prefers ClickID when set and falls
// back to Menu; right-click opens Menu. Legacy WM_LBUTTONUP/WM_RBUTTONUP
// messages are only handled when allowLegacy is true so standard Windows
// Explorer (which sends WM_*BUTTONUP followed by NIN_SELECT/WM_CONTEXTMENU
// under NOTIFYICON_VERSION_4) never fires an action twice.
func resolveTrayAction(event uint32, allowLegacy bool, hasMenu bool, clickID int) trayAction {
	switch event {
	case wmContextMenu:
		if hasMenu {
			return trayActionMenu
		}
	case wmRButtonUp:
		if allowLegacy && hasMenu {
			return trayActionMenu
		}
	case ninSelect, ninKeySelect:
		if clickID != 0 {
			return trayActionClick
		}
		if hasMenu {
			return trayActionMenu
		}
	case wmLButtonUp:
		if !allowLegacy {
			return trayActionNone
		}
		if clickID != 0 {
			return trayActionClick
		}
		if hasMenu {
			return trayActionMenu
		}
	}
	return trayActionNone
}

func cursorPos() (int32, int32, bool) {
	var pt point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.x, pt.y, r != 0
}

// wndProc is the hidden window's procedure. It runs on the main thread.
func wndProc(wnd windows.HWND, msg uint32, wparam, lparam uintptr) uintptr {
	switch {
	case msg == wmTray:
		clicked(decodeTrayMessage(wparam, lparam))
		return 0
	case msg == taskbarCreated && taskbarCreated != 0:
		// Explorer restarted, and its tray with no icon of ours.
		traysMu.Lock()
		entries := make([]trayEntry, 0, len(trays))
		for key, s := range trays {
			s.added = false
			s.v4 = false
			entries = append(entries, trayEntry{key: key, s: s})
		}
		traysMu.Unlock()
		for _, e := range entries {
			install(e.key, e.s)
		}
		return 0
	case msg == wmSettingChange:
		// A template icon follows the taskbar between light and dark.
		// Skip decoding and rescaling unless lightTaskbar() actually changed.
		light := lightTaskbar()
		traysMu.Lock()
		changed := !lastLightKnown || light != lastLight
		lastLight, lastLightKnown = light, true
		var entries []trayEntry
		if changed {
			for key, s := range trays {
				if s.cfg.Template && len(s.cfg.Icon) > 0 {
					entries = append(entries, trayEntry{key: key, s: s})
				}
			}
		}
		traysMu.Unlock()
		for _, e := range entries {
			install(e.key, e.s)
		}
	case msg == wmDpiChanged:
		// Rebuild tray icons at the new DPI so the notification area stays sharp.
		dpi := dpiFromWParam(wparam)
		traysMu.Lock()
		var entries []trayEntry
		for key, s := range trays {
			if len(s.cfg.Icon) > 0 {
				entries = append(entries, trayEntry{key: key, s: s})
			}
		}
		traysMu.Unlock()
		for _, e := range entries {
			installAtDPI(e.key, e.s, dpi)
		}
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(wnd), uintptr(msg), wparam, lparam)
	return r
}

// clicked answers an event about the icon named msg.key: primary clicks run
// ClickID when set (falling back to Menu), and right-clicks open Menu.
func clicked(msg trayMessage) {
	traysMu.Lock()
	s := trays[msg.key]
	if s == nil {
		traysMu.Unlock()
		return
	}
	menu := s.cfg.Menu
	clickID := s.cfg.ClickID
	allowLegacy := !s.v4 || msg.legacyFormat
	traysMu.Unlock()
	action := resolveTrayAction(msg.event, allowLegacy, len(menu) > 0, clickID)
	var id int
	switch action {
	case trayActionClick:
		id = clickID
	case trayActionMenu:
		x, y := msg.x, msg.y
		if msg.needCursorPos {
			if cx, cy, ok := cursorPos(); ok {
				x, y = cx, cy
			}
		}
		id = track(menu, x, y)
	default:
		return
	}
	if id == 0 {
		return
	}
	mu.Lock()
	fn := onSelect
	mu.Unlock()
	if fn != nil {
		fn(id)
	}
}

// track opens a menu of entries at the screen point and returns the id of
// the action chosen, or zero when it is dismissed.
func track(entries []Item, x, y int32) int {
	m := popupMenu(entries)
	if m == 0 {
		return 0
	}
	defer procDestroyMenu.Call(m)
	// Without the foreground, the menu would stay open after a click
	// elsewhere; the posted message is the documented way to close it
	// properly on a second click of the icon.
	procSetForegroundWindow.Call(uintptr(hwnd))
	flags := uintptr(tpmReturnCmd | tpmNoNotify | tpmRightButton | tpmBottomAlign)
	if right, _, _ := procGetSystemMetrics.Call(smMenuDropAlignment); right != 0 {
		flags |= tpmRightAlign
	}
	id, _, _ := procTrackPopupMenuEx.Call(m, flags, uintptr(x), uintptr(y), uintptr(hwnd), 0)
	procPostMessageW.Call(uintptr(hwnd), wmNull, 0, 0)
	return int(id)
}

// popupMenu builds a popup menu of entries, owned by the caller.
func popupMenu(entries []Item) uintptr {
	m, _, _ := procCreatePopupMenu.Call()
	if m == 0 {
		return 0
	}
	mu.Lock()
	defer mu.Unlock()
	var fill func(m uintptr, entries []Item)
	fill = func(m uintptr, entries []Item) {
		for _, e := range entries {
			if e.Separator {
				procAppendMenuW.Call(m, mfSeparator, 0, 0)
				continue
			}
			title := menuTitle(e.Title)
			if len(e.Items) > 0 {
				sub, _, _ := procCreatePopupMenu.Call()
				if sub == 0 {
					continue
				}
				fill(sub, e.Items)
				procAppendMenuW.Call(m, mfPopup|mfString, sub, uintptr(unsafe.Pointer(title)))
				continue
			}
			on, ok := enabled[e.ID]
			if !ok {
				on = e.Enabled
			}
			check, ok := checked[e.ID]
			if !ok {
				check = e.Checked
			}
			flags := uintptr(mfString)
			if !on {
				flags |= mfGrayed
			}
			if check {
				flags |= mfChecked
			}
			procAppendMenuW.Call(m, flags, uintptr(e.ID), uintptr(unsafe.Pointer(title)))
		}
	}
	fill(m, entries)
	return m
}

// menuTitle is title as a menu shows it: an ampersand marks the mnemonic
// there, so a literal one is doubled.
func menuTitle(title string) *uint16 {
	p, _ := windows.UTF16PtrFromString(strings.ReplaceAll(strings.ReplaceAll(title, "\x00", ""), "&", "&&"))
	return p
}

// appIcon is the icon of an icon-less tray: the executable's own, or the
// system's application icon. It is shared, never destroyed.
func appIcon() windows.Handle {
	if fallbackIcon != 0 {
		return fallbackIcon
	}
	if exe, err := os.Executable(); err == nil {
		if p, err := windows.UTF16PtrFromString(exe); err == nil {
			var small windows.Handle
			if n, _, _ := procExtractIconExW.Call(uintptr(unsafe.Pointer(p)), 0, 0, uintptr(unsafe.Pointer(&small)), 1); n > 0 && small != 0 {
				fallbackIcon = small
				return fallbackIcon
			}
		}
	}
	h, _, _ := procLoadIconW.Call(0, idiApplication)
	fallbackIcon = windows.Handle(h)
	return fallbackIcon
}

// dpiFromWParam extracts the new DPI from a WM_DPICHANGED wParam.
func dpiFromWParam(wparam uintptr) uint32 {
	return uint32(wparam & 0xFFFF)
}

// windowDPI returns the DPI of w via GetDpiForWindow, or 0 if unavailable.
func windowDPI(w windows.HWND) uint32 {
	if w != 0 && win32.GetDpiForWindow.Find() == nil {
		if dpi, _, _ := win32.GetDpiForWindow.Call(uintptr(w)); dpi > 0 {
			return uint32(dpi)
		}
	}
	return 0
}

// trayIconSize returns the notification area's small icon size in pixels for
// dpi (or hwnd's current DPI when dpi is 0), using GetSystemMetricsForDpi when
// available and falling back to GetSystemMetrics and finally 16.
func trayIconSize(dpi uint32) int {
	var metricsForDpi func(int, uint32) int
	if procGetSystemMetricsForDpi.Find() == nil {
		metricsForDpi = func(index int, d uint32) int {
			n, _, _ := procGetSystemMetricsForDpi.Call(uintptr(index), uintptr(d))
			return int(n)
		}
	}
	return resolveTrayIconSize(
		dpi,
		func() uint32 { return windowDPI(hwnd) },
		metricsForDpi,
		func(index int) int {
			n, _, _ := procGetSystemMetrics.Call(uintptr(index))
			return int(n)
		},
	)
}

// resolveTrayIconSize picks the small icon size in pixels for dpi using the
// supplied Win32 queries, falling back to GetSystemMetrics and finally 16.
func resolveTrayIconSize(dpi uint32, getWindowDPI func() uint32, metricsForDpi func(int, uint32) int, metrics func(int) int) int {
	if dpi == 0 && getWindowDPI != nil {
		dpi = getWindowDPI()
	}
	if dpi > 0 && metricsForDpi != nil {
		if n := metricsForDpi(smCxSmIcon, dpi); n > 0 {
			return n
		}
	}
	if metrics != nil {
		if n := metrics(smCxSmIcon); n > 0 {
			return n
		}
	}
	return 16
}

// makeIcon makes an icon of size×size pixels from a PNG, fitted within the
// square and centred. A template is drawn from its alpha alone, in white on a
// dark taskbar and black on a light one. It returns zero for no PNG, or one
// that does not decode.
func makeIcon(data []byte, template, light bool, size int) windows.Handle {
	if len(data) == 0 {
		return 0
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	if size <= 0 {
		size = 16
	}
	sb := src.Bounds()
	if sb.Dx() <= 0 || sb.Dy() <= 0 {
		return 0
	}
	w, h := size, size
	if sb.Dx() > sb.Dy() {
		h = max(1, size*sb.Dy()/sb.Dx())
	} else {
		w = max(1, size*sb.Dx()/sb.Dy())
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	at := image.Rect((size-w)/2, (size-h)/2, (size-w)/2+w, (size-h)/2+h)
	draw.CatmullRom.Scale(dst, at, src, sb, draw.Src, nil)
	if template {
		tintTemplateNRGBA(dst, light)
	}

	hdr := bitmapInfoHeader{width: int32(size), height: -int32(size), planes: 1, bitCount: 32, compression: biRGB}
	hdr.size = uint32(unsafe.Sizeof(hdr))
	var bits unsafe.Pointer
	color, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&hdr)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(color)
	// The icon's colour is straight BGRA; its alpha is what masks it.
	px := unsafe.Slice((*byte)(bits), size*size*4)
	for i := 0; i < len(px); i += 4 {
		px[i], px[i+1], px[i+2], px[i+3] = dst.Pix[i+2], dst.Pix[i+1], dst.Pix[i], dst.Pix[i+3]
	}
	// An all-clear mask: the alpha alone says what shows. Its rows are
	// whole 16-bit words.
	maskBits := make([]byte, (size+15)/16*2*size)
	mask, _, _ := procCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	if mask == 0 {
		return 0
	}
	defer procDeleteObject.Call(mask)
	info := iconInfo{icon: 1, mask: windows.Handle(mask), bmColor: windows.Handle(color)}
	icon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	return windows.Handle(icon)
}

// tintTemplateNRGBA tints a template icon monochrome from its alpha channel,
// zeroing RGB on fully transparent pixels to avoid GDI/DWM white-halo artifacts.
func tintTemplateNRGBA(dst *image.NRGBA, light bool) {
	var ink uint8 = 0xFF
	if light {
		ink = 0
	}
	for i := 0; i < len(dst.Pix); i += 4 {
		if dst.Pix[i+3] == 0 {
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = 0, 0, 0
			continue
		}
		dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = ink, ink, ink
	}
}

// lightTaskbar reports whether the taskbar is drawn light, as Windows 10
// and later allow; it is dark by default.
func lightTaskbar() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("SystemUsesLightTheme")
	return err == nil && v != 0
}
