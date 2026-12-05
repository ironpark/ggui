// Package dbus is a minimal, pure-Go D-Bus wire codec and connection client
// shared across ggui's freedesktop platform services (notifications, settings
// portal, inhibit, launcher entries, power events).
//
// It implements D-Bus basic types y b n q i u x t d s o g v h and containers
// (arrays, structs, dict entries, variants), including UNIX FD passing (type 'h'
// over SCM_RIGHTS) on Unix domain sockets.
package dbus

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
)

// UnixFD is an index into Message.FDs for a D-Bus UNIX_FD ('h') argument.
type UnixFD uint32

// Variant is a D-Bus variant (type 'v'): its signature and value.
type Variant struct {
	Sig string
	Val any
}

// DictEntry is a {kv} value, an element of an a{...} array.
type DictEntry struct {
	Key, Val any
}

// Message types.
const (
	MsgCall   byte = 1
	MsgReturn byte = 2
	MsgError  byte = 3
	MsgSignal byte = 4
)

// Header field codes.
const (
	fieldPath        byte = 1
	fieldInterface   byte = 2
	fieldMember      byte = 3
	fieldErrorName   byte = 4
	fieldReplySerial byte = 5
	fieldDestination byte = 6
	fieldSender      byte = 7
	fieldSignature   byte = 8
	fieldUnixFDs     byte = 9
)

// Limits set by the D-Bus specification.
const (
	maxArray   = 64 << 20
	maxMessage = 128 << 20
	maxDepth   = 64
)

// Message is a D-Bus message with its header fields and decoded body.
type Message struct {
	Type        byte
	Flags       byte
	Serial      uint32
	Path        string
	Interface   string
	Member      string
	ErrorName   string
	ReplySerial uint32
	Dest        string
	Sender      string
	Sig         string
	Body        []any
	FDs         []int  // attached UNIX file descriptors (index matches 'h' values in Body)
	unixFDs     uint32 // decoded UNIX_FDS header field count
}

// CloseFDs closes every file descriptor attached to m and clears m.FDs.
// Safe to call multiple times or on a nil Message.
func (m *Message) CloseFDs() {
	if m == nil || len(m.FDs) == 0 {
		return
	}
	closeFDs(m.FDs)
	m.FDs = nil
}

// Marshal encodes m in little-endian wire format with the given non-zero serial.
func (m *Message) Marshal(serial uint32) ([]byte, error) {
	if uint64(len(m.FDs)) > math.MaxUint32 {
		return nil, errors.New("dbus: too many unix FDs")
	}
	body := encoder{numFDs: uint32(len(m.FDs))}
	types, err := splitSig(m.Sig)
	if err != nil {
		return nil, err
	}
	if len(types) != len(m.Body) {
		return nil, fmt.Errorf("dbus: %d values for signature %q", len(m.Body), m.Sig)
	}
	for i, t := range types {
		if err := body.value(t, m.Body[i], 0); err != nil {
			return nil, err
		}
	}
	if len(body.b) > maxMessage {
		return nil, errors.New("dbus: message too long")
	}
	var fields []any
	add := func(code byte, sig string, v any) {
		fields = append(fields, []any{code, Variant{sig, v}})
	}
	if m.Path != "" {
		add(fieldPath, "o", m.Path)
	}
	if m.Interface != "" {
		add(fieldInterface, "s", m.Interface)
	}
	if m.Member != "" {
		add(fieldMember, "s", m.Member)
	}
	if m.ErrorName != "" {
		add(fieldErrorName, "s", m.ErrorName)
	}
	if m.ReplySerial != 0 {
		add(fieldReplySerial, "u", m.ReplySerial)
	}
	if m.Dest != "" {
		add(fieldDestination, "s", m.Dest)
	}
	if m.Sender != "" {
		add(fieldSender, "s", m.Sender)
	}
	if m.Sig != "" {
		add(fieldSignature, "g", m.Sig)
	}
	if len(m.FDs) > 0 {
		add(fieldUnixFDs, "u", uint32(len(m.FDs)))
	}
	h := encoder{b: []byte{'l', m.Type, m.Flags, 1}}
	h.u32(uint32(len(body.b)))
	h.u32(serial)
	if err := h.value("a(yv)", fields, 0); err != nil {
		return nil, err
	}
	h.pad(8)
	if len(h.b)+len(body.b) > maxMessage {
		return nil, errors.New("dbus: message too long")
	}
	return append(h.b, body.b...), nil
}

