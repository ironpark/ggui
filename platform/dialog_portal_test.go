package platform

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

type fakeFileChooserServer struct {
	mu           sync.Mutex
	version      uint32
	versionErr   *dbus.RemoteError
	callErr      *dbus.RemoteError
	responseCode uint32
	responseURIs []string
	omitURIs     bool

	gotMethod       string
	gotParentWindow string
	gotTitle        string
	gotOptions      map[string]dbus.Variant
}

func startFakeFileChooserBus(t *testing.T, srv *fakeFileChooserServer) *dbus.Conn {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})
	go func() {
		r := bufio.NewReader(server)
		if _, err := r.ReadByte(); err != nil {
			return
		}
		line, err := r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "AUTH ") {
			return
		}
		_, _ = server.Write([]byte("OK 0123456789abcdef\r\n"))
		line, err = r.ReadString('\n')
		if err != nil || strings.TrimSpace(line) != "BEGIN" {
			return
		}

		var seq uint32 = 1
		writeMsg := func(m *dbus.Message) {
			seq++
			b, err := m.Marshal(seq)
			if err != nil {
				return
			}
			_, _ = server.Write(b)
		}
		reply := func(m *dbus.Message, sig string, body ...any) {
			writeMsg(&dbus.Message{
				Type:        dbus.MsgReturn,
				ReplySerial: m.Serial,
				Sig:         sig,
				Body:        body,
			})
		}
		replyErr := func(m *dbus.Message, re *dbus.RemoteError) {
			writeMsg(&dbus.Message{
				Type:        dbus.MsgError,
				ReplySerial: m.Serial,
				ErrorName:   re.Name,
				Sig:         "s",
				Body:        []any{re.Message},
			})
		}

		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type != dbus.MsgCall {
				continue
			}
			if m.Interface == "org.freedesktop.DBus" {
				switch m.Member {
				case "Hello":
					reply(m, "s", ":1.42")
				case "AddMatch", "RemoveMatch":
					reply(m, "")
				}
				continue
			}
			if m.Interface == portal.PropertiesInterface && m.Member == "Get" {
				srv.mu.Lock()
				ver := srv.version
				verErr := srv.versionErr
				srv.mu.Unlock()
				if verErr != nil {
					replyErr(m, verErr)
					continue
				}
				reply(m, "v", dbus.Variant{Sig: "u", Val: ver})
				continue
			}
			if m.Interface == portal.FileChooserInterface && (m.Member == "OpenFile" || m.Member == "SaveFile") {
				opts := portal.DictToMap(m.Body[2])
				parent, _ := m.Body[0].(string)
				title, _ := m.Body[1].(string)
				tok, _ := opts["handle_token"].Val.(string)
				handle := portal.RequestPath(":1.42", tok)

				srv.mu.Lock()
				srv.gotMethod = m.Member
				srv.gotParentWindow = parent
				srv.gotTitle = title
				srv.gotOptions = opts
				callErr := srv.callErr
				code := srv.responseCode
				uris := append([]string(nil), srv.responseURIs...)
				omitURIs := srv.omitURIs
				srv.mu.Unlock()

				if callErr != nil {
					replyErr(m, callErr)
					continue
				}
				reply(m, "o", handle)

				var res []dbus.DictEntry
				if !omitURIs {
					res = append(res, dbus.DictEntry{
						Key: "uris",
						Val: dbus.Variant{Sig: "as", Val: uris},
					})
				}
				writeMsg(&dbus.Message{
					Type:      dbus.MsgSignal,
					Path:      handle,
					Interface: portal.RequestInterface,
					Member:    "Response",
					Sig:       "ua{sv}",
					Body:      []any{code, res},
				})
				continue
			}
		}
	}()

	conn, err := dbus.NewConn(client, nil)
	if err != nil {
		t.Fatalf("dbus.NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func decodedByteArray(t *testing.T, v dbus.Variant) []byte {
	t.Helper()
	if v.Sig != "ay" {
		t.Fatalf("variant sig = %q, want ay", v.Sig)
	}
	items, ok := v.Val.([]any)
	if !ok {
		t.Fatalf("ay variant value has type %T, want []any", v.Val)
	}
	out := make([]byte, len(items))
	for i, it := range items {
		b, ok := it.(byte)
		if !ok {
			t.Fatalf("ay element %d has type %T, want byte", i, it)
		}
		out[i] = b
	}
	return out
}

type decodedFilter struct {
	name     string
	patterns []string
}

func decodeFilterStruct(t *testing.T, raw any) decodedFilter {
	t.Helper()
	fields, ok := raw.([]any)
	if !ok || len(fields) != 2 {
		t.Fatalf("filter struct = %#v, want 2-element []any", raw)
	}
	name, ok := fields[0].(string)
	if !ok {
		t.Fatalf("filter name = %#v, want string", fields[0])
	}
	rawRules, ok := fields[1].([]any)
	if !ok {
		t.Fatalf("filter rules = %#v, want []any", fields[1])
	}
	patterns := make([]string, len(rawRules))
	for i, rr := range rawRules {
		pair, ok := rr.([]any)
		if !ok || len(pair) != 2 {
			t.Fatalf("rule %d = %#v, want (u, s)", i, rr)
		}
		if kind, ok := pair[0].(uint32); !ok || kind != 0 {
			t.Fatalf("rule %d kind = %#v, want uint32(0)", i, pair[0])
		}
		pat, ok := pair[1].(string)
		if !ok {
			t.Fatalf("rule %d pattern = %#v, want string", i, pair[1])
		}
		patterns[i] = pat
	}
	return decodedFilter{name: name, patterns: patterns}
}

func TestPortalDialogOpenFileAndMultiple(t *testing.T) {
	t.Run("OpenFile", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///home/user/report.pdf"},
		}
		conn := startFakeFileChooserBus(t, srv)

		paths, err := portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{
			Title:     "Open Document",
			Directory: "/home/user",
			Filters:   []FileFilter{{Name: "PDF", Extensions: []string{"pdf"}}},
		}, "x11:1a2b")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		if !slices.Equal(paths, []string{"/home/user/report.pdf"}) {
			t.Fatalf("paths = %q, want [/home/user/report.pdf]", paths)
		}
		if srv.gotMethod != "OpenFile" {
			t.Fatalf("method = %q, want OpenFile", srv.gotMethod)
		}
		if srv.gotParentWindow != "x11:1a2b" {
			t.Fatalf("parent_window = %q, want x11:1a2b", srv.gotParentWindow)
		}
		if srv.gotTitle != "Open Document" {
			t.Fatalf("title = %q, want Open Document", srv.gotTitle)
		}
		if modal, _ := srv.gotOptions["modal"].Val.(bool); !modal {
			t.Fatalf("modal = %#v, want true", srv.gotOptions["modal"])
		}
		if _, has := srv.gotOptions["multiple"]; has {
			t.Fatalf("single OpenFile should not set multiple option")
		}
		if _, has := srv.gotOptions["directory"]; has {
			t.Fatalf("OpenFile should not set directory option")
		}
		gotFolder := decodedByteArray(t, srv.gotOptions["current_folder"])
		if !bytes.Equal(gotFolder, portal.NulBytes("/home/user")) {
			t.Fatalf("current_folder = %q, want %q", gotFolder, portal.NulBytes("/home/user"))
		}
	})

	t.Run("OpenFiles", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///tmp/one.txt", "file:///tmp/two.txt"},
		}
		conn := startFakeFileChooserBus(t, srv)

		paths, err := portalDialogWithConn(context.Background(), conn, kindOpenMultiple, FileDialog{
			Title: "Pick Multiple",
		}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		if !slices.Equal(paths, []string{"/tmp/one.txt", "/tmp/two.txt"}) {
			t.Fatalf("paths = %q, want [/tmp/one.txt /tmp/two.txt]", paths)
		}
		if srv.gotMethod != "OpenFile" {
			t.Fatalf("method = %q, want OpenFile", srv.gotMethod)
		}
		if multi, _ := srv.gotOptions["multiple"].Val.(bool); !multi {
			t.Fatalf("multiple = %#v, want true", srv.gotOptions["multiple"])
		}
		if modal, _ := srv.gotOptions["modal"].Val.(bool); !modal {
			t.Fatalf("modal = %#v, want true", srv.gotOptions["modal"])
		}
	})
}

