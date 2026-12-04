package dbus

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

func roundTrip(t *testing.T, sig string, args []any) []any {
	t.Helper()
	m := &Message{Type: MsgCall, Path: "/p", Member: "M", Sig: sig, Body: args}
	b, err := m.Marshal(1)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := ReadMessage(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	return got.Body
}

func TestMarshalHello(t *testing.T) {
	m := &Message{Type: MsgCall, Dest: "org.freedesktop.DBus", Path: "/org/freedesktop/DBus", Interface: "org.freedesktop.DBus", Member: "Hello"}
	b, err := m.Marshal(1)
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	want = append(want, 'l', 1, 0, 1)
	want = binary.LittleEndian.AppendUint32(want, 0)
	want = binary.LittleEndian.AppendUint32(want, 1)
	field := func(code byte, sig, s string) []byte {
		f := []byte{code, 1, sig[0], 0}
		f = binary.LittleEndian.AppendUint32(f, uint32(len(s)))
		f = append(f, s...)
		return append(f, 0)
	}
	var fields []byte
	for _, f := range [][]byte{
		field(fieldPath, "o", "/org/freedesktop/DBus"),
		field(fieldInterface, "s", "org.freedesktop.DBus"),
		field(fieldMember, "s", "Hello"),
		field(fieldDestination, "s", "org.freedesktop.DBus"),
	} {
		for len(fields)%8 != 0 {
			fields = append(fields, 0)
		}
		fields = append(fields, f...)
	}
	want = binary.LittleEndian.AppendUint32(want, uint32(len(fields)))
	want = append(want, fields...)
	for len(want)%8 != 0 {
		want = append(want, 0)
	}
	if !bytes.Equal(b, want) {
		t.Errorf("Hello\n% x\nwant\n% x", b, want)
	}
}

func TestWireRoundTripAllBasicTypes(t *testing.T) {
	sig := "ybnqiuxtdsogasa{sv}(ddd)v"
	args := []any{
		byte(7), true, int16(-123), uint16(45678), int32(-3), uint32(1 << 31),
		int64(-9876543210), uint64(1<<63 + 42), 0.75,
		"héllo", "/a/b", "a{sv}",
		[]string{"x", "", "yz"},
		[]any{
			DictEntry{"k", Variant{"y", byte(1)}},
			DictEntry{"count", Variant{"x", int64(99)}},
			DictEntry{"progress", Variant{"d", 0.5}},
			DictEntry{"l", Variant{"as", []any{"q"}}},
		},
		[]any{0.25, 0.5, 1.0},
		Variant{"(ii)", []any{int32(1), int32(2)}},
	}
	got := roundTrip(t, sig, args)
	args[12] = []any{"x", "", "yz"}
	if !reflect.DeepEqual(got, args) {
		t.Errorf("round trip\n%#v\nwant\n%#v", got, args)
	}
	// Empty array of 8-aligned elements still pads to 8.
	got = roundTrip(t, "ya{sv}u", []any{byte(1), []any{}, uint32(5)})
	if !reflect.DeepEqual(got, []any{byte(1), []any{}, uint32(5)}) {
		t.Errorf("empty array round trip: %#v", got)
	}
}

func TestReadsBigEndian64(t *testing.T) {
	// Big-endian reply with signature "xtd": int64(-42), uint64(99), float64(3.25)
	var body []byte
	neg42 := int64(-42)
	body = binary.BigEndian.AppendUint64(body, uint64(neg42))
	body = binary.BigEndian.AppendUint64(body, 99)
	body = binary.BigEndian.AppendUint64(body, math.Float64bits(3.25))

	var b []byte
	b = append(b, 'B', MsgReturn, 0, 1)
	b = binary.BigEndian.AppendUint32(b, uint32(len(body)))
	b = binary.BigEndian.AppendUint32(b, 2)
	fields := []byte{fieldReplySerial, 1, 'u', 0}
	fields = binary.BigEndian.AppendUint32(fields, 9)
	fields = append(fields, fieldSignature, 1, 'g', 0, 3, 'x', 't', 'd', 0)
	b = binary.BigEndian.AppendUint32(b, uint32(len(fields)))
	b = append(b, fields...)
	for len(b)%8 != 0 {
		b = append(b, 0)
	}
	b = append(b, body...)

	m, err := ReadMessage(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	want := []any{int64(-42), uint64(99), float64(3.25)}
	if m.ReplySerial != 9 || !reflect.DeepEqual(m.Body, want) {
		t.Errorf("big-endian 64-bit reply = %#v, want %#v", m.Body, want)
	}
}

func TestMarshalRejectsWrongValues(t *testing.T) {
	for _, c := range []struct {
		sig  string
		args []any
	}{
		{"s", []any{1}},
		{"s", []any{"a\x00b"}},
		{"u", []any{int32(1)}},
		{"x", []any{uint64(1)}},
		{"d", []any{float32(1)}},
		{"ss", []any{"a"}},
		{"(us)", []any{[]any{uint32(1)}}},
		{"v", []any{Variant{"ss", []any{}}}},
		{"a{", []any{nil}},
	} {
		m := &Message{Type: MsgCall, Path: "/", Member: "M", Sig: c.sig, Body: c.args}
		if _, err := m.Marshal(1); err == nil {
			t.Errorf("Marshal of %v as %q succeeded", c.args, c.sig)
		}
	}
}

func TestReadMessageSurvivesDamage(t *testing.T) {
	m := &Message{
		Type:      MsgSignal,
		Path:      "/org/freedesktop/Notifications",
		Interface: "org.freedesktop.Notifications",
		Member:    "ActionInvoked",
		Sig:       "usa{sv}v",
		Body: []any{
			uint32(3), "default",
			[]any{DictEntry{"a", Variant{"u", uint32(1)}}},
			Variant{"as", []any{"x"}},
		},
	}
	b, err := m.Marshal(4)
	if err != nil {
		t.Fatal(err)
	}
	for n := range len(b) {
		if _, err := ReadMessage(bytes.NewReader(b[:n])); err == nil {
			t.Fatalf("message cut to %d of %d bytes was read", n, len(b))
		}
	}
	for i := range b {
		for _, v := range []byte{0, 0xff, 'a', '(', 0x80} {
			c := bytes.Clone(b)
			c[i] = v
			_, _ = ReadMessage(bytes.NewReader(c))
		}
	}
}

func TestDecodeStringRejectsMaxUint32Length(t *testing.T) {
	var buf [8]byte
	binary.LittleEndian.PutUint32(buf[:4], 0xffffffff)
	d := decoder{b: buf[:], order: binary.LittleEndian}
	if _, err := d.value("s", 0); err == nil {
		t.Fatal("decoded string with 0xffffffff length without error")
	}
}

func TestAddressParsing(t *testing.T) {
	if got := ParseAddress("unix:path=/tmp/foo%20bar,guid=123"); got != "/tmp/foo bar" {
		t.Errorf("ParseAddress path = %q", got)
	}
	if got := ParseAddress("unix:abstract=/tmp/dbus-abc"); got != "@/tmp/dbus-abc" {
		t.Errorf("ParseAddress abstract = %q", got)
	}
	if got := SessionBusPathWith(func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return "/run/user/1000"
		}
		return ""
	}, func(p string) bool { return p == "/run/user/1000/bus" }); got != "/run/user/1000/bus" {
		t.Errorf("SessionBusPathWith = %q", got)
	}
}
