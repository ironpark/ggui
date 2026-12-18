package webview

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func formatLegacyPart(s *homun.Source, val uint64) string {
	style := s.Draw(gen.IntRange(0, 4))
	switch style {
	case 0: // decimal
		return strconv.FormatUint(val, 10)
	case 1: // octal
		if val == 0 {
			return s.Draw(gen.OneOf("0", "00", "000"))
		}
		return "0" + strconv.FormatUint(val, 8)
	case 2: // lowercase hex
		if val == 0 {
			return s.Draw(gen.OneOf("0x", "0x0", "0x00"))
		}
		return "0x" + strconv.FormatUint(val, 16)
	case 3: // uppercase hex
		if val == 0 {
			return s.Draw(gen.OneOf("0X", "0X0"))
		}
		return "0X" + strings.ToUpper(strconv.FormatUint(val, 16))
	default: // octal/hex with extra leading zeros
		if s.Draw(gen.Bool()) {
			return "000" + strconv.FormatUint(val, 8)
		}
		return "0x00" + strconv.FormatUint(val, 16)
	}
}

func legacyIPv4Gen(ip [4]byte) homun.Gen[string] {
	return homun.Custom(func(s *homun.Source) string {
		return formatLegacyIPv4(s, ip)
	})
}

func obfuscatedURLGen(host string, isIPv6 bool) homun.Gen[string] {
	return homun.Custom(func(s *homun.Source) string {
		return wrapNetworkURL(s, obfuscateHost(s, host, isIPv6))
	})
}

func formatLegacyIPv4(s *homun.Source, ip [4]byte) string {
	nParts := s.Draw(gen.IntRange(1, 4))
	v := uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
	switch nParts {
	case 1:
		return formatLegacyPart(s, uint64(v))
	case 2:
		return formatLegacyPart(s, uint64(ip[0])) + "." + formatLegacyPart(s, uint64(v&0x00ffffff))
	case 3:
		return formatLegacyPart(s, uint64(ip[0])) + "." + formatLegacyPart(s, uint64(ip[1])) + "." + formatLegacyPart(s, uint64(v&0x0000ffff))
	default:
		return formatLegacyPart(s, uint64(ip[0])) + "." + formatLegacyPart(s, uint64(ip[1])) + "." + formatLegacyPart(s, uint64(ip[2])) + "." + formatLegacyPart(s, uint64(ip[3]))
	}
}

func obfuscateHost(s *homun.Source, host string, isIPv6 bool) string {
	out := host
	if !isIPv6 {
		// Optionally add trailing root dots.
		dots := s.Draw(gen.IntRange(0, 2))
		for range dots {
			out += s.Draw(gen.OneOf(".", "。", "｡", "．"))
		}
	}
	// Optional case flip.
	if s.Draw(gen.Bool()) {
		var b strings.Builder
		for i := 0; i < len(out); i++ {
			c := out[i]
			if c >= 'a' && c <= 'z' && s.Draw(gen.Bool()) {
				c -= 'a' - 'A'
			}
			b.WriteByte(c)
		}
		out = b.String()
	}
	// Optional full-width / zero-width / percent-encoding mutations.
	mode := s.Draw(gen.IntRange(0, 4))
	switch mode {
	case 0: // none
	case 1: // full-width ASCII on some chars (only non-IPv6 brackets)
		if !isIPv6 {
			var b strings.Builder
			for _, r := range out {
				if r >= 0x21 && r <= 0x7E && r != ':' && r != '[' && r != ']' && s.Draw(gen.Bool()) {
					b.WriteRune(r + 0xFEE0)
				} else if r == '.' && s.Draw(gen.Bool()) {
					b.WriteRune(s.Draw(gen.OneOf('。', '｡', '．')))
				} else {
					b.WriteRune(r)
				}
			}
			out = b.String()
		}
	case 2: // zero-width / soft hyphen insertions (at a rune boundary)
		if !isIPv6 {
			zw := s.Draw(gen.OneOf("\u00ad", "\u200b", "\u200c", "\u200d", "\u2060", "\ufeff"))
			runes := []rune(out)
			pos := s.Draw(gen.IntRange(0, len(runes)))
			out = string(runes[:pos]) + zw + string(runes[pos:])
		}
	case 3: // percent-encode selected ASCII chars
		var b strings.Builder
		for i := 0; i < len(out); i++ {
			c := out[i]
			if c < 0x80 && c != '%' && s.Draw(gen.Bool()) {
				if s.Draw(gen.Bool()) {
					fmt.Fprintf(&b, "%%%02x", c)
				} else {
					fmt.Fprintf(&b, "%%%02X", c)
				}
			} else {
				b.WriteByte(c)
			}
		}
		out = b.String()
	case 4: // tabs/newlines inside host (cleanURL drops these; insert at rune boundary)
		ins := s.Draw(gen.OneOf("\t", "\n", "\r"))
		runes := []rune(out)
		pos := s.Draw(gen.IntRange(0, len(runes)))
		out = string(runes[:pos]) + ins + string(runes[pos:])
	}
	return out
}

