package installer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParsePayloadRejectsSymlinksTraversalAndUnsafeMeta(t *testing.T) {
	t.Parallel()

	// 1. Reject symlink entries in ZIP.
	t.Run("symlink entry", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create(metaEntryName)
		_, _ = w.Write([]byte(`{"name":"App","id":"com.example.app","version":"1.0","executable":"App.exe"}`))
		hdr := &zip.FileHeader{Name: "files/link.txt"}
		hdr.SetMode(os.ModeSymlink | 0o777)
		sw, _ := zw.CreateHeader(hdr)
		_, _ = sw.Write([]byte("/etc/passwd"))
		_ = zw.Close()

		if _, err := ParsePayload(buf.Bytes()); err == nil {
			t.Fatal("ParsePayload accepted symlink entry")
		}
	})

	// 2. Reject raw .. traversal segments before path.Clean.
	t.Run("raw traversal", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create("files/sub/../../meta.json")
		_, _ = w.Write([]byte(`{"name":"App","id":"com.example.app","version":"1.0","executable":"App.exe"}`))
		fw, _ := zw.Create("files/App.exe")
		_, _ = fw.Write([]byte("bin"))
		_ = zw.Close()

		if _, err := ParsePayload(buf.Bytes()); err == nil {
			t.Fatal("ParsePayload accepted raw .. traversal path")
		}
	})

	// 3. Reject unsafe Meta.Name and Meta.ID.
	t.Run("unsafe metadata", func(t *testing.T) {
		for _, badName := range []string{"../evil", `a\b`, "a/b", "CON", "App."} {
			_, err := PackPayload(Metadata{
				Name:       badName,
				ID:         "com.example.app",
				Version:    "1.0",
				Executable: "App.exe",
			}, nil, map[string][]byte{"App.exe": []byte("bin")})
			if err == nil {
				t.Errorf("PackPayload accepted unsafe Meta.Name %q", badName)
			}
		}
		for _, badID := range []string{"../evil", `a\b`, "a/b"} {
			_, err := PackPayload(Metadata{
				Name:       "App",
				ID:         badID,
				Version:    "1.0",
				Executable: "App.exe",
			}, nil, map[string][]byte{"App.exe": []byte("bin")})
			if err == nil {
				t.Errorf("PackPayload accepted unsafe Meta.ID %q", badID)
			}
		}
	})
}

func TestInstallRejectsSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks require elevated privileges on Windows")
	}
	t.Parallel()

	outside := t.TempDir()
	victim := filepath.Join(outside, "victim.txt")
	if err := os.WriteFile(victim, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	installDir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(installDir, "sub")); err != nil {
		t.Fatal(err)
	}

	raw, err := PackPayload(Metadata{
		Name:       "SafeApp",
		ID:         "com.example.safe",
		Version:    "1.0.0",
		Executable: "SafeApp.exe",
	}, nil, map[string][]byte{
		"SafeApp.exe":    []byte("exe"),
		"sub/victim.txt": []byte("overwritten"),
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParsePayload(raw)
	if err != nil {
		t.Fatal(err)
	}

	fb := newFakeBackend(t)
	err = Install(context.Background(), p, InstallOptions{InstallDir: installDir}, fb, nil)
	if err == nil {
		t.Fatal("Install succeeded despite symlinked subdirectory escaping installDir")
	}
	got, err := os.ReadFile(victim)
	if err != nil || string(got) != "original" {
		t.Fatalf("outside victim file was modified: got=%q err=%v", got, err)
	}
}

func TestUninstallRejectsTamperedManifestTargets(t *testing.T) {
	t.Parallel()

	installDir := t.TempDir()
	outside := t.TempDir()
	victimFile := filepath.Join(outside, "important.txt")
	victimLnk := filepath.Join(outside, "outside.lnk")
	if err := os.WriteFile(victimFile, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(victimLnk, []byte("keep-lnk"), 0o644); err != nil {
		t.Fatal(err)
	}

	fb := newFakeBackend(t)
	// Seed an HKLM key and a user PATH env var to verify a user-scoped manifest cannot delete them.
	_ = fb.SetRegistryValue(RegistryHKLM, `Software\SystemOwned\App`, "Keep", StringValue("yes"))
	_ = fb.SetEnv(ScopeUser, "PATH", `C:\Windows`)

	meta := Metadata{
		Name:       "TamperTest",
		ID:         "com.example.tamper",
		Version:    "1.0.0",
		Executable: "Tamper.exe",
		Scope:      ScopeUser,
	}
	mf := InstallManifest{
		ID:        meta.ID,
		Name:      meta.Name,
		Version:   meta.Version,
		Files:     []string{"Tamper.exe"},
		Shortcuts: []string{victimFile, victimLnk},
		Env:       []ManifestEnvEntry{{Scope: ScopeUser, Name: "PATH"}},
		Registry:  []ManifestRegistryEntry{{Root: RegistryHKLM, Key: `Software\SystemOwned\App`, Name: "Keep", DeleteKey: true}},
	}
	mfBytes, _ := json.Marshal(mf)
	if err := os.WriteFile(filepath.Join(installDir, manifestName), mfBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installDir, "Tamper.exe"), []byte("exe"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Uninstall(context.Background(), meta, installDir, fb, nil); err != nil {
		t.Fatalf("Uninstall error: %v", err)
	}
	if _, err := os.Stat(victimFile); err != nil {
		t.Fatalf("tampered shortcut deleted arbitrary non-.lnk file: %v", err)
	}
	if _, err := os.Stat(victimLnk); err != nil {
		t.Fatalf("tampered shortcut deleted .lnk outside StartMenu/Desktop: %v", err)
	}
	if val, ok, _ := fb.GetRegistryValue(RegistryHKLM, `Software\SystemOwned\App`, "Keep"); !ok || val.String != "yes" {
		t.Fatalf("user-scoped uninstall modified HKLM registry value: ok=%v val=%+v", ok, val)
	}
	if val, ok, _ := fb.GetEnv(ScopeUser, "PATH"); !ok || val != `C:\Windows` {
		t.Fatalf("uninstall deleted protected PATH env var: ok=%v val=%q", ok, val)
	}
}
