package a11y

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const (
	wireVersion uint8 = 1

	wireSnapAlways uint8 = 1 << 0

	wireNodeSelected    uint16 = 1 << 0
	wireNodeDisabled    uint16 = 1 << 1
	wireNodeOffscreen   uint16 = 1 << 2
	wireNodeName        uint16 = 1 << 3
	wireNodeDescription uint16 = 1 << 4
	wireNodeValue       uint16 = 1 << 5
	wireNodeRange       uint16 = 1 << 6
	wireNodeLevel       uint16 = 1 << 7
	wireNodeSelection   uint16 = 1 << 8
	wireNodeActions     uint16 = 1 << 9
	wireNodeRuns        uint16 = 1 << 10
	wireNodeIDRect      uint16 = 1 << 11
	wireNodeIDRole      uint16 = 1 << 12
	wireNodeToken       uint16 = 1 << 13

	maxWireNodes   = 262144
	maxWireRuns    = 65536
	maxWireStops   = 131072
	maxWireNotices = 1024
	maxWireString  = 4 << 20
)

var (
	errWireVersion   = errors.New("a11y: unsupported wire version")
	errWireTruncated = errors.New("a11y: truncated wire payload")
	errWireLimit     = errors.New("a11y: wire payload exceeds bounds")
	errWireInvalid   = errors.New("a11y: invalid wire payload")
)

// EncodeSnapshot serializes a frozen SemTree and its frame announcements into
// a compact binary payload for remote viewer bridging. tokens, when non-nil,
// supplies a stable non-zero uint64 identity token for each identified node
// (or 0 for nodes keyed by rect and role). always marks snapshots published in
// Always accessibility mode so the viewer exposes them even when no screen
// reader is currently polling.
func EncodeSnapshot(t *SemTree, notices []Announcement, tokens []uint64, always bool) []byte {
	n := 0
	focused := -1
	if t != nil {
		n = t.Len()
		focused = t.FocusIndex()
	}
	var w wireWriter
	w.buf = make([]byte, 0, 64+n*48+len(notices)*32)
	w.u8(wireVersion)
	var hdr uint8
	if always {
		hdr |= wireSnapAlways
	}
	w.u8(hdr)
	w.i32(int32(focused))
	w.uvarint(uint64(n))
	for i := range n {
		sn := t.Ref(i)
		var tok uint64
		if i < len(tokens) {
			tok = tokens[i]
		}
		var flags uint16
		if sn.Selected {
			flags |= wireNodeSelected
		}
		if sn.Disabled {
			flags |= wireNodeDisabled
		}
		if sn.Offscreen {
			flags |= wireNodeOffscreen
		}
		if sn.Name != "" {
			flags |= wireNodeName
		}
		if sn.Description != "" {
			flags |= wireNodeDescription
		}
		if sn.Value != "" {
			flags |= wireNodeValue
		}
		if sn.Min != 0 || sn.Max != 0 || sn.Now != 0 {
			flags |= wireNodeRange
		}
		if sn.Level != 0 {
			flags |= wireNodeLevel
		}
		if sn.SelStart != 0 || sn.SelEnd != 0 {
			flags |= wireNodeSelection
		}
		if sn.Actions != 0 {
			flags |= wireNodeActions
		}
		if len(sn.Runs) > 0 {
			flags |= wireNodeRuns
		}
		if sn.ID.Rect != sn.Full {
			flags |= wireNodeIDRect
		}
		if sn.ID.Role != sn.Role {
			flags |= wireNodeIDRole
		}
		if tok != 0 {
			flags |= wireNodeToken
		}

		w.i32(int32(sn.Parent))
		w.u16(flags)
		w.u8((uint8(sn.Checked) & 0x0f) | (uint8(sn.Expanded) << 4))
		w.str(string(sn.Role))
		w.rect(sn.Rect)
		w.rect(sn.Full)
		if flags&wireNodeToken != 0 {
			w.u64(tok)
		}
		if flags&wireNodeIDRect != 0 {
			w.rect(sn.ID.Rect)
		}
		if flags&wireNodeIDRole != 0 {
			w.str(string(sn.ID.Role))
		}
		if flags&wireNodeName != 0 {
			w.str(sn.Name)
		}
		if flags&wireNodeDescription != 0 {
			w.str(sn.Description)
		}
		if flags&wireNodeValue != 0 {
			w.str(sn.Value)
		}
		if flags&wireNodeRange != 0 {
			w.f64(sn.Min)
			w.f64(sn.Max)
			w.f64(sn.Now)
		}
		if flags&wireNodeLevel != 0 {
			w.svarint(int64(sn.Level))
		}
		if flags&wireNodeSelection != 0 {
			w.svarint(int64(sn.SelStart))
			w.svarint(int64(sn.SelEnd))
		}
		if flags&wireNodeActions != 0 {
			w.uvarint(uint64(sn.Actions))
		}
		if flags&wireNodeRuns != 0 {
			w.uvarint(uint64(len(sn.Runs)))
			for _, run := range sn.Runs {
				w.rect(run.Rect)
				w.svarint(int64(run.Start))
				w.svarint(int64(run.End))
				w.uvarint(uint64(len(run.Stops)))
				for _, st := range run.Stops {
					w.svarint(int64(st.Byte))
					w.f64(st.X)
				}
			}
		}
	}
	w.uvarint(uint64(len(notices)))
	for _, notice := range notices {
		w.u8(uint8(notice.Politeness))
		w.str(notice.Text)
	}
	return w.buf
}