func wrapNetworkURL(s *homun.Source, host string) string {
	scheme := s.Draw(gen.OneOf("http", "https", "ws", "wss", "ftp", "HTTP", "HTTPS", "Ws", "FTP"))
	slashes := s.Draw(gen.OneOf("://", ":\\\\", ":/", ":", ":///", ":\\/\\", "://\\\\"))
	userinfo := s.Draw(gen.OneOf("", "user@", "user:pass@", "example.com@", "a@b@"))
	port := s.Draw(gen.OneOf("", ":80", ":3000", ":65535", ":", ":notaport"))
	tail := s.Draw(gen.OneOf("", "/", "/api", "\\admin", "\\@example.com", "?next=https://example.com", "#frag"))
	prefix := s.Draw(gen.OneOf("", " ", "\t", "\x00", " \r\n"))
	suffix := s.Draw(gen.OneOf("", " ", "\n", "\x1f", "\t "))
	u := prefix + scheme + slashes + userinfo + host + port + tail + suffix
	// Optionally inject a tab/CR/LF inside the scheme itself.
	if s.Draw(gen.IntRange(0, 3)) == 0 && len(prefix) == 0 && len(scheme) >= 2 {
		ins := s.Draw(gen.OneOf("\t", "\n", "\r"))
		u = scheme[:1] + ins + scheme[1:] + slashes + userinfo + host + port + tail + suffix
	}
	return u
}

func adversarialRawURLGen() homun.Gen[string] {
	token := gen.Weighted(
		gen.Weight(3, gen.OneOf("http", "https", "ws", "wss", "ftp", "file", "about", "data", "blob", "javascript", "mailto", "app", "x+y.z-1")),
		gen.Weight(3, gen.OneOf("://", ":\\\\", ":/", ":", "/", "\\", "?", "#", "@", ".", "..", "。", "．", "｡")),
		gen.Weight(4, gen.OneOf("localhost", "LOCALHOST", "ｌｏｃａｌｈｏｓｔ", "127.0.0.1", "127.1", "0177.0.0.1", "0x7f000001", "2130706433", "0.0.0.0", "0", "0x", "00")),
		gen.Weight(3, gen.OneOf("[::1]", "[::]", "[::ffff:127.0.0.1]", "[::ffff:7f00:1]", "[::ffff:0.0.0.1]", "[2001:db8::1]", "[::1%25lo0]", "[", "]", "%25lo0")),
		gen.Weight(2, gen.OneOf("127.cafe", "0.de", "example.com", "n-nodea.localhost", ".localhost", "8.8.8.8", "128.0.0.1", "4294967296")),
		gen.Weight(2, gen.OneOf("%6c", "%31", "%2e", "%3a", "%40", "%5b", "%5d", "%25", "%00", "%20", "%09", "%zz", "%")),
		gen.Weight(2, gen.OneOf("\t", "\n", "\r", " ", "\x00", "\u00ad", "\u200b", "\ufeff", "：", "［", "］", "１２７", "한글")),
		gen.Weight(1, gen.StringUTF8Edge(0, 8)),
	)
	return gen.SliceOf(token, 0, 8).Map(func(parts []string) string {
		return strings.Join(parts, "")
	})
}

