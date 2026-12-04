package platform

import (
	"context"
	"maps"
	"runtime"
	"strings"
	"testing"
)

func TestParseMarkedEnv(t *testing.T) {
	t.Parallel()

	marker := "__GGUI_ENV_deadbeef__"
	raw := "Welcome to zsh!\n" +
		marker +
		"FOO=bar\x00" +
		"MULTI=line1\nline2=still\x00" +
		"EMPTY=\x00" +
		ShellEnvVar + "=1\x00" +
		marker +
		"\nGoodbye!\n"

	got, err := parseMarkedEnv([]byte(raw), marker)
	if err != nil {
		t.Fatalf("parseMarkedEnv: %v", err)
	}
	want := map[string]string{
		"FOO":   "bar",
		"MULTI": "line1\nline2=still",
		"EMPTY": "",
	}
	if !maps.Equal(got, want) {
		t.Errorf("parseMarkedEnv =\n%#v\nwant\n%#v", got, want)
	}
}

func TestParseMarkedEnvRejectsFailedDumpAndDoesNotLeakValues(t *testing.T) {
	t.Parallel()

	marker := "__GGUI_ENV_cafebabe__"
	secret := "SUPER_SECRET_TOKEN_987654"

	// Missing start marker.
	if _, err := parseMarkedEnv([]byte("SECRET="+secret+"\x00"), marker); err == nil {
		t.Error("expected error when start marker is missing")
	} else if strings.Contains(err.Error(), secret) {
		t.Errorf("error leaked secret value: %v", err)
	}

	// Start marker present, closing marker missing (e.g. env -0 failed with &&).
	truncated := marker + "SECRET=" + secret + "\x00"
	if _, err := parseMarkedEnv([]byte(truncated), marker); err == nil {
		t.Error("expected error when closing marker is missing")
	} else if strings.Contains(err.Error(), secret) {
		t.Errorf("error leaked secret value: %v", err)
	}
}

func TestShellProbeArgs(t *testing.T) {
	t.Parallel()

	for _, shell := range []string{"/bin/bash", "/bin/zsh", "/opt/homebrew/bin/fish", "/bin/ksh", "/bin/sh", "/usr/bin/dash"} {
		args, err := shellProbeArgs(shell, "cmd")
		if err != nil {
			t.Errorf("shellProbeArgs(%q): %v", shell, err)
			continue
		}
		if strings.Join(args, " ") != "-l -i -c cmd" {
			t.Errorf("shellProbeArgs(%q) = %v; want [-l -i -c cmd]", shell, args)
		}
	}

	for _, shell := range []string{"/bin/tcsh", "/bin/csh"} {
		args, err := shellProbeArgs(shell, "cmd")
		if err != nil {
			t.Errorf("shellProbeArgs(%q): %v", shell, err)
			continue
		}
		if strings.Join(args, " ") != "-i -c cmd" {
			t.Errorf("shellProbeArgs(%q) = %v; want [-i -c cmd]", shell, args)
		}
	}

	for _, shell := range []string{"/sbin/nologin", "/usr/bin/python3", "/usr/bin/false"} {
		if _, err := shellProbeArgs(shell, "cmd"); err == nil {
			t.Errorf("shellProbeArgs(%q) = nil error; want unsupported shell error", shell)
		}
	}
}

func TestShouldSkipLoadShellEnv(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		env   map[string]string
		isTTY bool
		want  bool
	}{
		{"guard set", map[string]string{ShellEnvVar: "1"}, false, true},
		{"interactive tty", map[string]string{"TERM": "xterm-256color"}, true, true},
		{"dumb term on tty", map[string]string{"TERM": "dumb"}, true, false},
		{"empty term on tty", map[string]string{}, true, false},
		{"term set without tty", map[string]string{"TERM": "xterm-256color"}, false, false},
		{"gui launcher", map[string]string{}, false, false},
	}

	for _, tc := range cases {
		got := shouldSkipLoadShellEnv(func(k string) string { return tc.env[k] }, func() bool { return tc.isTTY })
		if got != tc.want {
			t.Errorf("%s: shouldSkipLoadShellEnv = %v; want %v", tc.name, got, tc.want)
		}
	}
}

