//go:build (linux && !android) || freebsd || netbsd || openbsd || dragonfly

package filedrag

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"time"

	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggui/internal/platform/x11"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

const (
	x11Button1Mask   uint16 = 0x0100
	x11AtomAtom      uint32 = 4 // XA_ATOM
	x11KeysymEscape  uint32 = 0xff1b
	xdndDropTimeout         = 2 * time.Second
	xdndMaxTreeDepth        = 64
)

type xdndAtoms struct {
	xdndAware      uint32
	xdndProxy      uint32
	xdndSelection  uint32
	xdndEnter      uint32
	xdndPosition   uint32
	xdndStatus     uint32
	xdndLeave      uint32
	xdndDrop       uint32
	xdndFinished   uint32
	xdndActionCopy uint32
	xdndTypeList   uint32
	targets        uint32
	uriList        uint32
}

func internXDNDAtoms(conn *x11.Conn) (xdndAtoms, error) {
	var a xdndAtoms
	pairs := []struct {
		name string
		dst  *uint32
	}{
		{"XdndAware", &a.xdndAware},
		{"XdndProxy", &a.xdndProxy},
		{"XdndSelection", &a.xdndSelection},
		{"XdndEnter", &a.xdndEnter},
		{"XdndPosition", &a.xdndPosition},
		{"XdndStatus", &a.xdndStatus},
		{"XdndLeave", &a.xdndLeave},
		{"XdndDrop", &a.xdndDrop},
		{"XdndFinished", &a.xdndFinished},
		{"XdndActionCopy", &a.xdndActionCopy},
		{"XdndTypeList", &a.xdndTypeList},
		{"TARGETS", &a.targets},
		{"text/uri-list", &a.uriList},
	}
	for _, p := range pairs {
		atom, err := conn.InternAtom(p.name, false)
		if err != nil {
			return xdndAtoms{}, fmt.Errorf("filedrag: intern %s: %w", p.name, err)
		}
		*p.dst = atom
	}
	return a, nil
}

var currentPlatform = native.CurrentPlatform

func startPlatform(nw *ggwd.Window, paths []string, _ image.Image, onEnd func(dropped bool)) error {
	if nw == nil {
		return platerr.ErrNotRunning
	}
	plat := currentPlatform()
	if plat == native.PlatformWayland {
		return startWaylandFileDrag(nw, paths, onEnd)
	}
	if !freedesktopDragSupported(plat, os.Getenv("DISPLAY")) {
		return platerr.ErrUnsupported
	}
	uriPayload, err := encodeURIList(paths)
	if err != nil {
		return err
	}

	conn, err := x11.Dial("")
	if err != nil {
		return fmt.Errorf("filedrag: x11 dial: %w", err)
	}
	cleanupConn := true
	defer func() {
		if cleanupConn {
			_ = conn.Close()
		}
	}()

	ptr, err := conn.QueryPointer(conn.Setup.RootWindow)
	if err != nil {
		return fmt.Errorf("filedrag: query pointer: %w", err)
	}
	if ptr.Mask&x11Button1Mask == 0 {
		return ErrNoDragGesture
	}

	// Release ggwd's implicit X11 pointer grab before claiming our own.
	native.CancelMousePress(nw)

	atoms, err := internXDNDAtoms(conn)
	if err != nil {
		return err
	}
	srcWin, err := conn.CreateInputOnlyWindow(
		conn.Setup.RootWindow,
		x11.EventMaskPropertyChange|x11.EventMaskKeyPress,
	)
	if err != nil {
		return fmt.Errorf("filedrag: create helper window: %w", err)
	}
	cleanupWin := true
	defer func() {
		if cleanupWin {
			_ = conn.DestroyWindow(srcWin)
		}
	}()

	initTS := acquireX11Timestamp(conn, srcWin, atoms.xdndSelection)
	if err := conn.SetSelectionOwner(srcWin, atoms.xdndSelection, initTS); err != nil {
		return fmt.Errorf("filedrag: set XdndSelection owner: %w", err)
	}

	grabMask := uint16(x11.EventMaskButtonRelease | x11.EventMaskPointerMotion)
	status, err := conn.GrabPointer(conn.Setup.RootWindow, grabMask, 0, initTS)
	if err != nil {
		return fmt.Errorf("filedrag: grab pointer: %w", err)
	}
	if status != 0 {
		return fmt.Errorf("filedrag: grab pointer failed (status=%d)", status)
	}

	cleanupConn = false
	cleanupWin = false
	go runXDNDSession(conn, srcWin, atoms, uriPayload, ptr.RootX, ptr.RootY, initTS, onEnd)
	return nil
}

