// Package portal provides shared XDG Desktop Portal helpers built on
// internal/platform/dbus: race-free Request/Response handling, interface
// version probing, sandbox detection, X11 parent_window formatting, and
// best-effort host app ID registration.
package portal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

const (
	Dest = "org.freedesktop.portal.Desktop"
	Path = "/org/freedesktop/portal/desktop"

	RequestInterface      = "org.freedesktop.portal.Request"
	FileChooserInterface  = "org.freedesktop.portal.FileChooser"
	OpenURIInterface      = "org.freedesktop.portal.OpenURI"
	TrashInterface        = "org.freedesktop.portal.Trash"
	NotificationInterface = "org.freedesktop.portal.Notification"
	BackgroundInterface   = "org.freedesktop.portal.Background"
	FileTransferInterface = "org.freedesktop.portal.FileTransfer"
	RegistryInterface     = "org.freedesktop.host.portal.Registry"

	DocumentsDest = "org.freedesktop.portal.Documents"
	DocumentsPath = "/org/freedesktop/portal/documents"

	FileManagerDest      = "org.freedesktop.FileManager1"
	FileManagerPath      = "/org/freedesktop/FileManager1"
	FileManagerInterface = "org.freedesktop.FileManager1"

	DBusDest            = "org.freedesktop.DBus"
	DBusPath            = "/org/freedesktop/DBus"
	DBusInterface       = "org.freedesktop.DBus"
	PropertiesInterface = "org.freedesktop.DBus.Properties"

	// DefaultCallTimeout bounds D-Bus method calls (not interactive user wait)
	// so systems with a portal service but no configured backend fail fast
	// instead of blocking for the 25-second D-Bus activation default.
	DefaultCallTimeout = 5 * time.Second
	closeCallTimeout   = 2 * time.Second
	maxBufferedEvents  = 128
)

const (
	ResponseSuccess   uint32 = 0
	ResponseCancelled uint32 = 1
	ResponseEnded     uint32 = 2
)

const (
	responseMatchRule = "type='signal',sender='org.freedesktop.portal.Desktop',interface='org.freedesktop.portal.Request',member='Response'"
	// NameOwnerChangedMatchRule subscribes to ownership changes for
	// org.freedesktop.portal.Desktop so callers can detect portal restarts or
	// exits without waiting indefinitely.
	NameOwnerChangedMatchRule = "type='signal',sender='org.freedesktop.DBus',path='/org/freedesktop/DBus',interface='org.freedesktop.DBus',member='NameOwnerChanged',arg0='org.freedesktop.portal.Desktop'"
)

// ErrUnavailable indicates that the XDG Desktop Portal service, interface, or
// requested method/version is not available in the current session.
var ErrUnavailable = errors.New("portal: unavailable")

// IsDenied reports whether err represents an explicit policy, permission, or
// authorization refusal from the portal or D-Bus daemon (which callers must
// not bypass by falling back to alternative handlers).
func IsDenied(err error) bool {
	if err == nil {
		return false
	}
	var re *dbus.RemoteError
	if errors.As(err, &re) {
		switch re.Name {
		case "org.freedesktop.portal.Error.NotAllowed",
			"org.freedesktop.portal.Error.Cancelled",
			"org.freedesktop.DBus.Error.AccessDenied",
			"org.freedesktop.DBus.Error.InteractiveAuthorizationRequired":
			return true
		}
	}
	return false
}

