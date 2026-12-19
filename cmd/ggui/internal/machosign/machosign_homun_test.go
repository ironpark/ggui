package machosign

import (
	"bytes"
	"crypto/sha256"
	"debug/macho"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/zapp/pkg/plist"
)

// buildSyntheticMachO builds a compact, valid 64-bit little-endian Mach-O
// executable image with __TEXT, __LINKEDIT, optional LC_UUID, and room for
// inserting LC_CODE_SIGNATURE (or an existing stub LC_CODE_SIGNATURE).
func buildSyntheticMachO(cpu, filetype uint32, uuid []byte, textPayload []byte, withCodeSig bool) []byte {
	le := binary.LittleEndian
	const (
		segCmdSize  = 72
		uuidCmdSize = 24
		sigCmdSize  = 16
	)
	ncmds := uint32(2)
	sizeof := uint32(segCmdSize * 2)
	if len(uuid) == 16 {
		ncmds++
		sizeof += uuidCmdSize
	}
	if withCodeSig {
		ncmds++
		sizeof += sigCmdSize
	}
	// Leave plenty of header pad before the first segment's file contents.
	textOff := uint64(0x1000)
	textSize := uint64(max(16, len(textPayload)))
	linkOff := alignUp(textOff+textSize, 16)
	linkContent := []byte("LINKEDIT-DATA-01")
	linkSize := uint64(len(linkContent))
	if withCodeSig {
		sigPlaceholder := make([]byte, 32)
		binary.BigEndian.PutUint32(sigPlaceholder[0:], magicSuperBlob)
		binary.BigEndian.PutUint32(sigPlaceholder[4:], uint32(len(sigPlaceholder)))
		linkContent = append(linkContent, sigPlaceholder...)
		linkSize = uint64(len(linkContent))
	}

	buf := make([]byte, linkOff+linkSize)
	le.PutUint32(buf[0:], magic64)
	le.PutUint32(buf[4:], cpu)
	le.PutUint32(buf[8:], 0) // cpusubtype
	le.PutUint32(buf[12:], filetype)
	le.PutUint32(buf[16:], ncmds)
	le.PutUint32(buf[20:], sizeof)

	off := headerSize
	writeSeg := func(name string, vmaddr, vmsize, fileoff, filesize uint64) {
		c := buf[off : off+segCmdSize]
		le.PutUint32(c[0:], lcSegment64)
		le.PutUint32(c[4:], segCmdSize)
		copy(c[8:24], name)
		le.PutUint64(c[24:], vmaddr)
		le.PutUint64(c[32:], vmsize)
		le.PutUint64(c[40:], fileoff)
		le.PutUint64(c[48:], filesize)
		off += segCmdSize
	}
	writeSeg("__TEXT", 0x100000000, alignUp(textSize, 0x1000), textOff, textSize)
	writeSeg("__LINKEDIT", 0x100004000, alignUp(linkSize, 0x4000), linkOff, linkSize)
	if len(uuid) == 16 {
		c := buf[off : off+uuidCmdSize]
		le.PutUint32(c[0:], lcUUID)
		le.PutUint32(c[4:], uuidCmdSize)
		copy(c[8:24], uuid)
		off += uuidCmdSize
	}
	if withCodeSig {
		c := buf[off : off+sigCmdSize]
		le.PutUint32(c[0:], lcCodeSignature)
		le.PutUint32(c[4:], sigCmdSize)
		le.PutUint32(c[8:], uint32(linkOff+16))
		le.PutUint32(c[12:], 32)
	}
	copy(buf[textOff:], textPayload)
	copy(buf[linkOff:], linkContent)
	return buf
}

func verifySignedMachO(data []byte, id string, infoPlist, resources, xmlEnts []byte) error {
	if isFat(data) {
		f, err := macho.NewFatFile(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("NewFatFile: %w", err)
		}
		if len(f.Arches) == 0 {
			return errors.New("fat file has zero arches")
		}
		for _, a := range f.Arches {
			if a.Align != 14 || a.Offset%(1<<14) != 0 {
				return fmt.Errorf("slice %v align=%d offset=%d", a.Cpu, a.Align, a.Offset)
			}
			if uint64(a.Offset)+uint64(a.Size) > uint64(len(data)) {
				return fmt.Errorf("slice %v out of bounds", a.Cpu)
			}
			if err := verifySignedThin(data[a.Offset:a.Offset+a.Size], id, infoPlist, resources, xmlEnts); err != nil {
				return fmt.Errorf("%v: %w", a.Cpu, err)
			}
		}
		return nil
	}
	return verifySignedThin(data, id, infoPlist, resources, xmlEnts)
}

