package windows

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// parseVersionStrict parses a VS_VERSIONINFO blob with strict overflow-safe
// bounds, alignment, and NUL-termination checks.
func parseVersionStrict(data []byte) (versionRead, error) {
	le := binary.LittleEndian
	out := versionRead{strings: map[string]string{}}
	var walkBlock func(b []byte, path string) error
	walkBlock = func(b []byte, path string) error {
		if len(b) < 6 {
			return fmt.Errorf("%s: truncated header (%d bytes)", path, len(b))
		}
		length := int(le.Uint16(b[0:]))
		valueLen := int(le.Uint16(b[2:]))
		typ := le.Uint16(b[4:])
		if length < 6 || length > len(b) {
			return fmt.Errorf("%s: bad wLength=%d in %d bytes", path, length, len(b))
		}
		b = b[:length]
		var key []uint16
		i := 6
		for {
			if i+2 > len(b) {
				return fmt.Errorf("%s: unterminated key", path)
			}
			u := le.Uint16(b[i:])
			i += 2
			if u == 0 {
				break
			}
			key = append(key, u)
		}
		name := string(utf16.Decode(key))
		path += "/" + name
		if i = int(align(uint32(i), 4)); i > len(b) {
			return fmt.Errorf("%s: key padding out of bounds", path)
		}
		valueBytes := valueLen
		if typ == textValue {
			valueBytes *= 2
		}
		if valueBytes < 0 || i+valueBytes > len(b) {
			return fmt.Errorf("%s: value (%d bytes) out of bounds in %d bytes at %d", path, valueBytes, len(b), i)
		}
		value := b[i : i+valueBytes]
		switch {
		case path == "/VS_VERSION_INFO":
			if valueLen != 52 || le.Uint32(value) != 0xFEEF04BD {
				return fmt.Errorf("bad VS_FIXEDFILEINFO: len=%d", valueLen)
			}
			out.fileMS, out.fileLS = le.Uint32(value[8:]), le.Uint32(value[12:])
		case strings.HasPrefix(path, "/VS_VERSION_INFO/StringFileInfo/040904B0/"):
			if valueLen < 1 {
				return fmt.Errorf("%s: empty text value", path)
			}
			u := make([]uint16, valueLen-1)
			for j := range u {
				u[j] = le.Uint16(value[2*j:])
			}
			if le.Uint16(value[2*len(u):]) != 0 {
				return fmt.Errorf("%s: missing NUL terminator", path)
			}
			out.strings[name] = string(utf16.Decode(u))
		case path == "/VS_VERSION_INFO/VarFileInfo/Translation":
			if valueLen < 4 {
				return fmt.Errorf("%s: short translation (%d)", path, valueLen)
			}
			out.translation = [2]uint16{le.Uint16(value[0:]), le.Uint16(value[2:])}
		}
		for i = int(align(uint32(i+valueBytes), 4)); i < length; {
			if i+6 > length {
				return fmt.Errorf("%s: trailing bytes at %d of %d", path, i, length)
			}
			childLen := int(le.Uint16(b[i:]))
			if childLen < 6 || i+childLen > length {
				return fmt.Errorf("%s: bad child length %d at %d of %d", path, childLen, i, length)
			}
			if err := walkBlock(b[i:], path); err != nil {
				return err
			}
			i = int(align(uint32(i+childLen), 4))
		}
		return nil
	}
	if err := walkBlock(data, ""); err != nil {
		return versionRead{}, err
	}
	if len(data) < 2 || int(binary.LittleEndian.Uint16(data[0:])) != len(data) {
		return versionRead{}, fmt.Errorf("root wLength=%d != len=%d", binary.LittleEndian.Uint16(data[0:]), len(data))
	}
	return out, nil
}