// DecodeSnapshot reconstructs a frozen SemTree and its announcements from a
// payload written by EncodeSnapshot. Nodes that carried a non-zero identity
// token receive NodeID.ID = uint64(token); all other nodes have NodeID.ID = nil.
func DecodeSnapshot(data []byte) (tree *SemTree, notices []Announcement, always bool, err error) {
	r := wireReader{b: data}
	ver, err := r.u8()
	if err != nil {
		return nil, nil, false, err
	}
	if ver != wireVersion {
		return nil, nil, false, fmt.Errorf("%w: %d", errWireVersion, ver)
	}
	hdr, err := r.u8()
	if err != nil {
		return nil, nil, false, err
	}
	always = hdr&wireSnapAlways != 0
	focused32, err := r.i32()
	if err != nil {
		return nil, nil, false, err
	}
	countU, err := r.uvarint()
	if err != nil {
		return nil, nil, false, err
	}
	if countU > maxWireNodes {
		return nil, nil, false, errWireLimit
	}
	count := int(countU)
	focused := int(focused32)
	if focused < -1 || focused >= count {
		return nil, nil, false, errWireInvalid
	}

	var nodes []SemNode
	if count > 0 {
		nodes = make([]SemNode, count)
	}
	totalRuns := 0
	totalStops := 0
	for i := range count {
		parent32, err := r.i32()
		if err != nil {
			return nil, nil, false, err
		}
		parent := int(parent32)
		if parent < -1 || parent >= i {
			return nil, nil, false, errWireInvalid
		}
		flags, err := r.u16()
		if err != nil {
			return nil, nil, false, err
		}
		stateByte, err := r.u8()
		if err != nil {
			return nil, nil, false, err
		}
		checked := Tristate(stateByte & 0x0f)
		expanded := Expansion(stateByte >> 4)
		if checked > TriMixed || expanded > ExpandOpen {
			return nil, nil, false, errWireInvalid
		}
		roleStr, err := r.str()
		if err != nil {
			return nil, nil, false, err
		}
		rect, err := r.rect()
		if err != nil {
			return nil, nil, false, err
		}
		full, err := r.rect()
		if err != nil {
			return nil, nil, false, err
		}

		sn := &nodes[i]
		sn.Parent = parent
		sn.Role = Role(roleStr)
		sn.Rect = rect
		sn.Full = full
		sn.Checked = checked
		sn.Expanded = expanded
		sn.Selected = flags&wireNodeSelected != 0
		sn.Disabled = flags&wireNodeDisabled != 0
		sn.Offscreen = flags&wireNodeOffscreen != 0
		sn.ID.Role = sn.Role
		sn.ID.Rect = sn.Full

		if flags&wireNodeToken != 0 {
			tok, err := r.u64()
			if err != nil {
				return nil, nil, false, err
			}
			if tok != 0 {
				sn.ID.ID = tok
			}
		}
		if flags&wireNodeIDRect != 0 {
			idRect, err := r.rect()
			if err != nil {
				return nil, nil, false, err
			}
			sn.ID.Rect = idRect
		}
		if flags&wireNodeIDRole != 0 {
			idRole, err := r.str()
			if err != nil {
				return nil, nil, false, err
			}
			sn.ID.Role = Role(idRole)
		}
		if flags&wireNodeName != 0 {
			sn.Name, err = r.str()
			if err != nil {
				return nil, nil, false, err
			}
		}
		if flags&wireNodeDescription != 0 {
			sn.Description, err = r.str()
			if err != nil {
				return nil, nil, false, err
			}
		}
		if flags&wireNodeValue != 0 {
			sn.Value, err = r.str()
			if err != nil {
				return nil, nil, false, err
			}
		}
		if flags&wireNodeRange != 0 {
			if sn.Min, err = r.f64(); err != nil {
				return nil, nil, false, err
			}
			if sn.Max, err = r.f64(); err != nil {
				return nil, nil, false, err
			}
			if sn.Now, err = r.f64(); err != nil {
				return nil, nil, false, err
			}
		}
		if flags&wireNodeLevel != 0 {
			lv, err := r.svarint()
			if err != nil {
				return nil, nil, false, err
			}
			sn.Level = int(lv)
		}
		if flags&wireNodeSelection != 0 {
			s0, err := r.svarint()
			if err != nil {
				return nil, nil, false, err
			}
			s1, err := r.svarint()
			if err != nil {
				return nil, nil, false, err
			}
			sn.SelStart, sn.SelEnd = int(s0), int(s1)
		}
		if flags&wireNodeActions != 0 {
			act, err := r.uvarint()
			if err != nil {
				return nil, nil, false, err
			}
			sn.Actions = ActionSet(act)
		}
		if flags&wireNodeRuns != 0 {
			rc, err := r.uvarint()
			if err != nil {
				return nil, nil, false, err
			}
			if rc > maxWireRuns || totalRuns+int(rc) > maxWireRuns {
				return nil, nil, false, errWireLimit
			}
			totalRuns += int(rc)
			runs := make([]TextRun, int(rc))
			for j := range runs {
				runRect, err := r.rect()
				if err != nil {
					return nil, nil, false, err
				}
				start, err := r.svarint()
				if err != nil {
					return nil, nil, false, err
				}
				end, err := r.svarint()
				if err != nil {
					return nil, nil, false, err
				}
				sc, err := r.uvarint()
				if err != nil {
					return nil, nil, false, err
				}
				if sc > maxWireStops || totalStops+int(sc) > maxWireStops {
					return nil, nil, false, errWireLimit
				}
				totalStops += int(sc)
				var stops []TextStop
				if sc > 0 {
					stops = make([]TextStop, int(sc))
					for k := range stops {
						bOff, err := r.svarint()
						if err != nil {
							return nil, nil, false, err
						}
						x, err := r.f64()
						if err != nil {
							return nil, nil, false, err
						}
						stops[k] = TextStop{Byte: int(bOff), X: x}
					}
				}
				runs[j] = TextRun{
					Rect:  runRect,
					Start: int(start),
					End:   int(end),
					Stops: stops,
				}
			}
			sn.Runs = runs
		}
	}

	noticeCountU, err := r.uvarint()
	if err != nil {
		return nil, nil, false, err
	}
	if noticeCountU > maxWireNotices {
		return nil, nil, false, errWireLimit
	}
	if noticeCountU > 0 {
		notices = make([]Announcement, int(noticeCountU))
		for i := range notices {
			pol, err := r.u8()
			if err != nil {
				return nil, nil, false, err
			}
			if Politeness(pol) > Assertive {
				return nil, nil, false, errWireInvalid
			}
			text, err := r.str()
			if err != nil {
				return nil, nil, false, err
			}
			notices[i] = Announcement{Text: text, Politeness: Politeness(pol)}
		}
	}
	if len(r.b) != 0 {
		return nil, nil, false, errWireInvalid
	}
	return Build(nodes, focused), notices, always, nil
}

