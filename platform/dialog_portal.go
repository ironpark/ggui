package platform

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

// showDialogWithFallback tries the XDG Desktop Portal dialog and falls back to
// CLI helpers only when the portal (or session bus) is unavailable. User
// cancellation and non-availability portal errors are returned directly.
func showDialogWithFallback(
	tryPortal func() ([]string, error),
	fallback func() ([]string, error),
) ([]string, error) {
	paths, err := tryPortal()
	if err == nil {
		return paths, nil
	}
	if portal.IsUnavailable(err) {
		return fallback()
	}
	return nil, err
}

// withPortalParent resolves the XDG Desktop Portal parent_window string using
// portalParent (if provided, e.g. Wayland zxdg_exporter_v2) with fallback to
// portal.ParentWindow(owner) (X11), invokes fn, and guarantees the exporter's
// release callback runs once fn returns.
func withPortalParent(
	owner uintptr,
	portalParent func() (string, func()),
	fn func(parentWindow string) ([]string, error),
) ([]string, error) {
	var parentWindow string
	if portalParent != nil {
		var release func()
		parentWindow, release = portalParent()
		if release != nil {
			defer release()
		}
	}
	if parentWindow == "" {
		parentWindow = portal.ParentWindow(owner)
	}
	return fn(parentWindow)
}

// portalDialog presents a file dialog via org.freedesktop.portal.FileChooser
// over a fresh D-Bus session connection.
func portalDialog(ctx context.Context, k dialogKind, d FileDialog, parentWindow string) ([]string, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	conn, err := dbus.DialSession(nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
	}
	defer conn.Close()
	return portalDialogWithConn(ctx, conn, k, d, parentWindow)
}

// portalDialogWithConn runs org.freedesktop.portal.FileChooser on an existing
// D-Bus connection.
func portalDialogWithConn(ctx context.Context, conn *dbus.Conn, k dialogKind, d FileDialog, parentWindow string) ([]string, error) {
	if conn == nil {
		return nil, portal.ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}

	ver, err := portal.Version(ctx, conn, portal.FileChooserInterface)
	if err != nil {
		return nil, err
	}
	if k == kindFolder && ver < 3 {
		return nil, portal.ErrUnavailable
	}

	method, baseOpts, err := fileChooserRequest(k, d)
	if err != nil {
		return nil, err
	}

	code, results, err := portal.CallRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := make([]dbus.DictEntry, 0, len(baseOpts)+1)
		opts = append(opts, dbus.DictEntry{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}})
		opts = append(opts, baseOpts...)
		return conn.Call(callCtx, portal.Dest, portal.Path, portal.FileChooserInterface, method, "ssa{sv}", parentWindow, d.Title, opts)
	})
	if err != nil {
		return nil, err
	}

	switch code {
	case portal.ResponseSuccess:
		return parsePortalURIs(results)
	case portal.ResponseCancelled:
		return nil, ErrCanceled
	default:
		return nil, fmt.Errorf("platform: file chooser portal ended with response %d", code)
	}
}