// walkRsrcStrict walks a .rsrc section strictly without panicking on corrupt input.
func walkRsrcStrict(sect []byte, rva uint32) (map[resKey][]byte, error) {
	le := binary.LittleEndian
	out := map[resKey][]byte{}
	var dir func(at uint32, depth int, path []uint16) error
	dir = func(at uint32, depth int, path []uint16) error {
		if uint64(at)+16 > uint64(len(sect)) {
			return fmt.Errorf("dir at %#x out of bounds", at)
		}
		named, ids := le.Uint16(sect[at+12:]), le.Uint16(sect[at+14:])
		if named != 0 {
			return fmt.Errorf("dir at %#x has %d named entries", at, named)
		}
		if uint64(at)+16+8*uint64(ids) > uint64(len(sect)) {
			return fmt.Errorf("dir entries at %#x out of bounds", at)
		}
		prev := -1
		for i := range uint32(ids) {
			e := at + 16 + 8*i
			id, to := le.Uint32(sect[e:]), le.Uint32(sect[e+4:])
			if id&0x80000000 != 0 || int(id) <= prev {
				return fmt.Errorf("dir at %#x entry %d id=%#x not strictly ascending after %d", at, i, id, prev)
			}
			prev = int(id)
			p := append(slices.Clone(path), uint16(id))
			switch {
			case to&0x80000000 != 0 && depth < 2:
				if err := dir(to&^0x80000000, depth+1, p); err != nil {
					return err
				}
			case to&0x80000000 == 0 && depth == 2:
				if uint64(to)+16 > uint64(len(sect)) {
					return fmt.Errorf("data entry at %#x out of bounds", to)
				}
				addr, size := le.Uint32(sect[to:]), le.Uint32(sect[to+4:])
				if addr < rva {
					return fmt.Errorf("resource %v addr %#x < rva %#x", p, addr, rva)
				}
				off := uint64(addr - rva)
				if off%8 != 0 {
					return fmt.Errorf("resource %v offset %#x not 8-byte aligned", p, off)
				}
				if off+uint64(size) > uint64(len(sect)) {
					return fmt.Errorf("resource %v data out of bounds", p)
				}
				out[resKey{p[0], p[1], p[2]}] = sect[off : off+uint64(size)]
			default:
				return fmt.Errorf("resource tree invalid depth %d at %v", depth, p)
			}
		}
		return nil
	}
	if err := dir(0, 0, nil); err != nil {
		return nil, err
	}
	return out, nil
}

