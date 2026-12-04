package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ShellEnvVar is the environment variable set while probing the user's login
// shell to guard against recursion (for example, if a shell rc file invokes
// the application). Setting it to any non-empty value also causes LoadShellEnv
// to skip probing.
const ShellEnvVar = "GGUI_SHELL_ENV"

// ShellEnv reads the user's login shell environment and returns it as a
// key-value map.
//
// On macOS, Linux, and BSDs, ShellEnv runs the user's login shell ($SHELL,
// falling back to /bin/sh) with a random output delimiter, a 5-second default
// timeout if ctx has no deadline, a 2 MiB output cap, and process-group
// cleanup on cancellation. If ShellEnvVar is already set in the process
// environment, ShellEnv refuses to recurse and returns an error.
//
// On Windows, ShellEnv reads the fresh user environment block for the current
// process token via CreateEnvironmentBlock.
//
// On unsupported platforms (such as browsers), ShellEnv returns an error
// wrapping ErrUnsupported.
func ShellEnv(ctx context.Context) (map[string]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return shellEnv(ctx)
}

// LoadShellEnv imports the user's login shell environment into the current
// process when the application was launched outside an interactive terminal
// (such as from Finder, Dock, or a desktop launcher).
//
// On Unix systems, LoadShellEnv is a no-op (returning nil) if ShellEnvVar is
// non-empty, or if TERM is set to a value other than "dumb" and either stdout
// or stderr is attached to a terminal. Otherwise it probes the login shell and
// merges variables into the process environment while preserving desktop
// session, loader, and caller-provided variables.
//
// On Windows, LoadShellEnv refreshes PATH and adds missing variables from the
// current user's environment block without overwriting existing overrides.
//
// On unsupported platforms (such as browsers), LoadShellEnv returns an error
// wrapping ErrUnsupported.
func LoadShellEnv() error {
	return loadShellEnv()
}

// shouldSkipLoadShellEnv reports whether LoadShellEnv on Unix should be a
// no-op because the guard variable is set or the process is already running
// inside an interactive terminal.
func shouldSkipLoadShellEnv(getenv func(string) string, isTTY func() bool) bool {
	if getenv(ShellEnvVar) != "" {
		return true
	}
	term := getenv("TERM")
	if term != "" && term != "dumb" && isTTY() {
		return true
	}
	return false
}

// shellProbeArgs validates the shell basename and returns the invocation
// arguments to run script in a login/interactive shell.
func shellProbeArgs(shellPath, script string) ([]string, error) {
	base := filepath.Base(shellPath)
	switch base {
	case "bash", "zsh", "fish", "ksh", "sh", "dash":
		return []string{"-l", "-i", "-c", script}, nil
	case "tcsh", "csh":
		return []string{"-i", "-c", script}, nil
	default:
		return nil, fmt.Errorf("platform: unsupported login shell %q", base)
	}
}

// shellProbeScript constructs the shell command that prints marker, dumps the
// NUL-delimited environment, and prints marker again only if the dump succeeds.
//
//lint:ignore U1000 used on Unix backends
func shellProbeScript(marker string, useAwkFallback bool) string {
	if useAwkFallback {
		return fmt.Sprintf(
			`printf '%%s' %s && awk 'BEGIN { for (k in ENVIRON) printf "%%s=%%s%%c", k, ENVIRON[k], 0 }' && printf '%%s' %s`,
			marker, marker,
		)
	}
	return fmt.Sprintf("printf '%%s' %s && /usr/bin/env -0 && printf '%%s' %s", marker, marker)
}

// parseMarkedEnv extracts the NUL-delimited KEY=VALUE environment pairs
// enclosed between two occurrences of marker in data. Any banner or profile
// noise before the opening marker or after the closing marker is ignored.
// Missing markers return an error without including captured env values.
func parseMarkedEnv(data []byte, marker string) (map[string]string, error) {
	if marker == "" {
		return nil, errors.New("platform: shell env marker is empty")
	}
	m := []byte(marker)
	start := bytes.Index(data, m)
	if start < 0 {
		return nil, errors.New("platform: shell env start marker not found")
	}
	rest := data[start+len(m):]
	end := bytes.Index(rest, m)
	if end < 0 {
		return nil, errors.New("platform: shell env end marker not found")
	}

	payload := rest[:end]
	env := make(map[string]string)
	for entry := range bytes.SplitSeq(payload, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		k, v, ok := strings.Cut(string(entry), "=")
		if !ok || k == "" {
			continue
		}
		env[k] = v
	}
	delete(env, ShellEnvVar)
	return env, nil
}

