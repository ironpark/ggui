package x11

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// Core X11 error codes.
const (
	ErrCodeRequest  uint8 = 1
	ErrCodeValue    uint8 = 2
	ErrCodeWindow   uint8 = 3
	ErrCodeAtom     uint8 = 5
	ErrCodeMatch    uint8 = 8
	ErrCodeAccess   uint8 = 10
	ErrCodeAlloc    uint8 = 11
	ErrCodeIDChoice uint8 = 14
)

// Core X11 event codes (masked with 0x7f).
const (
	EventKeyPress         uint8 = 2
	EventKeyRelease       uint8 = 3
	EventButtonPress      uint8 = 4
	EventButtonRelease    uint8 = 5
	EventMotionNotify     uint8 = 6
	EventPropertyNotify   uint8 = 28
	EventSelectionClear   uint8 = 29
	EventSelectionRequest uint8 = 30
	EventSelectionNotify  uint8 = 31
	EventClientMessage    uint8 = 33
	EventMappingNotify    uint8 = 34
)

// Core X11 modifier masks.
const (
	ModShift   uint16 = 1 << 0
	ModLock    uint16 = 1 << 1
	ModControl uint16 = 1 << 2
	Mod1       uint16 = 1 << 3 // Alt
	Mod2       uint16 = 1 << 4 // Usually NumLock
	Mod3       uint16 = 1 << 5
	Mod4       uint16 = 1 << 6 // Super / Meta
	Mod5       uint16 = 1 << 7
)

// Core X11 event mask bits.
const (
	EventMaskKeyPress         uint32 = 1 << 0
	EventMaskKeyRelease       uint32 = 1 << 1
	EventMaskButtonPress      uint32 = 1 << 2
	EventMaskButtonRelease    uint32 = 1 << 3
	EventMaskPointerMotion    uint32 = 1 << 6
	EventMaskPropertyChange   uint32 = 1 << 22
	EventMaskStructureNotify  uint32 = 1 << 17
)

// X11 constants.
const (
	CurrentTime    uint32 = 0
	CopyFromParent uint32 = 0
	InputOnly      uint16 = 2
	GrabModeAsync  uint8  = 1
	PropModeReplace uint8 = 0
)

// Error is a protocol error packet returned by the X server.
type Error struct {
	Code     uint8
	Seq      uint16
	BadValue uint32
	MinorOp  uint16
	MajorOp  uint8
}

func (e *Error) Error() string {
	return fmt.Sprintf("x11: error code %d (major=%d minor=%d seq=%d bad=0x%x)", e.Code, e.MajorOp, e.MinorOp, e.Seq, e.BadValue)
}

// Event is a raw 32-byte X11 event packet (Type already masked with 0x7f).
type Event struct {
	Type      uint8
	Detail    uint8
	Seq       uint16
	SendEvent bool
	Data      [32]byte
}

// KeyEventFields extracts fields from EventKeyPress / EventKeyRelease.
func (ev Event) KeyEventFields() (keycode uint8, timeMS uint32, root, eventWin uint32, state uint16) {
	keycode = ev.Detail
	timeMS = binary.LittleEndian.Uint32(ev.Data[4:8])
	root = binary.LittleEndian.Uint32(ev.Data[8:12])
	eventWin = binary.LittleEndian.Uint32(ev.Data[12:16])
	state = binary.LittleEndian.Uint16(ev.Data[28:30])
	return
}

// PointerEventFields extracts fields from ButtonPress/ButtonRelease/MotionNotify.
func (ev Event) PointerEventFields() (detail uint8, timeMS uint32, root, eventWin uint32, rootX, rootY int16, state uint16) {
	detail = ev.Detail
	timeMS = binary.LittleEndian.Uint32(ev.Data[4:8])
	root = binary.LittleEndian.Uint32(ev.Data[8:12])
	eventWin = binary.LittleEndian.Uint32(ev.Data[12:16])
	rootX = int16(binary.LittleEndian.Uint16(ev.Data[20:22]))
	rootY = int16(binary.LittleEndian.Uint16(ev.Data[22:24]))
	state = binary.LittleEndian.Uint16(ev.Data[28:30])
	return
}

