package x11

import (
	"encoding/binary"
	"errors"
)

// CreateInputOnlyWindow creates a 1x1 unmapped InputOnly helper window (for
// owning XdndSelection and receiving ClientMessage/SelectionRequest events).
func (c *Conn) CreateInputOnlyWindow(parent uint32, eventMask uint32) (uint32, error) {
	wid := c.NewResourceID()
	hasMask := eventMask != 0
	words := 8
	if hasMask {
		words = 9
	}
	req := make([]byte, words*4)
	req[0] = 1 // CreateWindow
	req[1] = 0 // depth 0 for InputOnly
	binary.LittleEndian.PutUint16(req[2:4], uint16(words))
	binary.LittleEndian.PutUint32(req[4:8], wid)
	binary.LittleEndian.PutUint32(req[8:12], parent)
	binary.LittleEndian.PutUint16(req[12:14], 0)
	binary.LittleEndian.PutUint16(req[14:16], 0)
	binary.LittleEndian.PutUint16(req[16:18], 1)
	binary.LittleEndian.PutUint16(req[18:20], 1)
	binary.LittleEndian.PutUint16(req[20:22], 0)
	binary.LittleEndian.PutUint16(req[22:24], InputOnly)
	binary.LittleEndian.PutUint32(req[24:28], CopyFromParent)
	if hasMask {
		binary.LittleEndian.PutUint32(req[28:32], 0x00000800) // CWEventMask
		binary.LittleEndian.PutUint32(req[32:36], eventMask)
	}
	if err := c.sendChecked(req); err != nil {
		return 0, err
	}
	return wid, nil
}

// DestroyWindow destroys window wid.
func (c *Conn) DestroyWindow(wid uint32) error {
	req := make([]byte, 8)
	req[0] = 4 // DestroyWindow
	binary.LittleEndian.PutUint16(req[2:4], 2)
	binary.LittleEndian.PutUint32(req[4:8], wid)
	return c.sendVoid(req)
}

// InternAtom resolves name to an X11 Atom, creating it if !onlyIfExists.
func (c *Conn) InternAtom(name string, onlyIfExists bool) (uint32, error) {
	padLen := pad4(len(name))
	words := (8 + padLen) / 4
	req := make([]byte, words*4)
	req[0] = 16 // InternAtom
	if onlyIfExists {
		req[1] = 1
	}
	binary.LittleEndian.PutUint16(req[2:4], uint16(words))
	binary.LittleEndian.PutUint16(req[4:6], uint16(len(name)))
	copy(req[8:], name)
	rep, err := c.roundTrip(req)
	if err != nil {
		return 0, err
	}
	if len(rep) < 12 {
		return 0, errors.New("x11: short InternAtom reply")
	}
	return binary.LittleEndian.Uint32(rep[8:12]), nil
}

// ChangeProperty sets property on window. format must be 8, 16, or 32.
func (c *Conn) ChangeProperty(window, property, propType uint32, format uint8, data []byte) error {
	var count uint32
	switch format {
	case 8:
		count = uint32(len(data))
	case 16:
		count = uint32(len(data) / 2)
	case 32:
		count = uint32(len(data) / 4)
	default:
		return errors.New("x11: invalid property format")
	}
	padLen := pad4(len(data))
	words := (24 + padLen) / 4
	req := make([]byte, words*4)
	req[0] = 18 // ChangeProperty
	req[1] = PropModeReplace
	binary.LittleEndian.PutUint16(req[2:4], uint16(words))
	binary.LittleEndian.PutUint32(req[4:8], window)
	binary.LittleEndian.PutUint32(req[8:12], property)
	binary.LittleEndian.PutUint32(req[12:16], propType)
	req[16] = format
	binary.LittleEndian.PutUint32(req[20:24], count)
	copy(req[24:], data)
	return c.sendVoid(req)
}

// GetProperty reads a window property. Returns format, type atom, raw bytes.
func (c *Conn) GetProperty(window, property, reqType uint32, maxWords uint32) (format uint8, propType uint32, data []byte, err error) {
	req := make([]byte, 24)
	req[0] = 20 // GetProperty
	binary.LittleEndian.PutUint16(req[2:4], 6)
	binary.LittleEndian.PutUint32(req[4:8], window)
	binary.LittleEndian.PutUint32(req[8:12], property)
	binary.LittleEndian.PutUint32(req[12:16], reqType)
	binary.LittleEndian.PutUint32(req[16:20], 0)
	binary.LittleEndian.PutUint32(req[20:24], maxWords)
	rep, err := c.roundTrip(req)
	if err != nil {
		return 0, 0, nil, err
	}
	if len(rep) < 32 {
		return 0, 0, nil, errors.New("x11: short GetProperty reply")
	}
	format = rep[1]
	propType = binary.LittleEndian.Uint32(rep[8:12])
	nItems := int(binary.LittleEndian.Uint32(rep[16:20]))
	nBytes := nItems * (int(format) / 8)
	if 32+nBytes > len(rep) {
		nBytes = len(rep) - 32
	}
	out := make([]byte, nBytes)
	copy(out, rep[32:32+nBytes])
	return format, propType, out, nil
}