// isProtectedUnixEnvVar reports whether key must never be imported or
// overwritten when merging a login shell environment on Unix.
func isProtectedUnixEnvVar(k string) bool {
	switch k {
	case "DISPLAY",
		"WAYLAND_DISPLAY",
		"XAUTHORITY",
		"DBUS_SESSION_BUS_ADDRESS",
		"HOME",
		"USER",
		"LOGNAME",
		"TMPDIR",
		"PWD",
		"OLDPWD",
		"SHLVL",
		"_",
		"COLUMNS",
		"LINES",
		ShellEnvVar:
		return true
	}
	return strings.HasPrefix(k, "XDG_") ||
		strings.HasPrefix(k, "LD_") ||
		strings.HasPrefix(k, "DYLD_") ||
		strings.HasPrefix(k, "GGUI_") ||
		strings.HasPrefix(k, "XPC_") ||
		strings.HasPrefix(k, "TERM")
}

// isShellWinsUnixEnvVar reports whether key is in the allowlist of variables
// where a non-empty login shell value overrides an existing launcher value.
func isShellWinsUnixEnvVar(k string) bool {
	return k == "SSH_AUTH_SOCK" || k == "LANG" || strings.HasPrefix(k, "LC_")
}

// mergePathEntries combines primary PATH entries followed by fallback entries,
// discarding empty elements and deduplicating entries (case-insensitively when
// foldCase is true).
func mergePathEntries(primary, fallback, sep string, foldCase bool) string {
	seen := make(map[string]struct{})
	var out []string
	add := func(list string) {
		if list == "" {
			return
		}
		for elem := range strings.SplitSeq(list, sep) {
			if elem == "" {
				continue
			}
			key := elem
			if foldCase {
				key = strings.ToLower(elem)
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, elem)
		}
	}
	add(primary)
	add(fallback)
	return strings.Join(out, sep)
}

// mergeUnixShellEnv applies the Unix LoadShellEnv merge policy using lookup
// and set callbacks.
func mergeUnixShellEnv(shellEnv map[string]string, lookup func(string) (string, bool), set func(string, string) error) error {
	if shellPath, ok := shellEnv["PATH"]; ok {
		procPath, _ := lookup("PATH")
		if merged := mergePathEntries(shellPath, procPath, ":", false); merged != "" {
			if err := set("PATH", merged); err != nil {
				return err
			}
		}
	}

	for k, v := range shellEnv {
		if k == "" || k == "PATH" || isProtectedUnixEnvVar(k) {
			continue
		}
		if isShellWinsUnixEnvVar(k) {
			if v != "" {
				if err := set(k, v); err != nil {
					return err
				}
			} else if _, exists := lookup(k); !exists {
				if err := set(k, v); err != nil {
					return err
				}
			}
			continue
		}
		if _, exists := lookup(k); exists {
			continue
		}
		if err := set(k, v); err != nil {
			return err
		}
	}
	return nil
}

// parseEnvironStrings parses KEY=VALUE slices (such as from Windows
// Token.Environ) into a map, skipping malformed entries and Windows internal
// per-drive CWD entries (keys starting with '=').
func parseEnvironStrings(entries []string) map[string]string {
	out := make(map[string]string, len(entries))
	for _, entry := range entries {
		idx := strings.IndexByte(entry, '=')
		if idx <= 0 {
			continue
		}
		out[entry[:idx]] = entry[idx+1:]
	}
	return out
}

// mergeWindowsShellEnv applies the Windows LoadShellEnv merge policy:
// PATH is updated with fresh block entries first plus process-only extras
// (case-insensitive dedup), and missing variables are added without
// clobbering existing process overrides (matched case-insensitively).
func mergeWindowsShellEnv(fresh map[string]string, procEnviron []string, set func(string, string) error) error {
	existing := make(map[string]string, len(procEnviron))
	existingKeys := make(map[string]string, len(procEnviron))
	for _, entry := range procEnviron {
		idx := strings.IndexByte(entry, '=')
		if idx <= 0 {
			continue
		}
		k := entry[:idx]
		upper := strings.ToUpper(k)
		existing[upper] = entry[idx+1:]
		existingKeys[upper] = k
	}

	for k, v := range fresh {
		if k == "" {
			continue
		}
		upper := strings.ToUpper(k)
		if upper == "PATH" {
			targetKey := k
			if procKey, ok := existingKeys["PATH"]; ok {
				targetKey = procKey
			}
			merged := mergePathEntries(v, existing["PATH"], ";", true)
			if merged != "" {
				if err := set(targetKey, merged); err != nil {
					return err
				}
			}
			continue
		}
		if _, exists := existing[upper]; exists {
			continue
		}
		if err := set(k, v); err != nil {
			return err
		}
	}
	return nil
}
