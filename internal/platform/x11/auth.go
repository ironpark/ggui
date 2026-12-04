// Package x11 is a minimal, pure-Go X11 wire protocol client shared by ggui's
// Linux/BSD global shortcut and outbound XDND backends. Speaking the X11 wire
// protocol directly avoids Xlib's process-global XSetErrorHandler races and
// purego struct-ABI limitations across architectures.
package x11

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DisplayAddr parses an X11 DISPLAY string (e.g. ":0", ":1.0", "localhost:10.0")
// into a dialable host, display number, and screen number.
type DisplayAddr struct {
	Host    string
	Display int
	Screen  int
}

// ParseDisplay parses an X11 DISPLAY specification.
func ParseDisplay(raw string) (DisplayAddr, error) {
	if raw == "" {
		return DisplayAddr{}, errors.New("x11: empty DISPLAY")
	}
	// Strip optional protocol prefix like "unix/".
	if idx := strings.LastIndex(raw, "/"); idx >= 0 && !strings.HasPrefix(raw, "/") {
		raw = raw[idx+1:]
	}
	colon := strings.LastIndex(raw, ":")
	if colon < 0 {
		return DisplayAddr{}, errors.New("x11: malformed DISPLAY")
	}
	host := raw[:colon]
	rest := raw[colon+1:]
	dispStr, screenStr, hasScreen := strings.Cut(rest, ".")
	disp, err := strconv.Atoi(dispStr)
	if err != nil || disp < 0 {
		return DisplayAddr{}, errors.New("x11: invalid display number")
	}
	screen := 0
	if hasScreen {
		screen, err = strconv.Atoi(screenStr)
		if err != nil || screen < 0 {
			return DisplayAddr{}, errors.New("x11: invalid screen number")
		}
	}
	return DisplayAddr{Host: host, Display: disp, Screen: screen}, nil
}

// readXAuth reads the first matching MIT-MAGIC-COOKIE-1 entry for display from
// $XAUTHORITY or ~/.Xauthority. Missing or unmatched auth returns empty strings
// (connecting unauthenticated, which works when xhost allows local connections).
func readXAuth(display int, host string) (name string, data []byte) {
	path := os.Getenv("XAUTHORITY")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", nil
		}
		path = filepath.Join(home, ".Xauthority")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil
	}
	defer f.Close()
	hostname, _ := os.Hostname()
	return parseXAuth(f, strconv.Itoa(display), host, hostname)
}

// parseXAuth parses an Xauthority binary stream looking for MIT-MAGIC-COOKIE-1.
func parseXAuth(r io.Reader, dispStr, host, hostname string) (string, []byte) {
	const (
		familyInternet = 0
		familyLocal    = 256
		familyWild     = 65535
	)
	readCounted := func() ([]byte, error) {
		var n uint16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, err
		}
		return b, nil
	}
	var fallbackName string
	var fallbackData []byte
	for {
		var family uint16
		if err := binary.Read(r, binary.BigEndian, &family); err != nil {
			break
		}
		addr, err := readCounted()
		if err != nil {
			break
		}
		num, err := readCounted()
		if err != nil {
			break
		}
		authName, err := readCounted()
		if err != nil {
			break
		}
		authData, err := readCounted()
		if err != nil {
			break
		}
		if string(authName) != "MIT-MAGIC-COOKIE-1" {
			continue
		}
		numMatch := len(num) == 0 || string(num) == dispStr
		if !numMatch {
			continue
		}
		local := host == "" || host == "unix" || host == "localhost"
		if family == familyWild {
			if fallbackName == "" {
				fallbackName, fallbackData = string(authName), authData
			}
			continue
		}
		if local && family == familyLocal && (string(addr) == hostname || len(addr) == 0) {
			return string(authName), authData
		}
		if !local && family == familyInternet && string(addr) == host {
			return string(authName), authData
		}
		if fallbackName == "" && local && family == familyLocal {
			fallbackName, fallbackData = string(authName), authData
		}
	}
	return fallbackName, fallbackData
}