func verifySignedThin(data []byte, id string, infoPlist, resources, xmlEnts []byte) error {
	f, err := macho.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("NewFile: %w", err)
	}
	le, be := binary.LittleEndian, binary.BigEndian
	var sigOff, sigSize uint32
	for _, l := range f.Loads {
		raw := l.Raw()
		if len(raw) >= 16 && le.Uint32(raw) == lcCodeSignature {
			sigOff, sigSize = le.Uint32(raw[8:]), le.Uint32(raw[12:])
		}
	}
	if sigOff == 0 || sigOff%16 != 0 || sigSize%16 != 0 {
		return fmt.Errorf("bad sig range off=%d size=%d", sigOff, sigSize)
	}
	if uint64(sigOff)+uint64(sigSize) != uint64(len(data)) {
		return fmt.Errorf("sig end %d != len %d", uint64(sigOff)+uint64(sigSize), len(data))
	}
	link := f.Segment("__LINKEDIT")
	if link == nil || link.Offset+link.Filesz != uint64(len(data)) || link.Memsz%(1<<14) != 0 || link.Memsz < link.Filesz {
		return fmt.Errorf("bad __LINKEDIT: %+v", link)
	}
	sig := data[sigOff : sigOff+sigSize]
	if len(sig) < 12 || be.Uint32(sig) != magicSuperBlob {
		return errors.New("missing superblob")
	}
	n := int(be.Uint32(sig[8:]))
	if 12+8*n > len(sig) {
		return errors.New("superblob index truncated")
	}
	blobs := map[uint32][]byte{}
	for i := range n {
		slot := be.Uint32(sig[12+8*i:])
		off := be.Uint32(sig[16+8*i:])
		if uint64(off)+8 > uint64(len(sig)) {
			return fmt.Errorf("blob %d header out of bounds", slot)
		}
		blen := be.Uint32(sig[off+4:])
		if uint64(off)+uint64(blen) > uint64(len(sig)) {
			return fmt.Errorf("blob %d body out of bounds", slot)
		}
		blobs[slot] = sig[off : off+blen]
	}
	cd := blobs[slotCodeDirectory]
	if len(cd) < cdHeaderSize || be.Uint32(cd) != magicCodeDirectory {
		return errors.New("bad code directory")
	}
	hashOff, identOff := be.Uint32(cd[16:]), be.Uint32(cd[20:])
	nSpecial, nCode := int(be.Uint32(cd[24:])), int(be.Uint32(cd[28:]))
	limit := be.Uint32(cd[32:])
	shift := cd[39]
	if limit != sigOff {
		return fmt.Errorf("codeLimit=%d != sigOff=%d", limit, sigOff)
	}
	endIdent := bytes.IndexByte(cd[identOff:], 0)
	if endIdent < 0 || string(cd[identOff:int(identOff)+endIdent]) != id {
		return fmt.Errorf("identifier mismatch")
	}
	page := 1 << shift
	for i := range nCode {
		h := sha256.Sum256(data[i*page : min((i+1)*page, int(limit))])
		got := cd[int(hashOff)+32*i : int(hashOff)+32*(i+1)]
		if !bytes.Equal(got, h[:]) {
			return fmt.Errorf("page %d hash mismatch", i)
		}
	}
	special := map[int][]byte{
		slotInfo:         infoPlist,
		slotRequirements: blobs[slotRequirements],
		slotResources:    resources,
	}
	if xmlEnts != nil {
		special[slotEntitlements] = blobs[slotEntitlements]
		special[slotDER] = blobs[slotDER]
	}
	for slot := 1; slot <= nSpecial; slot++ {
		var want [32]byte
		if v := special[slot]; v != nil {
			want = sha256.Sum256(v)
		}
		got := cd[int(hashOff)-32*slot : int(hashOff)-32*(slot-1)]
		if !bytes.Equal(got, want[:]) {
			return fmt.Errorf("special slot %d hash mismatch", slot)
		}
	}
	return nil
}