func TestPortalDialogPickFolderVersions(t *testing.T) {
	t.Run("v3 sets directory true and omits filters", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      3,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///home/user/projects"},
		}
		conn := startFakeFileChooserBus(t, srv)

		paths, err := portalDialogWithConn(context.Background(), conn, kindFolder, FileDialog{
			Title:     "Choose Folder",
			Directory: "/home/user",
			Filters:   []FileFilter{{Name: "Ignored", Extensions: []string{"txt"}}},
		}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		if !slices.Equal(paths, []string{"/home/user/projects"}) {
			t.Fatalf("paths = %q, want [/home/user/projects]", paths)
		}
		if srv.gotMethod != "OpenFile" {
			t.Fatalf("method = %q, want OpenFile", srv.gotMethod)
		}
		if dir, _ := srv.gotOptions["directory"].Val.(bool); !dir {
			t.Fatalf("directory = %#v, want true", srv.gotOptions["directory"])
		}
		if _, has := srv.gotOptions["filters"]; has {
			t.Fatal("PickFolder must not send filters")
		}
		if _, has := srv.gotOptions["current_filter"]; has {
			t.Fatal("PickFolder must not send current_filter")
		}
	})

	t.Run("v2 returns ErrUnavailable and triggers fallback", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      2,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///unused"},
		}
		conn := startFakeFileChooserBus(t, srv)

		_, err := portalDialogWithConn(context.Background(), conn, kindFolder, FileDialog{}, "")
		if !errors.Is(err, portal.ErrUnavailable) || !portal.IsUnavailable(err) {
			t.Fatalf("err = %v, want portal.ErrUnavailable", err)
		}
		if srv.gotMethod != "" {
			t.Fatalf("expected no OpenFile call on v2, got %q", srv.gotMethod)
		}

		fellBack := false
		paths, err := showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), conn, kindFolder, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return []string{"/fallback/dir"}, nil
			},
		)
		if err != nil || !fellBack || !slices.Equal(paths, []string{"/fallback/dir"}) {
			t.Fatalf("fallback = (%v, %q, %v), want (true, [/fallback/dir], nil)", fellBack, paths, err)
		}
	})
}