func policyAdversarialProp(t *homun.T) {
	// 1. Guaranteed loopback URLs under browser-like obfuscations.
	loopKind := t.Draw("loop_kind", gen.IntRange(0, 6))
	var loopHost string
	isIPv6 := false
	isSubdomain := false
	switch loopKind {
	case 0: // localhost (including degenerate leading-dot .localhost with no subdomain label)
		loopHost = t.Draw("localhost_form", gen.OneOf("localhost", ".localhost", "..localhost"))
	case 1: // 127.0.0.0/8 in legacy IPv4
		ip := [4]byte{127, t.Draw("b1", gen.Byte()), t.Draw("b2", gen.Byte()), t.Draw("b3", gen.Byte())}
		loopHost = t.Draw("loop_v4_127", legacyIPv4Gen(ip))
	case 2: // 0.0.0.0/8 in legacy IPv4
		ip := [4]byte{0, t.Draw("z1", gen.Byte()), t.Draw("z2", gen.Byte()), t.Draw("z3", gen.Byte())}
		loopHost = t.Draw("loop_v4_0", legacyIPv4Gen(ip))
	case 3: // ::1 or ::
		isIPv6 = true
		loopHost = t.Draw("v6loop", gen.OneOf("[::1]", "[0:0:0:0:0:0:0:1]", "[::]", "[0:0:0:0:0:0:0:0]", "[::1%25lo0]", "[::%25eth0]"))
	case 4: // IPv4-mapped IPv6 for 127.0.0.0/8 or 0.0.0.0/8
		isIPv6 = true
		first := t.Draw("v6first", gen.OneOf(byte(0), byte(127)))
		b1 := t.Draw("v6b1", gen.Byte())
		b2 := t.Draw("v6b2", gen.Byte())
		b3 := t.Draw("v6b3", gen.Byte())
		if t.Draw("v6hexform", gen.Bool()) {
			loopHost = fmt.Sprintf("[::ffff:%02x%02x:%02x%02x]", first, b1, b2, b3)
		} else {
			loopHost = fmt.Sprintf("[::ffff:%d.%d.%d.%d]", first, b1, b2, b3)
		}
		if t.Draw("v6zone", gen.Bool()) {
			loopHost = loopHost[:len(loopHost)-1] + "%25lo0]"
		}
	case 5: // *.localhost subdomain
		isSubdomain = true
		lbl := t.Draw("sub_lbl", gen.StringRegex(`^[a-z][a-z0-9-]{0,8}$`))
		if t.Draw("nested_sub", gen.Bool()) {
			lbl += "." + t.Draw("sub_lbl2", gen.StringRegex(`^[a-z][a-z0-9]{0,4}$`))
		}
		loopHost = lbl + ".localhost"
	case 6: // bare zero legacy spellings
		loopHost = t.Draw("bare_zero", gen.OneOf("0", "0x", "0X", "00", "0.0", "0x0.0"))
	}

	loopURL := t.Draw("loop_url", obfuscatedURLGen(loopHost, isIPv6))

	t.Cover("loop_ipv4", 10, loopKind == 1 || loopKind == 2)
	t.Cover("loop_ipv6", 10, loopKind == 3 || loopKind == 4)
	t.Cover("loop_subdomain", 5, isSubdomain)

	if !IsDirectLoopbackURL(loopURL, false) {
		t.Fatalf("IsDirectLoopbackURL(%q, proxied=false) = false, want true (base host=%q)", loopURL, loopHost)
	}
	if isSubdomain {
		if IsDirectLoopbackURL(loopURL, true) {
			t.Fatalf("IsDirectLoopbackURL(%q, proxied=true) = true, want false for *.localhost subdomain (base host=%q)", loopURL, loopHost)
		}
	} else {
		if !IsDirectLoopbackURL(loopURL, true) {
			t.Fatalf("IsDirectLoopbackURL(%q, proxied=true) = false, want true (base host=%q)", loopURL, loopHost)
		}
	}
	// Whitespace/C0/tab/CR/LF invariance on loopback URL.
	wrapped := " \x00" + loopURL + "\r\n\t "
	if IsDirectLoopbackURL(wrapped, false) != IsDirectLoopbackURL(loopURL, false) ||
		IsDirectLoopbackURL(wrapped, true) != IsDirectLoopbackURL(loopURL, true) {
		t.Fatalf("whitespace invariance failed for %q", loopURL)
	}

	// 2. Guaranteed non-loopback URLs must never false-positive.
	nonLoopKind := t.Draw("nonloop_kind", gen.IntRange(0, 4))
	var safeURL string
	switch nonLoopKind {
	case 0: // Non-loopback IPv4 (first octet not 0 and not 127)
		first := t.Draw("pub_b0", gen.IntRange(1, 255))
		if first == 127 {
			first = 128
		}
		ip := [4]byte{byte(first), t.Draw("pub_b1", gen.Byte()), t.Draw("pub_b2", gen.Byte()), t.Draw("pub_b3", gen.Byte())}
		safeURL = "https://" + t.Draw("pub_v4", legacyIPv4Gen(ip)) + ":8443/ok"
	case 1: // Non-loopback IPv6
		safeURL = t.Draw("pub_v6", gen.OneOf(
			"http://[2001:db8::1]:8080/",
			"http://[::2]/",
			"http://[fe80::1%25eth0]/",
			"http://[::ffff:8.8.8.8]/",
			"http://[::ffff:128.0.0.1]/",
			"http://[fd7a:115c:a1e0::1]:3000/",
		))
	case 2: // Lookalike domains & loopback in userinfo/path/query/fragment
		safeURL = t.Draw("lookalike", gen.OneOf(
			"http://127.cafe/",
			"http://0.de/",
			"http://0x7f.example/",
			"http://localhost.example.com/",
			"http://notlocalhost/",
			"http://127.0.0.1.example.com/",
			"http://4294967296/",
			"http://0x100000000/",
			"http://localhost@example.com/",
			"http://127.0.0.1:80@example.com/",
			"http://example.com/localhost",
			"http://example.com/?next=http://127.0.0.1/",
			"http://example.com/#@localhost",
			"http://한글.example.com/",
		))
	case 3: // Non-network schemes with loopback authority
		safeURL = t.Draw("nonnet", gen.OneOf(
			"about:blank",
			"data:text/html,http://localhost",
			"file://localhost/etc/hosts",
			"file:///etc/hosts",
			"blob:http://localhost:3000/id",
			"javascript:fetch('http://127.0.0.1')",
			"mailto:user@localhost",
			"mako-artifact://localhost/index.html",
		))
	default: // Malformed / scheme-less
		safeURL = t.Draw("malformed", gen.OneOf("", "localhost", "127.0.0.1:3000", "://localhost", "1http://localhost/"))
	}
	if IsDirectLoopbackURL(safeURL, false) || IsDirectLoopbackURL(safeURL, true) {
		t.Fatalf("IsDirectLoopbackURL(%q) false positive", safeURL)
	}

	// 3. ParseLegacyIPv4 exact mathematical oracle.
	ipBytes := [4]byte{t.Draw("lv0", gen.Byte()), t.Draw("lv1", gen.Byte()), t.Draw("lv2", gen.Byte()), t.Draw("lv3", gen.Byte())}
	legacyStr := t.Draw("legacy_str", legacyIPv4Gen(ipBytes))
	gotAddr, ok := ParseLegacyIPv4(legacyStr)
	wantAddr := netip.AddrFrom4(ipBytes)
	if !ok || gotAddr != wantAddr {
		t.Fatalf("ParseLegacyIPv4(%q) = (%v, %v), want (%v, true)", legacyStr, gotAddr, ok, wantAddr)
	}
	wantLoop := ipBytes[0] == 127 || ipBytes[0] == 0
	if got := IsLoopbackHost(legacyStr, false); got != wantLoop {
		t.Fatalf("IsLoopbackHost(%q, false) = %v, want %v (addr=%v)", legacyStr, got, wantLoop, wantAddr)
	}

	badLegacy := t.Draw("bad_legacy", gen.OneOf(
		"", ".", "1.", ".1", "1..2", "1.2.3.4.5", "127.cafe", "0.de",
		"08.0.0.1", "0x7g.0.0.1", "256.0.0.1", "1.256.0.1", "1.2.65536",
		"1.16777216", "4294967296", "0x100000000", "+127.0.0.1", "-1.0.0.1",
		"127.0.0.1.", " 127.0.0.1", "127_0.0.1",
	))
	if got, ok := ParseLegacyIPv4(badLegacy); ok {
		t.Fatalf("ParseLegacyIPv4(%q) = (%v, true), want false", badLegacy, got)
	}

	// 4. Raw adversarial URL/host fuzzing: zero panics + structural invariants.
	raw := t.Draw("raw_adversarial", adversarialRawURLGen())
	direct := IsDirectLoopbackURL(raw, false)
	proxied := IsDirectLoopbackURL(raw, true)
	if proxied && !direct {
		t.Fatalf("monotonicity violated: IsDirectLoopbackURL(%q, true)=true but false=false", raw)
	}
	if IsLoopbackHost(raw, true) && !IsLoopbackHost(raw, false) {
		t.Fatalf("monotonicity violated: IsLoopbackHost(%q, true)=true but false=false", raw)
	}
	if got := IsDirectLoopbackURL(" \x01"+raw+"\n\r\t ", false); got != direct {
		t.Fatalf("cleanURL invariance failed for %q: direct=%v vs wrapped=%v", raw, direct, got)
	}
	if addr, ok := ParseLegacyIPv4(raw); ok {
		if !addr.Is4() {
			t.Fatalf("ParseLegacyIPv4(%q) returned non-IPv4 %v", raw, addr)
		}
	}

	// 5. ParseProxyURL round-trip & injection-safety oracle.
	proxyScheme := t.Draw("proxy_scheme", gen.OneOf("http", "https", "socks5", "socks5h", "HTTP", "SOCKS5H"))
	proxyPort := t.Draw("proxy_port", gen.UintRange[uint16](1, 65535))
	var proxyHostIn, wantProxyHost string
	if t.Draw("proxy_ipv6", gen.Bool()) {
		addr := t.Draw("proxy_v6addr", gen.OneOf("::1", "2001:db8::1", "fe80::1", "::ffff:127.0.0.1", "2001:DB8::A"))
		proxyHostIn = "[" + addr + "]"
		wantProxyHost = netip.MustParseAddr(addr).String()
	} else {
		h := t.Draw("proxy_dns", gen.OneOf("127.0.0.1", "localhost", "Proxy.Example.COM", "a-1.b-2.internal", "10.0.0.2"))
		proxyHostIn = h
		wantProxyHost = strings.ToLower(h)
	}
	slash := ""
	if t.Draw("proxy_slash", gen.Bool()) {
		slash = "/"
	}
	goodProxy := fmt.Sprintf("%s://%s:%d%s", proxyScheme, proxyHostIn, proxyPort, slash)
	gotScheme, gotHost, gotPort, err := ParseProxyURL(goodProxy)
	if err != nil {
		t.Fatalf("ParseProxyURL(%q) unexpected error: %v", goodProxy, err)
	}
	if gotScheme != strings.ToLower(proxyScheme) || gotHost != wantProxyHost || gotPort != proxyPort {
		t.Fatalf("ParseProxyURL(%q) = (%q, %q, %d), want (%q, %q, %d)", goodProxy, gotScheme, gotHost, gotPort, strings.ToLower(proxyScheme), wantProxyHost, proxyPort)
	}
	// Idempotent re-parse.
	reHost := gotHost
	if strings.Contains(reHost, ":") {
		reHost = "[" + reHost + "]"
	}
	reformatted := fmt.Sprintf("%s://%s:%d", gotScheme, reHost, gotPort)
	s2, h2, p2, err2 := ParseProxyURL(reformatted)
	if err2 != nil || s2 != gotScheme || h2 != gotHost || p2 != gotPort {
		t.Fatalf("ParseProxyURL not idempotent on %q -> %q: (%q,%q,%d,%v)", goodProxy, reformatted, s2, h2, p2, err2)
	}
	// Raw adversarial proxy check: if it succeeds, output must be strictly command-line safe,
	// idempotent, and accepted by exactProxyURIMatch for http/https proxies.
	proxyAdv := t.Draw("proxy_adv", gen.OneOfGen(
		adversarialRawURLGen(),
		gen.OneOf(
			"http://127.0.0.1:08080",
			"https://proxy.example.com:0443",
			"http://[::1]:080",
			"http://127.0.0.1:00001",
			"http://127.0.0.1:8080/",
			"http://[::ffff:127.0.0.1]:8080",
		),
	))
	if ps, ph, pp, perr := ParseProxyURL(proxyAdv); perr == nil {
		t.Cover("raw_proxy_valid", 1, true)
		if pp == 0 || ph == "" || strings.ContainsAny(ph, " \t\r\n,=@\\%/?#;\"'") {
			t.Fatalf("ParseProxyURL(%q) returned unsafe host/port (%q, %q, %d)", proxyAdv, ps, ph, pp)
		}
		rh := ph
		if strings.Contains(rh, ":") {
			rh = "[" + rh + "]"
		}
		canon := fmt.Sprintf("%s://%s:%d", ps, rh, pp)
		if ps2, ph2, pp2, pe2 := ParseProxyURL(canon); pe2 != nil || ps2 != ps || ph2 != ph || pp2 != pp {
			t.Fatalf("ParseProxyURL(%q) not idempotent: (%q,%q,%d) vs (%q,%q,%d,%v)", proxyAdv, ps, ph, pp, ps2, ph2, pp2, pe2)
		}
		if ps == "http" || ps == "https" {
			if !exactProxyURIMatch(canon, proxyAdv) {
				t.Fatalf("ParseProxyURL(%q) succeeded with canonical %q, but exactProxyURIMatch(%q, %q) = false", proxyAdv, canon, canon, proxyAdv)
			}
		}
	} else {
		if !errors.Is(perr, ErrInvalidProxyURL) || ps != "" || ph != "" || pp != 0 {
			t.Fatalf("ParseProxyURL(%q) error contract violated: (%q,%q,%d,%v)", proxyAdv, ps, ph, pp, perr)
		}
	}

	// 6. NormalizeCustomSchemes & IsExternalScheme parity.
	h := http.NotFoundHandler()
	validSchemeName := t.Draw("custom_scheme", gen.StringRegex(`^[a-z][a-z0-9+.-]{0,10}$`))
	// Skip reserved schemes for valid custom test.
	isReserved := false
	for _, r := range reservedSchemes {
		if r == validSchemeName {
			isReserved = true
			break
		}
	}
	if !isReserved {
		// Decorate with case, surrounding whitespace, optional trailing colon.
		rawKey := validSchemeName
		if t.Draw("scheme_upper", gen.Bool()) {
			rawKey = strings.ToUpper(rawKey)
		}
		if t.Draw("scheme_colon", gen.Bool()) {
			rawKey += ":"
		}
		if t.Draw("scheme_space", gen.Bool()) {
			rawKey = " " + rawKey + " "
		}
		inMap := map[string]http.Handler{rawKey: h}
		norm, nerr := NormalizeCustomSchemes(inMap)
		if nerr != nil {
			t.Fatalf("NormalizeCustomSchemes(%q) unexpected error: %v", rawKey, nerr)
		}
		if len(norm) != 1 || norm[validSchemeName] == nil {
			t.Fatalf("NormalizeCustomSchemes(%q) = %v, want key %q", rawKey, norm, validSchemeName)
		}
		// Idempotence.
		norm2, nerr2 := NormalizeCustomSchemes(norm)
		if nerr2 != nil || len(norm2) != 1 || norm2[validSchemeName] == nil {
			t.Fatalf("NormalizeCustomSchemes not idempotent: %v, %v", norm2, nerr2)
		}
		// IsExternalScheme must say false for registered scheme (both raw and normalized maps), true for nil map.
		u := validSchemeName + "://host/path"
		if IsExternalScheme(u, inMap) || IsExternalScheme(u, norm) {
			t.Fatalf("IsExternalScheme(%q) = true for registered custom scheme", u)
		}
		if !IsExternalScheme(u, nil) {
			t.Fatalf("IsExternalScheme(%q, nil) = false, want true", u)
		}
		// Duplicate under different case/trimming must fail.
		dupKey := strings.ToUpper(validSchemeName) + ":"
		if dupKey != rawKey {
			if gotDup, derr := NormalizeCustomSchemes(map[string]http.Handler{rawKey: h, dupKey: h}); derr == nil || gotDup != nil || !errors.Is(derr, ErrInvalidCustomScheme) {
				t.Fatalf("expected duplicate error for %q + %q, got %v, %v", rawKey, dupKey, gotDup, derr)
			}
		}
	}
	// Check raw string against NormalizeCustomSchemes: if accepted, must be lowercase RFC 3986 and non-reserved.
	if normRaw, rerr := NormalizeCustomSchemes(map[string]http.Handler{raw: h}); rerr == nil {
		for k := range normRaw {
			if !validScheme(k) || k != strings.ToLower(k) {
				t.Fatalf("NormalizeCustomSchemes(%q) emitted invalid key %q", raw, k)
			}
			if IsExternalScheme(k+"://x", normRaw) {
				t.Fatalf("IsExternalScheme(%q) = true for normalized custom scheme", k)
			}
		}
	} else if normRaw != nil || !errors.Is(rerr, ErrInvalidCustomScheme) {
		t.Fatalf("NormalizeCustomSchemes(%q) error contract violated: %v, %v", raw, normRaw, rerr)
	}
	_ = IsExternalScheme(raw, nil)

	// 7. StoreDirName path-safety, determinism, and collision-resistance.
	idA := t.Draw("store_a", gen.StringUTF8Edge(0, 48))
	idB := t.Draw("store_b", gen.StringUTF8Edge(0, 48))
	dirA := StoreDirName(idA)
	dirB := StoreDirName(idB)
	t.Cover("store_empty", 1, idA == "")
	t.Cover("store_long", 5, len(idA) > storeDirPrefixMax)

	checkStoreDir := func(id, name string) {
		if id == "" {
			if name != "default" {
				t.Fatalf("StoreDirName(\"\") = %q, want default", name)
			}
			return
		}
		if name == "" || name == "default" {
			t.Fatalf("StoreDirName(%q) = %q invalid", id, name)
		}
		if len(name) > storeDirPrefixMax+1+16 {
			t.Fatalf("StoreDirName(%q) len=%d exceeds max", id, len(name))
		}
		for i := 0; i < len(name); i++ {
			c := name[i]
			if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
				t.Fatalf("StoreDirName(%q) = %q contains unsafe byte %q", id, name, c)
			}
		}
		sum := sha256.Sum256([]byte(id))
		wantSuffix := "-" + hex.EncodeToString(sum[:8])
		if !strings.HasSuffix(name, wantSuffix) {
			t.Fatalf("StoreDirName(%q) = %q missing hash suffix %q", id, name, wantSuffix)
		}
	}
	checkStoreDir(idA, dirA)
	checkStoreDir(idB, dirB)
	if idA == idB && dirA != dirB {
		t.Fatalf("StoreDirName not deterministic for %q", idA)
	}
	if idA != idB && dirA == dirB {
		t.Fatalf("StoreDirName collision: %q and %q both -> %q", idA, idB, dirA)
	}
}