// ReadMessage reads and decodes one D-Bus message from r.
func ReadMessage(r io.Reader) (*Message, error) {
	var fixed [16]byte
	if _, err := io.ReadFull(r, fixed[:]); err != nil {
		return nil, err
	}
	order, err := byteOrder(fixed[0])
	if err != nil {
		return nil, err
	}
	bodyLen := order.Uint32(fixed[4:])
	fieldsLen := order.Uint32(fixed[12:])
	buf, headerLen, err := readParts(r, fixed, bodyLen, fieldsLen)
	if err != nil {
		return nil, err
	}
	m := &Message{Type: fixed[1], Flags: fixed[2], Serial: order.Uint32(fixed[8:])}
	if err := m.readHeader(buf[:headerLen], order); err != nil {
		return nil, err
	}
	padded := (headerLen + 7) &^ 7
	if err := m.readBody(buf[padded:], order); err != nil {
		return nil, err
	}
	return m, nil
}

func byteOrder(mark byte) (binary.ByteOrder, error) {
	switch mark {
	case 'l':
		return binary.LittleEndian, nil
	case 'B':
		return binary.BigEndian, nil
	}
	return nil, fmt.Errorf("dbus: bad endianness %q", mark)
}

func readParts(r io.Reader, fixed [16]byte, bodyLen, fieldsLen uint32) ([]byte, int, error) {
	if fieldsLen > maxArray || bodyLen > maxMessage {
		return nil, 0, errors.New("dbus: message too long")
	}
	headerLen := 16 + int(fieldsLen)
	padded := (headerLen + 7) &^ 7
	if padded+int(bodyLen) > maxMessage {
		return nil, 0, errors.New("dbus: message too long")
	}
	buf := make([]byte, padded+int(bodyLen))
	copy(buf, fixed[:])
	if _, err := io.ReadFull(r, buf[16:]); err != nil {
		return nil, 0, err
	}
	return buf, headerLen, nil
}

func (m *Message) readHeader(buf []byte, order binary.ByteOrder) error {
	d := decoder{b: buf, pos: 12, order: order}
	fields, err := d.value("a(yv)", 0)
	if err != nil {
		return err
	}
	for _, f := range fields.([]any) {
		m.readField(f.([]any))
	}
	return nil
}

func (m *Message) readField(f []any) {
	code, v := f[0].(byte), f[1].(Variant)
	s, _ := v.Val.(string)
	switch code {
	case fieldPath:
		m.Path = s
	case fieldInterface:
		m.Interface = s
	case fieldMember:
		m.Member = s
	case fieldErrorName:
		m.ErrorName = s
	case fieldReplySerial:
		m.ReplySerial, _ = v.Val.(uint32)
	case fieldDestination:
		m.Dest = s
	case fieldSender:
		m.Sender = s
	case fieldSignature:
		m.Sig = s
	case fieldUnixFDs:
		m.unixFDs, _ = v.Val.(uint32)
	}
}

func (m *Message) readBody(buf []byte, order binary.ByteOrder) error {
	types, err := splitSig(m.Sig)
	if err != nil {
		return err
	}
	bd := decoder{b: buf, order: order, numFDs: m.unixFDs}
	for _, t := range types {
		v, err := bd.value(t, 0)
		if err != nil {
			return err
		}
		m.Body = append(m.Body, v)
	}
	return nil
}

func splitSig(sig string) ([]string, error) {
	var types []string
	for sig != "" {
		t, rest, err := nextType(sig, 0)
		if err != nil {
			return nil, err
		}
		types = append(types, t)
		sig = rest
	}
	return types, nil
}

