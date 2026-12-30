//go:build windows

package hotkey

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggui/internal/platform/win32"
	"github.com/ironpark/ggwd"
	"golang.org/x/sys/windows"
)

const (
	wmHotkey = 0x0312

	modAlt      uint32 = 0x0001
	modControl  uint32 = 0x0002
	modShift    uint32 = 0x0004
	modWin      uint32 = 0x0008
	modNoRepeat uint32 = 0x4000

	mapvkVscToVkEx uint32 = 3

	errHotkeyAlreadyRegistered = windows.Errno(1409)
	maxWinHotKeyID             = 0xBFFF
)

var (
	procRegisterHotKey   = win32.User32.NewProc("RegisterHotKey")
	procUnregisterHotKey = win32.User32.NewProc("UnregisterHotKey")
	procMapVirtualKeyW   = win32.User32.NewProc("MapVirtualKeyW")
)

var (
	winSubOnce sync.Once
	winMu      sync.Mutex
	winNextID  uint32
	winByID    = map[uint32]func(){}
	winBySpec  = map[Spec]uint32{}
)

func ensureWinHotKeySub() {
	winSubOnce.Do(func() {
		win32.SubscribeMessage(wmHotkey, func(_ uintptr, _ uint32, wparam, _ uintptr) (uintptr, bool) {
			id := uint32(wparam)
			winMu.Lock()
			fn := winByID[id]
			winMu.Unlock()
			if fn != nil {
				fn()
				return 0, true
			}
			return 0, false
		})
	})
}

func resolveWinVK(k ggwd.Key) (uint32, bool) {
	entry, ok := windowsKeyMapping(k)
	if !ok {
		return 0, false
	}
	if entry.scancode != 0 {
		vk, _, _ := procMapVirtualKeyW.Call(uintptr(entry.scancode), uintptr(mapvkVscToVkEx))
		if vk != 0 {
			return uint32(vk), true
		}
	}
	if entry.vk == 0 {
		return 0, false
	}
	return entry.vk, true
}

func winModifiers(m ggwd.Mods) uint32 {
	var out uint32
	if m.Alt {
		out |= modAlt
	}
	if m.Ctrl {
		out |= modControl
	}
	if m.Shift {
		out |= modShift
	}
	if m.Meta {
		out |= modWin
	}
	return out
}

func allocWinHotKeyIDLocked() (uint32, bool) {
	for range maxWinHotKeyID {
		winNextID++
		if winNextID == 0 || winNextID > maxWinHotKeyID {
			winNextID = 1
		}
		if _, used := winByID[winNextID]; !used {
			return winNextID, true
		}
	}
	return 0, false
}

type winHandle struct {
	once sync.Once
	id   uint32
	spec Spec
}

func (h *winHandle) Remove() {
	h.once.Do(func() {
		winMu.Lock()
		delete(winByID, h.id)
		if cur, ok := winBySpec[h.spec]; ok && cur == h.id {
			delete(winBySpec, h.spec)
		}
		winMu.Unlock()
		win32.RunOnServicePump(func(hwnd uintptr) {
			procUnregisterHotKey.Call(hwnd, uintptr(h.id))
		})
	})
}

func supported() bool { return true }

func register(spec Spec, fn func()) (Handle, error) {
	vk, ok := resolveWinVK(spec.Key)
	if !ok {
		return nil, platerr.ErrUnsupported
	}
	ensureWinHotKeySub()
	mods := winModifiers(spec.Mods) | modNoRepeat

	winMu.Lock()
	if _, exists := winBySpec[spec]; exists {
		winMu.Unlock()
		return nil, ErrConflict
	}
	id, ok := allocWinHotKeyIDLocked()
	if !ok {
		winMu.Unlock()
		return nil, errors.New("hotkey: exhausted Windows hotkey IDs")
	}
	winBySpec[spec] = id
	winByID[id] = fn
	winMu.Unlock()

	var regErr error
	ran := win32.RunOnServicePump(func(hwnd uintptr) {
		r, _, callErr := procRegisterHotKey.Call(hwnd, uintptr(id), uintptr(mods), uintptr(vk))
		if r == 0 {
			if errors.Is(callErr, errHotkeyAlreadyRegistered) {
				regErr = ErrConflict
			} else {
				regErr = fmt.Errorf("hotkey: RegisterHotKey failed: %w", callErr)
			}
		}
	})
	if !ran {
		regErr = errors.New("hotkey: Windows service window unavailable")
	}
	if regErr != nil {
		winMu.Lock()
		delete(winByID, id)
		if cur, exists := winBySpec[spec]; exists && cur == id {
			delete(winBySpec, spec)
		}
		winMu.Unlock()
		return nil, regErr
	}
	return &winHandle{id: id, spec: spec}, nil
}