// IsUnavailable reports whether err represents a missing portal daemon,
// interface, method, property, activation failure, or timed-out backend.
func IsUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUnavailable) {
		return true
	}
	var re *dbus.RemoteError
	if errors.As(err, &re) {
		if strings.HasPrefix(re.Name, "org.freedesktop.DBus.Error.Spawn.") {
			return true
		}
		switch re.Name {
		case "org.freedesktop.DBus.Error.ServiceUnknown",
			"org.freedesktop.DBus.Error.NameHasNoOwner",
			"org.freedesktop.DBus.Error.UnknownInterface",
			"org.freedesktop.DBus.Error.UnknownMethod",
			"org.freedesktop.DBus.Error.UnknownObject",
			"org.freedesktop.DBus.Error.UnknownProperty",
			"org.freedesktop.DBus.Error.NotSupported",
			"org.freedesktop.DBus.Error.TimedOut",
			"org.freedesktop.DBus.Error.NoReply",
			"org.freedesktop.DBus.Error.AccessDenied":
			return true
		}
	}
	return false
}

// NewToken returns a random D-Bus-object-path-safe handle_token.
func NewToken() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("ggui_%d", time.Now().UnixNano())
	}
	return "ggui_" + hex.EncodeToString(b[:])
}

// RequestPath returns the deterministic XDG Desktop Portal request object path
// for uniqueName (e.g. ":1.42") and handle_token.
func RequestPath(uniqueName, token string) string {
	sender := strings.TrimPrefix(uniqueName, ":")
	sender = strings.ReplaceAll(sender, ".", "_")
	return "/org/freedesktop/portal/desktop/request/" + sender + "/" + token
}

