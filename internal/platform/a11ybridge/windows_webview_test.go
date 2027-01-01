//go:build windows

package a11ybridge

import (
	"image"
	"testing"
)

func TestNativeAndLegacyWebViewUIAKeysDoNotCollide(t *testing.T) {
	const hwnd uintptr = 0x7777
	const sharedID uint64 = 1

	nativeKey := nativeUIAKey{id: sharedID}
	legacyKey := nativeUIAKey{legacy: true, id: sharedID}

	nativeUIAMu.Lock()
	nativeUIA[hwnd] = map[nativeUIAKey]*nativeUIAEntry{
		nativeKey: {key: nativeKey, gitCookie: 101},
		legacyKey: {key: legacyKey, gitCookie: 202},
	}
	nativeUIAMu.Unlock()
	defer func() {
		nativeUIAMu.Lock()
		delete(nativeUIA, hwnd)
		nativeUIAMu.Unlock()
	}()

	rNative := image.Rect(10, 10, 100, 100)
	rLegacy := image.Rect(200, 200, 300, 300)
	UpdateNativeUIAState(hwnd, sharedID, rNative, []image.Rectangle{rNative}, true, false)
	UpdateWebViewUIAState(hwnd, sharedID, rLegacy, []image.Rectangle{rLegacy}, true, true)
	UpdateNativeUIAFocus(hwnd, sharedID, true)

	snaps := snapshotNativeUIA(hwnd)
	if len(snaps) != 2 {
		t.Fatalf("snapshot count = %d, want 2 (legacy and core must not collide)", len(snaps))
	}
	if snaps[0].key != legacyKey || snaps[0].screenRect != rLegacy || !snaps[0].focused {
		t.Fatalf("legacy snap = %+v", snaps[0])
	}
	if snaps[1].key != nativeKey || snaps[1].screenRect != rNative || !snaps[1].focused {
		t.Fatalf("native snap = %+v", snaps[1])
	}

	// Removing one namespace must leave the other intact.
	if cookie := RemoveNativeUIAProvider(hwnd, sharedID); cookie != 101 {
		t.Fatalf("removed native cookie = %d, want 101", cookie)
	}
	snaps = snapshotNativeUIA(hwnd)
	if len(snaps) != 1 || snaps[0].key != legacyKey {
		t.Fatalf("after removing native, snaps = %+v, want legacy intact", snaps)
	}
}
