package dbus

import (
	"os"
	"path"
	"strings"
)

// DefaultSystemBusPath is the standard system bus Unix socket path.
const DefaultSystemBusPath = "/run/dbus/system_bus_socket"

// SessionBusPath returns the user's session bus socket path, or "" if none is found.
func SessionBusPath() string {
	return SessionBusPathWith(os.Getenv, fileExists)
}

// SystemBusPath returns the system bus socket path, or "" if none is found.
func SystemBusPath() string {
	return SystemBusPathWith(os.Getenv, fileExists)
}

// SessionBusPathWith resolves the session bus socket from getenv and exists.
func SessionBusPathWith(getenv func(string) string, exists func(string) bool) string {
	if addr := getenv("DBUS_SESSION_BUS_ADDRESS"); addr != "" {
		return ParseAddress(addr)
	}
	if dir := getenv("XDG_RUNTIME_DIR"); dir != "" {
		if p := path.Join(dir, "bus"); exists(p) {
			return p
		}
	}
	return ""
}

// SystemBusPathWith resolves the system bus socket from getenv and exists.
func SystemBusPathWith(getenv func(string) string, exists func(string) bool) string {
	if addr := getenv("DBUS_SYSTEM_BUS_ADDRESS"); addr != "" {
		return ParseAddress(addr)
	}
	if exists(DefaultSystemBusPath) {
		return DefaultSystemBusPath
	}
	if exists("/var/run/dbus/system_bus_socket") {
		return "/var/run/dbus/system_bus_socket"
	}
	return ""
}

// ParseAddress extracts the first unix path or abstract socket name from a
// D-Bus address string. Abstract sockets are returned prefixed with "@".
func ParseAddress(addr string) string {
	for a := range strings.SplitSeq(addr, ";") {
		rest, ok := strings.CutPrefix(a, "unix:")
		if !ok {
			continue
		}
		for kv := range strings.SplitSeq(rest, ",") {
			k, v, _ := strings.Cut(kv, "=")
			v = unescapeAddress(v)
			switch k {
			case "path":
				return v
			case "abstract":
				return "@" + v
			}
		}
	}
	return ""
}

func unescapeAddress(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if h, ok := unhex(s[i+1]); ok {
				if l, ok := unhex(s[i+2]); ok {
					b.WriteByte(h<<4 | l)
					i += 2
					continue
				}
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func unhex(c byte) (byte, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