func validateManifestXML(data []byte) (rootName, rootNS, idAttr, verAttr, levelAttr string, err error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	roots := 0
	depth := 0
	for {
		tok, terr := d.Token()
		if errors.Is(terr, io.EOF) {
			break
		}
		if terr != nil {
			return "", "", "", "", "", terr
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots > 1 {
					return "", "", "", "", "", errors.New("multiple root elements")
				}
				rootName, rootNS = el.Name.Local, el.Name.Space
			}
			if depth == 1 && el.Name.Local == "assemblyIdentity" {
				for _, a := range el.Attr {
					switch a.Name.Local {
					case "name":
						idAttr = a.Value
					case "version":
						verAttr = a.Value
					}
				}
			}
			if el.Name.Local == "requestedExecutionLevel" {
				for _, a := range el.Attr {
					if a.Name.Local == "level" {
						levelAttr = a.Value
					}
				}
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if roots != 1 {
		return "", "", "", "", "", fmt.Errorf("expected 1 root element, got %d", roots)
	}
	return rootName, rootNS, idAttr, verAttr, levelAttr, nil
}

var metaAlphabet = []rune{'a', 'Z', '0', ' ', '&', '<', '>', '"', '\'', '©', 'Ü', '한', '글', '日', '😀', 'é', '\u0000', '\x07', '\n', '\r', '\t'}

func genMetaString(minLen, maxLen int) homun.Gen[string] {
	return gen.StringOf(gen.RuneFrom(metaAlphabet), minLen, maxLen)
}

func windowsVersionManifestProp(t *homun.T) {
	major := t.Draw("major", gen.Uint16())
	minor := t.Draw("minor", gen.Uint16())
	patch := t.Draw("patch", gen.Uint16())
	build := t.Draw("build", gen.Uint16())
	ver := [4]uint16{major, minor, patch, build}
	verText := versionString(ver)

	product := t.Draw("product", genMetaString(0, 24))
	desc := t.Draw("desc", genMetaString(0, 24))
	company := t.Draw("company", genMetaString(0, 24))
	copyright := t.Draw("copyright", genMetaString(0, 24))
	internal := t.Draw("internal", genMetaString(0, 24))
	original := t.Draw("original", genMetaString(0, 24))
	id := t.Draw("id", genMetaString(0, 24))
	level := t.Draw("level", gen.OneOf("", ExecutionLevelAsInvoker, ExecutionLevelRequireAdmin, `x" y="z`))
	huge := t.Draw("huge", gen.Chance(1, 25))

	t.CoverOneOf("level", 5, level, "", ExecutionLevelAsInvoker, ExecutionLevelRequireAdmin, `x" y="z`)
	t.CoverBool("has_huge", 1, 20, huge)
	t.CoverBool("has_xml_chars", 10, 5, strings.ContainsAny(id, "&<>\"'"))

	if huge {
		company = strings.Repeat("A", 40000)
	}

	rawVer, verr := versionInfo(Version{
		Version: ver, Text: verText, Product: product, Description: desc,
		Company: company, Copyright: copyright, Internal: internal, Original: original,
	})
	if huge {
		if verr == nil {
			t.FailureID("windows:versioninfo_overflow_accepted")
			t.Fatal("versionInfo accepted >65535-byte block without error")
		}
	} else {
		if verr != nil {
			t.FailureID("windows:versioninfo_err")
			t.Fatalf("versionInfo unexpected error: %v", verr)
		}
		vr, err := parseVersionStrict(rawVer)
		if err != nil {
			t.FailureID("windows:versioninfo_invalid")
			t.Fatalf("parseVersionStrict failed: %v", err)
		}
		wantMS := uint32(ver[0])<<16 | uint32(ver[1])
		wantLS := uint32(ver[2])<<16 | uint32(ver[3])
		if vr.fileMS != wantMS || vr.fileLS != wantLS || vr.translation != [2]uint16{langENUS, 1200} {
			t.FailureID("windows:versioninfo_fixed")
			t.Fatalf("fixed info mismatch: %+v", vr)
		}
		for k, want := range map[string]string{
			"CompanyName":      company,
			"FileDescription":  desc,
			"FileVersion":      verText,
			"InternalName":     internal,
			"LegalCopyright":   copyright,
			"OriginalFilename": original,
			"ProductName":      product,
			"ProductVersion":   verText,
		} {
			got, exists := vr.strings[k]
			if want == "" {
				if exists {
					t.FailureID("windows:versioninfo_empty_present")
					t.Fatalf("empty field %s unexpectedly present: %q", k, got)
				}
				continue
			}
			if got != want {
				t.FailureID("windows:versioninfo_string_mismatch")
				t.Fatalf("field %s = %q, want %q", k, got, want)
			}
		}
	}

	m := manifest(id, ver, level)
	wantLevel := level
	if wantLevel == "" {
		wantLevel = ExecutionLevelAsInvoker
	}
	rootName, rootNS, gotID, gotVer, gotLevel, merr := validateManifestXML(m)
	if merr != nil {
		t.FailureID("windows:manifest_invalid_xml")
		t.Fatalf("generated manifest is not valid XML for id=%q level=%q: %v\n%s", id, level, merr, m)
	}
	// encoding/xml.EscapeText replaces characters illegal in XML 1.0 (e.g. \x00, \x07) with U+FFFD.
	sanitizeXML10 := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == 0x09 || r == 0x0A || r == 0x0D ||
				(r >= 0x20 && r <= 0xD7FF) ||
				(r >= 0xE000 && r <= 0xFFFD) ||
				(r >= 0x10000 && r <= 0x10FFFF) {
				return r
			}
			return '\uFFFD'
		}, s)
	}
	wantID := sanitizeXML10(id)
	wantLevel = sanitizeXML10(wantLevel)
	if rootName != "assembly" || rootNS != "urn:schemas-microsoft-com:asm.v1" || gotID != wantID || gotVer != verText || gotLevel != wantLevel {
		t.FailureID("windows:manifest_field_mismatch")
		t.Fatalf("manifest mismatch: root=<%s xmlns=%q> id=%q(want %q) ver=%q(want %q) level=%q(want %q)",
			rootName, rootNS, gotID, wantID, gotVer, verText, gotLevel, wantLevel)
	}
}

func TestWindowsVersionAndManifestHomun(t *testing.T) {
	homun.Check(t, windowsVersionManifestProp, homun.WithPropID("windows_version_manifest"))
}

func FuzzWindowsVersionAndManifestHomun(f *testing.F) {
	homun.Fuzz(f, windowsVersionManifestProp, homun.WithPropID("windows_version_manifest"))
}

