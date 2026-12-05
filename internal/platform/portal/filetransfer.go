package portal

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

// FileTransferMaxFDsPerCall caps the number of file descriptors sent in a
// single org.freedesktop.portal.FileTransfer.AddFiles call so transfers stay
// within dbus-daemon's default max_message_unix_fds limit (16).
const FileTransferMaxFDsPerCall = 16

// StartTransfer initiates an org.freedesktop.portal.FileTransfer session on
// org.freedesktop.portal.Documents and returns the opaque transfer key (to be
// advertised as MIME type "application/vnd.portal.filetransfer").
//
// Connection lifetime: the document portal binds the transfer session to the
// unique D-Bus sender of conn. Callers must keep conn open (and use the same
// conn for AddFiles and StopTransfer) until the receiver has completed
// RetrieveFiles; closing conn immediately terminates the transfer.
//
// By default (when "autostop" is omitted or true in opts), the portal
// automatically stops the transfer after the first RetrieveFiles call.
func StartTransfer(ctx context.Context, conn *dbus.Conn, opts map[string]dbus.Variant) (string, error) {
	if conn == nil {
		return "", ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
	defer cancel()
	rep, err := conn.Call(callCtx, DocumentsDest, DocumentsPath, FileTransferInterface, "StartTransfer", "a{sv}", mapToDict(opts))
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return "", err
	}
	if len(rep.Body) < 1 {
		return "", errors.New("portal: file transfer StartTransfer returned empty reply")
	}
	key, ok := rep.Body[0].(string)
	if !ok || key == "" {
		return "", fmt.Errorf("portal: file transfer StartTransfer returned invalid key %T", rep.Body[0])
	}
	return key, nil
}

// AddFiles attaches open file descriptors fds to the FileTransfer session
// identified by key, automatically chunking calls to at most
// FileTransferMaxFDsPerCall FDs per D-Bus message. The caller retains
// ownership of fds and is responsible for closing them after AddFiles returns.
//
// Partial failure contract: the document portal adds descriptors incrementally
// (both across batches and within a single batch). If AddFiles returns an
// error, earlier descriptors remain attached to key; callers should NOT retry
// AddFiles on the same key and should instead call StopTransfer (or close
// conn) and start a new transfer before advertising the key.
func AddFiles(ctx context.Context, conn *dbus.Conn, key string, fds []int, opts map[string]dbus.Variant) error {
	if conn == nil {
		return ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if key == "" {
		return errors.New("portal: file transfer key is empty")
	}
	if len(fds) == 0 {
		return nil
	}
	if !conn.SupportsUnixFD() {
		return dbus.ErrUnixFDUnsupported
	}
	dict := mapToDict(opts)
	for off := 0; off < len(fds); off += FileTransferMaxFDsPerCall {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(off+FileTransferMaxFDsPerCall, len(fds))
		batch := fds[off:end]
		handles := make([]any, len(batch))
		for i := range batch {
			handles[i] = dbus.UnixFD(i)
		}
		callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
		rep, err := conn.CallWithFDs(callCtx, DocumentsDest, DocumentsPath, FileTransferInterface, "AddFiles", "saha{sv}", batch, key, handles, dict)
		cancel()
		if err != nil {
			if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
				return fmt.Errorf("%w: %w", ErrUnavailable, err)
			}
			return err
		}
		rep.CloseFDs()
	}
	return nil
}

// RetrieveFiles resolves a FileTransfer key received from another application
// into local filesystem paths (original host paths when accessible directly,
// or document-portal FUSE paths when exported across sandboxes).
func RetrieveFiles(ctx context.Context, conn *dbus.Conn, key string, opts map[string]dbus.Variant) ([]string, error) {
	if conn == nil {
		return nil, ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if key == "" {
		return nil, errors.New("portal: file transfer key is empty")
	}
	callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
	defer cancel()
	rep, err := conn.Call(callCtx, DocumentsDest, DocumentsPath, FileTransferInterface, "RetrieveFiles", "sa{sv}", key, mapToDict(opts))
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		return nil, err
	}
	if len(rep.Body) < 1 {
		return nil, errors.New("portal: file transfer RetrieveFiles returned empty reply")
	}
	switch raw := rep.Body[0].(type) {
	case []string:
		return slices.Clone(raw), nil
	case []any:
		out := make([]string, 0, len(raw))
		for _, item := range raw {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("portal: file transfer RetrieveFiles returned non-string path %T", item)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("portal: file transfer RetrieveFiles returned unexpected type %T", rep.Body[0])
	}
}

// StopTransfer ends the FileTransfer session identified by key. It must be
// called on the same conn that invoked StartTransfer (and is only needed when
// "autostop" was false or before the receiver called RetrieveFiles).
func StopTransfer(ctx context.Context, conn *dbus.Conn, key string) error {
	if conn == nil {
		return ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if key == "" {
		return errors.New("portal: file transfer key is empty")
	}
	callCtx, cancel := withBoundedTimeout(ctx, DefaultCallTimeout)
	defer cancel()
	_, err := conn.Call(callCtx, DocumentsDest, DocumentsPath, FileTransferInterface, "StopTransfer", "s", key)
	if err != nil && ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return err
}

func mapToDict(opts map[string]dbus.Variant) []dbus.DictEntry {
	if len(opts) == 0 {
		return []dbus.DictEntry{}
	}
	keys := make([]string, 0, len(opts))
	for k := range opts {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]dbus.DictEntry, 0, len(keys))
	for _, k := range keys {
		out = append(out, dbus.DictEntry{Key: k, Val: opts[k]})
	}
	return out
}