func TestMergeUnixShellEnvPolicy(t *testing.T) {
	t.Parallel()

	proc := map[string]string{
		"PATH":                     ":/usr/bin::/launcher/only:/bin:",
		"SSH_AUTH_SOCK":            "/launcher/ssh.sock",
		"LANG":                     "C",
		"LC_ALL":                   "C",
		"EXISTING_NONEMPTY":        "keep-me",
		"SET_BUT_EMPTY":            "",
		"DISPLAY":                  ":0",
		"WAYLAND_DISPLAY":          "wayland-0",
		"XAUTHORITY":               "/run/xauth",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/run/bus",
		"XDG_RUNTIME_DIR":          "/run/user/1000",
		"HOME":                     "/home/proc",
		"USER":                     "procuser",
		"LOGNAME":                  "procuser",
		"TMPDIR":                   "/tmp/proc",
		"LD_LIBRARY_PATH":          "/proc/lib",
		"DYLD_LIBRARY_PATH":        "/proc/dylib",
		"GGUI_CUSTOM":              "proc-ggui",
		"XPC_SERVICE_NAME":         "com.apple.proc",
		"PWD":                      "/proc/pwd",
		"OLDPWD":                   "/proc/oldpwd",
		"SHLVL":                    "1",
		"_":                        "/proc/app",
		"TERM":                     "dumb",
		"TERM_PROGRAM":             "launcher",
		"COLUMNS":                  "80",
		"LINES":                    "24",
	}

	shell := map[string]string{
		"PATH":                     ":/opt/homebrew/bin::/usr/bin:/opt/homebrew/bin:/shell/bin:",
		"SSH_AUTH_SOCK":            "/shell/ssh.sock",
		"LANG":                     "en_US.UTF-8",
		"LC_ALL":                   "en_US.UTF-8",
		"LC_CTYPE":                 "UTF-8",
		"EXISTING_NONEMPTY":        "from-shell",
		"SET_BUT_EMPTY":            "must-not-overwrite-empty",
		"NEW_SHELL_VAR":            "imported",
		"DISPLAY":                  ":99",
		"WAYLAND_DISPLAY":          "wayland-99",
		"XAUTHORITY":               "/shell/xauth",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/shell/bus",
		"XDG_RUNTIME_DIR":          "/shell/runtime",
		"XDG_CONFIG_HOME":          "/shell/config",
		"HOME":                     "/home/shell",
		"USER":                     "shelluser",
		"LOGNAME":                  "shelluser",
		"TMPDIR":                   "/tmp/shell",
		"LD_PRELOAD":               "/shell/evil.so",
		"LD_LIBRARY_PATH":          "/shell/lib",
		"DYLD_INSERT_LIBRARIES":    "/shell/evil.dylib",
		"DYLD_LIBRARY_PATH":        "/shell/dylib",
		"GGUI_CUSTOM":              "shell-ggui",
		"GGUI_NEW":                 "must-not-import",
		"XPC_FLAGS":                "0x0",
		"XPC_SERVICE_NAME":         "com.shell",
		"PWD":                      "/shell/pwd",
		"OLDPWD":                   "/shell/oldpwd",
		"SHLVL":                    "2",
		"_":                        "/usr/bin/env",
		"TERM":                     "xterm-256color",
		"TERM_PROGRAM":             "iTerm.app",
		"COLUMNS":                  "120",
		"LINES":                    "40",
		ShellEnvVar:                "1",
	}

	lookup := func(k string) (string, bool) {
		v, ok := proc[k]
		return v, ok
	}
	set := func(k, v string) error {
		proc[k] = v
		return nil
	}

	if err := mergeUnixShellEnv(shell, lookup, set); err != nil {
		t.Fatalf("mergeUnixShellEnv: %v", err)
	}

	// PATH: shell first, launcher-only appended, deduplicated, empty stripped.
	wantPath := "/opt/homebrew/bin:/usr/bin:/shell/bin:/launcher/only:/bin"
	if proc["PATH"] != wantPath {
		t.Errorf("PATH = %q; want %q", proc["PATH"], wantPath)
	}

	// Shell-wins allowlist.
	for k, want := range map[string]string{
		"SSH_AUTH_SOCK": "/shell/ssh.sock",
		"LANG":          "en_US.UTF-8",
		"LC_ALL":        "en_US.UTF-8",
		"LC_CTYPE":      "UTF-8",
	} {
		if proc[k] != want {
			t.Errorf("shell-wins %s = %q; want %q", k, proc[k], want)
		}
	}

	// Non-protected existing vars preserved (including set-but-empty).
	if proc["EXISTING_NONEMPTY"] != "keep-me" {
		t.Errorf("EXISTING_NONEMPTY = %q; want keep-me", proc["EXISTING_NONEMPTY"])
	}
	if v, ok := proc["SET_BUT_EMPTY"]; !ok || v != "" {
		t.Errorf("SET_BUT_EMPTY = %q (ok=%v); want empty preserved", v, ok)
	}
	if proc["NEW_SHELL_VAR"] != "imported" {
		t.Errorf("NEW_SHELL_VAR = %q; want imported", proc["NEW_SHELL_VAR"])
	}

	// Protected vars must neither be overwritten nor newly imported.
	for k, want := range map[string]string{
		"DISPLAY":                  ":0",
		"WAYLAND_DISPLAY":          "wayland-0",
		"XAUTHORITY":               "/run/xauth",
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/run/bus",
		"XDG_RUNTIME_DIR":          "/run/user/1000",
		"HOME":                     "/home/proc",
		"USER":                     "procuser",
		"LOGNAME":                  "procuser",
		"TMPDIR":                   "/tmp/proc",
		"LD_LIBRARY_PATH":          "/proc/lib",
		"DYLD_LIBRARY_PATH":        "/proc/dylib",
		"GGUI_CUSTOM":              "proc-ggui",
		"XPC_SERVICE_NAME":         "com.apple.proc",
		"PWD":                      "/proc/pwd",
		"OLDPWD":                   "/proc/oldpwd",
		"SHLVL":                    "1",
		"_":                        "/proc/app",
		"TERM":                     "dumb",
		"TERM_PROGRAM":             "launcher",
		"COLUMNS":                  "80",
		"LINES":                    "24",
	} {
		if proc[k] != want {
			t.Errorf("protected %s = %q; want %q", k, proc[k], want)
		}
	}
	for _, forbiddenImport := range []string{"XDG_CONFIG_HOME", "LD_PRELOAD", "DYLD_INSERT_LIBRARIES", "GGUI_NEW", "XPC_FLAGS", ShellEnvVar} {
		if v, ok := proc[forbiddenImport]; ok {
			t.Errorf("protected var %s was imported with %q", forbiddenImport, v)
		}
	}
}

