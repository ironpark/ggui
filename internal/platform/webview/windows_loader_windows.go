//go:build windows

package webview

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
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
	wtdRevocationCheckNone           = 0x00000010
	wtdCacheOnlyURLRetrieval         = 0x00001000
	invalidHandleValue       uintptr = ^uintptr(0)

	// CryptoAPI CertGetNameStringW constants from wincrypt.h.
	certNameAttrType          = 3
	certNameSimpleDisplayType = 4

	// Negative probe cache TTL so repeated Available() calls don't rescan disk
	// every frame when WebView2Loader.dll or the runtime is absent.
	loaderNegCacheTTL = 5 * time.Second
)

var (
	dllWintrust                        = windows.NewLazySystemDLL("wintrust.dll")
	procWinVerifyTrust                 = dllWintrust.NewProc("WinVerifyTrust")
	procWTHelperProvDataFromStateData  = dllWintrust.NewProc("WTHelperProvDataFromStateData")
	procWTHelperGetProvSignerFromChain = dllWintrust.NewProc("WTHelperGetProvSignerFromChain")
	procWTHelperGetProvCertFromChain   = dllWintrust.NewProc("WTHelperGetProvCertFromChain")

	dllCrypt32          = windows.NewLazySystemDLL("crypt32.dll")
	procCertGetNameStrW = dllCrypt32.NewProc("CertGetNameStringW")

	wintrustActionGenericVerifyV2 = win32.MustGUID("{00AAC56B-CD44-11D0-8CC2-00C04FC295EE}")
)

