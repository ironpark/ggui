//go:build darwin && !ios

package hotkey

import (
	"errors"
	"fmt"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggwd"
)

const (
	carbonHotKeySig uint32 = 'G'<<24 | 'G'<<16 | 'U'<<8 | 'I'

	kEventClassKeyboard     uint32 = 'k'<<24 | 'e'<<16 | 'y'<<8 | 'b'
	kEventHotKeyPressed     uint32 = 5
	kEventParamDirectObject uint32 = '-'<<24 | '-'<<16 | '-'<<8 | '-'
	typeEventHotKeyID       uint32 = 'h'<<24 | 'k'<<16 | 'i'<<8 | 'd'

	kEventHotKeyExclusive uint32 = 1

	eventNotHandledErr   int32 = -9874
	eventHotKeyExistsErr int32 = -9878

	carbonCmdKey     uint32 = 1 << 8
	carbonShiftKey   uint32 = 1 << 9
	carbonOptionKey  uint32 = 1 << 11
	carbonControlKey uint32 = 1 << 12
)

type carbonEventTypeSpec struct {
	_          structs.HostLayout
	eventClass uint32
	eventKind  uint32
}

type carbonHotKeyID struct {
	_         structs.HostLayout
	signature uint32
	id        uint32
}

var (
	carbonInitOnce sync.Once
	carbonInitErr  error

	carbonGetApplicationEventTarget func() uintptr
	carbonInstallEventHandler       func(target, handler uintptr, numTypes uintptr, list unsafe.Pointer, userData uintptr, outRef *uintptr) int32
	carbonRegisterEventHotKey       func(keyCode, modifiers uint32, hotKeyID uint64, target uintptr, options uint32, outRef *uintptr) int32
	carbonUnregisterEventHotKey     func(hotKeyRef uintptr) int32
	carbonGetEventParameter         func(event uintptr, name, desiredType uint32, outActualType *uint32, bufferSize uintptr, outActualSize *uintptr, outData unsafe.Pointer) int32
	carbonHandlerCB                 uintptr
)

func initCarbon() error {
	carbonInitOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			carbonInitErr = err
			return
		}
		purego.RegisterLibFunc(&carbonGetApplicationEventTarget, lib, "GetApplicationEventTarget")
		purego.RegisterLibFunc(&carbonInstallEventHandler, lib, "InstallEventHandler")
		purego.RegisterLibFunc(&carbonRegisterEventHotKey, lib, "RegisterEventHotKey")
		purego.RegisterLibFunc(&carbonUnregisterEventHotKey, lib, "UnregisterEventHotKey")
		purego.RegisterLibFunc(&carbonGetEventParameter, lib, "GetEventParameter")
		carbonHandlerCB = purego.NewCallback(carbonHotKeyCallback)
	})
	return carbonInitErr
}

var (
	darwinMu               sync.Mutex
	darwinHandlerInstalled bool
	darwinNextID           uint32
	darwinByID             = map[uint32]func(){}
	darwinBySpec           = map[Spec]uint32{}
)

func osStatusReturn(st int32) uintptr {
	return uintptr(uint32(st))
}

func carbonHotKeyCallback(_, event, _ uintptr) (ret uintptr) {
	defer func() {
		if recover() != nil {
			ret = osStatusReturn(eventNotHandledErr)
		}
	}()
	var hkID carbonHotKeyID
	status := carbonGetEventParameter(
		event,
		kEventParamDirectObject,
		typeEventHotKeyID,
		nil,
		unsafe.Sizeof(hkID),
		nil,
		unsafe.Pointer(&hkID),
	)
	if status != 0 || hkID.signature != carbonHotKeySig {
		return osStatusReturn(eventNotHandledErr)
	}
	darwinMu.Lock()
	fn := darwinByID[hkID.id]
	darwinMu.Unlock()
	if fn == nil {
		return osStatusReturn(eventNotHandledErr)
	}
	fn()
	return 0
}

func darwinModifiers(m ggwd.Mods) uint32 {
	var out uint32
	if m.Meta {
		out |= carbonCmdKey
	}
	if m.Shift {
		out |= carbonShiftKey
	}
	if m.Alt {
		out |= carbonOptionKey
	}
	if m.Ctrl {
		out |= carbonControlKey
	}
	return out
}

func packCarbonHotKeyID(sig, id uint32) uint64 {
	return uint64(sig) | (uint64(id) << 32)
}

type darwinHandle struct {
	once sync.Once
	id   uint32
	spec Spec
	ref  uintptr
}

func (h *darwinHandle) Remove() {
	h.once.Do(func() {
		darwinMu.Lock()
		delete(darwinByID, h.id)
		if cur, ok := darwinBySpec[h.spec]; ok && cur == h.id {
			delete(darwinBySpec, h.spec)
		}
		ref := h.ref
		h.ref = 0
		darwinMu.Unlock()
		if ref != 0 {
			ggwd.RunOnMainThread(func() {
				carbonUnregisterEventHotKey(ref)
			})
		}
	})
}

func supported() bool { return true }

func register(spec Spec, fn func()) (Handle, error) {
	if err := initCarbon(); err != nil {
		return nil, err
	}
	keyCode, ok := darwinKeycode(spec.Key)
	if !ok {
		return nil, platerr.ErrUnsupported
	}
	mods := darwinModifiers(spec.Mods)

	darwinMu.Lock()
	if _, exists := darwinBySpec[spec]; exists {
		darwinMu.Unlock()
		return nil, ErrConflict
	}
	darwinNextID++
	id := darwinNextID
	darwinBySpec[spec] = id
	darwinByID[id] = fn
	darwinMu.Unlock()

	var (
		ran    bool
		ref    uintptr
		regErr error
	)
	ggwd.RunOnMainThread(func() {
		ran = true
		target := carbonGetApplicationEventTarget()
		if target == 0 {
			regErr = errors.New("hotkey: GetApplicationEventTarget returned nil")
			return
		}
		if !darwinHandlerInstalled {
			evType := carbonEventTypeSpec{
				eventClass: kEventClassKeyboard,
				eventKind:  kEventHotKeyPressed,
			}
			var href uintptr
			st := carbonInstallEventHandler(target, carbonHandlerCB, 1, unsafe.Pointer(&evType), 0, &href)
			if st != 0 {
				regErr = fmt.Errorf("hotkey: InstallEventHandler failed: OSStatus %d", st)
				return
			}
			_ = href
			darwinHandlerInstalled = true
		}
		st := carbonRegisterEventHotKey(
			keyCode,
			mods,
			packCarbonHotKeyID(carbonHotKeySig, id),
			target,
			kEventHotKeyExclusive,
			&ref,
		)
		if st == eventHotKeyExistsErr {
			regErr = ErrConflict
			return
		}
		if st != 0 {
			regErr = fmt.Errorf("hotkey: RegisterEventHotKey failed: OSStatus %d", st)
			return
		}
	})

	if !ran {
		regErr = platerr.ErrNotRunning
	}
	if regErr != nil {
		darwinMu.Lock()
		delete(darwinByID, id)
		if cur, exists := darwinBySpec[spec]; exists && cur == id {
			delete(darwinBySpec, spec)
		}
		darwinMu.Unlock()
		return nil, regErr
	}
	return &darwinHandle{id: id, spec: spec, ref: ref}, nil
}
