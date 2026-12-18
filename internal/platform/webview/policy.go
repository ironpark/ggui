package webview

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// This file is the one place the backends take their URL and storage policy
// from: what counts as a direct loopback address, which schemes leave the
// web view, how a custom scheme and a proxy URL are validated, and what a
// store's directory is called. It has no build tag, so every backend and
// every CI host compiles and tests the same rules.

// ErrInvalidCustomScheme is wrapped by the errors NormalizeCustomSchemes returns.
var ErrInvalidCustomScheme = errors.New("webview: invalid custom scheme")

// ErrInvalidProxyURL is wrapped by the errors ParseProxyURL returns.
var ErrInvalidProxyURL = errors.New("webview: invalid proxy URL")

// IsLoopbackHost reports whether host, a URL's hostname without its port,
// names this machine: what Config.BlockDirectLoopback and Config.Restricted
// keep web content from reaching directly. Brackets around an IPv6 literal, a
// zone, letter case and trailing root dots are ignored.
//
// It is always true for localhost, 127.0.0.0/8, 0.0.0.0/8, ::1, ::, their
// IPv4-mapped IPv6 forms, and the legacy spellings of those IPv4 addresses a
// browser still resolves (127.1, 0177.0.0.1, 0x7f000001, 2130706433).
//
// A name under .localhost resolves to loopback as well (RFC 6761), so it is
// true for every such name unless allowProxySubdomain is set: the caller
// then routes the view through a proxy (Config.ProxyURL), which is what
// answers a synthetic authority like n-nodea.localhost, and no request for
// one reaches the machine's own loopback interface.
func IsLoopbackHost(host string, allowProxySubdomain bool) bool {
	h := foldHost(host)
	if len(h) >= 2 && h[0] == '[' && h[len(h)-1] == ']' {
		h = h[1 : len(h)-1]
	}
	if i := strings.IndexByte(h, '%'); i >= 0 {
		h = h[:i] // an IPv6 zone
	}
	h = strings.TrimRight(h, ".")
	if h == "" {
		return false
	}
	if h == "localhost" {
		return true
	}
	if strings.HasSuffix(h, ".localhost") {
		if strings.Trim(h, ".") == "localhost" {
			return true
		}
		return !allowProxySubdomain
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		return isLoopbackAddr(addr)
	}
	if addr, ok := ParseLegacyIPv4(h); ok {
		return isLoopbackAddr(addr)
	}
	return false
}

// isLoopbackAddr reports whether addr is a loopback or unspecified address,
// or any other in 0.0.0.0/8, which reaches the local host on some systems.
func isLoopbackAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsUnspecified() {
		return true
	}
	return addr.Is4() && addr.As4()[0] == 0
}

// IsDirectLoopbackURL reports whether rawURL is a network URL (http, https,
// ws, wss or ftp) whose host IsLoopbackHost: one a view with
// BlockDirectLoopback or Restricted set must not load. proxied says the view
// has a proxy configured (Config.ProxyURL != ""), which alone lets names under
// .localhost through; see IsLoopbackHost.
//
// rawURL is read the way a browser reads it rather than the way net/url
// does, so that what the engine would resolve to loopback is caught however
// it is spelled: tabs and newlines are dropped, backslashes count as
// slashes, the slashes after the scheme may be missing or many, userinfo is
// skipped, and the host is percent-decoded and folded from its full-width
// forms. A URL with no host, or of another scheme (about:, data:, file:, a
// custom scheme), is not a direct loopback URL.
func IsDirectLoopbackURL(rawURL string, proxied bool) bool {
	scheme, rest, ok := splitScheme(cleanURL(rawURL))
	if !ok {
		return false
	}
	switch scheme {
	case "http", "https", "ws", "wss", "ftp":
	default:
		return false
	}
	host := specialAuthorityHost(rest)
	if host == "" {
		return false
	}
	return IsLoopbackHost(host, proxied)
}

// cleanURL drops what a browser's URL parser drops before it parses: leading
// and trailing C0 controls and spaces, and every tab and newline.
func cleanURL(raw string) string {
	raw = strings.TrimFunc(raw, func(r rune) bool { return r <= 0x20 })
	if !strings.ContainsAny(raw, "\t\n\r") {
		return raw
	}
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, raw)
}

