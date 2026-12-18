//go:build darwin && !ios

package webview

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/ironpark/ggwd"
)

// This file holds the macOS backend's pure decisions, kept apart from the
// Objective-C calls so that they can be tested without WebKit.

// webViewStoreNamespace is a fixed RFC 4122 namespace UUID used to derive
// deterministic UUIDv5 identifiers for WKWebsiteDataStore(forIdentifier:)
// from Config.StoreID.
var webViewStoreNamespace = [16]byte{
	0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1,
	0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8,
}

// storeUUIDBytes returns a deterministic RFC 4122 UUIDv5 for storeID.
func storeUUIDBytes(storeID string) [16]byte {
	h := sha1.New()
	h.Write(webViewStoreNamespace[:])
	h.Write([]byte("ggui.webview.store:"))
	h.Write([]byte(storeID))
	sum := h.Sum(nil)
	var out [16]byte
	copy(out[:], sum[:16])
	out[6] = (out[6] & 0x0f) | 0x50 // version 5
	out[8] = (out[8] & 0x3f) | 0x80 // RFC 4122 variant
	return out
}

// darwinCaps are the WebKit features a store plan depends on.
type darwinCaps struct {
	// perViewProxy: WKWebsiteDataStore.proxyConfigurations (macOS 14).
	perViewProxy bool
	// tlsProxy: nw_tls_create_options, for an https:// proxy.
	tlsProxy bool
	// dataStoreID: +[WKWebsiteDataStore dataStoreForIdentifier:] (macOS 14).
	dataStoreID bool
}

type storeKind uint8

const (
	// storeDefault is WKWebsiteDataStore.defaultDataStore, shared by the
	// whole process: nothing per view may be set on it.
	storeDefault storeKind = iota
	// storeEphemeral is a fresh nonPersistentDataStore of the view's own.
	storeEphemeral
	// storeIdentified is the persistent store dataStoreForIdentifier: keeps
	// for Config.StoreID, shared by every view open on that StoreID.
	storeIdentified
)

// proxySpec is a validated HTTP CONNECT proxy for Network.framework.
type proxySpec struct {
	tls        bool // https://: TLS to the proxy itself
	host       string
	port       uint16
	user, pass string
}

// storePlan says which WKWebsiteDataStore a Config gets, and which proxy.
type storePlan struct {
	kind storeKind
	id   [16]byte // storeIdentified: the UUID for StoreID
	// proxy is nil for a direct connection.
	proxy *proxySpec
	// proxyKey identifies proxy (empty for none), so that two views on one
	// identified store can be told to agree.
	proxyKey string
}

// resolveStorePlan decides a Config's data store and proxy, failing closed:
// a StoreID never falls back to the shared default store, and nothing that
// is per view (a proxy, a restricted profile) ever lands on it.
func resolveStorePlan(cfg Config, caps darwinCaps) (storePlan, error) {
	var plan storePlan
	if cfg.ProxyURL != "" {
		scheme, host, port, err := ParseProxyURL(cfg.ProxyURL)
		if err != nil {
			return plan, err
		}
		spec := &proxySpec{host: host, port: port, user: cfg.ProxyUser, pass: cfg.ProxyPass}
		switch scheme {
		case "http":
		case "https":
			spec.tls = true
		default:
			return plan, fmt.Errorf("%w: macOS WebKit supports http:// and https:// proxies, not %s://", ErrInvalidProxyURL, scheme)
		}
		if !caps.perViewProxy {
			return plan, errors.New("webview: a per-view proxy requires macOS 14 or newer")
		}
		if spec.tls && !caps.tlsProxy {
			return plan, errors.New("webview: an https:// proxy needs Network.framework TLS options, which this macOS lacks")
		}
		plan.proxy = spec
		sum := sha256.Sum256([]byte(spec.pass))
		plan.proxyKey = fmt.Sprintf("%s|%s|%d|%s|%s", scheme, host, port, spec.user, hex.EncodeToString(sum[:]))
	}
	if cfg.Restricted && !caps.perViewProxy {
		return plan, errors.New("webview: restricted browser profiles require macOS 14 or newer")
	}
	switch {
	case cfg.Ephemeral:
		plan.kind = storeEphemeral
	case cfg.StoreID != "":
		if !caps.dataStoreID {
			return plan, errors.New("webview: a persistent StoreID requires macOS 14 or newer (WKWebsiteDataStore dataStoreForIdentifier:)")
		}
		plan.kind = storeIdentified
		plan.id = storeUUIDBytes(cfg.StoreID)
	default:
		if plan.proxy != nil {
			return plan, errors.New("webview: a proxy needs a store of the view's own: set Ephemeral or StoreID")
		}
		if cfg.Restricted {
			return plan, errors.New("webview: a restricted profile needs a store of the view's own: set Ephemeral or StoreID")
		}
		plan.kind = storeDefault
	}
	return plan, nil
}

// isFileScheme reports whether rawURL uses the file:// scheme.
func isFileScheme(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Scheme, "file")
}