func machOSignRoundTripProp(t *homun.T) {
	mode := t.Draw("mode", gen.OneOf("thin_arm64", "thin_amd64", "fat_arm_amd", "fat_amd_arm"))
	withUUID := t.Draw("withUUID", gen.Bool())
	withCodeSig := t.Draw("withCodeSig", gen.Bool())
	withInfo := t.Draw("withInfo", gen.Bool())
	withEnts := t.Draw("withEnts", gen.Bool())
	id := t.Draw("id", gen.StringAlphaNum(1, 20))
	payload := t.Draw("payload", gen.Bytes(0, 96))

	var uuidA, uuidB []byte
	if withUUID {
		uuidA = make([]byte, 16)
		uuidB = make([]byte, 16)
		_, _ = io.ReadFull(t.RandReader(), uuidA)
		_, _ = io.ReadFull(t.RandReader(), uuidB)
	}
	t.CoverOneOf("mode", 5, mode, "thin_arm64", "thin_amd64", "fat_arm_amd", "fat_amd_arm")
	t.CoverBool("with_uuid", 10, 10, withUUID)
	t.CoverBool("with_codesig", 10, 10, withCodeSig)
	t.CoverBool("with_ents", 10, 10, withEnts)

	var img []byte
	switch mode {
	case "thin_arm64":
		img = buildSyntheticMachO(cpuARM64, mhExecute, uuidA, payload, withCodeSig)
	case "thin_amd64":
		img = buildSyntheticMachO(cpuX86_64, mhExecute, uuidA, payload, withCodeSig)
	case "fat_arm_amd":
		arm := buildSyntheticMachO(cpuARM64, mhExecute, uuidA, payload, withCodeSig)
		amd := buildSyntheticMachO(cpuX86_64, mhExecute, uuidB, payload, withCodeSig)
		var err error
		if img, err = Fat(arm, amd); err != nil {
			t.FailureID("machosign:fat_err")
			t.Fatalf("Fat(arm, amd): %v", err)
		}
	case "fat_amd_arm":
		arm := buildSyntheticMachO(cpuARM64, mhExecute, uuidA, payload, withCodeSig)
		amd := buildSyntheticMachO(cpuX86_64, mhExecute, uuidB, payload, withCodeSig)
		var err error
		if img, err = Fat(amd, arm); err != nil {
			t.FailureID("machosign:fat_err")
			t.Fatalf("Fat(amd, arm): %v", err)
		}
	}

	if !IsMachO(img) {
		t.FailureID("machosign:ismacho_false")
		t.Fatalf("IsMachO returned false for %s", mode)
	}
	if withUUID {
		wantUUID := uuidA
		if mode == "thin_amd64" {
			wantUUID = uuidA
		}
		if got := programUUID(img); !bytes.Equal(got, wantUUID) {
			t.FailureID("machosign:uuid_mismatch")
			t.Fatalf("programUUID = %x, want %x", got, wantUUID)
		}
	}

	var opts Options
	opts.Identifier = id
	if withInfo {
		opts.InfoPlist = []byte("<plist><dict/></plist>")
		opts.Resources = []byte("<plist><dict><key>files</key><dict/></dict></plist>")
	}
	var wantXMLEnts []byte
	if withEnts {
		dict := map[string]any{
			"com.apple.security.cs.allow-jit": true,
			"com.apple.security.app-sandbox":  false,
			"com.example.count":               int64(t.Draw("entInt", gen.IntRange(-300, 300))),
		}
		x, err := plist.MarshalXML(dict)
		if err != nil {
			t.Fatal(err)
		}
		opts.Entitlements = x
		wantXMLEnts = x
	}

	signed, err := Sign(img, opts)
	if err != nil {
		t.FailureID("machosign:sign_err")
		t.Fatalf("Sign(%s) failed: %v", mode, err)
	}
	if err := verifySignedMachO(signed, id, opts.InfoPlist, opts.Resources, wantXMLEnts); err != nil {
		t.FailureID("machosign:verify_err")
		t.Fatalf("verifySignedMachO(%s): %v", mode, err)
	}
	hashes, err := cdHashes(signed)
	if err != nil || len(hashes) == 0 {
		t.FailureID("machosign:cdhashes_err")
		t.Fatalf("cdHashes(%s): %v (len=%d)", mode, err, len(hashes))
	}
	if (mode == "fat_arm_amd" || mode == "fat_amd_arm") && (len(hashes) != 2 || hashes[0].cpu != cpuARM64) {
		t.FailureID("machosign:cdhashes_order")
		t.Fatalf("universal cdHashes = %+v, want arm64 first", hashes)
	}

	// Re-signing must be idempotent.
	resigned, err := Sign(signed, opts)
	if err != nil {
		t.FailureID("machosign:resign_err")
		t.Fatalf("re-Sign(%s) failed: %v", mode, err)
	}
	if !bytes.Equal(resigned, signed) {
		t.FailureID("machosign:resign_nondet")
		t.Fatalf("re-Sign(%s) changed signed bytes (len %d -> %d)", mode, len(signed), len(resigned))
	}
}