func nextType(sig string, depth int) (string, string, error) {
	if sig == "" {
		return "", "", errors.New("dbus: signature ends inside a type")
	}
	if depth > maxDepth {
		return "", "", errors.New("dbus: signature nested too deep")
	}
	switch c := sig[0]; c {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd', 's', 'o', 'g', 'v', 'h':
		return sig[:1], sig[1:], nil
	case 'a':
		elem, rest, err := nextType(sig[1:], depth+1)
		if err != nil {
			return "", "", err
		}
		return "a" + elem, rest, nil
	case '(', '{':
		end := byte(')')
		if c == '{' {
			end = '}'
		}
		i, n, err := scanFields(sig, end, depth)
		if err != nil {
			return "", "", err
		}
		if n == 0 || c == '{' && n != 2 {
			return "", "", fmt.Errorf("dbus: bad signature %q", sig)
		}
		return sig[:i+1], sig[i+1:], nil
	}
	return "", "", fmt.Errorf("dbus: bad signature %q", sig)
}

func scanFields(sig string, end byte, depth int) (i, n int, err error) {
	i, n = 1, 0
	for {
		if i < len(sig) && sig[i] == end {
			break
		}
		_, rest, err := nextType(sig[i:], depth+1)
		if err != nil {
			return 0, 0, err
		}
		i = len(sig) - len(rest)
		n++
	}
	return i, n, nil
}

func alignment(t string) int {
	switch t[0] {
	case 'y', 'g', 'v':
		return 1
	case 'n', 'q':
		return 2
	case 'x', 't', 'd', '(', '{':
		return 8
	}
	return 4
}

type encoder struct {
	b      []byte
	numFDs uint32
}

func (e *encoder) pad(n int) {
	for len(e.b)%n != 0 {
		e.b = append(e.b, 0)
	}
}

func (e *encoder) u16(v uint16) {
	e.pad(2)
	e.b = binary.LittleEndian.AppendUint16(e.b, v)
}

func (e *encoder) u32(v uint32) {
	e.pad(4)
	e.b = binary.LittleEndian.AppendUint32(e.b, v)
}

func (e *encoder) u64(v uint64) {
	e.pad(8)
	e.b = binary.LittleEndian.AppendUint64(e.b, v)
}

func (e *encoder) str(s string) {
	e.u32(uint32(len(s)))
	e.b = append(e.b, s...)
	e.b = append(e.b, 0)
}

func (e *encoder) value(t string, v any, depth int) error {
	if depth > maxDepth {
		return errors.New("dbus: value nested too deep")
	}
	switch t[0] {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd':
		return e.number(t, v)
	case 'h':
		var idx uint32
		switch fd := v.(type) {
		case UnixFD:
			idx = uint32(fd)
		case uint32:
			idx = fd
		default:
			return badValue(v, t)
		}
		if idx >= e.numFDs {
			return fmt.Errorf("dbus: unix FD index %d out of range (%d FDs)", idx, e.numFDs)
		}
		e.u32(idx)
		return nil
	case 's', 'o', 'g':
		return e.text(t, v)
	case 'a':
		return e.array(t, v, depth)
	case '(':
		return e.fields(t, v, depth)
	case '{':
		return e.entry(t, v, depth)
	case 'v':
		return e.variant(t, v, depth)
	default:
		return fmt.Errorf("dbus: type %s is not supported", t)
	}
}

func badValue(v any, t string) error {
	return fmt.Errorf("dbus: %T is not a value of type %s", v, t)
}

func (e *encoder) number(t string, v any) error {
	switch t[0] {
	case 'y':
		b, ok := v.(byte)
		if !ok {
			return badValue(v, t)
		}
		e.b = append(e.b, b)
	case 'b':
		b, ok := v.(bool)
		if !ok {
			return badValue(v, t)
		}
		n := uint32(0)
		if b {
			n = 1
		}
		e.u32(n)
	case 'n':
		n, ok := v.(int16)
		if !ok {
			return badValue(v, t)
		}
		e.u16(uint16(n))
	case 'q':
		n, ok := v.(uint16)
		if !ok {
			return badValue(v, t)
		}
		e.u16(n)
	case 'i':
		n, ok := v.(int32)
		if !ok {
			return badValue(v, t)
		}
		e.u32(uint32(n))
	case 'u':
		n, ok := v.(uint32)
		if !ok {
			return badValue(v, t)
		}
		e.u32(n)
	case 'x':
		n, ok := v.(int64)
		if !ok {
			return badValue(v, t)
		}
		e.u64(uint64(n))
	case 't':
		n, ok := v.(uint64)
		if !ok {
			return badValue(v, t)
		}
		e.u64(n)
	case 'd':
		n, ok := v.(float64)
		if !ok {
			return badValue(v, t)
		}
		e.u64(math.Float64bits(n))
	}
	return nil
}