func windowsObjectProp(t *homun.T) {
	arch := t.Draw("arch", gen.OneOf("amd64", "arm64", "386", "mips"))
	name := t.Draw("name", gen.OneOf("", "Hello", "Hello & Goodbye", "Ünïcødé 한글", "CON", "nul.app", "bad.", "a/b", `q"x`, "tab\tx"))
	ver := t.Draw("ver", gen.OneOf("1", "1.2", "1.2.3", "0.0.0.0", "65535.65535.65535.65535", "", "65536.0", "1.2.3.4.5", "1.x", "1."))
	id := t.Draw("id", gen.OneOf("com.example.app", "com.example.a&b<c>", "app"))
	level := t.Draw("level", gen.OneOf("", ExecutionLevelAsInvoker, ExecutionLevelRequireAdmin))
	desc := t.Draw("desc", gen.StringUTF8(0, 16))
	company := t.Draw("company", gen.StringUTF8(0, 16))
	copyright := t.Draw("copyright", gen.StringUTF8(0, 16))

	t.CoverOneOf("arch", 5, arch, "amd64", "arm64", "386", "mips")
	t.CoverOneOf("level", 5, level, "", ExecutionLevelAsInvoker, ExecutionLevelRequireAdmin)

	obj, warnings, err := Object(Resources{
		Arch: arch, Name: name, Executable: "exe", ID: id, Version: ver,
		Description: desc, Company: company, Copyright: copyright, ExecutionLevel: level,
	})

	_, verErr := ParseVersion(ver)
	nameErr := CheckFileName(name)
	archOK := slices.Contains(Arches, arch)
	wantOK := verErr == nil && nameErr == nil && archOK
	if !wantOK {
		if err == nil {
			t.FailureID("windows:object_accepted_invalid")
			t.Fatalf("Object(arch=%q, name=%q, ver=%q) succeeded unexpectedly", arch, name, ver)
		}
		return
	}
	if err != nil {
		t.FailureID("windows:object_err")
		t.Fatalf("Object(arch=%q, name=%q, ver=%q) failed: %v", arch, name, ver, err)
	}
	if len(warnings) != 0 {
		t.FailureID("windows:unexpected_warning")
		t.Fatalf("unexpected warnings without icon: %v", warnings)
	}
	f, err := pe.NewFile(bytes.NewReader(obj))
	if err != nil {
		t.FailureID("windows:pe_parse_err")
		t.Fatalf("pe.NewFile: %v", err)
	}
	if f.Machine != machine[arch].machine || len(f.Sections) != 1 || f.Sections[0].Name != ".rsrc" {
		t.FailureID("windows:pe_header_mismatch")
		t.Fatalf("unexpected COFF header/sections")
	}
	sect, err := f.Sections[0].Data()
	if err != nil {
		t.FailureID("windows:section_data_err")
		t.Fatalf("section.Data: %v", err)
	}
	res, err := walkRsrcStrict(sect, 0)
	if err != nil {
		t.FailureID("windows:rsrc_invalid")
		t.Fatalf("walkRsrcStrict: %v", err)
	}
	if len(res) != 2 || len(f.Sections[0].Relocs) != 2 {
		t.FailureID("windows:rsrc_count")
		t.Fatalf("got %d resources and %d relocs, want 2", len(res), len(f.Sections[0].Relocs))
	}
	if _, err := parseVersionStrict(res[resKey{rtVersion, 1, langENUS}]); err != nil {
		t.FailureID("windows:object_version_invalid")
		t.Fatalf("embedded versionInfo invalid: %v", err)
	}
	if _, _, _, _, _, err := validateManifestXML(res[resKey{rtManifest, 1, langENUS}]); err != nil {
		t.FailureID("windows:object_manifest_invalid")
		t.Fatalf("embedded manifest invalid: %v", err)
	}
}

func TestWindowsObjectAndRsrcHomun(t *testing.T) {
	homun.Check(t, windowsObjectProp, homun.WithPropID("windows_object_rsrc"))
}

func FuzzWindowsObjectAndRsrcHomun(f *testing.F) {
	homun.Fuzz(f, windowsObjectProp, homun.WithPropID("windows_object_rsrc"))
}