// splitScheme splits a cleaned URL at the colon after its scheme, which it
// returns in lower case; ok is false for a URL with no valid scheme.
func splitScheme(u string) (scheme, rest string, ok bool) {
	i := strings.IndexByte(u, ':')
	if i <= 0 || !validScheme(strings.ToLower(u[:i])) {
		return "", "", false
	}
	return strings.ToLower(u[:i]), u[i+1:], true
}

// validScheme reports whether s, in lower case, is an RFC 3986 scheme.
func validScheme(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '+' && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

// specialAuthorityHost returns the host of what follows the scheme of an
// http-like URL, read as a browser reads it: any run of slashes and
// backslashes is skipped, the authority runs to the next slash, backslash,
// question mark or hash, userinfo ends at its last at sign, and the port is
// cut off. The host is percent-decoded but otherwise as written.
func specialAuthorityHost(rest string) string {
	rest = strings.TrimLeft(rest, `/\`)
	if i := strings.IndexAny(rest, `/\?#`); i >= 0 {
		rest = rest[:i]
	}
	if i := strings.LastIndexByte(rest, '@'); i >= 0 {
		rest = rest[i+1:]
	}
	rest = percentDecode(rest)
	if strings.HasPrefix(rest, "[") {
		if i := strings.IndexByte(rest, ']'); i >= 0 {
			return rest[:i+1]
		}
		return rest
	}
	if i := strings.LastIndexByte(rest, ':'); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// percentDecode decodes the %XX sequences of s that are well formed and
// leaves the rest as they are, as a browser does for a host.
func percentDecode(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			hi, okHi := unhex(s[i+1])
			lo, okLo := unhex(s[i+2])
			if okHi && okLo {
				b.WriteByte(hi<<4 | lo)
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// foldHost maps host the way a browser's domain processing would before it
// compares names: full-width ASCII to ASCII, the ideographic full stops to a
// dot, the code points that processing ignores (soft hyphen, zero-width
// space and joiners, word joiner, BOM) to nothing, and letters to lower
// case. It is not all of UTS 46, only the part that turns another spelling
// into localhost or an IPv4 number.
func foldHost(host string) string {
	host = strings.TrimSpace(host)
	ascii := true
	for i := 0; i < len(host); i++ {
		if host[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return strings.ToLower(host)
	}
	return strings.ToLower(strings.Map(func(r rune) rune {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E: // full-width ASCII
			return r - 0xFEE0
		case r == 0x3002 || r == 0xFF61: // ideographic full stops
			return '.'
		case r == 0x00AD || r == 0x200B || r == 0x200C || r == 0x200D || r == 0x2060 || r == 0xFEFF:
			return -1
		}
		return r
	}, host))
}

// ParseLegacyIPv4 parses host as a browser's URL parser parses an IPv4
// address (the BSD inet_aton forms): one to four parts separated by dots,
// each decimal, octal with a leading 0, or hexadecimal with a leading 0x,
// the last filling the bytes the others leave. So 127.1, 0177.0.0.1,
// 0x7f000001 and 2130706433 are all 127.0.0.1. ok is false for anything
// else, a name such as 127.cafe or 0.de among it.
func ParseLegacyIPv4(host string) (netip.Addr, bool) {
	if host == "" {
		return netip.Addr{}, false
	}
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return netip.Addr{}, false
	}
	var vals [4]uint64
	for i, p := range parts {
		v, ok := parseLegacyIPv4Part(p)
		if !ok {
			return netip.Addr{}, false
		}
		vals[i] = v
	}
	n := len(parts)
	// Every part but the last is one byte; the last fills what is left.
	for _, v := range vals[:n-1] {
		if v > 0xff {
			return netip.Addr{}, false
		}
	}
	last := vals[n-1]
	if last >= uint64(1)<<(8*(5-n)) {
		return netip.Addr{}, false
	}
	ip := uint32(last)
	for i, v := range vals[:n-1] {
		ip |= uint32(v) << (8 * (3 - i))
	}
	return netip.AddrFrom4([4]byte{byte(ip >> 24), byte(ip >> 16), byte(ip >> 8), byte(ip)}), true
}

// parseLegacyIPv4Part parses one part of a legacy IPv4 address. A bare 0x is
// zero, as a browser reads it.
func parseLegacyIPv4Part(p string) (uint64, bool) {
	if p == "" {
		return 0, false
	}
	base, digits := 10, p
	switch {
	case len(p) >= 2 && p[0] == '0' && (p[1] == 'x' || p[1] == 'X'):
		base, digits = 16, p[2:]
		if digits == "" {
			return 0, true
		}
	case len(p) > 1 && p[0] == '0':
		base, digits = 8, p[1:]
	}
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		ok := false
		switch base {
		case 8:
			ok = c >= '0' && c <= '7'
		case 10:
			ok = c >= '0' && c <= '9'
		case 16:
			_, ok = unhex(c)
		}
		if !ok {
			return 0, false
		}
	}
	v, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// builtinWebSchemes are the schemes a web engine handles itself: a URL of
// one stays in the view.
var builtinWebSchemes = []string{"http", "https", "ws", "wss", "about", "data", "blob", "javascript", "file"}

// reservedSchemes are the schemes no custom handler may take: the engine's
// own and the ones the OS hands to another application.
var reservedSchemes = []string{"http", "https", "file", "about", "data", "javascript", "blob", "ws", "wss", "ftp", "mailto", "tel"}

// IsExternalScheme reports whether rawURL has a scheme that leaves the web
// view for the OS to handle (mailto:, tel:, vscode:): one that is neither
// the engine's own (http, https, ws, wss, about, data, blob, javascript,
// file) nor a key of customSchemes. Schemes compare without regard to case,
// customSchemes' keys included. A URL with no scheme is not external.
func IsExternalScheme(rawURL string, customSchemes map[string]http.Handler) bool {
	scheme, _, ok := splitScheme(cleanURL(rawURL))
	if !ok {
		return false
	}
	if slices.Contains(builtinWebSchemes, scheme) {
		return false
	}
	if _, ok := customSchemes[scheme]; ok {
		return false
	}
	for k := range customSchemes {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(k), ": "), scheme) {
			return false
		}
	}
	return true
}

// NormalizeCustomSchemes validates Config.CustomSchemes and returns a copy
// keyed the way a backend registers and looks schemes up: each name trimmed
// of spaces and of a trailing colon, in lower case. It returns an error
// wrapping ErrInvalidCustomScheme for a name that is not an RFC 3986 scheme
// (a letter, then letters, digits, +, . or -), for a nil handler, for a
// scheme the engine or the OS owns (http, https, file, about, data,
// javascript, blob, ws, wss, ftp, mailto, tel), and for two names that
// differ only by case or trimming. An empty map normalizes to nil.
func NormalizeCustomSchemes(schemes map[string]http.Handler) (map[string]http.Handler, error) {
	if len(schemes) == 0 {
		return nil, nil
	}
	// In the order of the names, so the error for a bad map is always the same.
	names := make([]string, 0, len(schemes))
	for name := range schemes {
		names = append(names, name)
	}
	slices.Sort(names)
	out := make(map[string]http.Handler, len(schemes))
	for _, name := range names {
		scheme := strings.ToLower(strings.TrimRight(strings.TrimSpace(name), ": "))
		switch {
		case !validScheme(scheme):
			return nil, fmt.Errorf("%w: %q is not a valid scheme name", ErrInvalidCustomScheme, name)
		case slices.Contains(reservedSchemes, scheme):
			return nil, fmt.Errorf("%w: %q is a built-in scheme", ErrInvalidCustomScheme, name)
		case schemes[name] == nil:
			return nil, fmt.Errorf("%w: %q has a nil handler", ErrInvalidCustomScheme, name)
		}
		if _, dup := out[scheme]; dup {
			return nil, fmt.Errorf("%w: %q is registered more than once", ErrInvalidCustomScheme, scheme)
		}
		out[scheme] = schemes[name]
	}
	return out, nil
}

// ParseProxyURL validates Config.ProxyURL and returns its parts: the scheme
// in lower case, one of http, https, socks5 and socks5h; the host in lower
// case, an IPv6 literal without its brackets; and the port, which must be
// written out and not zero.
//
// It accepts scheme://host:port, with at most a lone trailing slash, and
// nothing else: credentials belong in Config.ProxyUser and ProxyPass, so
// userinfo is an error, as are a path, a query and a fragment. So is any
// whitespace or control character, comma, equals sign, at sign, backslash
// or percent sign anywhere, and a host that is neither an IP literal nor
// letters, digits, hyphens and dots: the result is safe to put in a browser
// command line or a proxy configuration string as it is. Errors wrap
// ErrInvalidProxyURL.
func ParseProxyURL(raw string) (scheme, host string, port uint16, err error) {
	fail := func(format string, args ...any) (string, string, uint16, error) {
		return "", "", 0, fmt.Errorf("%w: "+format, append([]any{ErrInvalidProxyURL}, args...)...)
	}
	if raw == "" {
		return fail("empty")
	}
	for _, r := range raw {
		if r <= 0x20 || r == 0x7f || r >= 0x80 {
			return fail("contains whitespace, a control or a non-ASCII character")
		}
	}
	if i := strings.IndexAny(raw, `,=@\%`); i >= 0 {
		if raw[i] == '@' {
			return fail("must not contain credentials; set ProxyUser and ProxyPass")
		}
		return fail("contains %q", raw[i])
	}
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return fail("want scheme://host:port")
	}
	scheme = strings.ToLower(scheme)
	switch scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return fail("unsupported scheme %q", scheme)
	}
	rest = strings.TrimSuffix(rest, "/")
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		return fail("must not have a path, query or fragment")
	}
	var portStr string
	if strings.HasPrefix(rest, "[") {
		end := strings.IndexByte(rest, ']')
		if end < 0 {
			return fail("unterminated IPv6 literal")
		}
		addr, perr := netip.ParseAddr(rest[1:end])
		if perr != nil || !addr.Is6() {
			return fail("invalid IPv6 literal %q", rest[1:end])
		}
		host = addr.String()
		tail := rest[end+1:]
		if !strings.HasPrefix(tail, ":") {
			return fail("must include an explicit port")
		}
		portStr = tail[1:]
	} else {
		i := strings.LastIndexByte(rest, ':')
		if i < 0 {
			return fail("must include an explicit port")
		}
		host, portStr = strings.ToLower(rest[:i]), rest[i+1:]
		if !validProxyHostname(host) {
			return fail("invalid host %q", rest[:i])
		}
	}
	if portStr == "" || len(portStr) > 5 || portStr[0] == '0' {
		return fail("invalid port %q", portStr)
	}
	for i := 0; i < len(portStr); i++ {
		if portStr[i] < '0' || portStr[i] > '9' {
			return fail("invalid port %q", portStr)
		}
	}
	p, perr := strconv.ParseUint(portStr, 10, 16)
	if perr != nil || p == 0 {
		return fail("invalid port %q", portStr)
	}
	return scheme, host, uint16(p), nil
}

