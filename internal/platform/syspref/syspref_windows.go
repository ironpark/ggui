//go:build windows

package syspref

import (
	"image/color"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows/registry"
)

const (
	spiGetHighContrast        = 0x0042
	spiGetClientAreaAnimation = 0x1042
	hcfHighContrastOn         = 0x00000001

	wmSettingChange              = 0x001A
	wmDwmColorizationColorChange = 0x0320

	uiColorTypeAccent = 5
)

var (
	procSystemParametersInfoW = win32.User32.NewProc("SystemParametersInfoW")

	iidActivationFactory = win32.MustGUID("{00000035-0000-0000-C000-000000000046}")
	iidUISettings3       = win32.MustGUID("{03021BE4-5254-4781-8194-5168F7D06D7B}")
)

// highContrastW matches the Win32 HIGHCONTRASTW structure.
type highContrastW struct {
	cbSize            uint32
	dwFlags           uint32
	lpszDefaultScheme *uint16
}

// winrtColor matches ABI::Windows::UI::Color.
type winrtColor struct {
	A, R, G, B byte
}

func hasSyncRead() bool { return true }

func readSnapshot() Snapshot {
	return Snapshot{
		ReducedMotion: readReducedMotion(),
		HighContrast:  readHighContrast(),
		AccentColor:   readAccentColor(),
	}
}

func readReducedMotion() bool {
	var anim uint32
	r, _, _ := procSystemParametersInfoW.Call(
		spiGetClientAreaAnimation,
		0,
		uintptr(unsafe.Pointer(&anim)),
		0,
	)
	return r != 0 && anim == 0
}

func readHighContrast() bool {
	var hc highContrastW
	hc.cbSize = uint32(unsafe.Sizeof(hc))
	r, _, _ := procSystemParametersInfoW.Call(
		spiGetHighContrast,
		uintptr(hc.cbSize),
		uintptr(unsafe.Pointer(&hc)),
		0,
	)
	return r != 0 && (hc.dwFlags&hcfHighContrastOn) != 0
}

func readAccentColor() color.NRGBA {
	if c, ok := readWinRTAccentColor(); ok {
		return c
	}
	if c, ok := readRegistryAccentColor(); ok {
		return c
	}
	return color.NRGBA{}
}

func readWinRTAccentColor() (color.NRGBA, bool) {
	if err := win32.ProcRoInitialize.Find(); err != nil {
		return color.NRGBA{}, false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := win32.ProcRoInitialize.Call(win32.RoInitMultiThreaded)
	uninit := uint32(hr) == win32.SOK || uint32(hr) == win32.SFalse
	if win32.HResultFailed(hr) && uint32(hr) != win32.RPC_E_CHANGED_MODE {
		return color.NRGBA{}, false
	}
	if uninit {
		defer win32.ProcRoUninitialize.Call()
	}

	factory, err := win32.RoGetActivationFactory("Windows.UI.ViewManagement.UISettings", &iidActivationFactory)
	if err != nil || factory == 0 {
		return color.NRGBA{}, false
	}
	defer win32.ComRelease(factory)

	// IActivationFactory::ActivateInstance is vtable index 6.
	var inst uintptr
	hr = win32.ComCall(factory, 6, uintptr(unsafe.Pointer(&inst)))
	if win32.HResultFailed(hr) || inst == 0 {
		return color.NRGBA{}, false
	}
	defer win32.ComRelease(inst)

	settings3, hr := win32.ComQueryInterface(inst, &iidUISettings3)
	if win32.HResultFailed(hr) || settings3 == 0 {
		return color.NRGBA{}, false
	}
	defer win32.ComRelease(settings3)

	// IUISettings3::GetColorValue is vtable index 6.
	var c winrtColor
	hr = win32.ComCall(settings3, 6, uintptr(uiColorTypeAccent), uintptr(unsafe.Pointer(&c)))
	if win32.HResultFailed(hr) || c.A == 0 {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}, true
}

func readRegistryAccentColor() (color.NRGBA, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return color.NRGBA{}, false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AccentColor")
	if err != nil {
		return color.NRGBA{}, false
	}
	return parseWindowsDWMColor(uint32(v)), true
}

func watch(onChange func(Snapshot)) func() {
	handler := func(_ uintptr, _ uint32, _, _ uintptr) (uintptr, bool) {
		onChange(readSnapshot())
		return 0, false
	}
	unsubSetting := win32.SubscribeMessage(wmSettingChange, handler)
	unsubDwm := win32.SubscribeMessage(wmDwmColorizationColorChange, handler)
	var once sync.Once
	return func() {
		once.Do(func() {
			unsubSetting()
			unsubDwm()
		})
	}
}