func TestMachOSignRoundTripHomun(t *testing.T) {
	homun.Check(t, machOSignRoundTripProp, homun.WithPropID("machosign_roundtrip"))
}

func FuzzMachOSignRoundTripHomun(f *testing.F) {
	homun.Fuzz(f, machOSignRoundTripProp, homun.WithPropID("machosign_roundtrip"))
}

// decodeDERTLV decodes one canonical DER TLV element with strict length checks.
func decodeDERTLV(data []byte) (tag byte, body, rest []byte, err error) {
	if len(data) < 2 {
		return 0, nil, nil, errors.New("short DER TLV")
	}
	tag = data[0]
	l := data[1]
	hdr := 2
	var n uint64
	if l&0x80 == 0 {
		n = uint64(l)
	} else {
		nbytes := int(l & 0x7f)
		if nbytes == 0 || nbytes > 4 || len(data) < 2+nbytes {
			return 0, nil, nil, errors.New("bad DER length encoding")
		}
		if data[2] == 0 {
			return 0, nil, nil, errors.New("non-minimal DER length")
		}
		for i := range nbytes {
			n = n<<8 | uint64(data[2+i])
		}
		if n < 0x80 {
			return 0, nil, nil, errors.New("long form used for short DER length")
		}
		hdr = 2 + nbytes
	}
	if uint64(hdr)+n > uint64(len(data)) {
		return 0, nil, nil, errors.New("DER body out of bounds")
	}
	return tag, data[hdr : uint64(hdr)+n], data[uint64(hdr)+n:], nil
}

func decodeDERInt(body []byte) (*big.Int, error) {
	if len(body) == 0 {
		return nil, errors.New("empty DER integer")
	}
	if len(body) >= 2 {
		if body[0] == 0x00 && body[1]&0x80 == 0 {
			return nil, errors.New("non-minimal positive DER integer")
		}
		if body[0] == 0xff && body[1]&0x80 != 0 {
			return nil, errors.New("non-minimal negative DER integer")
		}
	}
	neg := body[0]&0x80 != 0
	if !neg {
		return new(big.Int).SetBytes(body), nil
	}
	inv := make([]byte, len(body))
	for i, b := range body {
		inv[i] = ^b
	}
	m := new(big.Int).SetBytes(inv)
	return new(big.Int).Not(m), nil
}

