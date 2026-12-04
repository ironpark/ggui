//go:build darwin && !ios

package platform

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

const (
	ioPMAssertionLevelOn uint32 = 255
	maxIOPMReasonBytes   int    = 128

	ioPMTypePreventUserIdleSystemSleep  = "PreventUserIdleSystemSleep"
	ioPMTypePreventUserIdleDisplaySleep = "PreventUserIdleDisplaySleep"
)

type ioKitPower struct {
	cfStringCreateWithCString func(alloc uintptr, cStr *byte, encoding uint32) uintptr
	cfRelease                 func(cf uintptr)
	assertionCreateWithName   func(assertionType uintptr, level uint32, reason uintptr, assertionID *uint32) int32
	assertionRelease          func(assertionID uint32) int32
}

var loadIOKitPower = sync.OnceValue(func() *ioKitPower {
	cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return nil
	}
	ioLib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return nil
	}
	p := &ioKitPower{}
	purego.RegisterLibFunc(&p.cfStringCreateWithCString, cfLib, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&p.cfRelease, cfLib, "CFRelease")
	purego.RegisterLibFunc(&p.assertionCreateWithName, ioLib, "IOPMAssertionCreateWithName")
	purego.RegisterLibFunc(&p.assertionRelease, ioLib, "IOPMAssertionRelease")
	return p
})

func (p *ioKitPower) cfString(s string) uintptr {
	b := append([]byte(s), 0)
	ref := p.cfStringCreateWithCString(0, &b[0], cfStringEncodingUTF8)
	runtime.KeepAlive(b)
	return ref
}

func clampIOPMReason(s string) string {
	s = sanitizeSleepReason(s)
	if len(s) <= maxIOPMReasonBytes {
		return s
	}
	n := 0
	for i := range s {
		if i > maxIOPMReasonBytes {
			break
		}
		n = i
	}
	if n == 0 {
		return defaultSleepReason
	}
	return s[:n]
}

func preventSleep(kind SleepKind, reason string) (func(), error) {
	p := loadIOKitPower()
	if p == nil {
		return nil, ErrUnsupported
	}
	assertionType := ioPMTypePreventUserIdleSystemSleep
	if kind == SleepDisplay {
		assertionType = ioPMTypePreventUserIdleDisplaySleep
	}
	typeCF := p.cfString(assertionType)
	if typeCF == 0 {
		return nil, fmt.Errorf("platform: CFStringCreateWithCString failed for assertion type")
	}
	defer p.cfRelease(typeCF)

	reasonCF := p.cfString(clampIOPMReason(reason))
	if reasonCF == 0 {
		return nil, fmt.Errorf("platform: CFStringCreateWithCString failed for reason")
	}
	defer p.cfRelease(reasonCF)

	var id uint32
	if ret := p.assertionCreateWithName(typeCF, ioPMAssertionLevelOn, reasonCF, &id); ret != 0 {
		return nil, fmt.Errorf("platform: IOPMAssertionCreateWithName failed (IOReturn %d)", ret)
	}
	return func() {
		_ = p.assertionRelease(id)
	}, nil
}