// EncodeAction serializes a target NodeID (from a decoded remote snapshot) and
// Action so the viewer can forward assistive technology commands to the app.
func EncodeAction(id NodeID, act Action) []byte {
	var w wireWriter
	w.buf = make([]byte, 0, 64+len(id.Role)+len(act.Text))
	w.u8(wireVersion)
	tok, ok := id.ID.(uint64)
	if ok && tok != 0 {
		w.u8(1)
		w.u64(tok)
	} else {
		w.u8(0)
	}
	w.str(string(id.Role))
	w.rect(id.Rect)
	w.uvarint(uint64(act.Kind))
	w.str(act.Text)
	w.f64(act.Num)
	w.svarint(int64(act.SelStart))
	w.svarint(int64(act.SelEnd))
	return w.buf
}

// DecodeAction parses a payload produced by EncodeAction. When token != 0, the
// caller resolves token back to the original local NodeID; otherwise fallback
// carries the target Role and Rect directly.
func DecodeAction(data []byte) (token uint64, fallback NodeID, act Action, err error) {
	r := wireReader{b: data}
	ver, err := r.u8()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	if ver != wireVersion {
		return 0, NodeID{}, Action{}, fmt.Errorf("%w: %d", errWireVersion, ver)
	}
	hasTok, err := r.u8()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	if hasTok > 1 {
		return 0, NodeID{}, Action{}, errWireInvalid
	}
	if hasTok == 1 {
		if token, err = r.u64(); err != nil {
			return 0, NodeID{}, Action{}, err
		}
	}
	roleStr, err := r.str()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	rect, err := r.rect()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	kind, err := r.uvarint()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	text, err := r.str()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	num, err := r.f64()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	s0, err := r.svarint()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	s1, err := r.svarint()
	if err != nil {
		return 0, NodeID{}, Action{}, err
	}
	if len(r.b) != 0 {
		return 0, NodeID{}, Action{}, errWireInvalid
	}
	return token, NodeID{Role: Role(roleStr), Rect: rect}, Action{
		Kind:     ActionSet(kind),
		Text:     text,
		Num:      num,
		SelStart: int(s0),
		SelEnd:   int(s1),
	}, nil
}

