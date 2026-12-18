package webview

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildSyntheticPE(machine uint16, characteristics uint16, peOffset uint32) []byte {
	total := int(peOffset) + peSignatureSize + peCOFFHeaderSize + 16
	buf := make([]byte, total)
	buf[0], buf[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(buf[0x3c:0x40], peOffset)
	copy(buf[peOffset:], []byte{'P', 'E', 0, 0})
	coff := buf[peOffset+peSignatureSize:]
	binary.LittleEndian.PutUint16(coff[0:2], machine)
	binary.LittleEndian.PutUint16(coff[18:20], characteristics)
	return buf
}

func TestValidateLoaderPE(t *testing.T) {
	amd64DLL := buildSyntheticPE(peMachineAMD64, peCharacteristicDLL, 0x80)
	arm64DLL := buildSyntheticPE(peMachineARM64, peCharacteristicDLL, 0x80)
	i386DLL := buildSyntheticPE(peMachineI386, peCharacteristicDLL, 0x80)
	nonDLL := buildSyntheticPE(peMachineAMD64, 0x0002, 0x80)

	if err := validateLoaderPE(amd64DLL, "amd64"); err != nil {
		t.Fatalf("amd64 DLL rejected on amd64: %v", err)
	}
	if err := validateLoaderPE(arm64DLL, "arm64"); err != nil {
		t.Fatalf("arm64 DLL rejected on arm64: %v", err)
	}
	if err := validateLoaderPE(i386DLL, "386"); err != nil {
		t.Fatalf("386 DLL rejected on 386: %v", err)
	}
	if err := validateLoaderPE(amd64DLL, "386"); !errors.Is(err, ErrLoaderArchMismatch) {
		t.Errorf("amd64 DLL on 386: got %v, want ErrLoaderArchMismatch", err)
	}
	if err := validateLoaderPE(i386DLL, "amd64"); !errors.Is(err, ErrLoaderArchMismatch) {
		t.Errorf("386 DLL on amd64: got %v, want ErrLoaderArchMismatch", err)
	}
	if err := validateLoaderPE(amd64DLL, "arm64"); !errors.Is(err, ErrLoaderArchMismatch) {
		t.Errorf("amd64 DLL on arm64: got %v, want ErrLoaderArchMismatch", err)
	}
	if err := validateLoaderPE(arm64DLL, "amd64"); !errors.Is(err, ErrLoaderArchMismatch) {
		t.Errorf("arm64 DLL on amd64: got %v, want ErrLoaderArchMismatch", err)
	}
	if err := validateLoaderPE(nonDLL, "amd64"); !errors.Is(err, ErrLoaderInvalidPE) {
		t.Errorf("non-DLL PE: got %v, want ErrLoaderInvalidPE", err)
	}

	// Corrupt / truncated inputs.
	corruptCases := [][]byte{
		nil,
		{},
		[]byte("MZ"),
		make([]byte, 128), // missing MZ
		func() []byte { // e_lfanew overflow / out of bounds
			b := make([]byte, 128)
			b[0], b[1] = 'M', 'Z'
			binary.LittleEndian.PutUint32(b[0x3c:0x40], 0xffffffff)
			return b
		}(),
		func() []byte { // bad PE signature
			b := buildSyntheticPE(peMachineAMD64, peCharacteristicDLL, 0x80)
			b[0x80] = 'X'
			return b
		}(),
	}
	for i, c := range corruptCases {
		if err := validateLoaderPE(c, "amd64"); !errors.Is(err, ErrLoaderInvalidPE) {
			t.Errorf("corrupt case %d: got %v, want ErrLoaderInvalidPE", i, err)
		}
	}
}

func FuzzParsePEMachine(f *testing.F) {
	f.Add(buildSyntheticPE(peMachineAMD64, peCharacteristicDLL, 0x80))
	f.Add(buildSyntheticPE(peMachineARM64, peCharacteristicDLL, 0x40))
	f.Add([]byte("MZ"))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _ = parsePEMachine(data)
		_ = validateLoaderPE(data, "amd64")
		_ = validateLoaderPE(data, "arm64")
	})
}

