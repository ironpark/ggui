package platform

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

// openPathFDFunc opens a local filesystem path and returns its OS file
// descriptor along with a cleanup function that closes it.
type openPathFDFunc func(path string) (fd int, closeFD func(), err error)

const openPortalDetachTimeout = 5 * time.Minute

var errInvalidLocalFileURI = errors.New("platform: invalid local file URI")

// canFallbackOpenPortal reports whether an error from the OpenURI/FileManager1
// portal path should fall back to xdg-open / ShowItems / opening the parent
// directory. Policy refusals (NotAllowed, AccessDenied, Cancelled), user
// cancellation, invalid file URIs, and missing local paths must NOT fall back.
func canFallbackOpenPortal(err error) bool {
	if err == nil {
		return false
	}
	if portal.IsDenied(err) {
		return false
	}
	if errors.Is(err, ErrCanceled) || errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, errInvalidLocalFileURI) || errors.Is(err, os.ErrNotExist) {
		return false
	}
	if portal.IsUnavailable(err) || errors.Is(err, dbus.ErrUnixFDUnsupported) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	return false
}

// startOpenURLPortalWithConn asks org.freedesktop.portal.OpenURI to open rawURL
// and returns a PendingRequest whose Request.Response subscription was armed
// before the method call. Callers that want OpenURL to return immediately must
// keep conn open in a background goroutine until req.WaitDetached completes,
// otherwise xdg-desktop-portal tears down any in-flight app chooser when the
// sender disconnects.
func startOpenURLPortalWithConn(ctx context.Context, conn *dbus.Conn, rawURL string, openFD openPathFDFunc) (*portal.PendingRequest, error) {
	if conn == nil {
		return nil, portal.ErrUnavailable
	}
	if hasNonFileScheme(rawURL) {
		return portal.StartRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
			opts := []dbus.DictEntry{
				{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}},
			}
			return conn.Call(callCtx, portal.Dest, portal.Path, portal.OpenURIInterface, "OpenURI", "ssa{sv}", "", rawURL, opts)
		})
	}

	localPath, err := localPathFromURL(rawURL)
	if err != nil {
		return nil, err
	}
	if !conn.SupportsUnixFD() || openFD == nil {
		return nil, dbus.ErrUnixFDUnsupported
	}
	fd, closeFD, err := openFD(localPath)
	if err != nil {
		return nil, err
	}
	defer closeFD()

	return portal.StartRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{
			{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}},
		}
		return conn.CallWithFDs(callCtx, portal.Dest, portal.Path, portal.OpenURIInterface, "OpenFile", "sha{sv}", []int{fd}, "", dbus.UnixFD(0), opts)
	})
}

// openURLPortalWithConn starts an OpenURI/OpenFile portal request and releases
// its local signal subscription once the initial handle reply is verified.
// Production callers use startOpenURLPortalWithConn so conn stays alive until
// Request.Response.
func openURLPortalWithConn(ctx context.Context, conn *dbus.Conn, rawURL string, openFD openPathFDFunc) error {
	req, err := startOpenURLPortalWithConn(ctx, conn, rawURL, openFD)
	if err != nil {
		return err
	}
	req.Cleanup()
	return nil
}

// revealPortalWithConn highlights abs in the desktop's file manager. It first
// tries org.freedesktop.portal.OpenURI.OpenDirectory (version >= 3, requiring
// UNIX FD passing) for non-symlink paths, waiting for Request.Response so
// interactive prompts are not closed prematurely, and falls back to direct
// D-Bus org.freedesktop.FileManager1.ShowItems only on unavailability.
func revealPortalWithConn(ctx context.Context, conn *dbus.Conn, abs string, openFD openPathFDFunc) error {
	if conn == nil {
		return portal.ErrUnavailable
	}
	isSymlink := false
	if fi, err := os.Lstat(abs); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		isSymlink = true
	}
	// Skip OpenDirectory for live symlinks: opening the path follows the link
	// and would reveal the target in the target's directory instead of the
	// symlink itself. FileManager1.ShowItems accepts the original symlink URI.
	if !isSymlink && conn.SupportsUnixFD() && openFD != nil {
		ver, err := portal.Version(ctx, conn, portal.OpenURIInterface)
		if err == nil && ver >= 3 {
			err = revealOpenDirectory(ctx, conn, abs, openFD)
			if err == nil {
				return nil
			}
			if !canFallbackOpenPortal(err) {
				return err
			}
		} else if err != nil && !canFallbackOpenPortal(err) {
			return err
		}
	}

	fileURI := (&url.URL{Scheme: "file", Path: abs}).String()
	callCtx, cancel := withOpenCallTimeout(ctx, portal.DefaultCallTimeout)
	defer cancel()
	_, err := conn.Call(callCtx, portal.FileManagerDest, portal.FileManagerPath, portal.FileManagerInterface, "ShowItems", "ass", []string{fileURI}, "")
	if err != nil {
		if ctx != nil && ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
		}
		return err
	}
	return nil
}

func revealOpenDirectory(ctx context.Context, conn *dbus.Conn, abs string, openFD openPathFDFunc) error {
	fd, closeFD, err := openFD(abs)
	if err != nil {
		return err
	}
	defer closeFD()

	code, _, err := portal.CallRequest(ctx, conn, func(callCtx context.Context, token string) (*dbus.Message, error) {
		opts := []dbus.DictEntry{
			{Key: "handle_token", Val: dbus.Variant{Sig: "s", Val: token}},
		}
		return conn.CallWithFDs(callCtx, portal.Dest, portal.Path, portal.OpenURIInterface, "OpenDirectory", "sha{sv}", []int{fd}, "", dbus.UnixFD(0), opts)
	})
	if err != nil {
		return err
	}
	switch code {
	case portal.ResponseSuccess:
		return nil
	case portal.ResponseCancelled:
		return ErrCanceled
	default:
		return fmt.Errorf("%w: open directory portal ended with response %d", portal.ErrUnavailable, code)
	}
}

// hasNonFileScheme reports whether rawURL has a URI scheme other than "file".
func hasNonFileScheme(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" {
		return false
	}
	return !strings.EqualFold(u.Scheme, "file")
}

// localPathFromURL resolves a local filesystem path or file:// URI to a local
// path suitable for opening a file descriptor.
func localPathFromURL(rawURL string) (string, error) {
	if len(rawURL) >= len("file:") && strings.EqualFold(rawURL[:len("file:")], "file:") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return "", fmt.Errorf("%w: %w", errInvalidLocalFileURI, err)
		}
		if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
			return "", fmt.Errorf("%w: non-local host in %q", errInvalidLocalFileURI, rawURL)
		}
		if u.Path == "" {
			return "", fmt.Errorf("%w: empty path in %q", errInvalidLocalFileURI, rawURL)
		}
		return u.Path, nil
	}
	return rawURL, nil
}

func withOpenCallTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if dl, ok := ctx.Deadline(); ok && time.Until(dl) <= d {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}