func decodeDERValue(data []byte) (any, []byte, error) {
	tag, body, rest, err := decodeDERTLV(data)
	if err != nil {
		return nil, nil, err
	}
	switch tag {
	case derBoolean:
		if len(body) != 1 || (body[0] != 0x00 && body[0] != 0xff) {
			return nil, nil, fmt.Errorf("non-canonical DER bool: %x", body)
		}
		return body[0] == 0xff, rest, nil
	case derInteger:
		n, err := decodeDERInt(body)
		if err != nil {
			return nil, nil, err
		}
		if n.IsInt64() {
			return n.Int64(), rest, nil
		}
		if n.IsUint64() {
			return n.Uint64(), rest, nil
		}
		return n.String(), rest, nil
	case derUTF8:
		return string(body), rest, nil
	case derSequence:
		var out []any
		rem := body
		for len(rem) > 0 {
			v, r, err := decodeDERValue(rem)
			if err != nil {
				return nil, nil, err
			}
			out = append(out, v)
			rem = r
		}
		return out, rest, nil
	case derDict:
		out := map[string]any{}
		rem := body
		prev := ""
		first := true
		for len(rem) > 0 {
			ptag, pair, r, err := decodeDERTLV(rem)
			if err != nil || ptag != derSequence {
				return nil, nil, errors.New("dict entry not sequence")
			}
			ktag, kbody, valBytes, err := decodeDERTLV(pair)
			if err != nil || ktag != derUTF8 {
				return nil, nil, errors.New("dict key not UTF-8")
			}
			key := string(kbody)
			if !first && key <= prev {
				return nil, nil, fmt.Errorf("dict keys not sorted: %q after %q", key, prev)
			}
			first, prev = false, key
			v, trail, err := decodeDERValue(valBytes)
			if err != nil || len(trail) != 0 {
				return nil, nil, fmt.Errorf("dict value for %q invalid", key)
			}
			out[key] = v
			rem = r
		}
		return out, rest, nil
	default:
		return nil, nil, fmt.Errorf("unexpected DER tag %#x", tag)
	}
}

func genEntValue(depth int) homun.Gen[any] {
	return homun.Custom(func(s *homun.Source) any {
		maxKind := 5
		if depth >= 2 {
			maxKind = 3
		}
		switch s.Draw(gen.IntRange(0, maxKind)) {
		case 0:
			return s.Draw(gen.Bool())
		case 1:
			return s.Draw(gen.IntRangeEdges(math.MinInt64, math.MaxInt64, -256, -129, -128, -1, 0, 1, 127, 128, 255, 256))
		case 2:
			return s.Draw(gen.StringUTF8(0, 24))
		case 3:
			// Exercise multi-byte DER lengths occasionally.
			n := s.Draw(gen.OneOf(0, 127, 128, 255, 256))
			return strings.Repeat("x", n)
		case 4:
			n := s.Draw(gen.IntRange(0, 3))
			arr := make([]any, n)
			for i := range n {
				arr[i] = s.Draw(genEntValue(depth + 1))
			}
			return arr
		default:
			n := s.Draw(gen.IntRange(0, 3))
			m := make(map[string]any, n)
			for range n {
				k := s.Draw(gen.StringAlphaNum(1, 12))
				m[k] = s.Draw(genEntValue(depth + 1))
			}
			return m
		}
	})
}

func normalizeEmptySlices(v any) any {
	switch x := v.(type) {
	case []any:
		if len(x) == 0 {
			return []any(nil)
		}
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalizeEmptySlices(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = normalizeEmptySlices(e)
		}
		return out
	default:
		return v
	}
}