func TestMergeWindowsShellEnvPolicy(t *testing.T) {
	t.Parallel()

	procList := []string{
		`Path=C:\Windows\System32;;C:\Custom\Bin;`,
		`EXISTING=keep`,
		`EmptyOverride=`,
		`=C:=C:\Users\alice`,
	}
	fresh := parseEnvironStrings([]string{
		`PATH=C:\Tools;;c:\windows\system32;C:\Go\bin`,
		`existing=clobber`,
		`EMPTYOVERRIDE=clobber`,
		`GOPATH=C:\Users\alice\go`,
		`=D:=D:\work`,
	})
	if _, ok := fresh["=D:"]; ok {
		t.Error("parseEnvironStrings kept internal drive entry =D:")
	}

	applied := make(map[string]string)
	err := mergeWindowsShellEnv(fresh, procList, func(k, v string) error {
		applied[k] = v
		return nil
	})
	if err != nil {
		t.Fatalf("mergeWindowsShellEnv: %v", err)
	}

	wantPath := `C:\Tools;c:\windows\system32;C:\Go\bin;C:\Custom\Bin`
	if applied["Path"] != wantPath {
		t.Errorf("Path = %q; want %q", applied["Path"], wantPath)
	}
	if applied["GOPATH"] != `C:\Users\alice\go` {
		t.Errorf("GOPATH = %q; want C:\\Users\\alice\\go", applied["GOPATH"])
	}
	if _, ok := applied["existing"]; ok {
		t.Error("existing override was clobbered")
	}
	if _, ok := applied["EMPTYOVERRIDE"]; ok {
		t.Error("set-but-empty override was clobbered")
	}
}

func TestShellEnvUnixLive(t *testing.T) {
	switch runtime.GOOS {
	case "darwin", "linux", "freebsd", "netbsd", "openbsd", "dragonfly":
	default:
		t.Skip("Unix shell probe test")
	}

	// Recursion guard blocks ShellEnv and causes LoadShellEnv to skip cleanly.
	t.Setenv(ShellEnvVar, "1")
	if _, err := ShellEnv(context.Background()); err == nil {
		t.Error("ShellEnv with GGUI_SHELL_ENV=1 = nil error; want recursion error")
	}
	if err := LoadShellEnv(); err != nil {
		t.Errorf("LoadShellEnv with GGUI_SHELL_ENV=1 = %v; want nil", err)
	}

	// Live probe using /bin/sh.
	t.Setenv(ShellEnvVar, "")
	t.Setenv("SHELL", "/bin/sh")
	env, err := ShellEnv(context.Background())
	if err != nil {
		t.Fatalf("ShellEnv(/bin/sh): %v", err)
	}
	if len(env) == 0 {
		t.Fatal("ShellEnv(/bin/sh) returned empty map")
	}
	if _, ok := env[ShellEnvVar]; ok {
		t.Errorf("ShellEnv returned internal guard var %s", ShellEnvVar)
	}

	// Canceled context fails cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ShellEnv(ctx); err == nil {
		t.Error("ShellEnv with canceled context = nil error; want error")
	}
}