func fileChooserRequest(k dialogKind, d FileDialog) (string, []dbus.DictEntry, error) {
	opts := []dbus.DictEntry{
		{Key: "modal", Val: dbus.Variant{Sig: "b", Val: true}},
	}
	var method string
	switch k {
	case kindOpen:
		method = "OpenFile"
	case kindOpenMultiple:
		method = "OpenFile"
		opts = append(opts, dbus.DictEntry{Key: "multiple", Val: dbus.Variant{Sig: "b", Val: true}})
	case kindFolder:
		method = "OpenFile"
		opts = append(opts, dbus.DictEntry{Key: "directory", Val: dbus.Variant{Sig: "b", Val: true}})
	case kindSave:
		method = "SaveFile"
	default:
		return "", nil, fmt.Errorf("platform: unknown dialog kind %d", k)
	}

	var absDir string
	if d.Directory != "" {
		if strings.IndexByte(d.Directory, 0) >= 0 {
			return "", nil, errors.New("platform: dialog directory contains NUL byte")
		}
		var err error
		absDir, err = filepath.Abs(d.Directory)
		if err != nil {
			return "", nil, fmt.Errorf("platform: resolve dialog directory: %w", err)
		}
		opts = append(opts, dbus.DictEntry{
			Key: "current_folder",
			Val: dbus.Variant{Sig: "ay", Val: portal.NulBytes(absDir)},
		})
	}
	if k == kindSave {
		if d.FileName != "" {
			if strings.IndexByte(d.FileName, 0) >= 0 {
				return "", nil, errors.New("platform: dialog file name contains NUL byte")
			}
			opts = append(opts, dbus.DictEntry{
				Key: "current_name",
				Val: dbus.Variant{Sig: "s", Val: d.FileName},
			})
		}
		if absDir != "" && d.FileName != "" {
			fullPath := filepath.Join(absDir, d.FileName)
			if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
				opts = append(opts, dbus.DictEntry{
					Key: "current_file",
					Val: dbus.Variant{Sig: "ay", Val: portal.NulBytes(fullPath)},
				})
			}
		}
	}
	if k != kindFolder && len(d.Filters) > 0 {
		filters := portalFilters(d.Filters)
		opts = append(opts,
			dbus.DictEntry{Key: "filters", Val: dbus.Variant{Sig: "a(sa(us))", Val: filters}},
			dbus.DictEntry{Key: "current_filter", Val: dbus.Variant{Sig: "(sa(us))", Val: filters[0]}},
		)
	}
	return method, opts, nil
}

func portalFilters(filters []FileFilter) []any {
	out := make([]any, 0, len(filters))
	for _, f := range filters {
		name := f.Name
		if name == "" {
			name = "All files"
		}
		out = append(out, []any{name, portalFilterRules(f.Extensions)})
	}
	return out
}

func portalFilterRules(extensions []string) []any {
	if len(extensions) == 0 {
		return []any{[]any{uint32(0), "*"}}
	}
	seen := make(map[string]struct{}, len(extensions)*2)
	rules := make([]any, 0, len(extensions)*2)
	add := func(pat string) {
		if _, ok := seen[pat]; ok {
			return
		}
		seen[pat] = struct{}{}
		rules = append(rules, []any{uint32(0), pat})
	}
	for _, raw := range extensions {
		ext := strings.TrimLeft(raw, ".")
		if ext == "" {
			continue
		}
		lower := strings.ToLower(ext)
		upper := strings.ToUpper(ext)
		add("*." + lower)
		add("*." + upper)
		if ext != lower && ext != upper {
			add("*." + ext)
		}
	}
	if len(rules) == 0 {
		return []any{[]any{uint32(0), "*"}}
	}
	return rules
}

func parsePortalURIs(results map[string]dbus.Variant) ([]string, error) {
	v, ok := results["uris"]
	if !ok {
		return nil, errors.New("platform: file chooser portal returned no paths")
	}
	var rawURIs []string
	switch xs := v.Val.(type) {
	case []any:
		rawURIs = make([]string, 0, len(xs))
		for _, item := range xs {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("platform: file chooser portal returned non-string URI %T", item)
			}
			rawURIs = append(rawURIs, s)
		}
	case []string:
		rawURIs = xs
	default:
		return nil, fmt.Errorf("platform: file chooser portal returned unexpected uris type %T", v.Val)
	}
	if len(rawURIs) == 0 {
		return nil, errors.New("platform: file chooser portal returned no paths")
	}
	paths := make([]string, 0, len(rawURIs))
	for _, raw := range rawURIs {
		p, err := decodeFileURI(raw)
		if err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, nil
}

func decodeFileURI(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("platform: invalid portal URI %q: %w", raw, err)
	}
	if u.Scheme != "file" {
		return "", fmt.Errorf("platform: unsupported portal URI scheme %q", u.Scheme)
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return "", fmt.Errorf("platform: unsupported portal URI host %q", u.Host)
	}
	if u.Path == "" || strings.IndexByte(u.Path, 0) >= 0 {
		return "", fmt.Errorf("platform: invalid portal file path in URI %q", raw)
	}
	return u.Path, nil
}