// acquireX11Timestamp triggers a zero-length ChangeProperty on srcWin (which
// has EventMaskPropertyChange) and reads the resulting PropertyNotify server
// timestamp so SetSelectionOwner and initial XdndPosition use a real timestamp
// instead of CurrentTime (0).
func acquireX11Timestamp(conn *x11.Conn, srcWin, propAtom uint32) uint32 {
	if err := conn.ChangeProperty(srcWin, propAtom, propAtom, 8, nil); err != nil {
		return x11.CurrentTime
	}
	timer := time.NewTimer(500 * time.Millisecond)
	defer timer.Stop()
	events := conn.Events()
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return x11.CurrentTime
			}
			if ev.Type == x11.EventPropertyNotify {
				win := binary.LittleEndian.Uint32(ev.Data[4:8])
				if win == srcWin {
					ts := binary.LittleEndian.Uint32(ev.Data[12:16])
					if ts != 0 {
						return ts
					}
				}
			}
		case <-timer.C:
			return x11.CurrentTime
		case <-conn.Done():
			return x11.CurrentTime
		}
	}
}

func runXDNDSession(
	conn *x11.Conn,
	srcWin uint32,
	atoms xdndAtoms,
	uriPayload []byte,
	initX, initY int16,
	initTS uint32,
	onEnd func(dropped bool),
) {
	dropped := false
	root := conn.Setup.RootWindow

	// Best-effort Escape grab so pressing Escape cancels the drag cleanly.
	var escKeycode uint8
	var grabbedEscMods []uint16
	if kc, ok, err := conn.KeycodeForKeysym(x11KeysymEscape); err == nil && ok && kc != 0 {
		escKeycode = kc
		numLock := conn.NumLockMask()
		for _, mod := range []uint16{0, x11.ModLock, numLock, x11.ModLock | numLock} {
			if err := conn.GrabKeyChecked(root, mod, kc); err == nil {
				grabbedEscMods = append(grabbedEscMods, mod)
			}
		}
	}

	pointerGrabbed := true
	ungrabAll := func() {
		if pointerGrabbed {
			_ = conn.UngrabPointer(x11.CurrentTime)
			pointerGrabbed = false
		}
		for _, mod := range grabbedEscMods {
			_ = conn.UngrabKey(root, mod, escKeycode)
		}
		grabbedEscMods = nil
	}

	defer func() {
		ungrabAll()
		_ = conn.DestroyWindow(srcWin)
		_ = conn.Sync()
		_ = conn.Close()
		if onEnd != nil {
			onEnd(dropped)
		}
	}()

	var (
		targetWin      uint32
		targetProxy    uint32
		targetVer      uint32
		targetAccepted bool
		waitingStatus  bool
		wantPosition   = true
		suppRect       [4]int16
		pendingPos     bool
		pendingX       int16
		pendingY       int16
		pendingTime    uint32
		lastTime       = initTS
	)

	sendToTarget := func(ev [32]byte) {
		if targetProxy != 0 {
			_ = conn.SendEvent(false, targetProxy, 0, ev)
		}
	}

	leaveTarget := func() {
		if targetWin != 0 {
			sendToTarget(xdndLeaveMsg(targetWin, srcWin, atoms.xdndLeave))
		}
		targetWin = 0
		targetProxy = 0
		targetVer = 0
		targetAccepted = false
		waitingStatus = false
		wantPosition = true
		suppRect = [4]int16{}
		pendingPos = false
	}

	updatePointer := func(rootX, rootY int16, ts uint32) {
		if ts != 0 {
			lastTime = ts
		}
		newTarget, newProxy, newVer := findXdndTarget(conn, root, srcWin, atoms)
		if newTarget != targetWin {
			leaveTarget()
			if newTarget != 0 {
				targetWin = newTarget
				targetProxy = newProxy
				targetVer = newVer
				sendToTarget(xdndEnterMsg(targetWin, srcWin, atoms.xdndEnter, atoms.uriList, targetVer))
				sendToTarget(xdndPositionMsg(targetWin, srcWin, atoms.xdndPosition, rootX, rootY, ts, atoms.xdndActionCopy))
				waitingStatus = true
			}
			return
		}
		if targetWin == 0 {
			return
		}
		if !wantPosition && pointInRect(rootX, rootY, suppRect) {
			return
		}
		if waitingStatus {
			pendingPos = true
			pendingX = rootX
			pendingY = rootY
			pendingTime = ts
			return
		}
		sendToTarget(xdndPositionMsg(targetWin, srcWin, atoms.xdndPosition, rootX, rootY, ts, atoms.xdndActionCopy))
		waitingStatus = true
	}

	handleSelectionRequest := func(ev x11.Event) {
		timeMS, _, requestor, selection, target, property := ev.SelectionRequestFields()
		if selection != atoms.xdndSelection {
			return
		}
		if property == 0 {
			property = target
		}
		replyProp := uint32(0)
		switch target {
		case atoms.targets:
			var buf [8]byte
			binary.LittleEndian.PutUint32(buf[0:4], atoms.targets)
			binary.LittleEndian.PutUint32(buf[4:8], atoms.uriList)
			if err := conn.ChangeProperty(requestor, property, x11AtomAtom, 32, buf[:]); err == nil {
				replyProp = property
			}
		case atoms.uriList:
			if err := conn.ChangeProperty(requestor, property, atoms.uriList, 8, uriPayload); err == nil {
				replyProp = property
			}
		}
		_ = conn.SendEvent(false, requestor, 0, buildSelectionNotify(timeMS, requestor, selection, target, replyProp))
	}

	// Probe the initial window under the pointer right away.
	updatePointer(initX, initY, initTS)

	events := conn.Events()
	for ev := range events {
		switch ev.Type {
		case x11.EventMotionNotify:
			_, ts, _, _, rootX, rootY, _ := ev.PointerEventFields()
			// Coalesce queued motion events so slow targets don't fall behind.
		coalesce:
			for {
				select {
				case next, ok := <-events:
					if !ok {
						return
					}
					if next.Type == x11.EventMotionNotify {
						_, ts, _, _, rootX, rootY, _ = next.PointerEventFields()
						continue
					}
					updatePointer(rootX, rootY, ts)
					// Process the non-motion event immediately.
					ev = next
					break coalesce
				default:
					updatePointer(rootX, rootY, ts)
					goto nextEvent
				}
			}
			// Fall through to handle the coalesced non-motion event.
			switch ev.Type {
			case x11.EventButtonRelease:
				detail, ts, _, _, _, _, _ := ev.PointerEventFields()
				if detail == 1 {
					if ts == 0 {
						ts = lastTime
					}
					ungrabAll()
					if targetWin != 0 && targetAccepted {
						sendToTarget(xdndDropMsg(targetWin, srcWin, atoms.xdndDrop, ts))
						dropped = waitForXdndFinished(conn, events, targetWin, targetProxy, targetVer, atoms, handleSelectionRequest)
					} else {
						leaveTarget()
					}
					return
				}
			case x11.EventKeyPress:
				kc, _, _, _, _ := ev.KeyEventFields()
				if escKeycode != 0 && kc == escKeycode {
					leaveTarget()
					return
				}
			case x11.EventSelectionClear:
				leaveTarget()
				return
			case x11.EventSelectionRequest:
				handleSelectionRequest(ev)
			case x11.EventClientMessage:
				_, _, msgType, data := ev.ClientMessageFields()
				if msgType == atoms.xdndStatus {
					statusWin, accept, wantPos, rect, action := parseXdndStatus(data)
					if statusWin == targetWin || (targetProxy != 0 && statusWin == targetProxy) {
						waitingStatus = false
						targetAccepted = accept && (action == atoms.xdndActionCopy || action == 0)
						wantPosition = wantPos
						suppRect = rect
						if pendingPos {
							pendingPos = false
							sendToTarget(xdndPositionMsg(targetWin, srcWin, atoms.xdndPosition, pendingX, pendingY, pendingTime, atoms.xdndActionCopy))
							waitingStatus = true
						}
					}
				}
			}
		case x11.EventButtonRelease:
			detail, ts, _, _, _, _, _ := ev.PointerEventFields()
			if detail != 1 {
				continue
			}
			if ts == 0 {
				ts = lastTime
			}
			ungrabAll()
			if targetWin != 0 && targetAccepted {
				sendToTarget(xdndDropMsg(targetWin, srcWin, atoms.xdndDrop, ts))
				dropped = waitForXdndFinished(conn, events, targetWin, targetProxy, targetVer, atoms, handleSelectionRequest)
			} else {
				leaveTarget()
			}
			return
		case x11.EventKeyPress:
			kc, _, _, _, _ := ev.KeyEventFields()
			if escKeycode != 0 && kc == escKeycode {
				leaveTarget()
				return
			}
		case x11.EventSelectionClear:
			leaveTarget()
			return
		case x11.EventSelectionRequest:
			handleSelectionRequest(ev)
		case x11.EventClientMessage:
			_, _, msgType, data := ev.ClientMessageFields()
			if msgType == atoms.xdndStatus {
				statusWin, accept, wantPos, rect, action := parseXdndStatus(data)
				if statusWin == targetWin || (targetProxy != 0 && statusWin == targetProxy) {
					waitingStatus = false
					targetAccepted = accept && (action == atoms.xdndActionCopy || action == 0)
					wantPosition = wantPos
					suppRect = rect
					if pendingPos {
						pendingPos = false
						sendToTarget(xdndPositionMsg(targetWin, srcWin, atoms.xdndPosition, pendingX, pendingY, pendingTime, atoms.xdndActionCopy))
						waitingStatus = true
					}
				}
			}
		}
	nextEvent:
	}
}