// ClientMessageFields extracts fields from EventClientMessage.
func (ev Event) ClientMessageFields() (format uint8, window, msgType uint32, data [20]byte) {
	format = ev.Detail
	window = binary.LittleEndian.Uint32(ev.Data[4:8])
	msgType = binary.LittleEndian.Uint32(ev.Data[8:12])
	copy(data[:], ev.Data[12:32])
	return
}

// SelectionRequestFields extracts fields from EventSelectionRequest.
func (ev Event) SelectionRequestFields() (timeMS, owner, requestor, selection, target, property uint32) {
	timeMS = binary.LittleEndian.Uint32(ev.Data[4:8])
	owner = binary.LittleEndian.Uint32(ev.Data[8:12])
	requestor = binary.LittleEndian.Uint32(ev.Data[12:16])
	selection = binary.LittleEndian.Uint32(ev.Data[16:20])
	target = binary.LittleEndian.Uint32(ev.Data[20:24])
	property = binary.LittleEndian.Uint32(ev.Data[24:28])
	return
}

// SetupInfo holds server setup metadata parsed during the X11 handshake.
type SetupInfo struct {
	ResourceIDBase uint32
	ResourceIDMask uint32
	MinKeycode     uint8
	MaxKeycode     uint8
	RootWindow     uint32
	RootDepth      uint8
	RootVisual     uint32
}

type replyOrErr struct {
	reply []byte
	err   *Error
}

// Conn is a thread-safe pure-Go X11 wire client connection.
type Conn struct {
	c   net.Conn
	r   *bufio.Reader
	wmu sync.Mutex

	Setup SetupInfo

	mu      sync.Mutex
	seq     uint16
	nextID  uint32
	waiters map[uint16]chan replyOrErr
	// checked records errors for void requests checked via a follow-up barrier.
	checked map[uint16]chan *Error
	events  chan Event
	err     error
	done    chan struct{}
}

// Dial connects to the X11 server named by display (or os.Getenv("DISPLAY") if empty).
func Dial(display string) (*Conn, error) {
	if display == "" {
		display = os.Getenv("DISPLAY")
	}
	addr, err := ParseDisplay(display)
	if err != nil {
		return nil, err
	}
	c, err := dialDisplay(addr)
	if err != nil {
		return nil, err
	}
	authName, authData := readXAuth(addr.Display, addr.Host)
	return NewConn(c, addr.Screen, authName, authData)
}

func dialDisplay(addr DisplayAddr) (net.Conn, error) {
	const timeout = 5 * time.Second
	if addr.Host == "" || addr.Host == "unix" {
		sockPath := "/tmp/.X11-unix/X" + strconv.Itoa(addr.Display)
		if runtime.GOOS == "linux" {
			if c, err := net.DialTimeout("unix", "@"+sockPath, timeout); err == nil {
				return c, nil
			}
		}
		return net.DialTimeout("unix", sockPath, timeout)
	}
	hostPort := net.JoinHostPort(addr.Host, strconv.Itoa(6000+addr.Display))
	return net.DialTimeout("tcp", hostPort, timeout)
}

// NewConn performs the X11 little-endian connection handshake over c and starts
// the background reader goroutine. Suitable for tests using net.Pipe.
func NewConn(c net.Conn, screen int, authName string, authData []byte) (*Conn, error) {
	if err := writeSetupRequest(c, authName, authData); err != nil {
		_ = c.Close()
		return nil, err
	}
	r := bufio.NewReader(c)
	setup, err := readSetupReply(r, screen)
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	conn := &Conn{
		c:       c,
		r:       r,
		Setup:   setup,
		waiters: map[uint16]chan replyOrErr{},
		checked: map[uint16]chan *Error{},
		events:  make(chan Event, 256),
		done:    make(chan struct{}),
	}
	go conn.readLoop()
	return conn, nil
}

func pad4(n int) int { return (n + 3) &^ 3 }