// hostFromURL extracts the hostname (without port or IPv6 brackets) for error reporting.
func hostFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	if h := u.Hostname(); h != "" {
		return h
	}
	h, _, err := net.SplitHostPort(u.Host)
	if err == nil {
		return h
	}
	return u.Host
}

// editActionFor names the standard Edit-menu action a Cmd chord performs in
// a focused text field, or returns "" for any other chord. ggwd's menu bar
// has no Edit menu to send them, so a focused WKWebView sends them itself.
// chars is the event's charactersIgnoringModifiers; a key that types no
// ASCII letter there (a non-Latin layout) falls back to its key position.
func editActionFor(chars string, key ggwd.Key, hasKey bool, flags uintptr) string {
	const mask = nsEventModifierFlagShift | nsEventModifierFlagControl | nsEventModifierFlagOption | nsEventModifierFlagCommand
	mods := flags & mask
	var letter byte
	if len(chars) == 1 && (chars[0]|0x20) >= 'a' && (chars[0]|0x20) <= 'z' {
		letter = chars[0] | 0x20
	} else if hasKey {
		switch key {
		case ggwd.KeyA:
			letter = 'a'
		case ggwd.KeyC:
			letter = 'c'
		case ggwd.KeyV:
			letter = 'v'
		case ggwd.KeyX:
			letter = 'x'
		case ggwd.KeyZ:
			letter = 'z'
		}
	}
	switch mods {
	case nsEventModifierFlagCommand:
		switch letter {
		case 'c':
			return "copy:"
		case 'v':
			return "paste:"
		case 'x':
			return "cut:"
		case 'a':
			return "selectAll:"
		case 'z':
			return "undo:"
		}
	case nsEventModifierFlagCommand | nsEventModifierFlagShift:
		if letter == 'z' {
			return "redo:"
		}
	case nsEventModifierFlagCommand | nsEventModifierFlagOption | nsEventModifierFlagShift:
		if letter == 'v' {
			return "pasteAsPlainText:"
		}
	}
	return ""
}

type contentRule struct {
	Trigger contentRuleTrigger `json:"trigger"`
	Action  contentRuleAction  `json:"action"`
}

type contentRuleTrigger struct {
	URLFilter string `json:"url-filter"`
}

type contentRuleAction struct {
	Type string `json:"type"`
}

// loopbackRuleListID names the compiled WKContentRuleList for one policy.
// Bump the version whenever loopbackBlockRuleListJSON changes, so a list
// compiled by an older build is never reused.
func loopbackRuleListID(proxied bool) string {
	if proxied {
		return "ggui.block-direct-loopback.v2.proxied"
	}
	return "ggui.block-direct-loopback.v2.direct"
}

// loopbackBlockRuleListJSON returns a WKContentRuleList that blocks the
// subresources, fetches, frames, EventSources, beacons and WebSockets the
// navigation policy (IsDirectLoopbackURL) would refuse: localhost, 127.0.0.0/8,
// 0.0.0.0/8, ::1, :: and their IPv4-mapped forms, and *.localhost unless
// proxied, when those name the proxy's synthetic authorities.
//
// WebKit matches url-filter against the URL as its parser serialized it: the
// host lowercased, an IPv4 address in any legacy form (127.1, 0x7f000001,
// 2130706433) written as four decimal parts, and an IPv6 address compressed,
// with an IPv4-mapped one in hex (::ffff:7f00:1). So the rules need name only
// those canonical forms, and do not catch hosts that merely start with digits
// (127.cafe, 0.de). WebKit's regular expressions have no '|' and no '{m,n}'.
func loopbackBlockRuleListJSON(proxied bool) string {
	schemes := []string{`https?://`, `wss?://`}
	const (
		octet = `[0-9][0-9]?[0-9]?`
		hex4  = `[0-9a-f][0-9a-f]?[0-9a-f]?[0-9a-f]?`
	)
	hosts := []string{
		`localhost\.*`,
		`127\.` + octet + `\.` + octet + `\.` + octet + `\.*`,
		`0\.` + octet + `\.` + octet + `\.` + octet + `\.*`,
		`\[::1?\]`,
		`\[::ffff:7f[0-9a-f][0-9a-f]:` + hex4 + `\]`,
		`\[::ffff:[0-9a-f][0-9a-f]?:` + hex4 + `\]`,
	}
	if !proxied {
		hosts = append(hosts, `[^/:?#@]*\.localhost\.*`)
	}
	terminators := []string{`[:/?#]`, `$`}

	rules := make([]contentRule, 0, len(schemes)*len(hosts)*len(terminators))
	for _, sc := range schemes {
		for _, h := range hosts {
			for _, term := range terminators {
				rules = append(rules, contentRule{
					Trigger: contentRuleTrigger{URLFilter: "^" + sc + "([^/@]*@)?" + h + term},
					Action:  contentRuleAction{Type: "block"},
				})
			}
		}
	}
	b, _ := json.Marshal(rules)
	return string(b)
}

// proxyPortString formats a proxy port for nw_endpoint_create_host.
func proxyPortString(p uint16) string { return strconv.Itoa(int(p)) }