func derEntitlementsProp(t *homun.T) {
	n := t.Draw("nkeys", gen.IntRange(0, 6))
	d := make(map[string]any, n)
	for range n {
		k := t.Draw("key", gen.StringUTF8(1, 16))
		d[k] = t.Draw("val", genEntValue(0))
	}
	t.CoverBool("empty_dict", 5, 20, len(d) == 0)

	xmlBytes, err := plist.MarshalXML(d)
	if err != nil {
		// zapp plist.MarshalXML may reject certain control chars; discard only those.
		t.Assume(false)
	}
	der, err := DEREntitlements(xmlBytes)
	if err != nil {
		// Check whether plist.ParseDict itself rejected it (e.g. control chars in XML).
		_, perr := plist.ParseDict(xmlBytes)
		t.Assume(perr == nil)
		t.FailureID("machosign:der_encode_err")
		t.Fatalf("DEREntitlements failed on valid plist: %v\n%s", err, xmlBytes)
	}
	tag, body, rest, err := decodeDERTLV(der)
	if err != nil || tag != derEnvelope || len(rest) != 0 {
		t.FailureID("machosign:der_envelope")
		t.Fatalf("bad DER envelope: tag=%#x rest=%d err=%v", tag, len(rest), err)
	}
	vtag, vbody, dictBytes, err := decodeDERTLV(body)
	if err != nil || vtag != derInteger || !bytes.Equal(vbody, []byte{derVersion}) {
		t.FailureID("machosign:der_version")
		t.Fatalf("bad DER version: tag=%#x body=%x err=%v", vtag, vbody, err)
	}
	got, trail, err := decodeDERValue(dictBytes)
	if err != nil || len(trail) != 0 {
		t.FailureID("machosign:der_decode_err")
		t.Fatalf("decodeDERValue failed: err=%v trail=%d", err, len(trail))
	}
	parsedDict, err := plist.ParseDict(xmlBytes)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(normalizeEmptySlices(got), normalizeEmptySlices(parsedDict)) {
		t.FailureID("machosign:der_roundtrip_mismatch")
		t.Fatalf("DER roundtrip mismatch:\n got=%#v\nwant=%#v", got, parsedDict)
	}

	// Also confirm direct uint64 edge encoding works canonically.
	u := t.Draw("u64", gen.OneOf(uint64(0), uint64(127), uint64(128), uint64(math.MaxInt64), uint64(math.MaxInt64)+1, uint64(math.MaxUint64)))
	uv, err := derValue(u)
	if err != nil {
		t.FailureID("machosign:der_u64_err")
		t.Fatalf("derValue(%d): %v", u, err)
	}
	dv, urest, err := decodeDERValue(uv)
	if err != nil || len(urest) != 0 {
		t.FailureID("machosign:der_u64_decode")
		t.Fatalf("decodeDERValue(u64=%d): %v", u, err)
	}
	var gotU uint64
	switch x := dv.(type) {
	case int64:
		gotU = uint64(x)
	case uint64:
		gotU = x
	default:
		t.FailureID("machosign:der_u64_type")
		t.Fatalf("decoded u64=%d as %T", u, dv)
	}
	if gotU != u {
		t.FailureID("machosign:der_u64_mismatch")
		t.Fatalf("decoded u64 = %d, want %d", gotU, u)
	}
}

func TestMachOSignDEREntitlementsHomun(t *testing.T) {
	homun.Check(t, derEntitlementsProp, homun.WithPropID("machosign_der_entitlements"))
}

func FuzzMachOSignDEREntitlementsHomun(f *testing.F) {
	homun.Fuzz(f, derEntitlementsProp, homun.WithPropID("machosign_der_entitlements"))
}

