//go:build windows

package webview

import (
	"bytes"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

// WebView2 COM interface GUIDs extracted from Microsoft.Web.WebView2 SDK WebView2.h.
var (
	iidWV2EnvironmentOptions                  = win32.MustGUID("{2fde08a8-1e9a-4766-8c05-95a9ceb9d1c5}")
	iidWV2EnvironmentOptions4                 = win32.MustGUID("{ac52d13f-0d38-475a-9dca-876580d6793e}")
	iidWV2CustomSchemeRegistration            = win32.MustGUID("{d60ac92c-37a6-4b26-a39e-95cfe59047bb}")
	iidWV2CreateEnvironmentCompleted          = win32.MustGUID("{4e8a3389-c9d8-4bd2-b6b5-124fee6cc14d}")
	iidWV2CreateCompositionCtrlCompleted      = win32.MustGUID("{02fab84b-1428-4fb7-ad45-1b2e64736184}")
	iidWV2Environment3                        = win32.MustGUID("{80a22ae3-be7c-4ce2-afe1-5a50056cdeeb}")
	iidWV2Environment5                        = win32.MustGUID("{319e423d-e0d7-4b8d-9254-ae9475de9b17}")
	iidWV2Environment10                       = win32.MustGUID("{ee0eb9df-6f12-46ce-b53f-3f47b9c928e0}")
	iidWV2CompositionController2              = win32.MustGUID("{0b6a3d24-49cb-4806-ba20-b5e0734a7b26}")
	iidWV2Controller                          = win32.MustGUID("{4d00c0d1-9434-4eb6-8078-8697a560334f}")
	iidWV2Core10                              = win32.MustGUID("{b1690564-6f5a-4983-8e48-31d1143fecdb}")
	iidWV2Core22                              = win32.MustGUID("{db75dfc7-a857-4632-a398-6969dde26c0a}")
	iidWV2Settings2                           = win32.MustGUID("{ee9a0f68-f46c-4e32-ac23-ef8cac224d2a}")
	iidWV2NavigationStartingHandler           = win32.MustGUID("{9adbe429-f36d-432b-9ddc-f8881fbd76e3}")
	iidWV2NavigationCompletedHandler          = win32.MustGUID("{d33a35bf-1c49-4f98-93ab-006e0533fe1c}")
	iidWV2DocumentTitleChangedHandler         = win32.MustGUID("{f5f2b923-953e-4042-9f95-f3a118e1afd4}")
	iidWV2SourceChangedHandler                = win32.MustGUID("{3c067f9f-5388-4772-8b48-79f7ef1ab37c}")
	iidWV2HistoryChangedHandler               = win32.MustGUID("{c79a420c-efd9-4058-9295-3e8b4bcab645}")
	iidWV2NewWindowRequestedHandler           = win32.MustGUID("{d4c185fe-c81c-4989-97af-2d3fa7ab5651}")
	iidWV2WindowCloseRequestedHandler         = win32.MustGUID("{5c19e9e0-092f-486b-affa-ca8231913039}")
	iidWV2WebResourceRequestedHandler         = win32.MustGUID("{ab00b74c-15f1-4646-80e8-e76341d25d71}")
	iidWV2BasicAuthRequestedHandler           = win32.MustGUID("{58b4d6c2-18d4-497e-b39b-9a96533fa278}")
	iidWV2PermissionRequestedHandler          = win32.MustGUID("{15e1c6a3-c72a-4df3-91d7-d097fbec6bfd}")
	iidWV2ProcessFailedHandler                = win32.MustGUID("{79e0aea4-990b-42d9-aa1d-0fcc2e5bc7f1}")
	iidWV2BrowserProcessExitedHandler         = win32.MustGUID("{fa504257-a216-4911-a860-fe8825712861}")
	iidWV2CursorChangedHandler                = win32.MustGUID("{9da43ccc-26e1-4dad-b56c-d8961c94c571}")
	iidWV2FocusChangedHandler                 = win32.MustGUID("{05ea24bd-6452-4926-9014-4b82b498135d}")
	iidWV2AcceleratorKeyPressedHandler        = win32.MustGUID("{b29c7e28-fa79-41a8-8e44-65811c76dcb2}")
	iidWV2ExecuteScriptCompletedHandler       = win32.MustGUID("{49511172-cc67-4bca-9923-137112f4c4cc}")
	iidWV2CapturePreviewCompletedHandler      = win32.MustGUID("{697e05e9-3d8f-45fa-96f4-8ffe1ededaf5}")
	iidWV2AddScriptOnDocumentCreatedCompleted = win32.MustGUID("{b99369f3-9b11-47b5-bc6f-8e7895fcea17}")
)

// Exact 0-based COM vtable indices verified against Microsoft.Web.WebView2 WebView2.h.
const (
	// ICoreWebView2Environment / Environment3 / Environment5 / Environment10
	vtblEnvCreateWebResourceResponse                = 4
	vtblEnv3CreateCompositionController             = 9
	vtblEnv3CreatePointerInfo                       = 10
	vtblEnv5AddBrowserProcessExited                 = 12
	vtblEnv5RemoveBrowserProcessExited              = 13
	vtblEnv10CreateControllerOptions                = 20
	vtblEnv10CreateCompositionControllerWithOptions = 22

	// ICoreWebView2ControllerOptions
	vtblCtrlOptsPutProfileName     = 4
	vtblCtrlOptsPutIsInPrivateMode = 6

	// ICoreWebView2CompositionController / CompositionController2
	vtblCompPutRootVisualTarget    = 4
	vtblCompSendMouseInput         = 5
	vtblCompSendPointerInput       = 6
	vtblCompGetSystemCursorId      = 8
	vtblCompAddCursorChanged       = 9
	vtblCompRemoveCursorChanged    = 10
	vtblComp2GetAutomationProvider = 11

	// ICoreWebView2Controller
	vtblControllerPutIsVisible                = 4
	vtblControllerPutBounds                   = 6
	vtblControllerPutZoomFactor               = 8
	vtblControllerMoveFocus                   = 12
	vtblControllerAddGotFocus                 = 15
	vtblControllerRemoveGotFocus              = 16
	vtblControllerAddLostFocus                = 17
	vtblControllerRemoveLostFocus             = 18
	vtblControllerAddAcceleratorKeyPressed    = 19
	vtblControllerRemoveAcceleratorKeyPressed = 20
	vtblControllerPutParentWindow             = 22
	vtblControllerNotifyParentMoved           = 23
	vtblControllerClose                       = 24
	vtblControllerGetCoreWebView2             = 25

	// ICoreWebView2 / ICoreWebView2_10 / ICoreWebView2_22
	vtblWV2GetSettings                                            = 3
	vtblWV2GetSource                                              = 4
	vtblWV2Navigate                                               = 5
	vtblWV2NavigateToString                                       = 6
	vtblWV2AddNavigationStarting                                  = 7
	vtblWV2RemoveNavigationStarting                               = 8
	vtblWV2AddSourceChanged                                       = 11
	vtblWV2RemoveSourceChanged                                    = 12
	vtblWV2AddHistoryChanged                                      = 13
	vtblWV2RemoveHistoryChanged                                   = 14
	vtblWV2AddNavigationCompleted                                 = 15
	vtblWV2RemoveNavigationCompleted                              = 16
	vtblWV2AddFrameNavigationStarting                             = 17
	vtblWV2RemoveFrameNavigationStarting                          = 18
	vtblWV2AddPermissionRequested                                 = 23
	vtblWV2RemovePermissionRequested                              = 24
	vtblWV2AddProcessFailed                                       = 25
	vtblWV2RemoveProcessFailed                                    = 26
	vtblWV2AddScriptOnDocumentCreated                             = 27
	vtblWV2ExecuteScript                                          = 29
	vtblWV2CapturePreview                                         = 30
	vtblWV2Reload                                                 = 31
	vtblWV2GetCanGoBack                                           = 38
	vtblWV2GetCanGoForward                                        = 39
	vtblWV2GoBack                                                 = 40
	vtblWV2GoForward                                              = 41
	vtblWV2Stop                                                   = 43
	vtblWV2AddNewWindowRequested                                  = 44
	vtblWV2RemoveNewWindowRequested                               = 45
	vtblWV2AddDocumentTitleChanged                                = 46
	vtblWV2RemoveDocumentTitleChanged                             = 47
	vtblWV2GetDocumentTitle                                       = 48
	vtblWV2OpenDevToolsWindow                                     = 51
	vtblWV2AddWebResourceRequested                                = 55
	vtblWV2RemoveWebResourceRequested                             = 56
	vtblWV2AddWebResourceRequestedFilter                          = 57
	vtblWV2AddWindowCloseRequested                                = 59
	vtblWV2RemoveWindowCloseRequested                             = 60
	vtblWV2_10AddBasicAuthenticationRequested                     = 97
	vtblWV2_10RemoveBasicAuthenticationRequested                  = 98
	vtblWV2_22AddWebResourceRequestedFilterWithRequestSourceKinds = 123

	// ICoreWebView2Settings / Settings2
	vtblSettingsPutIsStatusBarEnabled            = 10
	vtblSettingsPutAreDevToolsEnabled            = 12
	vtblSettingsPutAreDefaultContextMenusEnabled = 14
	vtblSettingsPutAreHostObjectsAllowed         = 16
	vtblSettings2PutUserAgent                    = 22

	// ICoreWebView2Deferral
	vtblDeferralComplete = 3

	// EventArgs & HTTP interfaces
	vtblNavStartGetUri                 = 3
	vtblNavStartPutCancel              = 8
	vtblNavCompletedGetIsSuccess       = 3
	vtblNavCompletedGetWebErrorStatus  = 4
	vtblNewWinGetUri                   = 3
	vtblNewWinPutNewWindow             = 4
	vtblNewWinPutHandled               = 6
	vtblNewWinGetDeferral              = 9
	vtblWebResArgsGetRequest           = 3
	vtblWebResArgsPutResponse          = 5
	vtblWebResArgsGetDeferral          = 6
	vtblWebResReqGetUri                = 3
	vtblWebResReqGetMethod             = 5
	vtblWebResReqGetContent            = 7
	vtblWebResReqGetHeaders            = 9
	vtblHttpReqHeadersGetIterator      = 8
	vtblHttpHdrIterGetCurrentHeader    = 3
	vtblHttpHdrIterGetHasCurrentHeader = 4
	vtblHttpHdrIterMoveNext            = 5
	vtblBasicAuthArgsGetUri            = 3
	vtblBasicAuthArgsGetResponse       = 5
	vtblBasicAuthArgsPutCancel         = 7
	vtblBasicAuthRespPutUserName       = 4
	vtblBasicAuthRespPutPassword       = 6
	vtblPermArgsPutState               = 7
	vtblProcessFailedGetKind           = 3
	vtblAccelGetKeyEventKind           = 3
	vtblAccelGetVirtualKey             = 4
	vtblAccelGetKeyEventLParam         = 5
	vtblAccelGetPhysicalKeyStatus      = 6
	vtblAccelPutHandled                = 8

	// ICoreWebView2PointerInfo
	vtblPointerInfoPutPointerKind       = 4
	vtblPointerInfoPutPointerId         = 6
	vtblPointerInfoPutFrameId           = 8
	vtblPointerInfoPutPointerFlags      = 10
	vtblPointerInfoPutPointerDeviceRect = 12
	vtblPointerInfoPutDisplayRect       = 14
	vtblPointerInfoPutPixelLocation     = 16
	vtblPointerInfoPutHimetricLocation  = 18
	vtblPointerInfoPutTime              = 24
	vtblPointerInfoPutButtonChangeKind  = 34

	// IStream
	vtblStreamRead = 3
	vtblStreamSeek = 5
)

// WebView2 enum constants from WebView2.h.
const (
	wv2MoveFocusProgrammatic            uint32 = 0
	wv2WebResourceContextAll            uint32 = 0
	wv2WebResourceRequestSourceKindsAll uint32 = 0xFFFFFFFF
	wv2CaptureFormatPNG                 uint32 = 0

	// COM HRESULTs
	comEInvalidArg  uintptr = 0x80070057
	comEOutOfMemory uintptr = 0x8007000E
	comEPointer     uintptr = 0x80004003
)

type win32Rect struct {
	Left, Top, Right, Bottom int32
}

type win32Point struct {
	X, Y int32
}

// wv2PhysicalKeyStatus mirrors COREWEBVIEW2_PHYSICAL_KEY_STATUS in WebView2.h.
type wv2PhysicalKeyStatus struct {
	RepeatCount   uint32
	ScanCode      uint32
	IsExtendedKey int32
	IsMenuKeyDown int32
	WasKeyDown    int32
	IsKeyReleased int32
}

// WebView2PointerInfo carries touch/pen pointer fields for ForwardPointer.
type WebView2PointerInfo struct {
	EventKind         uint32
	PointerKind       uint32
	PointerID         uint32
	FrameID           uint32
	PointerFlags      uint32
	PointerDeviceRect image.Rectangle
	DisplayRect       image.Rectangle
	PixelX            int32
	PixelY            int32
	HimetricX         int32
	HimetricY         int32
	Time              uint32
	ButtonChangeKind  int32
}

var (
	dllShlwapi             = windows.NewLazySystemDLL("shlwapi.dll")
	procSHCreateMemStream  = dllShlwapi.NewProc("SHCreateMemStream")
	procCoTaskMemAlloc     = win32.Ole32.NewProc("CoTaskMemAlloc")
	procClientToScreen     = win32.User32.NewProc("ClientToScreen")
	procGetFocus           = win32.User32.NewProc("GetFocus")
	procSetFocus           = win32.User32.NewProc("SetFocus")
	procIsChild            = win32.User32.NewProc("IsChild")
	procGetKeyState        = win32.User32.NewProc("GetKeyState")
	procGetCurrentThreadId = win32.Kernel32.NewProc("GetCurrentThreadId")
)

func currentWin32ThreadID() uint32 {
	tid, _, _ := procGetCurrentThreadId.Call()
	return uint32(tid)
}

func wv2GlobalAlloc(size uintptr) uintptr {
	// GMEM_FIXED | GMEM_ZEROINIT
	p, _, _ := win32.GlobalAlloc.Call(0x0040, size)
	return p
}

func coTaskMemDupUTF16(s string) uintptr {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		u16 = []uint16{0}
	}
	byteLen := uintptr(len(u16)) * 2
	p, _, _ := procCoTaskMemAlloc.Call(byteLen)
	if p == 0 {
		return 0
	}
	dst := unsafe.Slice((*uint16)(win32.Ptr(p)), len(u16))
	copy(dst, u16)
	return p
}