func (e *encoder) text(t string, v any) error {
	switch t[0] {
	case 's', 'o':
		s, ok := v.(string)
		if !ok || strings.IndexByte(s, 0) >= 0 {
			return badValue(v, t)
		}
		e.str(s)
	case 'g':
		s, ok := v.(string)
		if !ok || len(s) > 255 {
			return badValue(v, t)
		}
		e.b = append(e.b, byte(len(s)))
		e.b = append(e.b, s...)
		e.b = append(e.b, 0)
	}
	return nil
}

func (e *encoder) array(t string, v any, depth int) error {
	elem := t[1:]
	var items []any
	switch v := v.(type) {
	case []byte:
		if elem != "y" {
			return badValue(v, t)
		}
		if len(v) > maxArray {
			return errors.New("dbus: array too long")
		}
		e.u32(uint32(len(v)))
		e.b = append(e.b, v...)
		return nil
	case []any:
		items = v
	case []string:
		for _, s := range v {
			items = append(items, s)
		}
	case []DictEntry:
		for _, kv := range v {
			items = append(items, kv)
		}
	default:
		return badValue(v, t)
	}
	e.u32(0)
	at := len(e.b) - 4
	e.pad(alignment(elem))
	start := len(e.b)
	for _, item := range items {
		if err := e.value(elem, item, depth+1); err != nil {
			return err
		}
	}
	if len(e.b)-start > maxArray {
		return errors.New("dbus: array too long")
	}
	binary.LittleEndian.PutUint32(e.b[at:], uint32(len(e.b)-start))
	return nil
}