func writeSetupRequest(w io.Writer, authName string, authData []byte) error {
	namePad := pad4(len(authName))
	dataPad := pad4(len(authData))
	buf := make([]byte, 12+namePad+dataPad)
	buf[0] = 'l' // little-endian
	binary.LittleEndian.PutUint16(buf[2:4], 11)
	binary.LittleEndian.PutUint16(buf[4:6], 0)
	binary.LittleEndian.PutUint16(buf[6:8], uint16(len(authName)))
	binary.LittleEndian.PutUint16(buf[8:10], uint16(len(authData)))
	copy(buf[12:], authName)
	copy(buf[12+namePad:], authData)
	_, err := w.Write(buf)
	return err
}

func readSetupReply(r io.Reader, screenIdx int) (SetupInfo, error) {
	var hdr [8]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return SetupInfo{}, err
	}
	status := hdr[0]
	extraWords := int(binary.LittleEndian.Uint16(hdr[6:8]))
	body := make([]byte, extraWords*4)
	if _, err := io.ReadFull(r, body); err != nil {
		return SetupInfo{}, err
	}
	if status != 1 {
		reasonLen := int(hdr[1])
		if reasonLen > len(body) {
			reasonLen = len(body)
		}
		return SetupInfo{}, fmt.Errorf("x11: connection refused (status=%d): %s", status, string(body[:reasonLen]))
	}
	if len(body) < 32 {
		return SetupInfo{}, errors.New("x11: setup reply too short")
	}
	info := SetupInfo{
		ResourceIDBase: binary.LittleEndian.Uint32(body[4:8]),
		ResourceIDMask: binary.LittleEndian.Uint32(body[8:12]),
		MinKeycode:     body[26],
		MaxKeycode:     body[27],
	}
	vendorLen := int(binary.LittleEndian.Uint16(body[16:18]))
	numScreens := int(body[20])
	numFormats := int(body[21])
	pos := 32 + pad4(vendorLen) + numFormats*8
	if numScreens == 0 {
		return SetupInfo{}, errors.New("x11: no screens in setup reply")
	}
	if screenIdx >= numScreens {
		screenIdx = 0
	}
	for s := 0; s < numScreens; s++ {
		if pos+40 > len(body) {
			return SetupInfo{}, errors.New("x11: truncated screen descriptor")
		}
		rootWin := binary.LittleEndian.Uint32(body[pos : pos+4])
		rootVisual := binary.LittleEndian.Uint32(body[pos+32 : pos+36])
		rootDepth := body[pos+38]
		numDepths := int(body[pos+39])
		if s == screenIdx {
			info.RootWindow = rootWin
			info.RootVisual = rootVisual
			info.RootDepth = rootDepth
			return info, nil
		}
		pos += 40
		for d := 0; d < numDepths; d++ {
			if pos+8 > len(body) {
				return SetupInfo{}, errors.New("x11: truncated depth descriptor")
			}
			numVisuals := int(binary.LittleEndian.Uint16(body[pos+2 : pos+4]))
			pos += 8 + numVisuals*24
		}
	}
	return info, nil
}

// NewResourceID allocates a fresh X11 resource ID within this client's mask.
func (c *Conn) NewResourceID() uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	return c.Setup.ResourceIDBase | (c.nextID & c.Setup.ResourceIDMask)
}

// Events returns the channel of incoming X11 events (closed when Conn closes).
func (c *Conn) Events() <-chan Event { return c.events }

// Done is closed when the connection closes.
func (c *Conn) Done() <-chan struct{} { return c.done }

// Close closes the underlying connection.
func (c *Conn) Close() error {
	c.closeWith(errors.New("x11: connection closed"))
	return nil
}

func (c *Conn) closeWith(err error) {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	c.err = err
	_ = c.c.Close()
	for _, ch := range c.waiters {
		close(ch)
	}
	c.waiters = nil
	for _, ch := range c.checked {
		close(ch)
	}
	c.checked = nil
	close(c.done)
	c.mu.Unlock()
}