func waitForXdndFinished(
	conn *x11.Conn,
	events <-chan x11.Event,
	targetWin uint32,
	targetProxy uint32,
	targetVer uint32,
	atoms xdndAtoms,
	handleSelectionRequest func(x11.Event),
) bool {
	timer := time.NewTimer(xdndDropTimeout)
	defer timer.Stop()
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return false
			}
			switch ev.Type {
			case x11.EventSelectionRequest:
				handleSelectionRequest(ev)
			case x11.EventSelectionClear:
				return false
			case x11.EventClientMessage:
				_, _, msgType, data := ev.ClientMessageFields()
				if msgType == atoms.xdndFinished {
					finWin, accepted, _ := parseXdndFinished(data)
					if finWin == targetWin || (targetProxy != 0 && finWin == targetProxy) {
						if targetVer >= 5 {
							return accepted
						}
						return true
					}
				}
			}
		case <-timer.C:
			return false
		case <-conn.Done():
			return false
		}
	}
}

func findXdndTarget(conn *x11.Conn, root, srcWin uint32, atoms xdndAtoms) (targetWin, proxyWin, version uint32) {
	win := root
	for range xdndMaxTreeDepth {
		if win != root && win != srcWin {
			if ver, proxy := checkXdndAware(conn, win, atoms); ver >= 3 {
				targetWin = win
				proxyWin = proxy
				version = min(ver, 5)
			}
		}
		rep, err := conn.QueryPointer(win)
		if err != nil || rep.Child == 0 || rep.Child == srcWin {
			break
		}
		win = rep.Child
	}
	return targetWin, proxyWin, version
}