func windowsCorruptProp(validObj []byte) func(*homun.T) {
	return func(t *homun.T) {
		mode := t.Draw("mode", gen.OneOf("pe_arbitrary", "pe_truncate", "pe_tamper", "manifest_input", "rsrc_walk"))
		t.CoverOneOf("mode", 5, mode, "pe_arbitrary", "pe_truncate", "pe_tamper", "manifest_input", "rsrc_walk")
		dir := t.TempDir()
		switch mode {
		case "pe_arbitrary":
			raw := t.Draw("raw", gen.Bytes(0, 160))
			p := filepath.Join(dir, "bad.syso")
			if err := os.WriteFile(p, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			_ = HasResources(p)
		case "pe_truncate":
			n := t.Draw("n", gen.IntRange(0, len(validObj)))
			p := filepath.Join(dir, "trunc.syso")
			if err := os.WriteFile(p, validObj[:n], 0o644); err != nil {
				t.Fatal(err)
			}
			got := HasResources(p)
			if n == len(validObj) && !got {
				t.FailureID("windows:valid_syso_no_rsrc")
				t.Fatal("valid .syso reported HasResources=false")
			}
		case "pe_tamper":
			mut := t.Draw("tampered", gen.TamperBytes(slices.Clone(validObj)))
			p := filepath.Join(dir, "mut.syso")
			if err := os.WriteFile(p, mut, 0o644); err != nil {
				t.Fatal(err)
			}
			_ = HasResources(p)
		case "manifest_input":
			raw := t.Draw("xml", gen.OneOf(
				[]byte(`<assembly xmlns="urn:schemas-microsoft-com:asm.v1"/>`),
				[]byte(`<assembly xmlns="urn:schemas-microsoft-com:asm.v1"></assembly><extra/>`),
				[]byte(`<assembly xmlns="urn:schemas-microsoft-com:asm.v2"/>`),
				[]byte(`<assembly xmlns="urn:schemas-microsoft-com:asm.v1">`),
				[]byte(``),
				t.Draw("xmlBytes", gen.Bytes(0, 96)),
			))
			p := filepath.Join(dir, "test.manifest")
			if err := os.WriteFile(p, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			if got, err := ReadManifest(p); err == nil {
				if _, _, _, _, _, verr := validateManifestXML(got); verr != nil {
					t.FailureID("windows:readmanifest_accepted_invalid")
					t.Fatalf("ReadManifest accepted invalid manifest %q: %v", raw, verr)
				}
			}
		case "rsrc_walk":
			raw := t.Draw("sect", gen.Bytes(0, 128))
			_, _ = walkRsrcStrict(raw, t.Draw("rva", gen.Uint32()))
			_, _ = parseVersionStrict(raw)
		}
	}
}

func TestWindowsPEAndManifestCorruptHomun(t *testing.T) {
	validObj, _, err := Object(Resources{
		Arch: "amd64", Name: "Sample", Executable: "sample", ID: "com.example.sample", Version: "1.0.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	homun.Check(t, windowsCorruptProp(validObj), homun.WithPropID("windows_pe_manifest_corrupt"))
}

func FuzzWindowsPEAndManifestCorruptHomun(f *testing.F) {
	validObj, _, err := Object(Resources{
		Arch: "amd64", Name: "Sample", Executable: "sample", ID: "com.example.sample", Version: "1.0.0",
	})
	if err != nil {
		f.Fatal(err)
	}
	homun.Fuzz(f, windowsCorruptProp(validObj), homun.WithPropID("windows_pe_manifest_corrupt"))
}

func TestWindowsRegressions(t *testing.T) {
	t.Run("manifest_level_xml_escape", func(t *testing.T) {
		homun.Replay(t, "v1:0ec4e59b:13:c932dcafcf804cdf:00000000000000000000000300", windowsVersionManifestProp, homun.WithPropID("windows_version_manifest"))
	})
	t.Run("versioninfo_uint16_overflow", func(t *testing.T) {
		homun.Replay(t, "v1:0ec4e59b:13:c932dcafcf804cdf:00000000000000000000000001", windowsVersionManifestProp, homun.WithPropID("windows_version_manifest"))
	})
	t.Run("readmanifest_multiple_roots", func(t *testing.T) {
		validObj, _, err := Object(Resources{
			Arch: "amd64", Name: "Sample", Executable: "sample", ID: "com.example.sample", Version: "1.0.0",
		})
		if err != nil {
			t.Fatal(err)
		}
		homun.Replay(t, "v1:d08479be:3:7185a36c1c47758f:030001", windowsCorruptProp(validObj), homun.WithPropID("windows_pe_manifest_corrupt"))
	})
}