func (e *encoder) fields(t string, v any, depth int) error {
	fields, ok := v.([]any)
	if !ok {
		return badValue(v, t)
	}
	types, err := splitSig(t[1 : len(t)-1])
	if err != nil {
		return err
	}
	if len(types) != len(fields) {
		return badValue(v, t)
	}
	e.pad(8)
	for i, ft := range types {
		if err := e.value(ft, fields[i], depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) entry(t string, v any, depth int) error {
	kv, ok := v.(DictEntry)
	if !ok {
		return badValue(v, t)
	}
	types, err := splitSig(t[1 : len(t)-1])
	if err != nil {
		return err
	}
	e.pad(8)
	if err := e.value(types[0], kv.Key, depth+1); err != nil {
		return err
	}
	return e.value(types[1], kv.Val, depth+1)
}

func (e *encoder) variant(t string, v any, depth int) error {
	vv, ok := v.(Variant)
	if !ok {
		return badValue(v, t)
	}
	if _, rest, err := nextType(vv.Sig, 0); err != nil || rest != "" {
		return fmt.Errorf("dbus: variant of signature %q", vv.Sig)
	}
	if err := e.value("g", vv.Sig, depth+1); err != nil {
		return err
	}
	return e.value(vv.Sig, vv.Val, depth+1)
}

type decoder struct {
	b      []byte
	pos    int
	order  binary.ByteOrder
	numFDs uint32
}

var errShort = errors.New("dbus: message ends inside a value")

func (d *decoder) align(n int) error {
	p := (d.pos + n - 1) &^ (n - 1)
	if p > len(d.b) {
		return errShort
	}
	d.pos = p
	return nil
}

func (d *decoder) take(n int) ([]byte, error) {
	if n < 0 || len(d.b)-d.pos < n {
		return nil, errShort
	}
	b := d.b[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *decoder) u32() (uint32, error) {
	if err := d.align(4); err != nil {
		return 0, err
	}
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	return d.order.Uint32(b), nil
}

func (d *decoder) value(t string, depth int) (any, error) {
	if depth > maxDepth {
		return nil, errors.New("dbus: value nested too deep")
	}
	switch t[0] {
	case 'y', 'b', 'i', 'u', 'h':
		return d.smallInt(t)
	case 'n', 'q':
		return d.int16(t)
	case 'x', 't', 'd':
		return d.num64(t)
	case 's', 'o', 'g':
		return d.text(t)
	case 'a':
		return d.array(t, depth)
	case '(', '{':
		return d.fields(t, depth)
	case 'v':
		return d.variant(depth)
	default:
		return nil, fmt.Errorf("dbus: type %s is not supported", t)
	}
}

func (d *decoder) smallInt(t string) (any, error) {
	switch t[0] {
	case 'y':
		b, err := d.take(1)
		if err != nil {
			return nil, err
		}
		return b[0], nil
	case 'b':
		n, err := d.u32()
		return n != 0, err
	case 'i':
		n, err := d.u32()
		return int32(n), err
	case 'u':
		return d.u32()
	case 'h':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		if n >= d.numFDs {
			return nil, fmt.Errorf("dbus: unix FD index %d out of range (%d FDs)", n, d.numFDs)
		}
		return UnixFD(n), nil
	}
	return nil, fmt.Errorf("dbus: type %s is not supported", t)
}

func (d *decoder) int16(t string) (any, error) {
	if err := d.align(2); err != nil {
		return nil, err
	}
	b, err := d.take(2)
	if err != nil {
		return nil, err
	}
	if t[0] == 'n' {
		return int16(d.order.Uint16(b)), nil
	}
	return d.order.Uint16(b), nil
}

func (d *decoder) num64(t string) (any, error) {
	if err := d.align(8); err != nil {
		return nil, err
	}
	b, err := d.take(8)
	if err != nil {
		return nil, err
	}
	u := d.order.Uint64(b)
	switch t[0] {
	case 'x':
		return int64(u), nil
	case 'd':
		return math.Float64frombits(u), nil
	default:
		return u, nil
	}
}

func (d *decoder) text(t string) (any, error) {
	switch t[0] {
	case 's', 'o':
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		if uint64(n) >= uint64(len(d.b)-d.pos) {
			return nil, errShort
		}
		b, err := d.take(int(n) + 1)
		if err != nil {
			return nil, err
		}
		return string(b[:n]), nil
	case 'g':
		l, err := d.take(1)
		if err != nil {
			return nil, err
		}
		b, err := d.take(int(l[0]) + 1)
		if err != nil {
			return nil, err
		}
		return string(b[:l[0]]), nil
	}
	return nil, fmt.Errorf("dbus: type %s is not supported", t)
}

func (d *decoder) array(t string, depth int) (any, error) {
	n, err := d.u32()
	if err != nil {
		return nil, err
	}
	if n > maxArray {
		return nil, errors.New("dbus: array too long")
	}
	elem := t[1:]
	if err := d.align(alignment(elem)); err != nil {
		return nil, err
	}
	if int(n) > len(d.b)-d.pos {
		return nil, errShort
	}
	end := d.pos + int(n)
	items := []any{}
	for d.pos < end {
		v, err := d.value(elem, depth+1)
		if err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	if d.pos != end {
		return nil, errors.New("dbus: array elements overrun its length")
	}
	return items, nil
}

func (d *decoder) fields(t string, depth int) (any, error) {
	if err := d.align(8); err != nil {
		return nil, err
	}
	types, err := splitSig(t[1 : len(t)-1])
	if err != nil {
		return nil, err
	}
	var fields []any
	for _, ft := range types {
		v, err := d.value(ft, depth+1)
		if err != nil {
			return nil, err
		}
		fields = append(fields, v)
	}
	if t[0] == '{' {
		return DictEntry{fields[0], fields[1]}, nil
	}
	return fields, nil
}

func (d *decoder) variant(depth int) (any, error) {
	s, err := d.value("g", depth+1)
	if err != nil {
		return nil, err
	}
	sig := s.(string)
	if _, rest, err := nextType(sig, depth+1); err != nil || rest != "" {
		return nil, fmt.Errorf("dbus: variant of signature %q", sig)
	}
	v, err := d.value(sig, depth+1)
	if err != nil {
		return nil, err
	}
	return Variant{sig, v}, nil
}