func machOCorruptProp(validThin, validSigned, validFat []byte) func(*homun.T) {
	return func(t *homun.T) {
		mode := t.Draw("mode", gen.OneOf("arbitrary", "truncate_thin", "tamper_signed", "tamper_fat", "crafted_edges"))
		t.CoverOneOf("mode", 5, mode, "arbitrary", "truncate_thin", "tamper_signed", "tamper_fat", "crafted_edges")

		exercise := func(data []byte) {
			_ = IsMachO(data)
			_, _ = Sign(data, Options{Identifier: "fuzz.id"})
			_, _ = cdHashes(data)
			_ = programUUID(data)
			if isFat(data) {
				_, _ = fatSlices(data)
			} else if th, err := parseThin(data); err == nil {
				_, _ = codeDirectoryOf(data, th)
			}
		}

		switch mode {
		case "arbitrary":
			raw := t.Draw("raw", gen.Bytes(0, 160))
			exercise(raw)
			_, _ = DEREntitlements(raw)
			_, _ = xmlEntitlements(raw)
		case "truncate_thin":
			n := t.Draw("n", gen.IntRange(0, len(validThin)))
			exercise(validThin[:n])
		case "tamper_signed":
			mut := t.Draw("tampered", gen.TamperBytes(slices.Clone(validSigned)))
			exercise(mut)
		case "tamper_fat":
			mut := t.Draw("tamperedFat", gen.TamperBytes(slices.Clone(validFat)))
			exercise(mut)
		case "crafted_edges":
			edge := t.Draw("edge", gen.OneOf("sigoff_zero", "link_overflow", "fat_zero_slices", "huge_nsects", "short_cd_blob"))
			t.CoverOneOf("edge", 1, edge, "sigoff_zero", "link_overflow", "fat_zero_slices", "huge_nsects", "short_cd_blob")
			le, be := binary.LittleEndian, binary.BigEndian
			switch edge {
			case "sigoff_zero":
				// __LINKEDIT at fileoff=0 with LC_CODE_SIGNATURE dataoff=0.
				img := buildSyntheticMachO(cpuARM64, mhExecute, nil, nil, true)
				le.PutUint64(img[headerSize+72+40:], 0)
				le.PutUint32(img[headerSize+72*2+8:], 0)
				exercise(img)
			case "link_overflow":
				// __LINKEDIT fileoff + filesize wraps uint64 to len(img).
				img := buildSyntheticMachO(cpuARM64, mhExecute, nil, nil, false)
				le.PutUint64(img[headerSize+72+40:], math.MaxUint64-15)
				le.PutUint64(img[headerSize+72+48:], uint64(len(img))+16)
				exercise(img)
			case "fat_zero_slices":
				img := make([]byte, 8)
				be.PutUint32(img[0:], fatMagic)
				be.PutUint32(img[4:], 0)
				exercise(img)
				if _, err := Sign(img, Options{Identifier: "fuzz.id"}); err == nil {
					t.FailureID("machosign:accepted_empty_fat")
					t.Fatal("Sign accepted 0-slice universal Mach-O")
				}
			case "huge_nsects":
				img := buildSyntheticMachO(cpuARM64, mhExecute, nil, nil, false)
				le.PutUint32(img[headerSize+64:], 0x04000000)
				exercise(img)
			case "short_cd_blob":
				img := slices.Clone(validSigned)
				th, err := parseThin(img)
				if err == nil && th.codeSig != 0 {
					sigOff := le.Uint32(img[th.codeSig+8:])
					sig := img[sigOff:]
					if len(sig) > 20 {
						cdOff := be.Uint32(sig[16:])
						if int(cdOff)+8 <= len(sig) {
							be.PutUint32(sig[cdOff+4:], 4) // shorter than header
						}
					}
				}
				exercise(img)
			}
		}
	}
}

func TestMachOSignCorruptHomun(t *testing.T) {
	thin := buildSyntheticMachO(cpuARM64, mhExecute, nil, []byte("hello"), false)
	signed, err := Sign(thin, Options{Identifier: "test.id"})
	if err != nil {
		t.Fatal(err)
	}
	amd := buildSyntheticMachO(cpuX86_64, mhExecute, nil, []byte("hello"), false)
	fat, err := Fat(thin, amd)
	if err != nil {
		t.Fatal(err)
	}
	homun.Check(t, machOCorruptProp(thin, signed, fat), homun.WithPropID("machosign_corrupt"))
}

func FuzzMachOSignCorruptHomun(f *testing.F) {
	thin := buildSyntheticMachO(cpuARM64, mhExecute, nil, []byte("hello"), false)
	signed, err := Sign(thin, Options{Identifier: "test.id"})
	if err != nil {
		f.Fatal(err)
	}
	amd := buildSyntheticMachO(cpuX86_64, mhExecute, nil, []byte("hello"), false)
	fat, err := Fat(thin, amd)
	if err != nil {
		f.Fatal(err)
	}
	homun.Fuzz(f, machOCorruptProp(thin, signed, fat), homun.WithPropID("machosign_corrupt"))
}

var darwinFixtures struct {
	once sync.Once
	arm  []byte
	amd  []byte
	fat  []byte
	err  error
}

