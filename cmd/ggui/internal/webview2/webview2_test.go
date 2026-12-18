package webview2

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// The SHA-256 of the WebView2 SDK 1.0.2903.40 loaders as NuGet ships them.
// amd64 and arm64 are also pinned in internal/platform/webview.
var wantSHA256 = map[string]string{
	"amd64": "462b36fd1be6ca9f7563466a89e57c41ef4a4def3e0a84fa885d203aea4a3aaf",
	"386":   "6f59ad578fde1f65c44b6935dab0901f014b5268e056b930fb34c0919f1bf4b9",
	"arm64": "cb561ae4537e39bba5dd8af1f648f189d9562b1003fd110a9e889ace527fb4e8",
}

func TestLoaders(t *testing.T) {
	machines := map[string]uint16{
		"amd64": pe.IMAGE_FILE_MACHINE_AMD64,
		"386":   pe.IMAGE_FILE_MACHINE_I386,
		"arm64": pe.IMAGE_FILE_MACHINE_ARM64,
	}
	for arch, want := range wantSHA256 {
		b, err := Loader(arch)
		if err != nil {
			t.Fatalf("Loader(%s): %v", arch, err)
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("loader for %s: SHA-256 %s, want %s", arch, got, want)
		}
		f, err := pe.NewFile(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("loader for %s: %v", arch, err)
		}
		if f.Machine != machines[arch] {
			t.Errorf("loader for %s: PE machine %#x, want %#x", arch, f.Machine, machines[arch])
		}
	}
	if _, err := Loader("riscv64"); err == nil {
		t.Error("Loader(riscv64) returned a loader")
	}
}

// TestMarkerMatchesGGUI keeps Marker in step with the string ggui.WebView
// leaves in a program.
func TestMarkerMatchesGGUI(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "webview.go"))
	if err != nil {
		t.Skipf("the ggui package's source is not here: %v", err)
	}
	if !bytes.Contains(src, []byte("const webViewMarker = "+strconv.Quote(Marker))) {
		t.Fatalf("webview.go does not declare webViewMarker as %q", Marker)
	}
}

func TestContainsAcrossChunks(t *testing.T) {
	needle := []byte(Marker)
	for _, at := range []int{0, 1<<20 - len(needle)/2, 1 << 20, 3<<20 - 1} {
		data := make([]byte, 3<<20+len(needle))
		copy(data[at:], needle)
		ok, err := contains(bytes.NewReader(data), needle)
		if err != nil || !ok {
			t.Errorf("marker at %d: contains = %v, %v", at, ok, err)
		}
	}
	ok, err := contains(bytes.NewReader(make([]byte, 3<<20)), needle)
	if err != nil || ok {
		t.Errorf("no marker: contains = %v, %v", ok, err)
	}
}

func TestPlace(t *testing.T) {
	dir := t.TempDir()
	with := filepath.Join(dir, "with.exe")
	without := filepath.Join(dir, "without.exe")
	if err := os.WriteFile(with, append([]byte("MZ...."), Marker...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(without, []byte("MZ...."), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mode     string
		programs []string
		want     bool
	}{
		{"", []string{without}, false},
		{Auto, []string{without}, false},
		{Auto, []string{without, with}, true},
		{"", []string{with}, true},
		{Never, []string{with}, false},
		{Always, []string{without}, true},
	} {
		out := t.TempDir()
		paths, err := Place(tc.mode, "amd64", out, tc.programs...)
		if err != nil {
			t.Fatalf("Place(%q): %v", tc.mode, err)
		}
		_, statErr := os.Stat(filepath.Join(out, FileName))
		if got := statErr == nil; got != tc.want || (len(paths) == 2) != tc.want {
			t.Errorf("Place(%q, %v): wrote %v (paths %v), want %v", tc.mode, tc.programs, got, paths, tc.want)
		}
		if tc.want {
			if _, err := os.Stat(filepath.Join(out, LicenseFileName)); err != nil {
				t.Errorf("Place(%q): no license beside the loader: %v", tc.mode, err)
			}
		}
	}
	if _, err := Place("sometimes", "amd64", t.TempDir(), with); err == nil {
		t.Error("Place accepted an unknown mode")
	}
}

func TestValidMode(t *testing.T) {
	for _, m := range []string{"", Auto, Always, Never} {
		if !ValidMode(m) {
			t.Errorf("ValidMode(%q) = false", m)
		}
	}
	if ValidMode("yes") {
		t.Error(`ValidMode("yes") = true`)
	}
}