func coTaskMemReadAndFreeString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	defer win32.CoTaskMemFree.Call(ptr)
	return windows.UTF16PtrToString((*uint16)(win32.Ptr(ptr)))
}

func createMemStream(data []byte) uintptr {
	if err := procSHCreateMemStream.Find(); err != nil {
		return 0
	}
	if len(data) == 0 {
		s, _, _ := procSHCreateMemStream.Call(0, 0)
		return s
	}
	s, _, _ := procSHCreateMemStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	return s
}

func readAllFromIStream(stream uintptr, maxBytes int) ([]byte, error) {
	if stream == 0 {
		return nil, fmt.Errorf("webview: nil IStream")
	}
	// Seek to beginning (STREAM_SEEK_SET = 0) via arch-specific 64-bit LARGE_INTEGER shim.
	var pos uint64
	if hr := comCallStreamSeek(stream, 0, 0, &pos); win32.HResultFailed(hr) {
		return nil, fmt.Errorf("webview: IStream::Seek failed: 0x%08x", uint32(hr))
	}
	var out bytes.Buffer
	buf := make([]byte, 32*1024)
	for {
		var n uint32
		hr := win32.ComCall(stream, vtblStreamRead, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(buf)
		if n > 0 {
			if maxBytes > 0 && out.Len()+int(n) > maxBytes {
				return nil, fmt.Errorf("webview: IStream exceeds limit of %d bytes", maxBytes)
			}
			out.Write(buf[:n])
		}
		if win32.HResultFailed(hr) {
			return nil, fmt.Errorf("webview: IStream::Read failed: 0x%08x", uint32(hr))
		}
		if n == 0 || hr == win32.SFalse {
			break
		}
	}
	return out.Bytes(), nil
}

// --- Off-heap COM object registry (never passes Go pointers to COM) ---

type wv2COMHeader struct {
	vtbl uintptr
	refs int32
	_    int32
	id   uint64
}

type wv2Handler1State struct {
	iid windows.GUID
	fn  func(a1 uintptr) uintptr
}

type wv2Handler2State struct {
	iid windows.GUID
	fn  func(a1, a2 uintptr) uintptr
}

type wv2EnvOptionsObj struct {
	vtblOpts  uintptr
	vtblOpts4 uintptr
	refs      int32
	_         int32
	id        uint64
}

type wv2EnvOptionsState struct {
	additionalArgs string
	language       string
	targetVersion  string
	allowSSO       bool
	customSchemes  []string
}

type wv2CustomSchemeState struct {
	schemeName     string
	secure         bool
	hasAuth        bool
	allowedOrigins []string
}

var (
	wv2COMOnce   sync.Once
	wv2NextObjID atomic.Uint64
	wv2ObjMap    sync.Map // uint64 -> state

	vtblHandler1     uintptr
	vtblHandler2     uintptr
	vtblEnvOpts      uintptr
	vtblEnvOpts4     uintptr
	vtblCustomScheme uintptr
)

func allocVtable(entries ...uintptr) uintptr {
	p := wv2GlobalAlloc(uintptr(len(entries)) * unsafe.Sizeof(uintptr(0)))
	copy(unsafe.Slice(win32.Deref[uintptr](p), len(entries)), entries)
	return p
}

func initWV2COMVtables() {
	wv2COMOnce.Do(func() {
		// Single-interface generic handler vtables (1-arg and 2-arg Invoke).
		qiH := syscall.NewCallback(wv2HandlerQI)
		arH := syscall.NewCallback(wv2HandlerAddRef)
		rlH := syscall.NewCallback(wv2HandlerRelease)
		vtblHandler1 = allocVtable(qiH, arH, rlH, syscall.NewCallback(wv2Handler1Invoke))
		vtblHandler2 = allocVtable(qiH, arH, rlH, syscall.NewCallback(wv2Handler2Invoke))

		// Multi-interface ICoreWebView2EnvironmentOptions + Options4.
		qiEO := syscall.NewCallback(wv2EnvOptsQI)
		arEO := syscall.NewCallback(wv2EnvOptsAddRef)
		rlEO := syscall.NewCallback(wv2EnvOptsRelease)
		vtblEnvOpts = allocVtable(
			qiEO, arEO, rlEO,
			syscall.NewCallback(wv2EnvOptsGetAdditionalArgs),
			syscall.NewCallback(wv2EnvOptsPutAdditionalArgs),
			syscall.NewCallback(wv2EnvOptsGetLanguage),
			syscall.NewCallback(wv2EnvOptsPutLanguage),
			syscall.NewCallback(wv2EnvOptsGetTargetVersion),
			syscall.NewCallback(wv2EnvOptsPutTargetVersion),
			syscall.NewCallback(wv2EnvOptsGetAllowSSO),
			syscall.NewCallback(wv2EnvOptsPutAllowSSO),
		)
		vtblEnvOpts4 = allocVtable(
			qiEO, arEO, rlEO,
			syscall.NewCallback(wv2EnvOpts4GetCustomSchemes),
			syscall.NewCallback(wv2EnvOpts4SetCustomSchemes),
		)

		// ICoreWebView2CustomSchemeRegistration.
		vtblCustomScheme = allocVtable(
			syscall.NewCallback(wv2CustomSchemeQI),
			arH, rlH,
			syscall.NewCallback(wv2CustomSchemeGetName),
			syscall.NewCallback(wv2CustomSchemeGetTreatAsSecure),
			syscall.NewCallback(wv2CustomSchemePutTreatAsSecure),
			syscall.NewCallback(wv2CustomSchemeGetAllowedOrigins),
			syscall.NewCallback(wv2CustomSchemeSetAllowedOrigins),
			syscall.NewCallback(wv2CustomSchemeGetHasAuthority),
			syscall.NewCallback(wv2CustomSchemePutHasAuthority),
		)
	})
}

func newWV2Handler1(iid windows.GUID, fn func(a1 uintptr) uintptr) uintptr {
	initWV2COMVtables()
	p := wv2GlobalAlloc(unsafe.Sizeof(wv2COMHeader{}))
	if p == 0 {
		return 0
	}
	id := wv2NextObjID.Add(1)
	h := win32.Deref[wv2COMHeader](p)
	h.vtbl = vtblHandler1
	h.refs = 1
	h.id = id
	wv2ObjMap.Store(id, &wv2Handler1State{iid: iid, fn: fn})
	return p
}

func newWV2Handler2(iid windows.GUID, fn func(a1, a2 uintptr) uintptr) uintptr {
	initWV2COMVtables()
	p := wv2GlobalAlloc(unsafe.Sizeof(wv2COMHeader{}))
	if p == 0 {
		return 0
	}
	id := wv2NextObjID.Add(1)
	h := win32.Deref[wv2COMHeader](p)
	h.vtbl = vtblHandler2
	h.refs = 1
	h.id = id
	wv2ObjMap.Store(id, &wv2Handler2State{iid: iid, fn: fn})
	return p
}

// wv2TargetCompatibleBrowserVersion is the oldest WebView2 Runtime the environment options ask for,
// the one the WebView2 SDK's own options report for its CoreWebView2 baseline. The loader refuses
// options whose TargetCompatibleBrowserVersion is NULL with E_INVALIDARG.
const wv2TargetCompatibleBrowserVersion = "86.0.616.0"

func newWV2EnvOptions(additionalArgs string, customSchemes []string) uintptr {
	initWV2COMVtables()
	p := wv2GlobalAlloc(unsafe.Sizeof(wv2EnvOptionsObj{}))
	if p == 0 {
		return 0
	}
	id := wv2NextObjID.Add(1)
	o := win32.Deref[wv2EnvOptionsObj](p)
	o.vtblOpts = vtblEnvOpts
	o.vtblOpts4 = vtblEnvOpts4
	o.refs = 1
	o.id = id
	wv2ObjMap.Store(id, &wv2EnvOptionsState{
		additionalArgs: additionalArgs,
		targetVersion:  wv2TargetCompatibleBrowserVersion,
		customSchemes:  customSchemes,
	})
	return p
}

func newWV2CustomSchemeRegistration(name string) uintptr {
	initWV2COMVtables()
	p := wv2GlobalAlloc(unsafe.Sizeof(wv2COMHeader{}))
	if p == 0 {
		return 0
	}
	id := wv2NextObjID.Add(1)
	h := win32.Deref[wv2COMHeader](p)
	h.vtbl = vtblCustomScheme
	h.refs = 1
	h.id = id
	wv2ObjMap.Store(id, &wv2CustomSchemeState{
		schemeName:     name,
		secure:         true,
		hasAuth:        true,
		allowedOrigins: []string{"*"},
	})
	return p
}

func wv2HandlerQI(this, riid, ppv uintptr) uintptr {
	if ppv == 0 {
		return comEPointer
	}
	*win32.Deref[uintptr](ppv) = 0
	if this == 0 || riid == 0 {
		return win32.ENoInterface
	}
	h := win32.Deref[wv2COMHeader](this)
	want := *win32.Deref[windows.GUID](riid)
	if want == win32.IIDUnknown {
		wv2HandlerAddRef(this)
		*win32.Deref[uintptr](ppv) = this
		return win32.SOK
	}
	if v, ok := wv2ObjMap.Load(h.id); ok {
		switch st := v.(type) {
		case *wv2Handler1State:
			if want == st.iid {
				wv2HandlerAddRef(this)
				*win32.Deref[uintptr](ppv) = this
				return win32.SOK
			}
		case *wv2Handler2State:
			if want == st.iid {
				wv2HandlerAddRef(this)
				*win32.Deref[uintptr](ppv) = this
				return win32.SOK
			}
		}
	}
	return win32.ENoInterface
}

func wv2HandlerAddRef(this uintptr) uintptr {
	if this == 0 {
		return 0
	}
	h := win32.Deref[wv2COMHeader](this)
	return uintptr(atomic.AddInt32(&h.refs, 1))
}

func wv2HandlerRelease(this uintptr) uintptr {
	if this == 0 {
		return 0
	}
	h := win32.Deref[wv2COMHeader](this)
	n := atomic.AddInt32(&h.refs, -1)
	if n == 0 {
		wv2ObjMap.Delete(h.id)
		win32.GlobalFree.Call(this)
		return 0
	}
	if n < 0 {
		return 0
	}
	return uintptr(n)
}

func wv2Handler1Invoke(this, a1 uintptr) uintptr {
	if this == 0 {
		return win32.SOK
	}
	h := win32.Deref[wv2COMHeader](this)
	if v, ok := wv2ObjMap.Load(h.id); ok {
		if st, ok := v.(*wv2Handler1State); ok && st.fn != nil {
			return st.fn(a1)
		}
	}
	return win32.SOK
}

func wv2Handler2Invoke(this, a1, a2 uintptr) uintptr {
	if this == 0 {
		return win32.SOK
	}
	h := win32.Deref[wv2COMHeader](this)
	if v, ok := wv2ObjMap.Load(h.id); ok {
		if st, ok := v.(*wv2Handler2State); ok && st.fn != nil {
			return st.fn(a1, a2)
		}
	}
	return win32.SOK
}

// --- ICoreWebView2EnvironmentOptions + Options4 implementation ---

func envOptsBase(this uintptr) (*wv2EnvOptionsObj, *wv2EnvOptionsState) {
	if this == 0 {
		return nil, nil
	}
	table := *win32.Deref[uintptr](this)
	var base uintptr
	switch table {
	case vtblEnvOpts:
		base = this
	case vtblEnvOpts4:
		base = this - unsafe.Sizeof(uintptr(0))
	default:
		return nil, nil
	}
	o := win32.Deref[wv2EnvOptionsObj](base)
	v, ok := wv2ObjMap.Load(o.id)
	if !ok {
		return o, nil
	}
	st, _ := v.(*wv2EnvOptionsState)
	return o, st
}

func wv2EnvOptsQI(this, riid, ppv uintptr) uintptr {
	if ppv == 0 {
		return comEPointer
	}
	*win32.Deref[uintptr](ppv) = 0
	o, st := envOptsBase(this)
	if o == nil || st == nil || riid == 0 {
		return win32.ENoInterface
	}
	want := *win32.Deref[windows.GUID](riid)
	base := uintptr(unsafe.Pointer(o))
	switch {
	case want == win32.IIDUnknown || want == iidWV2EnvironmentOptions:
		atomic.AddInt32(&o.refs, 1)
		*win32.Deref[uintptr](ppv) = base
		return win32.SOK
	case want == iidWV2EnvironmentOptions4 && len(st.customSchemes) > 0:
		atomic.AddInt32(&o.refs, 1)
		*win32.Deref[uintptr](ppv) = base + unsafe.Sizeof(uintptr(0))
		return win32.SOK
	default:
		return win32.ENoInterface
	}
}

func wv2EnvOptsAddRef(this uintptr) uintptr {
	o, _ := envOptsBase(this)
	if o == nil {
		return 0
	}
	return uintptr(atomic.AddInt32(&o.refs, 1))
}

func wv2EnvOptsRelease(this uintptr) uintptr {
	o, _ := envOptsBase(this)
	if o == nil {
		return 0
	}
	n := atomic.AddInt32(&o.refs, -1)
	if n == 0 {
		wv2ObjMap.Delete(o.id)
		win32.GlobalFree.Call(uintptr(unsafe.Pointer(o)))
		return 0
	}
	if n < 0 {
		return 0
	}
	return uintptr(n)
}

func wv2EnvOptsGetAdditionalArgs(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	_, st := envOptsBase(this)
	if st == nil || st.additionalArgs == "" {
		*win32.Deref[uintptr](out) = 0
		return win32.SOK
	}
	p := coTaskMemDupUTF16(st.additionalArgs)
	if p == 0 {
		*win32.Deref[uintptr](out) = 0
		return comEOutOfMemory
	}
	*win32.Deref[uintptr](out) = p
	return win32.SOK
}

func wv2EnvOptsPutAdditionalArgs(this, val uintptr) uintptr {
	_, st := envOptsBase(this)
	if st != nil {
		if val == 0 {
			st.additionalArgs = ""
		} else {
			st.additionalArgs = windows.UTF16PtrToString((*uint16)(win32.Ptr(val)))
		}
	}
	return win32.SOK
}

func wv2EnvOptsGetLanguage(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	_, st := envOptsBase(this)
	if st == nil || st.language == "" {
		*win32.Deref[uintptr](out) = 0
		return win32.SOK
	}
	p := coTaskMemDupUTF16(st.language)
	if p == 0 {
		*win32.Deref[uintptr](out) = 0
		return comEOutOfMemory
	}
	*win32.Deref[uintptr](out) = p
	return win32.SOK
}

func wv2EnvOptsPutLanguage(this, val uintptr) uintptr {
	_, st := envOptsBase(this)
	if st != nil && val != 0 {
		st.language = windows.UTF16PtrToString((*uint16)(win32.Ptr(val)))
	}
	return win32.SOK
}

func wv2EnvOptsGetTargetVersion(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	_, st := envOptsBase(this)
	if st == nil || st.targetVersion == "" {
		*win32.Deref[uintptr](out) = 0
		return win32.SOK
	}
	p := coTaskMemDupUTF16(st.targetVersion)
	if p == 0 {
		*win32.Deref[uintptr](out) = 0
		return comEOutOfMemory
	}
	*win32.Deref[uintptr](out) = p
	return win32.SOK
}

func wv2EnvOptsPutTargetVersion(this, val uintptr) uintptr {
	_, st := envOptsBase(this)
	if st != nil && val != 0 {
		st.targetVersion = windows.UTF16PtrToString((*uint16)(win32.Ptr(val)))
	}
	return win32.SOK
}

func wv2EnvOptsGetAllowSSO(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	_, st := envOptsBase(this)
	var v int32
	if st != nil && st.allowSSO {
		v = 1
	}
	*win32.Deref[int32](out) = v
	return win32.SOK
}

func wv2EnvOptsPutAllowSSO(this, val uintptr) uintptr {
	_, st := envOptsBase(this)
	if st != nil {
		st.allowSSO = val != 0
	}
	return win32.SOK
}

func wv2EnvOpts4GetCustomSchemes(this, countOut, regsOut uintptr) uintptr {
	if countOut == 0 || regsOut == 0 {
		return comEPointer
	}
	*win32.Deref[uint32](countOut) = 0
	*win32.Deref[uintptr](regsOut) = 0
	_, st := envOptsBase(this)
	if st == nil || len(st.customSchemes) == 0 {
		return win32.SOK
	}
	n := len(st.customSchemes)
	arr, _, _ := procCoTaskMemAlloc.Call(uintptr(n) * unsafe.Sizeof(uintptr(0)))
	if arr == 0 {
		return comEOutOfMemory
	}
	slots := unsafe.Slice(win32.Deref[uintptr](arr), n)
	for i, name := range st.customSchemes {
		reg := newWV2CustomSchemeRegistration(name)
		if reg == 0 {
			for j := 0; j < i; j++ {
				win32.ComRelease(slots[j])
			}
			win32.CoTaskMemFree.Call(arr)
			return comEOutOfMemory
		}
		slots[i] = reg
	}
	*win32.Deref[uint32](countOut) = uint32(n)
	*win32.Deref[uintptr](regsOut) = arr
	return win32.SOK
}

func wv2EnvOpts4SetCustomSchemes(_, _, _ uintptr) uintptr {
	return win32.SOK
}

// --- ICoreWebView2CustomSchemeRegistration implementation ---

func customSchemeState(this uintptr) *wv2CustomSchemeState {
	if this == 0 {
		return nil
	}
	h := win32.Deref[wv2COMHeader](this)
	v, _ := wv2ObjMap.Load(h.id)
	st, _ := v.(*wv2CustomSchemeState)
	return st
}

func wv2CustomSchemeQI(this, riid, ppv uintptr) uintptr {
	if ppv == 0 {
		return comEPointer
	}
	*win32.Deref[uintptr](ppv) = 0
	if this == 0 || riid == 0 {
		return win32.ENoInterface
	}
	want := *win32.Deref[windows.GUID](riid)
	if want == win32.IIDUnknown || want == iidWV2CustomSchemeRegistration {
		wv2HandlerAddRef(this)
		*win32.Deref[uintptr](ppv) = this
		return win32.SOK
	}
	return win32.ENoInterface
}

func wv2CustomSchemeGetName(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	st := customSchemeState(this)
	if st == nil {
		*win32.Deref[uintptr](out) = 0
		return win32.SOK
	}
	p := coTaskMemDupUTF16(st.schemeName)
	if p == 0 {
		*win32.Deref[uintptr](out) = 0
		return comEOutOfMemory
	}
	*win32.Deref[uintptr](out) = p
	return win32.SOK
}

func wv2CustomSchemeGetTreatAsSecure(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	st := customSchemeState(this)
	var v int32
	if st != nil && st.secure {
		v = 1
	}
	*win32.Deref[int32](out) = v
	return win32.SOK
}

func wv2CustomSchemePutTreatAsSecure(this, val uintptr) uintptr {
	if st := customSchemeState(this); st != nil {
		st.secure = val != 0
	}
	return win32.SOK
}

func wv2CustomSchemeGetAllowedOrigins(this, countOut, originsOut uintptr) uintptr {
	if countOut == 0 || originsOut == 0 {
		return comEPointer
	}
	*win32.Deref[uint32](countOut) = 0
	*win32.Deref[uintptr](originsOut) = 0
	st := customSchemeState(this)
	if st == nil || len(st.allowedOrigins) == 0 {
		return win32.SOK
	}
	n := len(st.allowedOrigins)
	arr, _, _ := procCoTaskMemAlloc.Call(uintptr(n) * unsafe.Sizeof(uintptr(0)))
	if arr == 0 {
		return comEOutOfMemory
	}
	slots := unsafe.Slice(win32.Deref[uintptr](arr), n)
	for i, orig := range st.allowedOrigins {
		p := coTaskMemDupUTF16(orig)
		if p == 0 {
			for j := 0; j < i; j++ {
				win32.CoTaskMemFree.Call(slots[j])
			}
			win32.CoTaskMemFree.Call(arr)
			return comEOutOfMemory
		}
		slots[i] = p
	}
	*win32.Deref[uint32](countOut) = uint32(n)
	*win32.Deref[uintptr](originsOut) = arr
	return win32.SOK
}

func wv2CustomSchemeSetAllowedOrigins(this, count, origins uintptr) uintptr {
	st := customSchemeState(this)
	if st == nil {
		return win32.SOK
	}
	if count == 0 || origins == 0 {
		st.allowedOrigins = nil
		return win32.SOK
	}
	ptrs := unsafe.Slice(win32.Deref[uintptr](origins), int(count))
	list := make([]string, 0, len(ptrs))
	for _, p := range ptrs {
		if p != 0 {
			list = append(list, windows.UTF16PtrToString((*uint16)(win32.Ptr(p))))
		}
	}
	st.allowedOrigins = list
	return win32.SOK
}

func wv2CustomSchemeGetHasAuthority(this, out uintptr) uintptr {
	if out == 0 {
		return comEPointer
	}
	st := customSchemeState(this)
	var v int32
	if st != nil && st.hasAuth {
		v = 1
	}
	*win32.Deref[int32](out) = v
	return win32.SOK
}

func wv2CustomSchemePutHasAuthority(this, val uintptr) uintptr {
	if st := customSchemeState(this); st != nil {
		st.hasAuth = val != 0
	}
	return win32.SOK
}
