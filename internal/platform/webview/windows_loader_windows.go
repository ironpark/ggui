//go:build windows

package webview

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

const (
	// Restricted DLL search flags so LoadLibraryExW resolves only from the DLL's
	// own protected absolute directory and System32 — never CWD or PATH.
	loadLibrarySearchDLLLoadDir = 0x00000100
	loadLibrarySearchSystem32   = 0x00000800
	loaderSafeFlags             = loadLibrarySearchDLLLoadDir | loadLibrarySearchSystem32

	// WinVerifyTrust constants from wintrust.h / softpub.h.
	wtdUINone                        = 2
	wtdRevokeNone                    = 0
	wtdChoiceFile                    = 1
	wtdStateActionVerify             = 1
	wtdStateActionClose              = 2
	wtdCacheOnlyURLRetrieval         = 0x00000004
	wtdRevocationCheckNone           = 0x00000010
	invalidHandleValue       uintptr = ^uintptr(0)
)

var (
	dllWintrust        = windows.NewLazySystemDLL("wintrust.dll")
	procWinVerifyTrust = dllWintrust.NewProc("WinVerifyTrust")

	wintrustActionGenericVerifyV2 = win32.MustGUID("{00AAC56B-CD44-11D0-8CC2-00C04FC295EE}")
)

type winTrustFileInfo struct {
	cbStruct      uint32
	pcwszFilePath *uint16
	_             uintptr // hFile (WINTRUST_FILE_INFO ABI layout)
	_             uintptr // pgKnownSubject (WINTRUST_FILE_INFO ABI layout)
}

type winTrustData struct {
	cbStruct            uint32
	pPolicyCallbackData uintptr
	pSIPClientData      uintptr
	dwUIChoice          uint32
	fdwRevocationChecks uint32
	dwUnionChoice       uint32
	pFile               *winTrustFileInfo
	dwStateAction       uint32
	hWVTStateData       uintptr
	pwszURLReference    *uint16
	dwProvFlags         uint32
	dwUIContext         uint32
	pSignatureSettings  uintptr
}

// verifyAuthenticode validates path's Authenticode signature via WinVerifyTrust
// without network revocation stalls or UI prompts.
func verifyAuthenticode(path string) error {
	if err := procWinVerifyTrust.Find(); err != nil {
		return fmt.Errorf("%w: wintrust unavailable: %v", ErrLoaderUntrusted, err)
	}
	u16, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrLoaderUntrusted, err)
	}
	fi := winTrustFileInfo{
		cbStruct:      uint32(unsafe.Sizeof(winTrustFileInfo{})),
		pcwszFilePath: u16,
	}
	data := winTrustData{
		cbStruct:            uint32(unsafe.Sizeof(winTrustData{})),
		dwUIChoice:          wtdUINone,
		fdwRevocationChecks: wtdRevokeNone,
		dwUnionChoice:       wtdChoiceFile,
		pFile:               &fi,
		dwStateAction:       wtdStateActionVerify,
		dwProvFlags:         wtdCacheOnlyURLRetrieval | wtdRevocationCheckNone,
	}
	action := wintrustActionGenericVerifyV2
	r, _, _ := procWinVerifyTrust.Call(
		uintptr(invalidHandleValue),
		uintptr(unsafe.Pointer(&action)),
		uintptr(unsafe.Pointer(&data)),
	)
	// Always close WinVerifyTrust state data handle to avoid leaking crypto handles.
	data.dwStateAction = wtdStateActionClose
	procWinVerifyTrust.Call(
		uintptr(invalidHandleValue),
		uintptr(unsafe.Pointer(&action)),
		uintptr(unsafe.Pointer(&data)),
	)
	if r != 0 {
		return fmt.Errorf("%w: WinVerifyTrust returned 0x%08x", ErrLoaderUntrusted, uint32(r))
	}
	return nil
}

type webView2Loader struct {
	handle        windows.Handle
	path          string
	sha256        string
	procCreateEnv uintptr
	procGetVer    uintptr
}

var (
	wv2LoaderMu     sync.Mutex
	wv2LoaderCached *webView2Loader
)

// loadWebView2Loader locates, verifies (absolute path, PE architecture,
// optional SHA-256 pin, and Authenticode signature), and loads the official SDK
// WebView2Loader.dll via LoadLibraryExW with restricted search flags.
// Never falls back to undocumented EmbeddedBrowserWebView.dll ABIs.
func loadWebView2Loader() (*webView2Loader, error) {
	wv2LoaderMu.Lock()
	defer wv2LoaderMu.Unlock()
	if wv2LoaderCached != nil {
		return wv2LoaderCached, nil
	}

	envOverride := os.Getenv(WebView2LoaderEnvOverride)
	exePath, _ := os.Executable()
	searchDirs := configuredLoaderSearchDirs()
	pinned := pinnedDigestsForArch(runtime.GOARCH)

	path, digest, err := resolveWebView2LoaderPath(envOverride, exePath, searchDirs, runtime.GOARCH, pinned)
	if err != nil {
		return nil, err
	}

	// Enforce Authenticode verification unless an explicit local test override
	// or explicit SHA-256 digest pin already vouches for the binary.
	if envOverride == "" && len(pinned) == 0 {
		if err := verifyAuthenticode(path); err != nil {
			return nil, err
		}
	}

	h, err := windows.LoadLibraryEx(path, 0, loaderSafeFlags)
	if err != nil {
		return nil, fmt.Errorf("webview: LoadLibraryExW(%s): %w", path, err)
	}

	procCreate, err := windows.GetProcAddress(h, "CreateCoreWebView2EnvironmentWithOptions")
	if err != nil {
		_ = windows.FreeLibrary(h)
		return nil, fmt.Errorf("webview: missing CreateCoreWebView2EnvironmentWithOptions: %w", err)
	}
	procVer, err := windows.GetProcAddress(h, "GetAvailableCoreWebView2BrowserVersionString")
	if err != nil {
		_ = windows.FreeLibrary(h)
		return nil, fmt.Errorf("webview: missing GetAvailableCoreWebView2BrowserVersionString: %w", err)
	}

	l := &webView2Loader{
		handle:        h,
		path:          path,
		sha256:        digest,
		procCreateEnv: procCreate,
		procGetVer:    procVer,
	}
	wv2LoaderCached = l
	return l, nil
}

// availableBrowserVersion queries the installed WebView2 Runtime version string
// via GetAvailableCoreWebView2BrowserVersionString. Returns an error when
// either WebView2Loader.dll or the Evergreen WebView2 Runtime is missing.
func (l *webView2Loader) availableBrowserVersion() (string, error) {
	if l == nil || l.procGetVer == 0 {
		return "", ErrUnavailable
	}
	var verPtr uintptr
	hr, _, _ := syscall.SyscallN(l.procGetVer, 0, uintptr(unsafe.Pointer(&verPtr)))
	if win32.HResultFailed(hr) || verPtr == 0 {
		return "", fmt.Errorf("%w: WebView2 Runtime not installed (0x%08x)", ErrUnavailable, uint32(hr))
	}
	defer win32.CoTaskMemFree.Call(verPtr)
	ver := windows.UTF16PtrToString((*uint16)(win32.Ptr(verPtr)))
	if ver == "" {
		return "", errors.New("webview: empty WebView2 browser version")
	}
	return ver, nil
}
