// Package filedrag implements OS-native outbound file drags (copy-only)
// without cgo: AppKit NSDraggingSession on macOS, OLE/Shell SHDoDragDrop on
// Windows, and pure-Go X11 XDND v5 or Wayland wl_data_device (+ XDG Desktop
// Portal FileTransfer) on Linux/BSD.
package filedrag

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

// ErrNoDragGesture is returned when no active primary pointer press exists on
// the window to initiate an outbound OS file drag.
var ErrNoDragGesture = errors.New("filedrag: no active primary pointer press")

// ErrDragInProgress is returned when the display backend already has an active
// outbound drag session in progress.
var ErrDragInProgress = errors.New("filedrag: drag already in progress")

// ErrPayloadTooLarge is returned when the encoded file list exceeds the
// platform transport limit (e.g., 200 KiB for X11 text/uri-list).
var ErrPayloadTooLarge = errors.New("filedrag: file list exceeds maximum payload size")

// maxURIListBytes caps the X11 text/uri-list payload so a single ChangeProperty
// request stays well under typical X server maximum request sizes (256 KiB).
const maxURIListBytes = 200 * 1024

// Start begins an asynchronous copy-only OS file drag for the validated
// absolute paths on nw.
//
// If Start returns a non-nil error, onEnd is never called.
// If Start returns nil, onEnd is called exactly once when the OS drag session
// ends, with dropped=true if a drop target accepted the copy.
func Start(nw *ggwd.Window, paths []string, icon image.Image, onEnd func(dropped bool)) error {
	return startPlatform(nw, paths, icon, onEnd)
}

// freedesktopDragSupported reports whether an outbound drag backend (Wayland
// wl_data_device or X11 XDND) may run for the active display platform and
// DISPLAY environment value.
func freedesktopDragSupported(plat native.Platform, display string) bool {
	if plat == native.PlatformWayland {
		return true
	}
	return display != ""
}

// encodeURIList encodes absolute paths as an RFC 2483 / freedesktop
// text/uri-list payload ("file://<percent-encoded-path>\r\n"), enforcing the
// X11 200 KiB payload cap.
func encodeURIList(paths []string) ([]byte, error) {
	return encodeURIListLimit(paths, maxURIListBytes)
}

// encodeURIListLimit encodes absolute paths as text/uri-list, enforcing
// maxBytes when positive.
func encodeURIListLimit(paths []string, maxBytes int) ([]byte, error) {
	if len(paths) == 0 {
		return nil, errors.New("filedrag: no paths to encode")
	}
	var b strings.Builder
	for _, p := range paths {
		if p == "" {
			return nil, errors.New("filedrag: empty path")
		}
		slash := filepath.ToSlash(p)
		b.WriteString("file://")
		writePercentEncodedPath(&b, slash)
		b.WriteString("\r\n")
		if maxBytes > 0 && b.Len() > maxBytes {
			return nil, fmt.Errorf("%w (%d > %d bytes)", ErrPayloadTooLarge, b.Len(), maxBytes)
		}
	}
	return []byte(b.String()), nil
}

// writePercentEncodedPath percent-encodes bytes of s according to RFC 3986
// path encoding (keeping unreserved ASCII A-Za-z0-9-._~ and '/' unencoded).
func writePercentEncodedPath(b *strings.Builder, s string) {
	const hex = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUnreservedOrSlash(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0f])
	}
}