func TestPortalDialogSaveFileCurrentFile(t *testing.T) {
	dir := t.TempDir()
	existingName := "existing.txt"
	existingPath := filepath.Join(dir, existingName)
	if err := os.WriteFile(existingPath, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	t.Run("existing file passes current_folder, current_name, and current_file", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///tmp/saved.txt"},
		}
		conn := startFakeFileChooserBus(t, srv)

		paths, err := portalDialogWithConn(context.Background(), conn, kindSave, FileDialog{
			Title:     "Save File",
			Directory: dir,
			FileName:  existingName,
		}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		if !slices.Equal(paths, []string{"/tmp/saved.txt"}) {
			t.Fatalf("paths = %q, want [/tmp/saved.txt]", paths)
		}
		if srv.gotMethod != "SaveFile" {
			t.Fatalf("method = %q, want SaveFile", srv.gotMethod)
		}
		if name, _ := srv.gotOptions["current_name"].Val.(string); name != existingName {
			t.Fatalf("current_name = %q, want %q", name, existingName)
		}
		gotFolder := decodedByteArray(t, srv.gotOptions["current_folder"])
		if !bytes.Equal(gotFolder, portal.NulBytes(dir)) {
			t.Fatalf("current_folder = %q, want %q", gotFolder, portal.NulBytes(dir))
		}
		gotFile := decodedByteArray(t, srv.gotOptions["current_file"])
		if !bytes.Equal(gotFile, portal.NulBytes(existingPath)) {
			t.Fatalf("current_file = %q, want %q", gotFile, portal.NulBytes(existingPath))
		}
	})

	t.Run("non-existing file omits current_file", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///tmp/new.txt"},
		}
		conn := startFakeFileChooserBus(t, srv)

		_, err := portalDialogWithConn(context.Background(), conn, kindSave, FileDialog{
			Title:     "Save New",
			Directory: dir,
			FileName:  "does-not-exist.txt",
		}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		if srv.gotMethod != "SaveFile" {
			t.Fatalf("method = %q, want SaveFile", srv.gotMethod)
		}
		if name, _ := srv.gotOptions["current_name"].Val.(string); name != "does-not-exist.txt" {
			t.Fatalf("current_name = %q, want does-not-exist.txt", name)
		}
		gotFolder := decodedByteArray(t, srv.gotOptions["current_folder"])
		if !bytes.Equal(gotFolder, portal.NulBytes(dir)) {
			t.Fatalf("current_folder = %q, want %q", gotFolder, portal.NulBytes(dir))
		}
		if _, has := srv.gotOptions["current_file"]; has {
			t.Fatalf("non-existing target should NOT pass current_file: %#v", srv.gotOptions["current_file"])
		}
	})
}