// validProxyHostname reports whether host, in lower case, is a DNS name or a
// dotted IPv4 address: labels of letters, digits and inner hyphens.
func validProxyHostname(host string) bool {
	if host == "" || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
				return false
			}
		}
	}
	return true
}

// storeDirPrefixMax bounds the readable part of a StoreDirName.
const storeDirPrefixMax = 32

// StoreDirName returns the name of the directory a persistent store keeps
// its data in, under Config.DataDir: the same for the same StoreID, and one
// path element whatever the ID holds. It is the ID's letters, digits,
// hyphens and underscores, every other byte replaced by an underscore and
// the whole cut to 32 bytes, for a person to read; then a hyphen and the
// first 16 hex digits of the SHA-256 of the ID as given, which is what
// keeps two IDs apart that read the same once cleaned ("a/b" and "a_b"), or
// that differ only by case on a file system that folds it. The empty ID is
// "default", which no other ID can produce.
func StoreDirName(storeID string) string {
	if storeID == "" {
		return "default"
	}
	prefix := []byte(storeID)
	if len(prefix) > storeDirPrefixMax {
		prefix = prefix[:storeDirPrefixMax]
	}
	for i, c := range prefix {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
			prefix[i] = '_'
		}
	}
	sum := sha256.Sum256([]byte(storeID))
	return string(prefix) + "-" + hex.EncodeToString(sum[:8])
}