func isUnreservedOrSlash(c byte) bool {
	return (c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~' || c == '/'
}

// encodeDropFiles encodes paths into a Windows CF_HDROP buffer: a 20-byte
// DROPFILES header (pFiles=20, fWide=1) followed by NUL-terminated UTF-16LE
// paths and a final terminating NUL (double-NUL terminated).
func encodeDropFiles(paths []string) []byte {
	const dropFilesHeaderSize = 20
	totalUnits := 1 // final double-NUL terminator
	encoded := make([][]uint16, len(paths))
	for i, p := range paths {
		u := utf16.Encode([]rune(p))
		encoded[i] = u
		totalUnits += len(u) + 1
	}
	buf := make([]byte, dropFilesHeaderSize+totalUnits*2)
	binary.LittleEndian.PutUint32(buf[0:4], dropFilesHeaderSize) // pFiles
	// pt.x, pt.y, fNC remain 0
	binary.LittleEndian.PutUint32(buf[16:20], 1) // fWide = TRUE
	off := dropFilesHeaderSize
	for _, u := range encoded {
		for _, code := range u {
			binary.LittleEndian.PutUint16(buf[off:off+2], code)
			off += 2
		}
		off += 2 // per-path NUL terminator (zero-initialized)
	}
	return buf
}

// X11 ClientMessage and SelectionNotify wire helpers for XDND v5.

const (
	x11EventSelectionNotify uint8 = 31
	x11EventClientMessage   uint8 = 33
)

func buildClientMessage(window, msgType, d0, d1, d2, d3, d4 uint32) [32]byte {
	var ev [32]byte
	ev[0] = x11EventClientMessage
	ev[1] = 32 // format = 32-bit values
	binary.LittleEndian.PutUint32(ev[4:8], window)
	binary.LittleEndian.PutUint32(ev[8:12], msgType)
	binary.LittleEndian.PutUint32(ev[12:16], d0)
	binary.LittleEndian.PutUint32(ev[16:20], d1)
	binary.LittleEndian.PutUint32(ev[20:24], d2)
	binary.LittleEndian.PutUint32(ev[24:28], d3)
	binary.LittleEndian.PutUint32(ev[28:32], d4)
	return ev
}

func xdndEnterMsg(targetWin, srcWin, xdndEnterAtom, uriListAtom, version uint32) [32]byte {
	if version > 5 {
		version = 5
	}
	return buildClientMessage(targetWin, xdndEnterAtom, srcWin, version<<24, uriListAtom, 0, 0)
}

func xdndPositionMsg(targetWin, srcWin, xdndPositionAtom uint32, rootX, rootY int16, timestamp, actionCopyAtom uint32) [32]byte {
	coords := (uint32(uint16(rootX)) << 16) | uint32(uint16(rootY))
	return buildClientMessage(targetWin, xdndPositionAtom, srcWin, 0, coords, timestamp, actionCopyAtom)
}

func xdndLeaveMsg(targetWin, srcWin, xdndLeaveAtom uint32) [32]byte {
	return buildClientMessage(targetWin, xdndLeaveAtom, srcWin, 0, 0, 0, 0)
}

func xdndDropMsg(targetWin, srcWin, xdndDropAtom, timestamp uint32) [32]byte {
	return buildClientMessage(targetWin, xdndDropAtom, srcWin, 0, timestamp, 0, 0)
}

func parseXdndStatus(data [20]byte) (targetWin uint32, accept bool, wantPosition bool, rect [4]int16, action uint32) {
	targetWin = binary.LittleEndian.Uint32(data[0:4])
	flags := binary.LittleEndian.Uint32(data[4:8])
	accept = flags&1 != 0
	wantPosition = flags&2 != 0
	xy := binary.LittleEndian.Uint32(data[8:12])
	wh := binary.LittleEndian.Uint32(data[12:16])
	rect = [4]int16{
		int16(uint16(xy >> 16)),
		int16(uint16(xy & 0xffff)),
		int16(uint16(wh >> 16)),
		int16(uint16(wh & 0xffff)),
	}
	action = binary.LittleEndian.Uint32(data[16:20])
	return
}

func parseXdndFinished(data [20]byte) (targetWin uint32, accepted bool, action uint32) {
	targetWin = binary.LittleEndian.Uint32(data[0:4])
	flags := binary.LittleEndian.Uint32(data[4:8])
	accepted = flags&1 != 0
	action = binary.LittleEndian.Uint32(data[8:12])
	return
}

func buildSelectionNotify(timeMS, requestor, selection, target, property uint32) [32]byte {
	var ev [32]byte
	ev[0] = x11EventSelectionNotify
	binary.LittleEndian.PutUint32(ev[4:8], timeMS)
	binary.LittleEndian.PutUint32(ev[8:12], requestor)
	binary.LittleEndian.PutUint32(ev[12:16], selection)
	binary.LittleEndian.PutUint32(ev[16:20], target)
	binary.LittleEndian.PutUint32(ev[20:24], property)
	return ev
}
