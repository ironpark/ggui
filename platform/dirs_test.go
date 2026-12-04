package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeAppDirID(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"com.example.editor", "com.example.editor", false},
		{"Hello World", "Hello World", false},
		{"a/b:c", "a_b_c", false},
		{" .com.example.app. ", "com.example.app", false},
		{"a\tb\x00c", "a_b_c", false},
		{"COM", "COM", false},
		{"COM0", "COM0", false},
		{"COM10", "COM10", false},
		{"LPT0", "LPT0", false},
		{"CONSOLE", "CONSOLE", false},
		{"null", "null", false},
		{"", "", true},
		{"   ", "", true},
		{".", "", true},
		{"..", "", true},
		{"...", "", true},
		{"CON", "", true},
		{"con", "", true},
		{"PRN", "", true},
		{"AUX", "", true},
		{"NUL", "", true},
		{"NUL.txt", "", true},
		{"con.foo.bar", "", true},
		{"COM1", "", true},
		{"com9.log", "", true},
		{"LPT1", "", true},
		{"lpt9.json", "", true},
		{"  nul .txt ", "", true},
	} {
		got, err := sanitizeAppDirID(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("sanitizeAppDirID(%q) = %q, nil; want error", c.in, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("sanitizeAppDirID(%q) = %q, %v; want %q, nil", c.in, got, err, c.want)
		}
	}

	if _, err := AppDirs(""); err == nil {
		t.Error("AppDirs(\"\") = nil error; want error")
	}
	if _, err := AppDirs("NUL.txt"); err == nil {
		t.Error("AppDirs(\"NUL.txt\") = nil error; want error")
	}
}

func TestDarwinAppDirs(t *testing.T) {
	t.Parallel()

	d := darwinAppDirs("/Users/alice", "com.example.app")
	wantSupport := filepath.Join("/Users/alice", "Library", "Application Support", "com.example.app")
	if d.Config != wantSupport {
		t.Errorf("Config = %q; want %q", d.Config, wantSupport)
	}
	if d.Data != wantSupport {
		t.Errorf("Data = %q; want %q", d.Data, wantSupport)
	}
	if want := filepath.Join("/Users/alice", "Library", "Caches", "com.example.app"); d.Cache != want {
		t.Errorf("Cache = %q; want %q", d.Cache, want)
	}
	if want := filepath.Join("/Users/alice", "Library", "Logs", "com.example.app"); d.Logs != want {
		t.Errorf("Logs = %q; want %q", d.Logs, want)
	}
}

func TestWindowsAppDirs(t *testing.T) {
	t.Parallel()

	d := windowsAppDirs(`C:\Users\alice\AppData\Roaming`, `C:\Users\alice\AppData\Local`, "com.example.app")
	if want := filepath.Join(`C:\Users\alice\AppData\Roaming`, "com.example.app"); d.Config != want {
		t.Errorf("Config = %q; want %q", d.Config, want)
	}
	if want := filepath.Join(`C:\Users\alice\AppData\Local`, "com.example.app"); d.Data != want {
		t.Errorf("Data = %q; want %q", d.Data, want)
	}
	if want := filepath.Join(`C:\Users\alice\AppData\Local`, "com.example.app", "Cache"); d.Cache != want {
		t.Errorf("Cache = %q; want %q", d.Cache, want)
	}
	if want := filepath.Join(`C:\Users\alice\AppData\Local`, "com.example.app", "Logs"); d.Logs != want {
		t.Errorf("Logs = %q; want %q", d.Logs, want)
	}
}

func TestXDGAppDirs(t *testing.T) {
	t.Parallel()

	// Defaults when unset.
	emptyEnv := func(string) string { return "" }
	d := xdgAppDirs(emptyEnv, "/home/alice", "com.example.app")
	if want := filepath.Join("/home/alice", ".config", "com.example.app"); d.Config != want {
		t.Errorf("default Config = %q; want %q", d.Config, want)
	}
	if want := filepath.Join("/home/alice", ".local", "share", "com.example.app"); d.Data != want {
		t.Errorf("default Data = %q; want %q", d.Data, want)
	}
	if want := filepath.Join("/home/alice", ".cache", "com.example.app"); d.Cache != want {
		t.Errorf("default Cache = %q; want %q", d.Cache, want)
	}
	if want := filepath.Join("/home/alice", ".local", "state", "com.example.app", "logs"); d.Logs != want {
		t.Errorf("default Logs = %q; want %q", d.Logs, want)
	}

	// Absolute overrides respected.
	custom := map[string]string{
		"XDG_CONFIG_HOME": "/srv/cfg",
		"XDG_DATA_HOME":   "/srv/data",
		"XDG_CACHE_HOME":  "/srv/cache",
		"XDG_STATE_HOME":  "/srv/state",
	}
	d = xdgAppDirs(func(k string) string { return custom[k] }, "/home/alice", "com.example.app")
	if want := filepath.Join("/srv/cfg", "com.example.app"); d.Config != want {
		t.Errorf("custom Config = %q; want %q", d.Config, want)
	}
	if want := filepath.Join("/srv/data", "com.example.app"); d.Data != want {
		t.Errorf("custom Data = %q; want %q", d.Data, want)
	}
	if want := filepath.Join("/srv/cache", "com.example.app"); d.Cache != want {
		t.Errorf("custom Cache = %q; want %q", d.Cache, want)
	}
	if want := filepath.Join("/srv/state", "com.example.app", "logs"); d.Logs != want {
		t.Errorf("custom Logs = %q; want %q", d.Logs, want)
	}

	// Relative XDG paths must be ignored and fall back to defaults.
	rel := map[string]string{
		"XDG_CONFIG_HOME": "relative/cfg",
		"XDG_DATA_HOME":   "./data",
		"XDG_CACHE_HOME":  "cache",
		"XDG_STATE_HOME":  "../state",
	}
	d = xdgAppDirs(func(k string) string { return rel[k] }, "/home/alice", "com.example.app")
	if want := filepath.Join("/home/alice", ".config", "com.example.app"); d.Config != want {
		t.Errorf("relative fallback Config = %q; want %q", d.Config, want)
	}
	if want := filepath.Join("/home/alice", ".local", "share", "com.example.app"); d.Data != want {
		t.Errorf("relative fallback Data = %q; want %q", d.Data, want)
	}
	if want := filepath.Join("/home/alice", ".cache", "com.example.app"); d.Cache != want {
		t.Errorf("relative fallback Cache = %q; want %q", d.Cache, want)
	}
	if want := filepath.Join("/home/alice", ".local", "state", "com.example.app", "logs"); d.Logs != want {
		t.Errorf("relative fallback Logs = %q; want %q", d.Logs, want)
	}
}

func TestAppDirsDoesNotCreateOnDisk(t *testing.T) {
	t.Parallel()

	id := "com.example.ggui-unit-test-nonexistent-" + filepath.Base(t.TempDir())
	dirs, err := AppDirs(id)
	if err != nil {
		if errors.Is(err, ErrUnsupported) {
			t.Skip("AppDirs unsupported on this platform")
		}
		t.Fatalf("AppDirs(%q): %v", id, err)
	}
	for name, p := range map[string]string{
		"Config": dirs.Config,
		"Data":   dirs.Data,
		"Cache":  dirs.Cache,
		"Logs":   dirs.Logs,
	} {
		if p == "" {
			t.Errorf("%s is empty", name)
			continue
		}
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("AppDirs created or found existing %s dir %q (err=%v)", name, p, err)
		}
	}
}