type wireWriter struct {
	buf []byte
}

func (w *wireWriter) u8(v uint8)   { w.buf = append(w.buf, v) }
func (w *wireWriter) u16(v uint16) { w.buf = binary.LittleEndian.AppendUint16(w.buf, v) }
func (w *wireWriter) i32(v int32)  { w.buf = binary.LittleEndian.AppendUint32(w.buf, uint32(v)) }
func (w *wireWriter) u64(v uint64) { w.buf = binary.LittleEndian.AppendUint64(w.buf, v) }
func (w *wireWriter) f64(v float64) {
	w.buf = binary.LittleEndian.AppendUint64(w.buf, math.Float64bits(v))
}
func (w *wireWriter) uvarint(v uint64) { w.buf = binary.AppendUvarint(w.buf, v) }
func (w *wireWriter) svarint(v int64)  { w.buf = binary.AppendVarint(w.buf, v) }
func (w *wireWriter) str(s string) {
	w.uvarint(uint64(len(s)))
	w.buf = append(w.buf, s...)
}
func (w *wireWriter) rect(r Rect) {
	w.f64(r.Origin.X)
	w.f64(r.Origin.Y)
	w.f64(r.Size.W)
	w.f64(r.Size.H)
}

type wireReader struct {
	b []byte
}

func (r *wireReader) u8() (uint8, error) {
	if len(r.b) < 1 {
		return 0, errWireTruncated
	}
	v := r.b[0]
	r.b = r.b[1:]
	return v, nil
}

func (r *wireReader) u16() (uint16, error) {
	if len(r.b) < 2 {
		return 0, errWireTruncated
	}
	v := binary.LittleEndian.Uint16(r.b[:2])
	r.b = r.b[2:]
	return v, nil
}

func (r *wireReader) i32() (int32, error) {
	if len(r.b) < 4 {
		return 0, errWireTruncated
	}
	v := int32(binary.LittleEndian.Uint32(r.b[:4]))
	r.b = r.b[4:]
	return v, nil
}

func (r *wireReader) u64() (uint64, error) {
	if len(r.b) < 8 {
		return 0, errWireTruncated
	}
	v := binary.LittleEndian.Uint64(r.b[:8])
	r.b = r.b[8:]
	return v, nil
}

func (r *wireReader) f64() (float64, error) {
	bits, err := r.u64()
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(bits), nil
}

func (r *wireReader) uvarint() (uint64, error) {
	v, n := binary.Uvarint(r.b)
	if n == 0 {
		return 0, errWireTruncated
	}
	if n < 0 {
		return 0, errWireInvalid
	}
	r.b = r.b[n:]
	return v, nil
}

func (r *wireReader) svarint() (int64, error) {
	v, n := binary.Varint(r.b)
	if n == 0 {
		return 0, errWireTruncated
	}
	if n < 0 {
		return 0, errWireInvalid
	}
	r.b = r.b[n:]
	return v, nil
}

func (r *wireReader) str() (string, error) {
	n, err := r.uvarint()
	if err != nil {
		return "", err
	}
	if n > maxWireString || n > uint64(len(r.b)) {
		if n > maxWireString {
			return "", errWireLimit
		}
		return "", errWireTruncated
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s, nil
}

func (r *wireReader) rect() (Rect, error) {
	var out Rect
	var err error
	if out.Origin.X, err = r.f64(); err != nil {
		return Rect{}, err
	}
	if out.Origin.Y, err = r.f64(); err != nil {
		return Rect{}, err
	}
	if out.Size.W, err = r.f64(); err != nil {
		return Rect{}, err
	}
	if out.Size.H, err = r.f64(); err != nil {
		return Rect{}, err
	}
	return out, nil
}