func TestFileChooserFiltersAndCurrentFilter(t *testing.T) {
	srv := &fakeFileChooserServer{
		version:      4,
		responseCode: portal.ResponseSuccess,
		responseURIs: []string{"file:///tmp/img.png"},
	}
	conn := startFakeFileChooserBus(t, srv)

	_, err := portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{
		Filters: []FileFilter{
			{Name: "Images", Extensions: []string{".png", "PNG", "JpG", "123"}},
			{Name: "", Extensions: nil},
			{Name: "Empty Dots", Extensions: []string{"", "."}},
		},
	}, "")
	if err != nil {
		t.Fatalf("portalDialogWithConn: %v", err)
	}

	filtersVar, ok := srv.gotOptions["filters"]
	if !ok || filtersVar.Sig != "a(sa(us))" {
		t.Fatalf("filters variant = %#v, want sig a(sa(us))", filtersVar)
	}
	rawFilters, ok := filtersVar.Val.([]any)
	if !ok || len(rawFilters) != 3 {
		t.Fatalf("filters len = %d, want 3", len(rawFilters))
	}

	f0 := decodeFilterStruct(t, rawFilters[0])
	wantPatterns0 := []string{"*.png", "*.PNG", "*.jpg", "*.JPG", "*.JpG", "*.123"}
	if f0.name != "Images" || !slices.Equal(f0.patterns, wantPatterns0) {
		t.Fatalf("filter[0] = (%q, %q), want (Images, %q)", f0.name, f0.patterns, wantPatterns0)
	}

	f1 := decodeFilterStruct(t, rawFilters[1])
	if f1.name != "All files" || !slices.Equal(f1.patterns, []string{"*"}) {
		t.Fatalf("filter[1] = (%q, %q), want (All files, [*])", f1.name, f1.patterns)
	}

	f2 := decodeFilterStruct(t, rawFilters[2])
	if f2.name != "Empty Dots" || !slices.Equal(f2.patterns, []string{"*"}) {
		t.Fatalf("filter[2] = (%q, %q), want (Empty Dots, [*])", f2.name, f2.patterns)
	}

	curVar, ok := srv.gotOptions["current_filter"]
	if !ok || curVar.Sig != "(sa(us))" {
		t.Fatalf("current_filter variant = %#v, want sig (sa(us))", curVar)
	}
	cur := decodeFilterStruct(t, curVar.Val)
	if cur.name != f0.name || !slices.Equal(cur.patterns, f0.patterns) {
		t.Fatalf("current_filter = (%q, %q), want first filter (%q, %q)", cur.name, cur.patterns, f0.name, f0.patterns)
	}
}

func TestFileChooserURIDecoding(t *testing.T) {
	t.Run("valid URIs with spaces, percent-encoding, and localhost", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{
				"file:///home/user/my%20file%20%231.txt",
				"file://localhost/tmp/100%25%20done%3F+a.txt",
				"file://LOCALHOST/tmp/%ED%95%9C%EA%B8%80.md",
			},
		}
		conn := startFakeFileChooserBus(t, srv)

		paths, err := portalDialogWithConn(context.Background(), conn, kindOpenMultiple, FileDialog{}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		want := []string{
			"/home/user/my file #1.txt",
			"/tmp/100% done?+a.txt",
			"/tmp/한글.md",
		}
		if !slices.Equal(paths, want) {
			t.Fatalf("paths = %q, want %q", paths, want)
		}
	})

	for _, tc := range []struct {
		name string
		uri  string
	}{
		{"non-file scheme", "https://example.com/file.txt"},
		{"smb scheme", "smb://server/share/file.txt"},
		{"remote host", "file://remotehost/share/file.txt"},
		{"host with port", "file://localhost:8080/tmp/file.txt"},
		{"missing path", "file://localhost"},
		{"malformed escape", "file:///tmp/bad%ZZ.txt"},
		{"nul byte in path", "file:///tmp/a%00b.txt"},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			srv := &fakeFileChooserServer{
				version:      4,
				responseCode: portal.ResponseSuccess,
				responseURIs: []string{tc.uri},
			}
			conn := startFakeFileChooserBus(t, srv)

			paths, err := portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, "")
			if err == nil {
				t.Fatalf("expected error for %q, got paths %q", tc.uri, paths)
			}
			if errors.Is(err, ErrCanceled) {
				t.Fatalf("invalid URI returned ErrCanceled: %v", err)
			}
			if portal.IsUnavailable(err) {
				t.Fatalf("invalid URI should not be treated as unavailable: %v", err)
			}
		})
	}
}