func TestVerifyLoaderDigestAndResolution(t *testing.T) {
	dir := t.TempDir()
	amd64Bytes := buildSyntheticPE(peMachineAMD64, peCharacteristicDLL, 0x80)
	arm64Bytes := buildSyntheticPE(peMachineARM64, peCharacteristicDLL, 0x80)

	sumAMD64 := sha256.Sum256(amd64Bytes)
	hexAMD64 := hex.EncodeToString(sumAMD64[:])
	wrongHex := strings.Repeat("0", 64)

	dllPath := filepath.Join(dir, "WebView2Loader.dll")
	if err := os.WriteFile(dllPath, amd64Bytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// Matching digest succeeds.
	gotPath, gotHex, err := resolveWebView2LoaderPath("", filepath.Join(dir, "app.exe"), nil, "amd64", []string{hexAMD64})
	if err != nil {
		t.Fatalf("resolveWebView2LoaderPath: %v", err)
	}
	if gotPath != dllPath || gotHex != hexAMD64 {
		t.Fatalf("got (%q, %q), want (%q, %q)", gotPath, gotHex, dllPath, hexAMD64)
	}

	// Wrong pinned digest fails with ErrLoaderDigestFailed.
	if _, _, err := resolveWebView2LoaderPath("", filepath.Join(dir, "app.exe"), nil, "amd64", []string{wrongHex}); !errors.Is(err, ErrLoaderDigestFailed) {
		t.Fatalf("wrong digest: got %v, want ErrLoaderDigestFailed", err)
	}

	// Explicit override takes priority over exe directory.
	overrideDir := t.TempDir()
	overridePath := filepath.Join(overrideDir, "WebView2Loader.dll")
	if err := os.WriteFile(overridePath, arm64Bytes, 0o600); err != nil {
		t.Fatal(err)
	}
	gotPath, _, err = resolveWebView2LoaderPath(overridePath, filepath.Join(dir, "app.exe"), nil, "arm64", nil)
	if err != nil {
		t.Fatalf("override resolve failed: %v", err)
	}
	if gotPath != overridePath {
		t.Fatalf("override path = %q, want %q", gotPath, overridePath)
	}

	// PinWebView2LoaderSHA256 rejects malformed hex and stores valid pins.
	if err := PinWebView2LoaderSHA256("amd64", "not-a-sha256"); !errors.Is(err, ErrLoaderDigestFailed) {
		t.Errorf("bad pin accepted: %v", err)
	}
	if err := PinWebView2LoaderSHA256("amd64", OfficialWebView2Loader10290340AMD64SHA256); err != nil {
		t.Fatalf("valid pin failed: %v", err)
	}
	t.Cleanup(func() { _ = PinWebView2LoaderSHA256("amd64") })
	pins := pinnedDigestsForArch("amd64")
	if len(pins) != 1 || pins[0] != OfficialWebView2Loader10290340AMD64SHA256 {
		t.Fatalf("unexpected pins: %v", pins)
	}
}

func TestValidateAbsoluteLocalPath(t *testing.T) {
	bad := []string{
		"",
		"WebView2Loader.dll",
		"./WebView2Loader.dll",
		"../WebView2Loader.dll",
		`\\fileserver\share\WebView2Loader.dll`,
		`//fileserver/share/WebView2Loader.dll`,
		`C:WebView2Loader.dll`,
		"/opt/app/../evil/WebView2Loader.dll",
		"/opt/app/bad\x00.dll",
	}
	for _, p := range bad {
		if err := validateAbsoluteLocalPath(p); !errors.Is(err, ErrLoaderUnsafePath) {
			t.Errorf("validateAbsoluteLocalPath(%q) = %v, want ErrLoaderUnsafePath", p, err)
		}
	}

	good := []string{
		filepath.Join(t.TempDir(), "WebView2Loader.dll"),
		`C:\Program Files\Mako\WebView2Loader.dll`,
	}
	for _, p := range good {
		if err := validateAbsoluteLocalPath(p); err != nil {
			t.Errorf("validateAbsoluteLocalPath(%q) = %v, want nil", p, err)
		}
	}
}

func TestSetWebView2LoaderSearchDirs(t *testing.T) {
	t.Cleanup(func() { SetWebView2LoaderSearchDirs(nil) })

	validDir := t.TempDir()
	SetWebView2LoaderSearchDirs([]string{
		"",
		"relative/path",
		`\\fileserver\share`,
		validDir + string(filepath.Separator) + ".." + string(filepath.Separator) + "escape",
		validDir + string(filepath.Separator),
	})

	got := configuredLoaderSearchDirs()
	if len(got) != 1 || got[0] != filepath.Clean(validDir) {
		t.Fatalf("configuredLoaderSearchDirs() = %v, want [%q]", got, filepath.Clean(validDir))
	}

	// Returned slice must be a defensive copy.
	got[0] = "/mutated"
	if again := configuredLoaderSearchDirs(); len(again) != 1 || again[0] != filepath.Clean(validDir) {
		t.Fatalf("configuredLoaderSearchDirs() mutated: %v", again)
	}
}

func TestLoaderTrustPolicyOverrideNeverSkipsAuthenticode(t *testing.T) {
	// With no SHA-256 pin configured, Authenticode MUST ALWAYS be verified
	// regardless of whether GGUI_WEBVIEW2_LOADER is set.
	if !shouldVerifyAuthenticode(nil) {
		t.Fatal("shouldVerifyAuthenticode(nil) = false, want true")
	}
	if !shouldVerifyAuthenticode([]string{}) {
		t.Fatal("shouldVerifyAuthenticode(empty) = false, want true")
	}
	// Only an explicit SHA-256 pin allows skipping Authenticode (after digest match).
	if shouldVerifyAuthenticode([]string{OfficialWebView2Loader10290340AMD64SHA256}) {
		t.Fatal("shouldVerifyAuthenticode(pinned) = true, want false")
	}

	// Signer verification must accept Microsoft Corporation and reject third parties.
	if !isTrustedMicrosoftSigner("Microsoft Corporation") {
		t.Error("rejected exact Microsoft Corporation signer")
	}
	if !isTrustedMicrosoftSigner("  microsoft corporation  ") {
		t.Error("rejected case-folded Microsoft Corporation signer")
	}
	for _, bad := range []string{"", "Evil Corp", "Microsoft Corporation Fake", "Contoso Ltd"} {
		if isTrustedMicrosoftSigner(bad) {
			t.Errorf("accepted untrusted signer %q", bad)
		}
	}

	// Changing search dirs or pins must bump loaderConfigGen to invalidate negative caches.
	g0 := loaderConfigGen.Load()
	SetWebView2LoaderSearchDirs([]string{t.TempDir()})
	t.Cleanup(func() { SetWebView2LoaderSearchDirs(nil) })
	g1 := loaderConfigGen.Load()
	if g1 <= g0 {
		t.Fatalf("SetWebView2LoaderSearchDirs did not bump loaderConfigGen (%d -> %d)", g0, g1)
	}
	if err := PinWebView2LoaderSHA256("amd64", OfficialWebView2Loader10290340AMD64SHA256); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = PinWebView2LoaderSHA256("amd64") })
	if g2 := loaderConfigGen.Load(); g2 <= g1 {
		t.Fatalf("PinWebView2LoaderSHA256 did not bump loaderConfigGen (%d -> %d)", g1, g2)
	}
}