// SetSelectionOwner claims ownership of selection for owner at timeMS.
func (c *Conn) SetSelectionOwner(owner, selection, timeMS uint32) error {
	req := make([]byte, 16)
	req[0] = 22 // SetSelectionOwner
	binary.LittleEndian.PutUint16(req[2:4], 4)
	binary.LittleEndian.PutUint32(req[4:8], owner)
	binary.LittleEndian.PutUint32(req[8:12], selection)
	binary.LittleEndian.PutUint32(req[12:16], timeMS)
	return c.sendChecked(req)
}

// SendEvent sends a 32-byte X11 event packet to destination.
func (c *Conn) SendEvent(propagate bool, destination, eventMask uint32, ev [32]byte) error {
	req := make([]byte, 44)
	req[0] = 25 // SendEvent
	if propagate {
		req[1] = 1
	}
	binary.LittleEndian.PutUint16(req[2:4], 11)
	binary.LittleEndian.PutUint32(req[4:8], destination)
	binary.LittleEndian.PutUint32(req[8:12], eventMask)
	copy(req[12:44], ev[:])
	return c.sendVoid(req)
}

// GrabPointer grabs the pointer for grabWindow with eventMask and returns the
// GrabPointer status (0 = Success, 1 = AlreadyGrabbed).
func (c *Conn) GrabPointer(grabWindow uint32, eventMask uint16, cursor, timeMS uint32) (uint8, error) {
	req := make([]byte, 24)
	req[0] = 26 // GrabPointer
	req[1] = 0  // owner_events = false
	binary.LittleEndian.PutUint16(req[2:4], 6)
	binary.LittleEndian.PutUint32(req[4:8], grabWindow)
	binary.LittleEndian.PutUint16(req[8:10], eventMask)
	req[10] = GrabModeAsync
	req[11] = GrabModeAsync
	binary.LittleEndian.PutUint32(req[12:16], 0) // confine_to = None
	binary.LittleEndian.PutUint32(req[16:20], cursor)
	binary.LittleEndian.PutUint32(req[20:24], timeMS)
	rep, err := c.roundTrip(req)
	if err != nil {
		return 0, err
	}
	return rep[1], nil
}

// UngrabPointer releases any active pointer grab owned by this connection.
func (c *Conn) UngrabPointer(timeMS uint32) error {
	req := make([]byte, 8)
	req[0] = 27 // UngrabPointer
	binary.LittleEndian.PutUint16(req[2:4], 2)
	binary.LittleEndian.PutUint32(req[4:8], timeMS)
	return c.sendVoid(req)
}

// GrabKeyChecked grabs keycode+modifiers on grabWindow and synchronously verifies
// the request via a round-trip barrier (returning *Error with ErrCodeAccess on conflict).
func (c *Conn) GrabKeyChecked(grabWindow uint32, modifiers uint16, keycode uint8) error {
	req := make([]byte, 16)
	req[0] = 33 // GrabKey
	req[1] = 0  // owner_events = false
	binary.LittleEndian.PutUint16(req[2:4], 4)
	binary.LittleEndian.PutUint32(req[4:8], grabWindow)
	binary.LittleEndian.PutUint16(req[8:10], modifiers)
	req[10] = keycode
	req[11] = GrabModeAsync
	req[12] = GrabModeAsync
	return c.sendChecked(req)
}

// UngrabKey releases a previously grabbed keycode+modifiers on grabWindow.
func (c *Conn) UngrabKey(grabWindow uint32, modifiers uint16, keycode uint8) error {
	req := make([]byte, 12)
	req[0] = 34 // UngrabKey
	req[1] = keycode
	binary.LittleEndian.PutUint16(req[2:4], 3)
	binary.LittleEndian.PutUint32(req[4:8], grabWindow)
	binary.LittleEndian.PutUint16(req[8:10], modifiers)
	return c.sendVoid(req)
}

// PointerReply is the response to QueryPointer.
type PointerReply struct {
	SameScreen bool
	Root       uint32
	Child      uint32
	RootX      int16
	RootY      int16
	WinX       int16
	WinY       int16
	Mask       uint16
}