func TestPortalDialogCancelAndErrorSemantics(t *testing.T) {
	t.Run("ResponseCancelled returns ErrCanceled and does not trigger fallback", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseCancelled,
		}
		conn := startFakeFileChooserBus(t, srv)

		fellBack := false
		_, err := showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return []string{"/should/not/run"}, nil
			},
		)
		if !errors.Is(err, ErrCanceled) {
			t.Fatalf("err = %v, want ErrCanceled", err)
		}
		if fellBack {
			t.Fatal("user cancel must NOT trigger CLI fallback")
		}
	})

	t.Run("ResponseEnded returns non-cancel non-unavailable error without fallback", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseEnded,
		}
		conn := startFakeFileChooserBus(t, srv)

		fellBack := false
		_, err := showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return nil, nil
			},
		)
		if err == nil || errors.Is(err, ErrCanceled) || portal.IsUnavailable(err) {
			t.Fatalf("unexpected err = %v", err)
		}
		if fellBack {
			t.Fatal("ResponseEnded must NOT trigger CLI fallback")
		}
	})

	t.Run("ResponseSuccess with empty uris returns non-ErrCanceled error even through all()", func(t *testing.T) {
		for _, omit := range []bool{false, true} {
			srv := &fakeFileChooserServer{
				version:      4,
				responseCode: portal.ResponseSuccess,
				responseURIs: nil,
				omitURIs:     omit,
			}
			conn := startFakeFileChooserBus(t, srv)

			paths, err := all(portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, ""))
			if err == nil {
				t.Fatalf("omit=%v: expected error, got paths %q", omit, paths)
			}
			if errors.Is(err, ErrCanceled) {
				t.Fatalf("omit=%v: empty uris with code=0 must NOT become ErrCanceled: %v", omit, err)
			}
			if portal.IsUnavailable(err) {
				t.Fatalf("omit=%v: empty uris with code=0 must NOT be unavailable: %v", omit, err)
			}
		}
	})

	t.Run("ServiceUnknown returns portal.IsUnavailable == true and triggers fallback", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			versionErr: &dbus.RemoteError{
				Name:    "org.freedesktop.DBus.Error.ServiceUnknown",
				Message: "The name org.freedesktop.portal.Desktop was not provided by any .service files",
			},
		}
		conn := startFakeFileChooserBus(t, srv)

		_, err := portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, "")
		if !portal.IsUnavailable(err) {
			t.Fatalf("ServiceUnknown: portal.IsUnavailable(%v) = false, want true", err)
		}

		fellBack := false
		paths, err := showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return []string{"/from/zenity"}, nil
			},
		)
		if err != nil || !fellBack || !slices.Equal(paths, []string{"/from/zenity"}) {
			t.Fatalf("fallback = (%v, %q, %v), want (true, [/from/zenity], nil)", fellBack, paths, err)
		}
	})

	t.Run("portalDialog without session bus returns unavailable", func(t *testing.T) {
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
		t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

		_, err := portalDialog(context.Background(), kindOpen, FileDialog{}, "")
		if !portal.IsUnavailable(err) {
			t.Fatalf("missing session bus: portal.IsUnavailable(%v) = false, want true", err)
		}
	})

	t.Run("GLib InvalidArgs on Version triggers fallback but InvalidArgs on OpenFile does not", func(t *testing.T) {
		srvVer := &fakeFileChooserServer{
			versionErr: &dbus.RemoteError{
				Name:    "org.freedesktop.DBus.Error.InvalidArgs",
				Message: "No such interface",
			},
		}
		connVer := startFakeFileChooserBus(t, srvVer)
		fellBack := false
		paths, err := showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), connVer, kindOpen, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return []string{"/from/kdialog"}, nil
			},
		)
		if err != nil || !fellBack || !slices.Equal(paths, []string{"/from/kdialog"}) {
			t.Fatalf("GLib InvalidArgs fallback = (%v, %q, %v), want fallback", fellBack, paths, err)
		}

		srvCall := &fakeFileChooserServer{
			version: 4,
			callErr: &dbus.RemoteError{
				Name:    "org.freedesktop.DBus.Error.InvalidArgs",
				Message: "bad option",
			},
		}
		connCall := startFakeFileChooserBus(t, srvCall)
		fellBack = false
		_, err = showDialogWithFallback(
			func() ([]string, error) {
				return portalDialogWithConn(context.Background(), connCall, kindOpen, FileDialog{}, "")
			},
			func() ([]string, error) {
				fellBack = true
				return []string{"/must/not/run"}, nil
			},
		)
		if err == nil || fellBack {
			t.Fatalf("OpenFile InvalidArgs must not fall back: fellBack=%v err=%v", fellBack, err)
		}
	})

	t.Run("relative Directory is resolved to absolute current_folder and current_file", func(t *testing.T) {
		dir := t.TempDir()
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dir = resolved
		}
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		existing := filepath.Join(sub, "note.txt")
		if err := os.WriteFile(existing, []byte("hi"), 0o600); err != nil {
			t.Fatal(err)
		}
		oldWD, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(oldWD) })

		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file://" + existing},
		}
		conn := startFakeFileChooserBus(t, srv)
		_, err = portalDialogWithConn(context.Background(), conn, kindSave, FileDialog{
			Title:     "Save",
			Directory: "sub",
			FileName:  "note.txt",
		}, "")
		if err != nil {
			t.Fatalf("portalDialogWithConn: %v", err)
		}
		gotFolder := decodedByteArray(t, srv.gotOptions["current_folder"])
		if !bytes.Equal(gotFolder, portal.NulBytes(sub)) {
			t.Fatalf("current_folder = %q, want %q", gotFolder, portal.NulBytes(sub))
		}
		gotFile := decodedByteArray(t, srv.gotOptions["current_file"])
		if !bytes.Equal(gotFile, portal.NulBytes(existing)) {
			t.Fatalf("current_file = %q, want %q", gotFile, portal.NulBytes(existing))
		}
	})
}