func checkXdndAware(conn *x11.Conn, win uint32, atoms xdndAtoms) (version uint32, proxy uint32) {
	// Check XdndProxy first per XDND spec.
	checkWin := win
	if format, _, data, err := conn.GetProperty(win, atoms.xdndProxy, 0, 1); err == nil && format == 32 && len(data) >= 4 {
		p := binary.LittleEndian.Uint32(data[0:4])
		if p != 0 {
			if pf, _, pdata, perr := conn.GetProperty(p, atoms.xdndProxy, 0, 1); perr == nil && pf == 32 && len(pdata) >= 4 {
				if binary.LittleEndian.Uint32(pdata[0:4]) == p {
					checkWin = p
				}
			}
		}
	}
	format, _, data, err := conn.GetProperty(checkWin, atoms.xdndAware, 0, 1)
	if err != nil || format != 32 || len(data) < 4 {
		return 0, 0
	}
	ver := binary.LittleEndian.Uint32(data[0:4])
	if ver < 3 {
		return 0, 0
	}
	return ver, checkWin
}

func pointInRect(x, y int16, r [4]int16) bool {
	if r[2] <= 0 || r[3] <= 0 {
		return false
	}
	return x >= r[0] && x < r[0]+r[2] && y >= r[1] && y < r[1]+r[3]
}