func loadDarwinFixtures() ([]byte, []byte, []byte, error) {
	darwinFixtures.once.Do(func() {
		dir, err := os.MkdirTemp("", "machosign-homun-fixture-")
		if err != nil {
			darwinFixtures.err = err
			return
		}
		defer os.RemoveAll(dir)
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module mini\n\ngo 1.27\n"), 0o644); err != nil {
			darwinFixtures.err = err
			return
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
			darwinFixtures.err = err
			return
		}
		build := func(arch string) ([]byte, error) {
			out := filepath.Join(dir, "mini-"+arch)
			cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOOS=darwin", "GOARCH="+arch, "CGO_ENABLED=0", "GOWORK=off")
			if msg, err := cmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("build %s: %v\n%s", arch, err, msg)
			}
			return os.ReadFile(out)
		}
		darwinFixtures.arm, darwinFixtures.err = build("arm64")
		if darwinFixtures.err != nil {
			return
		}
		darwinFixtures.amd, darwinFixtures.err = build("amd64")
		if darwinFixtures.err != nil {
			return
		}
		darwinFixtures.fat, darwinFixtures.err = Fat(darwinFixtures.arm, darwinFixtures.amd)
	})
	return darwinFixtures.arm, darwinFixtures.amd, darwinFixtures.fat, darwinFixtures.err
}

func TestMachOSignCodesignDiffHomun(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("codesign differential check requires darwin")
	}
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skip("codesign not installed")
	}
	arm, amd, fat, err := loadDarwinFixtures()
	if err != nil {
		t.Fatal(err)
	}

	homun.Check(t, func(t *homun.T) {
		variant := t.Draw("variant", gen.OneOf("arm64", "amd64", "fat"))
		withEnts := t.Draw("withEnts", gen.Bool())
		resign := t.Draw("resign", gen.Bool())
		id := t.Draw("id", gen.StringRegex(`^[a-z]{1,6}(\.[a-z]{1,6}){0,2}$`))

		var bin []byte
		switch variant {
		case "arm64":
			bin = arm
		case "amd64":
			bin = amd
		default:
			bin = fat
		}
		var ents []byte
		if withEnts {
			d := map[string]any{
				"com.apple.security.cs.allow-jit": t.Draw("jit", gen.Bool()),
				"com.apple.security.app-sandbox":  t.Draw("sandbox", gen.Bool()),
				"com.example.val":                 int64(t.Draw("val", gen.IntRange(-200, 200))),
			}
			var err error
			ents, err = plist.MarshalXML(d)
			if err != nil {
				t.Fatal(err)
			}
		}
		signed, err := Sign(bin, Options{Identifier: id, Entitlements: ents})
		if err != nil {
			t.FailureID("machosign:darwin_sign_err")
			t.Fatalf("Sign(%s, id=%q): %v", variant, id, err)
		}
		if resign {
			signed, err = Sign(signed, Options{Identifier: id, Entitlements: ents})
			if err != nil {
				t.FailureID("machosign:darwin_resign_err")
				t.Fatalf("re-Sign(%s, id=%q): %v", variant, id, err)
			}
		}
		p := filepath.Join(t.TempDir(), "bin")
		if err := os.WriteFile(p, signed, 0o755); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("codesign", "--verify", "--strict", "-vv", p).CombinedOutput()
		if err != nil {
			t.FailureID("machosign:codesign_verify_fail")
			t.Fatalf("codesign --verify --strict failed for %s id=%q withEnts=%v resign=%v: %v\n%s",
				variant, id, withEnts, resign, err, out)
		}
		t.CoverOneOf("variant", 5, variant, "arm64", "amd64", "fat")
	}, homun.WithChecks(8), homun.WithPropID("machosign_codesign_diff"))
}

func TestMachOSignRegressions(t *testing.T) {
	thin := buildSyntheticMachO(cpuARM64, mhExecute, nil, []byte("hello"), false)
	signed, err := Sign(thin, Options{Identifier: "test.id"})
	if err != nil {
		t.Fatal(err)
	}
	amd := buildSyntheticMachO(cpuX86_64, mhExecute, nil, []byte("hello"), false)
	fat, err := Fat(thin, amd)
	if err != nil {
		t.Fatal(err)
	}
	prop := machOCorruptProp(thin, signed, fat)
	t.Run("signthin_sigoff_zero", func(t *testing.T) {
		homun.Replay(t, "v1:92ab8176:2:f9415b18489d4159:0400", prop, homun.WithPropID("machosign_corrupt"))
	})
	t.Run("fat_zero_slices", func(t *testing.T) {
		homun.Replay(t, "v1:92ab8176:2:f9415b18489d4159:0402", prop, homun.WithPropID("machosign_corrupt"))
	})
}