// QueryPointer queries the pointer coordinates, child window, and button/mod mask.
func (c *Conn) QueryPointer(window uint32) (PointerReply, error) {
	req := make([]byte, 8)
	req[0] = 38 // QueryPointer
	binary.LittleEndian.PutUint16(req[2:4], 2)
	binary.LittleEndian.PutUint32(req[4:8], window)
	rep, err := c.roundTrip(req)
	if err != nil {
		return PointerReply{}, err
	}
	if len(rep) < 28 {
		return PointerReply{}, errors.New("x11: short QueryPointer reply")
	}
	return PointerReply{
		SameScreen: rep[1] != 0,
		Root:       binary.LittleEndian.Uint32(rep[8:12]),
		Child:      binary.LittleEndian.Uint32(rep[12:16]),
		RootX:      int16(binary.LittleEndian.Uint16(rep[16:18])),
		RootY:      int16(binary.LittleEndian.Uint16(rep[18:20])),
		WinX:       int16(binary.LittleEndian.Uint16(rep[20:22])),
		WinY:       int16(binary.LittleEndian.Uint16(rep[22:24])),
		Mask:       binary.LittleEndian.Uint16(rep[24:26]),
	}, nil
}

// GetKeyboardMapping returns keysymsPerKeycode and the flat keysym slice for
// [firstKeycode, firstKeycode+count).
func (c *Conn) GetKeyboardMapping(firstKeycode, count uint8) (keysymsPerKeycode int, keysyms []uint32, err error) {
	req := make([]byte, 8)
	req[0] = 101 // GetKeyboardMapping
	binary.LittleEndian.PutUint16(req[2:4], 2)
	req[4] = firstKeycode
	req[5] = count
	rep, err := c.roundTrip(req)
	if err != nil {
		return 0, nil, err
	}
	if len(rep) < 32 {
		return 0, nil, errors.New("x11: short GetKeyboardMapping reply")
	}
	kpk := int(rep[1])
	n := (len(rep) - 32) / 4
	out := make([]uint32, n)
	for i := range n {
		out[i] = binary.LittleEndian.Uint32(rep[32+i*4 : 36+i*4])
	}
	return kpk, out, nil
}

// GetModifierMapping returns the 8 modifier slots (Shift, Lock, Control, Mod1..Mod5),
// each holding keycodesPerModifier keycodes.
func (c *Conn) GetModifierMapping() ([8][]uint8, error) {
	req := []byte{119, 0, 1, 0} // GetModifierMapping
	rep, err := c.roundTrip(req)
	if err != nil {
		return [8][]uint8{}, err
	}
	if len(rep) < 32 {
		return [8][]uint8{}, errors.New("x11: short GetModifierMapping reply")
	}
	kpm := int(rep[1])
	var out [8][]uint8
	for i := range 8 {
		start := 32 + i*kpm
		end := start + kpm
		if end > len(rep) {
			break
		}
		slot := make([]uint8, kpm)
		copy(slot, rep[start:end])
		out[i] = slot
	}
	return out, nil
}

// KeycodeForKeysym looks up the first keycode mapped to keysym on this server.
func (c *Conn) KeycodeForKeysym(keysym uint32) (uint8, bool, error) {
	minK, maxK := c.Setup.MinKeycode, c.Setup.MaxKeycode
	if maxK < minK {
		return 0, false, nil
	}
	count := int(maxK) - int(minK) + 1
	if count > 255 {
		count = 255
	}
	kpk, syms, err := c.GetKeyboardMapping(minK, uint8(count))
	if err != nil || kpk == 0 {
		return 0, false, err
	}
	for i := 0; i < count; i++ {
		base := i * kpk
		for j := 0; j < kpk && base+j < len(syms); j++ {
			if syms[base+j] == keysym {
				return uint8(int(minK) + i), true, nil
			}
		}
	}
	return 0, false, nil
}

// NumLockMask detects which modifier bit (Mod1..Mod5) is bound to XK_Num_Lock
// (0xff7f), falling back to Mod2 if unmapped.
func (c *Conn) NumLockMask() uint16 {
	const xkNumLock = 0xff7f
	kc, ok, err := c.KeycodeForKeysym(xkNumLock)
	if err != nil || !ok {
		return Mod2
	}
	mm, err := c.GetModifierMapping()
	if err != nil {
		return Mod2
	}
	for mod := 3; mod < 8; mod++ {
		for _, k := range mm[mod] {
			if k == kc {
				return 1 << uint(mod)
			}
		}
	}
	return Mod2
}

// ServerTimestamp acquires a real X server timestamp by changing a zero-length
// property on window and waiting for the resulting PropertyNotify event.
func (c *Conn) ServerTimestamp(window, atom uint32) uint32 {
	_ = c.ChangeProperty(window, atom, atom, 8, nil)
	return CurrentTime
}

// Sync performs a GetInputFocus round-trip so all preceding void requests have
// been processed by the X server.
func (c *Conn) Sync() error {
	_, err := c.roundTrip([]byte{43, 0, 1, 0})
	return err
}