type winTrustFileInfo struct {
	cbStruct      uint32
	pcwszFilePath *uint16
	hFile         uintptr
	_             uintptr // pgKnownSubject (Win32 WINTRUST_FILE_INFO ABI layout)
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

// cryptProviderCert mirrors the leading fields of wintrust.h CRYPT_PROVIDER_CERT.
type cryptProviderCert struct {
	_     uint32  // cbStruct (Win32 CRYPT_PROVIDER_CERT ABI layout)
	pCert uintptr // PCCERT_CONTEXT
}

// verifyAuthenticodeHandle validates the Authenticode signature of the already
// open read-only-shared file handle hFile (at path) via WinVerifyTrust and
// verifies that the leaf signer certificate identifies Microsoft Corporation.
func verifyAuthenticodeHandle(path string, hFile windows.Handle) error {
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
		hFile:         uintptr(hFile),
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
	var signerErr error
	if r == 0 {
		signerErr = verifyMicrosoftSignerFromStateData(data.hWVTStateData)
	}
	// Always close WinVerifyTrust state data handle to avoid leaking crypto handles.
	data.dwStateAction = wtdStateActionClose
	procWinVerifyTrust.Call(
		uintptr(invalidHandleValue),
		uintptr(unsafe.Pointer(&action)),
		uintptr(unsafe.Pointer(&data)),
	)
	runtime.KeepAlive(u16)
	runtime.KeepAlive(&fi)
	if r != 0 {
		return fmt.Errorf("%w: WinVerifyTrust returned 0x%08x", ErrLoaderUntrusted, uint32(r))
	}
	return signerErr
}

// verifyMicrosoftSignerFromStateData inspects the WinVerifyTrust provider state
// chain before WTD_STATEACTION_CLOSE and requires a Microsoft Corporation
// Authenticode leaf signer.
func verifyMicrosoftSignerFromStateData(hStateData uintptr) error {
	if hStateData == 0 {
		return fmt.Errorf("%w: empty WinVerifyTrust state data", ErrLoaderUntrusted)
	}
	if err := procWTHelperProvDataFromStateData.Find(); err != nil {
		return fmt.Errorf("%w: WTHelperProvDataFromStateData unavailable: %v", ErrLoaderUntrusted, err)
	}
	if err := procWTHelperGetProvSignerFromChain.Find(); err != nil {
		return fmt.Errorf("%w: WTHelperGetProvSignerFromChain unavailable: %v", ErrLoaderUntrusted, err)
	}
	if err := procWTHelperGetProvCertFromChain.Find(); err != nil {
		return fmt.Errorf("%w: WTHelperGetProvCertFromChain unavailable: %v", ErrLoaderUntrusted, err)
	}
	if err := procCertGetNameStrW.Find(); err != nil {
		return fmt.Errorf("%w: CertGetNameStringW unavailable: %v", ErrLoaderUntrusted, err)
	}

	provData, _, _ := procWTHelperProvDataFromStateData.Call(hStateData)
	if provData == 0 {
		return fmt.Errorf("%w: missing CRYPT_PROVIDER_DATA", ErrLoaderUntrusted)
	}
	signer, _, _ := procWTHelperGetProvSignerFromChain.Call(provData, 0, 0, 0)
	if signer == 0 {
		return fmt.Errorf("%w: missing primary signer", ErrLoaderUntrusted)
	}
	provCertPtr, _, _ := procWTHelperGetProvCertFromChain.Call(signer, 0)
	if provCertPtr == 0 {
		return fmt.Errorf("%w: missing signer certificate", ErrLoaderUntrusted)
	}
	provCert := win32.Deref[cryptProviderCert](provCertPtr)
	if provCert.pCert == 0 {
		return fmt.Errorf("%w: nil signer CERT_CONTEXT", ErrLoaderUntrusted)
	}

	// Read simple display name (CN) and Organization (O, OID 2.5.4.10).
	if name := certGetNameString(provCert.pCert, certNameSimpleDisplayType, nil); isTrustedMicrosoftSigner(name) {
		return nil
	}
	orgOID := []byte("2.5.4.10\x00")
	if org := certGetNameString(provCert.pCert, certNameAttrType, &orgOID[0]); isTrustedMicrosoftSigner(org) {
		return nil
	}
	return fmt.Errorf("%w: signer is not Microsoft Corporation", ErrLoaderUntrusted)
}

func certGetNameString(certCtx uintptr, nameType uint32, typePara *byte) string {
	var buf [256]uint16
	n, _, _ := procCertGetNameStrW.Call(
		certCtx,
		uintptr(nameType),
		0,
		uintptr(unsafe.Pointer(typePara)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if n <= 1 {
		return ""
	}
	return windows.UTF16ToString(buf[:n-1])
}

// openAndVerifyLoaderLocked opens candidate path with read-only sharing (no
// write/delete share) to prevent TOCTOU swaps across PE check, SHA-256 check,
// WinVerifyTrust, and LoadLibraryEx. Caller must close the returned handle.
func openAndVerifyLoaderLocked(path, goarch string, pinned []string) (windows.Handle, string, error) {
	if err := validateAbsoluteLocalPath(path); err != nil {
		return 0, "", err
	}
	u16, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, "", fmt.Errorf("%w: %v", ErrLoaderUnsafePath, err)
	}
	// FILE_SHARE_READ only: denies concurrent writers/deleters while we verify
	// and map the DLL via LoadLibraryEx.
	hFile, err := windows.CreateFile(
		u16,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return 0, "", os.ErrNotExist
		}
		return 0, "", err
	}
	keepOpen := false
	defer func() {
		if !keepOpen {
			_ = windows.CloseHandle(hFile)
		}
	}()

	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(hFile, &info); err != nil {
		return 0, "", err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
		return 0, "", fmt.Errorf("%w: %s is not a regular file", ErrLoaderUnsafePath, path)
	}
	const maxLoaderBytes = 16 << 20
	size := (int64(info.FileSizeHigh) << 32) | int64(info.FileSizeLow)
	if size <= 0 || size > maxLoaderBytes {
		return 0, "", fmt.Errorf("%w: unexpected file size %d", ErrLoaderInvalidPE, size)
	}

	data := make([]byte, size)
	var readTotal int
	for readTotal < len(data) {
		var n uint32
		if err := windows.ReadFile(hFile, data[readTotal:], &n, nil); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, "", err
		}
		if n == 0 {
			break
		}
		readTotal += int(n)
	}
	data = data[:readTotal]

	if err := validateLoaderPE(data, goarch); err != nil {
		return 0, "", err
	}
	digest, err := verifyLoaderDigest(data, pinned)
	if err != nil {
		return 0, "", err
	}
	if shouldVerifyAuthenticode(pinned) {
		if err := verifyAuthenticodeHandle(path, hFile); err != nil {
			return 0, "", err
		}
	}
	keepOpen = true
	return hFile, digest, nil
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
// optional SHA-256 pin, and Microsoft Authenticode signature under a read-only
// share lock), and loads the official SDK WebView2Loader.dll via LoadLibraryExW
// with restricted search flags.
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
	candidates := webView2LoaderCandidates(envOverride, exePath, searchDirs, runtime.GOARCH)

	var lastErr error
	for _, path := range candidates {
		hFile, digest, err := openAndVerifyLoaderLocked(path, runtime.GOARCH, pinned)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				lastErr = err
			}
			continue
		}
		// Keep hFile open across LoadLibraryEx so the verified file cannot be
		// replaced or deleted between verification and mapping.
		h, loadErr := windows.LoadLibraryEx(path, 0, loaderSafeFlags)
		_ = windows.CloseHandle(hFile)
		if loadErr != nil {
			lastErr = fmt.Errorf("webview: LoadLibraryExW(%s): %w", path, loadErr)
			continue
		}

		procCreate, err := windows.GetProcAddress(h, "CreateCoreWebView2EnvironmentWithOptions")
		if err != nil {
			_ = windows.FreeLibrary(h)
			lastErr = fmt.Errorf("webview: missing CreateCoreWebView2EnvironmentWithOptions: %w", err)
			continue
		}
		procVer, err := windows.GetProcAddress(h, "GetAvailableCoreWebView2BrowserVersionString")
		if err != nil {
			_ = windows.FreeLibrary(h)
			lastErr = fmt.Errorf("webview: missing GetAvailableCoreWebView2BrowserVersionString: %w", err)
			continue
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
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, ErrLoaderNotFound
}

// availableBrowserVersion queries the installed WebView2 Runtime version string
// via GetAvailableCoreWebView2BrowserVersionString. Returns an error when
// either WebView2Loader.dll or the Evergreen WebView2 Runtime is missing.
func (l *webView2Loader) availableBrowserVersion() (string, error) {
	if l == nil || l.procGetVer == 0 {
		return "", ErrUnavailable
	}
	var verPtr uintptr
	hr := win32.StdCall(l.procGetVer, 0, uintptr(unsafe.Pointer(&verPtr)))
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