// NulBytes encodes s as a NUL-terminated byte slice for D-Bus 'ay' path options.
func NulBytes(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

// Version queries the uint32 "version" property of portal interface iface.
// Unregistered interfaces (GDBus returns InvalidArgs "No such interface") and
// internal call timeouts (when ctx itself is not done) are wrapped with
// ErrUnavailable so callers can safely fall back.
func Version(ctx context.Context, conn *dbus.Conn, iface string) (uint32, error) {
	if conn == nil {
		return 0, ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
	defer cancel()
	rep, err := conn.Call(callCtx, Dest, Path, PropertiesInterface, "Get", "ss", iface, "version")
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return 0, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		var re *dbus.RemoteError
		if errors.As(err, &re) && re.Name == "org.freedesktop.DBus.Error.InvalidArgs" {
			return 0, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return 0, err
	}
	if len(rep.Body) < 1 {
		return 0, fmt.Errorf("portal: %s version reply empty", iface)
	}
	v := rep.Body[0]
	if vr, ok := v.(dbus.Variant); ok {
		v = vr.Val
	}
	ver, ok := v.(uint32)
	if !ok {
		return 0, fmt.Errorf("portal: %s version has type %T, want uint32", iface, v)
	}
	return ver, nil
}

// RegisterHostApp performs a best-effort org.freedesktop.host.portal.Registry.Register
// call for unsandboxed host applications so portals can associate appID with
// this D-Bus connection. Unsupported portals and sandboxed environments ignore it.
func RegisterHostApp(ctx context.Context, conn *dbus.Conn, appID string) {
	if conn == nil || appID == "" || InSandbox() {
		return
	}
	callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
	defer cancel()
	_, _ = conn.Call(callCtx, Dest, Path, RegistryInterface, "Register", "sa{sv}", appID, []dbus.DictEntry{})
}

type bufferedResponse struct {
	path    string
	sender  string
	code    uint32
	results map[string]dbus.Variant
}

type ownerChange struct {
	oldOwner string
	newOwner string
}

// PendingRequest represents an in-flight XDG Desktop Portal Request whose
// Request.Response and NameOwnerChanged subscriptions were registered before
// the portal method was invoked.
type PendingRequest struct {
	conn        *dbus.Conn
	handle      string
	matched     <-chan bufferedResponse
	ownerLostCh <-chan struct{}
	earlyRes    *bufferedResponse
	earlyLost   bool
	cleanupOnce sync.Once
	cleanupFn   func()
}

// Handle returns the D-Bus object path of the pending Request.
func (r *PendingRequest) Handle() string { return r.handle }

// Cleanup unsubscribes signal handlers and removes match rules. Safe to call
// multiple times; Wait and WaitDetached call it automatically.
func (r *PendingRequest) Cleanup() {
	if r == nil {
		return
	}
	r.cleanupOnce.Do(func() {
		if r.cleanupFn != nil {
			r.cleanupFn()
		}
	})
}

// Wait blocks until the portal emits Request.Response, the portal daemon exits,
// the bus connection drops, or ctx is cancelled. If ctx is cancelled, Wait
// sends Request.Close() and returns ctx.Err() without waiting for Response.
func (r *PendingRequest) Wait(ctx context.Context) (uint32, map[string]dbus.Variant, error) {
	return r.wait(ctx, true)
}

// WaitDetached behaves like Wait, except when ctx expires/cancels it does NOT
// send Request.Close(). Useful for fire-and-forget callers (like OpenURI) that
// keep the D-Bus connection alive in a background goroutine until Response.
func (r *PendingRequest) WaitDetached(ctx context.Context) (uint32, map[string]dbus.Variant, error) {
	return r.wait(ctx, false)
}

func (r *PendingRequest) wait(ctx context.Context, closeOnCancel bool) (uint32, map[string]dbus.Variant, error) {
	defer r.Cleanup()
	if r.earlyRes != nil {
		return r.earlyRes.code, r.earlyRes.results, nil
	}
	if r.earlyLost {
		return 0, nil, errors.New("portal: desktop portal service exited before responding")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case ev := <-r.matched:
		return ev.code, ev.results, nil
	case <-r.ownerLostCh:
		select {
		case ev := <-r.matched:
			return ev.code, ev.results, nil
		default:
			return 0, nil, errors.New("portal: desktop portal service exited before responding")
		}
	case <-r.conn.Done():
		select {
		case ev := <-r.matched:
			return ev.code, ev.results, nil
		default:
			return 0, nil, r.conn.Err()
		}
	case <-ctx.Done():
		if closeOnCancel {
			closeCtx, cancelClose := context.WithTimeout(context.Background(), closeCallTimeout)
			defer cancelClose()
			_, _ = r.conn.Call(closeCtx, Dest, r.handle, RequestInterface, "Close", "")
		}
		return 0, nil, ctx.Err()
	}
}

// StartRequest subscribes to Request.Response and NameOwnerChanged before
// invoking the portal method, validates the returned Request handle, and
// returns a PendingRequest ready to be awaited.
//
// Internal DefaultCallTimeout expirations during AddMatch or invoke (when ctx
// itself is not done) are wrapped with ErrUnavailable.
func StartRequest(
	ctx context.Context,
	conn *dbus.Conn,
	invoke func(callCtx context.Context, token string) (*dbus.Message, error),
) (*PendingRequest, error) {
	if conn == nil {
		return nil, ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}

	token := NewToken()

	var (
		mu             sync.Mutex
		target         string
		portalOwner    string
		buffered       []bufferedResponse
		bufferedOwners []ownerChange
		matched        = make(chan bufferedResponse, 1)
		ownerLostCh    = make(chan struct{}, 1)
	)

	unsub := conn.Subscribe(func(m *dbus.Message) {
		if m == nil || m.Type != dbus.MsgSignal {
			return
		}
		if m.Interface == DBusInterface && m.Member == "NameOwnerChanged" {
			if len(m.Body) < 3 {
				return
			}
			name, _ := m.Body[0].(string)
			oldOwner, _ := m.Body[1].(string)
			newOwner, _ := m.Body[2].(string)
			if name != Dest || oldOwner == "" || oldOwner == newOwner {
				return
			}
			mu.Lock()
			if target == "" {
				if len(bufferedOwners) < maxBufferedEvents {
					bufferedOwners = append(bufferedOwners, ownerChange{oldOwner: oldOwner, newOwner: newOwner})
				}
			} else if portalOwner != "" && oldOwner == portalOwner {
				select {
				case ownerLostCh <- struct{}{}:
				default:
				}
			}
			mu.Unlock()
			return
		}
		if m.Interface != RequestInterface || m.Member != "Response" {
			return
		}
		if len(m.Body) < 1 {
			return
		}
		rc, ok := m.Body[0].(uint32)
		if !ok {
			return
		}
		var res map[string]dbus.Variant
		if len(m.Body) >= 2 {
			res = DictToMap(m.Body[1])
		}
		ev := bufferedResponse{path: m.Path, sender: m.Sender, code: rc, results: res}
		mu.Lock()
		if target == "" {
			if len(buffered) < maxBufferedEvents {
				buffered = append(buffered, ev)
			}
		} else if m.Path == target && (portalOwner == "" || m.Sender == portalOwner) {
			select {
			case matched <- ev:
			default:
			}
		}
		mu.Unlock()
	})

	addedResponseMatch := false
	addedOwnerMatch := false
	cleanup := func() {
		unsub()
		if conn.Err() != nil {
			return
		}
		if addedResponseMatch {
			rmCtx, cancelRm := context.WithTimeout(context.Background(), closeCallTimeout)
			_ = conn.RemoveMatch(rmCtx, responseMatchRule)
			cancelRm()
		}
		if addedOwnerMatch {
			rmCtx, cancelRm := context.WithTimeout(context.Background(), closeCallTimeout)
			_ = conn.RemoveMatch(rmCtx, NameOwnerChangedMatchRule)
			cancelRm()
		}
	}

	matchCtx, cancelMatch := withBoundedTimeout(ctx, DefaultCallTimeout)
	err := conn.AddMatch(matchCtx, responseMatchRule)
	cancelMatch()
	if err != nil {
		cleanup()
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return nil, err
	}
	addedResponseMatch = true

	ownerCtx, cancelOwner := withBoundedTimeout(ctx, DefaultCallTimeout)
	err = conn.AddMatch(ownerCtx, NameOwnerChangedMatchRule)
	cancelOwner()
	if err != nil {
		cleanup()
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return nil, err
	}
	addedOwnerMatch = true

	callCtx, cancelCall := withBoundedTimeout(ctx, DefaultCallTimeout)
	rep, err := invoke(callCtx, token)
	cancelCall()
	if err != nil {
		cleanup()
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return nil, err
	}
	if rep != nil {
		defer rep.CloseFDs()
	}
	if rep == nil || len(rep.Body) < 1 {
		cleanup()
		return nil, errors.New("portal: request method returned empty reply")
	}
	handle, ok := rep.Body[0].(string)
	if !ok || handle == "" {
		cleanup()
		return nil, fmt.Errorf("portal: request method returned invalid handle %T", rep.Body[0])
	}
	owner := rep.Sender

	var earlyRes *bufferedResponse
	earlyLost := false
	mu.Lock()
	target = handle
	portalOwner = owner
	for i := range buffered {
		ev := buffered[i]
		if ev.path == handle && (owner == "" || ev.sender == owner) {
			evCopy := ev
			earlyRes = &evCopy
			break
		}
	}
	if earlyRes == nil && owner != "" {
		for _, oc := range bufferedOwners {
			if oc.oldOwner == owner && oc.newOwner != owner {
				earlyLost = true
				break
			}
		}
	}
	buffered = nil
	bufferedOwners = nil
	mu.Unlock()

	return &PendingRequest{
		conn:        conn,
		handle:      handle,
		matched:     matched,
		ownerLostCh: ownerLostCh,
		earlyRes:    earlyRes,
		earlyLost:   earlyLost,
		cleanupFn:   cleanup,
	}, nil
}

// CallRequest runs an interactive XDG Desktop Portal method that returns an
// org.freedesktop.portal.Request handle and waits for its Response signal.
func CallRequest(
	ctx context.Context,
	conn *dbus.Conn,
	invoke func(callCtx context.Context, token string) (*dbus.Message, error),
) (code uint32, results map[string]dbus.Variant, err error) {
	req, err := StartRequest(ctx, conn, invoke)
	if err != nil {
		return 0, nil, err
	}
	return req.Wait(ctx)
}

// DictToMap converts a decoded D-Bus a{sv} slice ([]any of dbus.DictEntry) into
// a string-keyed map of Variants.
func DictToMap(raw any) map[string]dbus.Variant {
	items, ok := raw.([]any)
	if !ok || len(items) == 0 {
		return nil
	}
	out := make(map[string]dbus.Variant, len(items))
	for _, item := range items {
		kv, ok := item.(dbus.DictEntry)
		if !ok {
			continue
		}
		k, ok1 := kv.Key.(string)
		v, ok2 := kv.Val.(dbus.Variant)
		if ok1 && ok2 {
			out[k] = v
		}
	}
	return out
}

// InFlatpak reports whether the current process is running inside a Flatpak
// sandbox (verified via /.flatpak-info rather than inherited environment
// variables, which can leak across flatpak-spawn --host).
func InFlatpak() bool {
	return inFlatpakWith(func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	})
}

func inFlatpakWith(exists func(string) bool) bool {
	return exists("/.flatpak-info")
}

// InSnap reports whether the current process is running inside a confined Snap
// sandbox. It verifies that SNAP points to an absolute directory, the running
// executable lives beneath SNAP (handling /snap -> /var/lib/snapd/snap
// symlinks), and the snap manifest does not declare classic confinement.
// This prevents false positives for host processes launched from a Snap
// terminal/IDE or classic snaps.
func InSnap() bool {
	return inSnapWith(os.Getenv, os.Executable, filepath.EvalSymlinks, os.ReadFile)
}

func inSnapWith(
	getenv func(string) string,
	executable func() (string, error),
	evalSymlinks func(string) (string, error),
	readFile func(string) ([]byte, error),
) bool {
	snap := getenv("SNAP")
	if snap == "" || !filepath.IsAbs(snap) {
		return false
	}
	exe, err := executable()
	if err != nil || exe == "" {
		return false
	}
	snapClean := filepath.Clean(snap)
	exeClean := filepath.Clean(exe)
	underSnap := hasDirPrefix(exeClean, snapClean)
	if !underSnap && evalSymlinks != nil {
		exeResolved, err1 := evalSymlinks(exeClean)
		snapResolved, err2 := evalSymlinks(snapClean)
		if err1 == nil && err2 == nil {
			underSnap = hasDirPrefix(filepath.Clean(exeResolved), filepath.Clean(snapResolved))
		} else if err1 == nil {
			underSnap = hasDirPrefix(filepath.Clean(exeResolved), snapClean)
		} else if err2 == nil {
			underSnap = hasDirPrefix(exeClean, filepath.Clean(snapResolved))
		}
	}
	if !underSnap {
		return false
	}
	if readFile != nil {
		if data, err := readFile(filepath.Join(snapClean, "meta", "snap.yaml")); err == nil {
			if isClassicSnapYAML(string(data)) {
				return false
			}
		}
	}
	return true
}

func hasDirPrefix(path, dir string) bool {
	if path == dir {
		return true
	}
	if dir == string(filepath.Separator) {
		return strings.HasPrefix(path, dir)
	}
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}

func isClassicSnapYAML(content string) bool {
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) == 0 || line[0] == ' ' || line[0] == '\t' || line[0] == '#' {
			continue
		}
		rest, ok := strings.CutPrefix(line, "confinement:")
		if !ok {
			continue
		}
		if idx := strings.IndexByte(rest, '#'); idx >= 0 {
			rest = rest[:idx]
		}
		val := strings.TrimSpace(rest)
		val = strings.Trim(val, `"'`)
		return val == "classic"
	}
	return false
}

// InSandbox reports whether the current process is running inside a Flatpak or
// confined Snap desktop sandbox where host XDG directories are isolated.
func InSandbox() bool {
	return InFlatpak() || InSnap()
}

func withBoundedTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if dl, ok := ctx.Deadline(); ok && time.Until(dl) <= d {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}