func (c *Conn) closedErr() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func (c *Conn) readLoop() {
	defer close(c.events)
	for {
		var pkt [32]byte
		if _, err := io.ReadFull(c.r, pkt[:]); err != nil {
			c.closeWith(err)
			return
		}
		switch pkt[0] {
		case 0: // Error
			xerr := &Error{
				Code:     pkt[1],
				Seq:      binary.LittleEndian.Uint16(pkt[2:4]),
				BadValue: binary.LittleEndian.Uint32(pkt[4:8]),
				MinorOp:  binary.LittleEndian.Uint16(pkt[8:10]),
				MajorOp:  pkt[10],
			}
			c.mu.Lock()
			if ch, ok := c.waiters[xerr.Seq]; ok {
				delete(c.waiters, xerr.Seq)
				ch <- replyOrErr{err: xerr}
			} else if ch, ok := c.checked[xerr.Seq]; ok {
				delete(c.checked, xerr.Seq)
				ch <- xerr
			}
			c.mu.Unlock()
		case 1: // Reply
			seq := binary.LittleEndian.Uint16(pkt[2:4])
			extraWords := binary.LittleEndian.Uint32(pkt[4:8])
			if extraWords > (16 << 20) {
				c.closeWith(errors.New("x11: reply too large"))
				return
			}
			full := make([]byte, 32+int(extraWords)*4)
			copy(full, pkt[:])
			if extraWords > 0 {
				if _, err := io.ReadFull(c.r, full[32:]); err != nil {
					c.closeWith(err)
					return
				}
			}
			c.mu.Lock()
			if ch, ok := c.waiters[seq]; ok {
				delete(c.waiters, seq)
				ch <- replyOrErr{reply: full}
			}
			c.mu.Unlock()
		default: // Event
			ev := Event{
				Type:      pkt[0] & 0x7f,
				Detail:    pkt[1],
				Seq:       binary.LittleEndian.Uint16(pkt[2:4]),
				SendEvent: pkt[0]&0x80 != 0,
				Data:      pkt,
			}
			select {
			case c.events <- ev:
			default:
				// Drop oldest only if consumer stalled completely; never deadlock reader.
			}
		}
	}
}

func (c *Conn) sendRaw(req []byte, expectReply bool, expectChecked bool) (uint16, chan replyOrErr, chan *Error, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return 0, nil, nil, err
	}
	c.seq++
	seq := c.seq
	var rch chan replyOrErr
	var ech chan *Error
	if expectReply {
		rch = make(chan replyOrErr, 1)
		c.waiters[seq] = rch
	} else if expectChecked {
		ech = make(chan *Error, 1)
		c.checked[seq] = ech
	}
	c.mu.Unlock()

	if _, err := c.c.Write(req); err != nil {
		c.closeWith(err)
		return 0, nil, nil, err
	}
	return seq, rch, ech, nil
}

func (c *Conn) roundTrip(req []byte) ([]byte, error) {
	seq, rch, _, err := c.sendRaw(req, true, false)
	if err != nil {
		return nil, err
	}
	select {
	case res, ok := <-rch:
		if !ok {
			return nil, c.closedErr()
		}
		if res.err != nil {
			return nil, res.err
		}
		return res.reply, nil
	case <-time.After(5 * time.Second):
		c.mu.Lock()
		delete(c.waiters, seq)
		c.mu.Unlock()
		return nil, errors.New("x11: request timed out")
	case <-c.done:
		return nil, c.closedErr()
	}
}

// sendChecked sends a void request followed by a GetInputFocus round-trip
// barrier so any synchronous X error (such as BadAccess on GrabKey) is
// returned directly.
func (c *Conn) sendChecked(req []byte) error {
	seq, _, ech, err := c.sendRaw(req, false, true)
	if err != nil {
		return err
	}
	defer func() {
		c.mu.Lock()
		delete(c.checked, seq)
		c.mu.Unlock()
	}()
	// GetInputFocus (opcode 43, length 1 word) acts as a reply-producing sync barrier.
	if _, err := c.roundTrip([]byte{43, 0, 1, 0}); err != nil {
		// Still check if the void request itself failed first.
		select {
		case xerr := <-ech:
			if xerr != nil {
				return xerr
			}
		default:
		}
		return err
	}
	select {
	case xerr := <-ech:
		if xerr != nil {
			return xerr
		}
	default:
	}
	return nil
}

func (c *Conn) sendVoid(req []byte) error {
	_, _, _, err := c.sendRaw(req, false, false)
	return err
}