func TestWithPortalParentLifecycle(t *testing.T) {
	t.Run("passes Wayland handle to portal and releases once on completion", func(t *testing.T) {
		srv := &fakeFileChooserServer{
			version:      4,
			responseCode: portal.ResponseSuccess,
			responseURIs: []string{"file:///tmp/chosen.txt"},
		}
		conn := startFakeFileChooserBus(t, srv)

		released := 0
		paths, err := withPortalParent(0, func() (string, func()) {
			return "wayland:exported-handle-123", func() { released++ }
		}, func(parentWindow string) ([]string, error) {
			if released != 0 {
				t.Fatal("release called before dialog completed")
			}
			return portalDialogWithConn(context.Background(), conn, kindOpen, FileDialog{Title: "Open"}, parentWindow)
		})
		if err != nil {
			t.Fatalf("withPortalParent: %v", err)
		}
		if !slices.Equal(paths, []string{"/tmp/chosen.txt"}) {
			t.Fatalf("paths = %q, want [/tmp/chosen.txt]", paths)
		}
		if srv.gotParentWindow != "wayland:exported-handle-123" {
			t.Fatalf("parent_window = %q, want wayland:exported-handle-123", srv.gotParentWindow)
		}
		if released != 1 {
			t.Fatalf("released = %d, want 1", released)
		}
	})

	t.Run("releases handle on error and when exporter returns empty handle", func(t *testing.T) {
		released := 0
		wantErr := errors.New("dialog failed")
		_, err := withPortalParent(0, func() (string, func()) {
			return "wayland:handle-err", func() { released++ }
		}, func(parentWindow string) ([]string, error) {
			if parentWindow != "wayland:handle-err" {
				t.Fatalf("parentWindow = %q, want wayland:handle-err", parentWindow)
			}
			return nil, wantErr
		})
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}
		if released != 1 {
			t.Fatalf("released = %d, want 1", released)
		}

		emptyReleased := 0
		var gotParent string
		_, err = withPortalParent(0x1a2b, func() (string, func()) {
			return "", func() { emptyReleased++ }
		}, func(parentWindow string) ([]string, error) {
			gotParent = parentWindow
			return nil, nil
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if want := portal.ParentWindow(0x1a2b); gotParent != want {
			t.Fatalf("gotParent = %q, want portal.ParentWindow(0x1a2b) = %q", gotParent, want)
		}
		if emptyReleased != 1 {
			t.Fatalf("emptyReleased = %d, want 1", emptyReleased)
		}
	})
}