func TestPolicyAdversarialHomun(t *testing.T) {
	homun.Check(t, policyAdversarialProp,
		homun.WithPropID("webview_policy_adversarial"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
	)
}

func FuzzPolicyAdversarialHomun(f *testing.F) {
	homun.Fuzz(f, policyAdversarialProp,
		homun.WithPropID("webview_policy_adversarial"),
	)
}

func TestPolicyMinedRegressions(t *testing.T) {
	// Focused regressions for bugs mined by TestPolicyAdversarialHomun:
	// 1. Mined token: v1:3e2cf75e:13:f8f90e8ae4cd8cd7:00010000000000000000000001
	//    Leading-dot ".localhost" bypassed proxied=true loopback check.
	for _, u := range []string{"http://.localhost", "http://.localhost/", "http://..localhost:3000/", "https://.localhost./"} {
		if !IsDirectLoopbackURL(u, true) {
			t.Fatalf("IsDirectLoopbackURL(%q, true) = false, want true", u)
		}
		if !IsDirectLoopbackURL(u, false) {
			t.Fatalf("IsDirectLoopbackURL(%q, false) = false, want true", u)
		}
	}
	if !IsLoopbackHost(".localhost", true) || !IsLoopbackHost("..localhost.", true) {
		t.Fatal("IsLoopbackHost must block leading-dot .localhost even when allowProxySubdomain=true")
	}

	// 2. Mined token: v1:3e2cf75e:35:4b3aee8213f69fca:0300000000000000000000000000000000000000000000000000000000000000000100
	//    Leading-zero proxy port "http://127.0.0.1:08080" accepted by ParseProxyURL
	//    but rejected by exactProxyURIMatch/canonicalAuthority.
	for _, u := range []string{"http://127.0.0.1:08080", "https://proxy.example.com:0443", "http://[::1]:080", "http://127.0.0.1:00001"} {
		if s, h, p, err := ParseProxyURL(u); !errors.Is(err, ErrInvalidProxyURL) || s != "" || h != "" || p != 0 {
			t.Fatalf("ParseProxyURL(%q) = (%q,%q,%d,%v), want ErrInvalidProxyURL", u, s, h, p, err)
		}
	}
}
