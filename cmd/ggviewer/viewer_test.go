//go:build (unix && !ios && !android) || windows

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/remote"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/platform/filedrag"
	"github.com/ironpark/ggui/internal/platform/nativemenu"
	"github.com/ironpark/ggui/platform"
)

func TestParseCommand(t *testing.T) {
	good := []struct {
		line  string
		debug bool
		want  command
	}{
		{`{"type":"building"}`, false, command{Type: cmdBuilding}},
		{`{"type":"build-failed","output":"./a.go:1:1: x\n"}`, false, command{Type: cmdBuildFailed, Output: "./a.go:1:1: x\n"}},
		{`{"type":"app-exited","status":"exit status 2","output":"panic: x"}`, false, command{Type: cmdAppExited, Status: "exit status 2", Output: "panic: x"}},
		{`{"type":"clear","extra":1}`, false, command{Type: cmdClear}},
		{`{"type":"quit"}`, false, command{Type: cmdQuit}},
		{`{"type":"debug-dump","path":"/tmp/a.png"}`, true, command{Type: cmdDebugDump, Path: "/tmp/a.png"}},
		{`{"type":"debug-window","action":"resize","width":300,"height":200}`, true, command{Type: cmdDebugWindow, Action: "resize", Width: 300, Height: 200}},
		{`{"type":"debug-input","input":{"kind":7,"text":"한","start":0,"end":3}}`, true,
			command{Type: cmdDebugInput, Input: &remote.Input{Kind: remote.InputComposition, Text: "한", End: 3}}},
	}
	for _, c := range good {
		got, err := parseCommand([]byte(c.line), c.debug)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseCommand(%s) = %+v, %v; want %+v", c.line, got, err, c.want)
		}
	}
	bad := []struct {
		line  string
		debug bool
	}{
		{`building`, true},
		{`{}`, true},
		{`{"type":"rebuild"}`, true},
		{`{"type":"debug-dump","path":"/tmp/a.png"}`, false},
		{`{"type":"debug-dump"}`, true},
		{`{"type":"debug-window","action":"explode"}`, true},
		{`{"type":"debug-window","action":"resize"}`, true},
		{`{"type":"debug-input"}`, true},
	}
	for _, c := range bad {
		if got, err := parseCommand([]byte(c.line), c.debug); err == nil {
			t.Errorf("parseCommand(%s) = %+v, want an error", c.line, got)
		}
	}
}

func TestEvents(t *testing.T) {
	var b bytes.Buffer
	e := &events{w: &b}
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() { e.send(event{Type: evAppAttached, PID: i + 1}) })
	}
	wg.Wait()
	e.send(event{Type: evReady, Socket: "/tmp/s"})
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != 51 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, l := range lines {
		var ev map[string]any
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Errorf("%q: %v", l, err)
		}
	}
	if want := `{"type":"ready","socket":"/tmp/s"}`; lines[50] != want {
		t.Errorf("got %s, want %s", lines[50], want)
	}
}

func TestState(t *testing.T) {
	dir := t.TempDir()
	p := statePath(dir, "/home/me/my app")
	if !strings.HasPrefix(p, filepath.Join(dir, "ggui", "ggviewer", "my_app-")) || !strings.HasSuffix(p, ".json") {
		t.Errorf("statePath: %s", p)
	}
	if q := statePath(dir, "/elsewhere/my app"); q == p {
		t.Error("two projects of one base name share a state file")
	}
	if _, ok := loadState(p, "/home/me/my app"); ok {
		t.Error("a state loaded from no file")
	}
	g := geometry{X: 10, Y: -20.5, Width: 640, Height: 480}
	if err := saveState(p, "/home/me/my app", g); err != nil {
		t.Fatal(err)
	}
	if got, ok := loadState(p, "/home/me/my app"); !ok || got != g {
		t.Errorf("loaded %+v, %t; want %+v", got, ok, g)
	}
	// A file of another project, one that is broken, or a size of nothing,
	// is not used.
	if _, ok := loadState(p, "/other"); ok {
		t.Error("a state loaded for another project")
	}
	for _, s := range []string{`{`, `{"project":"/home/me/my app","window":{"Width":0,"Height":10}}`} {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, ok := loadState(p, "/home/me/my app"); ok {
			t.Errorf("a state loaded from %s", s)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("the state's directory has %d files, want 1", len(entries))
	}
}

type fakeWindow struct{ calls []string }

func (w *fakeWindow) SetTitle(s string)        { w.calls = append(w.calls, "title "+s) }
func (w *fakeWindow) SetSize(x, y float64)     { w.calls = append(w.calls, sprint("size", x, y)) }
func (w *fakeWindow) SetPosition(x, y float64) { w.calls = append(w.calls, sprint("position", x, y)) }
func (w *fakeWindow) SetPositionOn(_ *ggwd.Monitor, x, y float64) {
	w.calls = append(w.calls, sprint("position-on", x, y))
}
func (w *fakeWindow) SetSizeLimits(a, b, c, d float64) {
	w.calls = append(w.calls, sprint("limits", a, b, c, d))
}
func (w *fakeWindow) SetResizable(v bool) { w.calls = append(w.calls, sprint("resizable", v)) }
func (w *fakeWindow) SetDecorated(v bool) { w.calls = append(w.calls, sprint("decorated", v)) }
func (w *fakeWindow) SetTitlebarHidden(v bool) {
	w.calls = append(w.calls, sprint("titlebar-hidden", v))
}
func (w *fakeWindow) SetTrafficLights(p *ggwd.Point) {
	w.calls = append(w.calls, sprint("traffic-lights", p))
}
func (w *fakeWindow) SetFloating(v bool)         { w.calls = append(w.calls, sprint("floating", v)) }
func (w *fakeWindow) SetMousePassthrough(v bool) { w.calls = append(w.calls, sprint("passthrough", v)) }
func (w *fakeWindow) Maximize()                  { w.calls = append(w.calls, "maximize") }
func (w *fakeWindow) Restore()                   { w.calls = append(w.calls, "restore") }
func (w *fakeWindow) Show()                      { w.calls = append(w.calls, "show") }
func (w *fakeWindow) Hide()                      { w.calls = append(w.calls, "hide") }
func sprint(name string, args ...any) string {
	b, _ := json.Marshal(args)
	return name + " " + string(b)
}
func (w *fakeWindow) reset() []string { c := w.calls; w.calls = nil; return c }
func appOptions(f func(*remote.OpenWindow)) remote.OpenWindow {
	o := placeholder
	o.Title = "app"
	f(&o)
	return o
}

func TestPlanOptions(t *testing.T) {
	first := appOptions(func(o *remote.OpenWindow) { o.Width, o.Height = 400, 300 })
	hiddenBar := appOptions(func(o *remote.OpenWindow) {
		o.Width, o.Height = 400, 300
		o.TitlebarHidden = true
		o.TrafficLightsSet, o.TrafficLightsX, o.TrafficLightsY = true, 16, 14
	})
	undecoratedHidden := appOptions(func(o *remote.OpenWindow) {
		o.Width, o.Height = 400, 300
		o.Decorated = false
		o.TitlebarHidden = true
	})
	for _, c := range []struct {
		name     string
		prev     *remote.OpenWindow
		next     remote.OpenWindow
		title    string
		restored bool
		want     []string
	}{
		{"the same app again", &first, first, "app", false, nil},
		{"the same app again, whose old one set its title", &first, first, "count 3", false, []string{"title app"}},
		{"a new size", &first, appOptions(func(o *remote.OpenWindow) { o.Width = 500 }), "app", false, []string{`size [500,600]`}},
		{"new limits", &first, appOptions(func(o *remote.OpenWindow) { o.Width, o.Height, o.MinWidth, o.MaxHeight = 400, 300, 200, 900 }), "app", false,
			[]string{`limits [200,0,0,900]`}},
		{"flags", &first, appOptions(func(o *remote.OpenWindow) {
			o.Width, o.Height, o.Resizable, o.Decorated, o.Floating, o.TitlebarHidden, o.Transparent = 400, 300, false, false, true, true, true
		}), "app", false, []string{"resizable [false]", "decorated [false]", "titlebar-hidden [true]", "traffic-lights [null]", "floating [true]"}},
		{"the first app in a window opened for a failure", nil, first, "ggviewer", false,
			[]string{"title app", "limits [0,0,0,0]", "resizable [true]", "decorated [true]", "floating [false]", "size [400,300]"}},
		{"the first app in a window of a remembered size", nil, first, "ggviewer", true,
			[]string{"title app", "limits [0,0,0,0]", "resizable [true]", "decorated [true]", "floating [false]"}},
		{"first app with hidden titlebar and traffic lights in failure window", nil, hiddenBar, "ggviewer", false,
			[]string{"title app", "limits [0,0,0,0]", "resizable [true]", "decorated [true]", "titlebar-hidden [true]", `traffic-lights [{"X":16,"Y":14}]`, "floating [false]", "size [400,300]"}},
		{"rebuilt app clears hidden titlebar and traffic lights", &hiddenBar, first, "app", false,
			[]string{"titlebar-hidden [false]", "traffic-lights [null]"}},
		{"rebuilt app moves traffic lights", &hiddenBar, appOptions(func(o *remote.OpenWindow) {
			o.Width, o.Height = 400, 300
			o.TitlebarHidden = true
			o.TrafficLightsSet, o.TrafficLightsX, o.TrafficLightsY = true, 24, 18
		}), "app", false, []string{"titlebar-hidden [true]", `traffic-lights [{"X":24,"Y":18}]`}},
		{"re-enabling decoration re-applies hidden titlebar", &undecoratedHidden, appOptions(func(o *remote.OpenWindow) {
			o.Width, o.Height = 400, 300
			o.Decorated = true
			o.TitlebarHidden = true
		}), "app", false, []string{"decorated [true]", "titlebar-hidden [true]", "traffic-lights [null]"}},
		{"position maximized hidden passthrough", &first, appOptions(func(o *remote.OpenWindow) {
			o.Width, o.Height = 400, 300
			o.PositionSet, o.X, o.Y = true, 120, 80
			o.MousePassthrough = true
			o.Maximized = true
			o.Hidden = true
		}), "app", false, []string{"passthrough [true]", "position [120,80]", "maximize", "hide"}},
		{"restore and show when flags clear", &remote.OpenWindow{
			Title: "app", Width: 400, Height: 300, Resizable: true, Decorated: true,
			MinWidth: -1, MinHeight: -1, MaxWidth: -1, MaxHeight: -1,
			Maximized: true, Hidden: true, MousePassthrough: true,
		}, first, "app", false, []string{"passthrough [false]", "restore", "show"}},
	} {
		var w fakeWindow
		planOptions(c.prev, &c.next, c.title, c.restored).apply(&w)
		if got := w.reset(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

type fakeMenuBar struct {
	mu           sync.Mutex
	sets         [][]nativemenu.Item
	enabled      map[int]bool
	checked      map[int]bool
	trays        map[int]nativemenu.Tray
	removedTrays []int
	popupFn      func(win *ggwd.Window, x, y float64, items []nativemenu.Item) (int, bool)
}

func newFakeMenuBar() *fakeMenuBar {
	return &fakeMenuBar{
		enabled: map[int]bool{},
		checked: map[int]bool{},
		trays:   map[int]nativemenu.Tray{},
	}
}

func (m *fakeMenuBar) Set(menus []nativemenu.Item) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sets = append(m.sets, menus)
}

func (m *fakeMenuBar) SetEnabled(id int, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enabled[id] = on
}

func (m *fakeMenuBar) SetChecked(id int, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checked[id] = on
}

func (m *fakeMenuBar) SetTray(key int, t nativemenu.Tray) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trays[key] = t
}

func (m *fakeMenuBar) RemoveTray(key int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.trays, key)
	m.removedTrays = append(m.removedTrays, key)
}

func (m *fakeMenuBar) Popup(win *ggwd.Window, x, y float64, items []nativemenu.Item) (int, bool) {
	m.mu.Lock()
	fn := m.popupFn
	m.mu.Unlock()
	if fn != nil {
		return fn(win, x, y, items)
	}
	return 0, false
}

func TestRemoteToNativeMenu(t *testing.T) {
	if got := remoteToNativeMenu(nil); got != nil {
		t.Fatalf("remoteToNativeMenu(nil) = %v, want nil", got)
	}
	in := []remote.MenuItem{
		{
			Title: "File",
			Items: []remote.MenuItem{
				{Title: "Save", ID: 1, Key: "s", Cmd: true, Enabled: true},
				{Separator: true},
				{
					Title: "Recent",
					Items: []remote.MenuItem{
						{Title: "a.go", ID: 2, Enabled: false, Checked: true, Shift: true, Alt: true, Ctrl: true},
					},
				},
			},
		},
	}
	want := []nativemenu.Item{
		{
			Title: "File",
			Items: []nativemenu.Item{
				{Title: "Save", ID: 1, Key: "s", Cmd: true, Enabled: true},
				{Separator: true},
				{
					Title: "Recent",
					Items: []nativemenu.Item{
						{Title: "a.go", ID: 2, Enabled: false, Checked: true, Shift: true, Alt: true, Ctrl: true},
					},
				},
			},
		},
	}
	if got := remoteToNativeMenu(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("remoteToNativeMenu =\n%+v\nwant\n%+v", got, want)
	}
}

func unixPair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	t.Helper()
	dir, err := os.MkdirTemp("", "ggvt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	addr := &net.UnixAddr{Name: filepath.Join(dir, "s"), Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan *net.UnixConn, 1)
	go func() {
		c, err := ln.AcceptUnix()
		if err == nil {
			accepted <- c
		}
	}()
	client, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	server := <-accepted
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})
	return server, client
}

func TestSessionMenuAndRequestsRoundTrip(t *testing.T) {
	var evBuf bytes.Buffer
	v := newSession(options{}, &events{w: &evBuf})
	fb := newFakeMenuBar()
	v.menu = fb

	c1Viewer, c1App := unixPair(t)

	a1 := &app{
		pid:  101,
		conn: remote.NewConn(c1Viewer),
		opts: appOptions(func(o *remote.OpenWindow) {
			o.TitlebarHidden = true
			o.TrafficLightsSet, o.TrafficLightsX, o.TrafficLightsY = true, 16, 14
		}),
	}
	v.attach(a1, true)
	app1Conn := remote.NewConn(c1App)

	// Send menu + dynamic item state updates + window requests from app 1.
	menuMsg := &remote.SetMenu{
		Items: []remote.MenuItem{
			{
				Title: "File",
				Items: []remote.MenuItem{
					{Title: "Save", ID: 7, Key: "s", Cmd: true, Enabled: true},
					{Title: "Dark", ID: 8, Checked: false, Enabled: true},
				},
			},
		},
	}
	if err := app1Conn.Send(menuMsg); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.UpdateMenuItem{ID: 7, SetEnabled: true, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.UpdateMenuItem{ID: 8, SetChecked: true, Checked: true}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetTray{
		Key:      1,
		Icon:     []byte{0x89, 'P', 'N', 'G'},
		Template: true,
		Title:    "Tray1",
		Tooltip:  "Tip1",
		Menu:     []remote.MenuItem{{Title: "Show", ID: 9, Enabled: true}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetTray{Key: 2, Title: "Tray2", ClickID: 10}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.RemoveTray{Key: 2}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetSize{WindowID: 1, Width: 640, Height: 480}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetPosition{WindowID: 1, X: 10, Y: 20}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetColorMode{Mode: uint8(ggwd.ColorModeDark)}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.SetDockIcon{Visible: false}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.WindowRequest{WindowID: 1, Request: remote.RequestStartDrag}); err != nil {
		t.Fatal(err)
	}
	if err := app1Conn.Send(&remote.WindowRequest{WindowID: 1, Request: remote.RequestTitlebarDoubleClick}); err != nil {
		t.Fatal(err)
	}

	// Wait until the reader goroutine has processed the last request (1 initial OpenWindow + 4 window msgs = 5).
	deadline := time.Now().Add(2 * time.Second)
	for {
		v.mu.Lock()
		got := len(v.req.winOps)
		v.mu.Unlock()
		if got == 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for requests; got %d winOps", got)
		}
		time.Sleep(5 * time.Millisecond)
	}

	v.mu.Lock()
	r := v.req
	v.req = requests{}
	v.mu.Unlock()

	o, ok := r.winOps[0].msg.(*remote.OpenWindow)
	if !ok || !o.TitlebarHidden || !o.TrafficLightsSet || o.TrafficLightsX != 16 || o.TrafficLightsY != 14 {
		t.Fatalf("winOps[0] = %#v, want OpenWindow with TitlebarHidden + TrafficLights(16,14)", r.winOps[0].msg)
	}
	sz, ok := r.winOps[1].msg.(*remote.SetSize)
	if !ok || sz.WindowID != 1 || sz.Width != 640 || sz.Height != 480 {
		t.Fatalf("winOps[1] = %#v", r.winOps[1].msg)
	}
	pos, ok := r.winOps[2].msg.(*remote.SetPosition)
	if !ok || pos.WindowID != 1 || pos.X != 10 || pos.Y != 20 {
		t.Fatalf("winOps[2] = %#v", r.winOps[2].msg)
	}
	if r.colorMode == nil || r.colorMode.Mode != uint8(ggwd.ColorModeDark) {
		t.Fatalf("colorMode = %+v", r.colorMode)
	}
	if r.dockIcon == nil || r.dockIcon.Visible {
		t.Fatalf("dockIcon = %+v", r.dockIcon)
	}
	if r.menu == nil || len(r.menuUpdates) != 2 {
		t.Fatalf("menu = %+v, updates = %d", r.menu, len(r.menuUpdates))
	}
	wr1, ok1 := r.winOps[3].msg.(*remote.WindowRequest)
	wr2, ok2 := r.winOps[4].msg.(*remote.WindowRequest)
	if !ok1 || !ok2 || wr1.Request != remote.RequestStartDrag || wr2.Request != remote.RequestTitlebarDoubleClick {
		t.Fatalf("window requests = %#v, %#v", r.winOps[3].msg, r.winOps[4].msg)
	}

	// Apply menu, trays & updates against fakeMenuBar as pump does.
	v.menu.Set(remoteToNativeMenu(r.menu.Items))
	v.applyTrays(r.trays)
	for _, u := range r.menuUpdates {
		if u.SetEnabled {
			v.menu.SetEnabled(u.ID, u.Enabled)
		}
		if u.SetChecked {
			v.menu.SetChecked(u.ID, u.Checked)
		}
	}
	if len(fb.sets) != 1 || len(fb.sets[0]) != 1 || fb.sets[0][0].Title != "File" {
		t.Fatalf("menu sets = %+v", fb.sets)
	}
	if fb.enabled[7] != false || fb.checked[8] != true {
		t.Fatalf("enabled=%v checked=%v", fb.enabled, fb.checked)
	}
	if len(fb.trays) != 1 || fb.trays[1].Title != "Tray1" || !fb.trays[1].Template || len(fb.trays[1].Menu) != 1 || fb.trays[1].Menu[0].ID != 9 {
		t.Fatalf("trays = %+v", fb.trays)
	}
	if !reflect.DeepEqual(fb.removedTrays, []int{2}) {
		t.Fatalf("removedTrays = %v, want [2]", fb.removedTrays)
	}
	// Reset clears remaining installed trays cleanly.
	v.clearTrays()
	if len(fb.trays) != 0 || !reflect.DeepEqual(fb.removedTrays, []int{2, 1}) {
		t.Fatalf("after clearTrays: trays=%+v removed=%v", fb.trays, fb.removedTrays)
	}

	// Menu click and AppEvent travel back to the attached app.
	received := make(chan remote.Message, 2)
	go func() {
		for range 2 {
			m, err := app1Conn.Receive()
			if err != nil {
				return
			}
			received <- m
		}
	}()
	v.menuSelected(7)
	v.sendAppEvent(remote.AppEvent{Kind: remote.AppEventReopen})

	m1 := <-received
	sel, ok := m1.(*remote.MenuSelected)
	if !ok || sel.ID != 7 {
		t.Fatalf("got %T (%+v), want *remote.MenuSelected{ID:7}", m1, m1)
	}
	m2 := <-received
	ae, ok := m2.(*remote.AppEvent)
	if !ok || ae.Kind != remote.AppEventReopen {
		t.Fatalf("got %T (%+v), want *remote.AppEvent{Kind:AppEventReopen}", m2, m2)
	}

	// Replacing app 1 with app 2 queues a reset and drops stale app 1 updates.
	v.request(a1, &remote.UpdateMenuItem{ID: 7, SetEnabled: true, Enabled: true})
	c2Viewer, c2App := unixPair(t)
	a2 := &app{pid: 202, conn: remote.NewConn(c2Viewer), opts: appOptions(func(o *remote.OpenWindow) {})}
	v.attach(a2, true)
	// A late request from the superseded app 1 must be ignored once app 2 is active.
	v.request(a1, &remote.SetTitle{WindowID: 1, Title: "stale"})

	v.mu.Lock()
	r2 := v.req
	v.req = requests{}
	v.mu.Unlock()
	if !r2.reset {
		t.Fatal("replacing app did not set reset")
	}
	if len(r2.menuUpdates) != 0 {
		t.Fatalf("replacing app kept stale menuUpdates: %+v", r2.menuUpdates)
	}
	for _, op := range r2.winOps {
		if st, ok := op.msg.(*remote.SetTitle); ok {
			t.Fatalf("stale app poisoned active requests with title %q", st.Title)
		}
	}

	// Closing app 2 detaches it and queues a reset.
	_ = c2App.Close()
	deadline = time.Now().Add(2 * time.Second)
	for {
		v.mu.Lock()
		detached := v.cur == nil && v.req.reset
		v.mu.Unlock()
		if detached {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for app 2 detach reset")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Clicking a menu item with no attached app is a safe no-op.
	v.menuSelected(7)
}

func TestSetAppHiddenSyncsLastOpts(t *testing.T) {
	hiddenOpts := appOptions(func(o *remote.OpenWindow) {
		o.Width, o.Height = 400, 300
		o.Hidden = true
	})
	last := hiddenOpts
	vw := &viewerWindow{lastOpts: &last, appHid: true}

	// Detach reset or error overlay shows the window and syncs lastOpts.Hidden.
	vw.setAppHidden(false)
	if vw.appHid || vw.lastOpts.Hidden {
		t.Fatalf("after setAppHidden(false): appHid=%v lastOpts.Hidden=%v, want both false", vw.appHid, vw.lastOpts.Hidden)
	}
	// A rebuilt app attaching with Hidden: true must hide the window again.
	var w fakeWindow
	planOptions(vw.lastOpts, &hiddenOpts, "app", false).apply(&w)
	if got := w.reset(); !reflect.DeepEqual(got, []string{"hide"}) {
		t.Fatalf("rebuilt Hidden:true after reveal = %q, want [hide]", got)
	}

	// Runtime RequestHide syncs lastOpts.Hidden = true so a visible re-attach shows it.
	visibleOpts := appOptions(func(o *remote.OpenWindow) {
		o.Width, o.Height = 400, 300
		o.Hidden = false
	})
	last2 := visibleOpts
	vw.lastOpts = &last2
	vw.setAppHidden(true)
	if !vw.appHid || !vw.lastOpts.Hidden {
		t.Fatalf("after setAppHidden(true): appHid=%v lastOpts.Hidden=%v, want both true", vw.appHid, vw.lastOpts.Hidden)
	}
	planOptions(vw.lastOpts, &visibleOpts, "app", false).apply(&w)
	if got := w.reset(); !reflect.DeepEqual(got, []string{"show"}) {
		t.Fatalf("rebuilt Hidden:false after RequestHide = %q, want [show]", got)
	}
}

func TestOverlay(t *testing.T) {
	const w, h = 1000, 800
	if img, _ := (&overlay{}).render(w, h, 2); img != nil {
		t.Error("no overlay drew something")
	}

	// Building is a small note in the top right corner.
	img, l := (&overlay{kind: overlayBuilding}).render(w, h, 2)
	if img == nil || !l.rect.In(image.Rect(w/2, 0, w, h/8)) || img.Rect.Size() != l.rect.Size() {
		t.Errorf("building: %v at %v", img.Rect, l.rect)
	}
	if !hasInk(img) {
		t.Error("building: nothing drawn")
	}

	// A failure's panel is at the bottom, no higher than its share of the
	// window, and scrolls when the output is longer.
	o := &overlay{kind: overlayBuildFailed, output: strings.Repeat("./main.go:1:2: undefined: x\n", 200), scroll: 1000}
	img, l = o.render(w, h, 2)
	if l.rect.Max.Y > h || l.rect.Dy() > int(h*panelMaxHeight) || l.rect.Dx() > w {
		t.Errorf("build-failed: the panel is at %v", l.rect)
	}
	if !l.scrollable() || l.lines != 200 || o.scroll != l.lines-l.rows {
		t.Errorf("build-failed: %d of %d lines from %d", l.rows, l.lines, o.scroll)
	}
	if !hasInk(img) {
		t.Error("build-failed: nothing drawn")
	}

	// A short one fits.
	o = &overlay{kind: overlayAppExited, status: "exit status 2", output: "panic: x\n"}
	_, l = o.render(w, h, 1)
	if l.scrollable() || l.lines != 1 || l.rect.Dy() > h/4 {
		t.Errorf("app-exited: %+v", l)
	}
}

func hasInk(img *image.RGBA) bool {
	if img == nil {
		return false
	}
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return true
		}
	}
	return false
}

func TestCleanAndWrapText(t *testing.T) {
	if got, want := cleanText("\x1b[31merror\x1b[0m:\r\n\tx\x00y\n\n"), "error:\n    xy"; got != want {
		t.Errorf("cleanText: %q, want %q", got, want)
	}
	if got, want := wrapText("abcdefg\n한글한글한", 3), []string{"abc", "def", "g", "한글한", "글한"}; !reflect.DeepEqual(got, want) {
		t.Errorf("wrapText: %q, want %q", got, want)
	}
	if got := wrapText("", 3); got != nil {
		t.Errorf("wrapText of nothing: %q", got)
	}
}

func TestSessionAppsMapCleansUpOnDetach(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	for i := range 5 {
		cViewer, cApp := unixPair(t)
		a := &app{pid: 1000 + i, conn: remote.NewConn(cViewer), opts: placeholder}
		v.attach(a, false)
		_ = cApp.Close()
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		v.mu.Lock()
		n := len(v.apps)
		v.mu.Unlock()
		if n == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("v.apps still has %d leaked entries after all apps detached", n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestAcceptHandshakesConcurrently(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	v.conns = make(chan *net.UnixConn, 2)
	go v.accept()
	t.Cleanup(func() {
		close(v.conns)
		v.detachAll()
	})

	// First connection stalls without sending Hello.
	stalledViewer, stalledApp := unixPair(t)
	defer stalledApp.Close()
	v.conns <- stalledViewer

	// Second connection completes the handshake immediately and must attach
	// without waiting for handshakeTimeout on the first.
	goodViewer, goodApp := unixPair(t)
	v.conns <- goodViewer

	conn := remote.NewConn(goodApp)
	if _, err := conn.Receive(); err != nil { // Welcome
		t.Fatalf("receiving Welcome: %v", err)
	}
	if err := conn.Send(&remote.Hello{Version: remote.Version, PID: 4242}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Receive(); err != nil { // Monitors
		t.Fatalf("receiving Monitors: %v", err)
	}
	if _, err := conn.Receive(); err != nil { // SystemColorMode
		t.Fatalf("receiving SystemColorMode: %v", err)
	}
	if err := conn.Send(&placeholder); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		v.mu.Lock()
		cur := v.cur
		v.mu.Unlock()
		if cur != nil && cur.pid == 4242 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("stalled connection blocked subsequent app handshake")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestPendingBatchCapturesShmSnapshot(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	cViewer, cApp := unixPair(t)
	a := &app{pid: 555, conn: remote.NewConn(cViewer), opts: placeholder}
	shm1 := []byte("first-shm")
	shm2 := []byte("second-shm")
	a.shm = shm1
	v.attach(a, false)

	appConn := remote.NewConn(cApp)
	if err := appConn.Send(&remote.Batch{Seq: 1, Offset: 0, Length: 5}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		a.mu.Lock()
		n := len(a.pending)
		a.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for batch 1")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Simulate shm replacement before replay drains pending.
	a.mu.Lock()
	a.oldShm = append(a.oldShm, a.shm)
	a.shm = shm2
	a.mu.Unlock()

	if err := appConn.Send(&remote.Batch{Seq: 2, Offset: 0, Length: 6}); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for {
		a.mu.Lock()
		n := len(a.pending)
		a.mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for batch 2")
		}
		time.Sleep(5 * time.Millisecond)
	}

	a.mu.Lock()
	p0, p1 := a.pending[0], a.pending[1]
	a.mu.Unlock()
	if string(p0.shm) != "first-shm" || string(p1.shm) != "second-shm" {
		t.Fatalf("pending shm snapshots = (%q, %q), want (first-shm, second-shm)", p0.shm, p1.shm)
	}
	_ = cApp.Close()
}

func TestRememberDebouncesStateSaves(t *testing.T) {
	dir := t.TempDir()
	v := newSession(options{project: "/proj"}, &events{w: &bytes.Buffer{}})
	v.statePath = statePath(dir, "/proj")
	v.saveDelay = 30 * time.Millisecond
	defer v.quit()

	v.remember(func(g *geometry) { *g = geometry{X: 1, Y: 2, Width: 300, Height: 200} })
	v.remember(func(g *geometry) { *g = geometry{X: 10, Y: 20, Width: 640, Height: 480} })

	deadline := time.Now().Add(2 * time.Second)
	for {
		if got, ok := loadState(v.statePath, "/proj"); ok && got == (geometry{X: 10, Y: 20, Width: 640, Height: 480}) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("debounced remember did not persist final geometry")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestParseCommandWindowID(t *testing.T) {
	cases := []struct {
		line string
		want command
	}{
		{
			`{"type":"debug-dump","path":"/tmp/w2.png","window_id":2}`,
			command{Type: cmdDebugDump, Path: "/tmp/w2.png", WindowID: 2},
		},
		{
			`{"type":"debug-window","action":"close","window_id":3}`,
			command{Type: cmdDebugWindow, Action: "close", WindowID: 3},
		},
		{
			`{"type":"debug-input","window_id":2,"input":{"kind":5,"key":67,"pressed":true}}`,
			command{Type: cmdDebugInput, WindowID: 2, Input: &remote.Input{Kind: remote.InputKey, Key: 67, Pressed: true}},
		},
	}
	for _, tc := range cases {
		got, err := parseCommand([]byte(tc.line), true)
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("parseCommand(%s) = %+v, %v; want %+v", tc.line, got, err, tc.want)
		}
	}
}

func TestStateMonitorPersistence(t *testing.T) {
	dir := t.TempDir()
	p := statePath(dir, "/proj/multi")
	g := geometry{X: 100, Y: 50, Width: 900, Height: 600, Monitor: "display-2"}
	if err := saveState(p, "/proj/multi", g); err != nil {
		t.Fatal(err)
	}
	got, ok := loadState(p, "/proj/multi")
	if !ok || got != g {
		t.Fatalf("loadState = %+v, %t; want %+v, true", got, ok, g)
	}
}

func TestMatchReusablePriority(t *testing.T) {
	t.Run("placeholder mainWin claimed by first window even with Identity", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		ph := &viewerWindow{title: "ggviewer", lastOpts: nil}
		v.mainWin = ph
		v.reusable = []*viewerWindow{ph}

		got := v.matchReusable(&remote.OpenWindow{WindowID: 1, Identity: "main", Title: "App"}, true)
		if got != ph {
			t.Fatalf("got %p, want placeholder %p", got, ph)
		}
	})

	t.Run("Identity priority and no hijacking of Identity-keyed mainWin", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		optsMain := placeholder
		optsInsp := placeholder
		mainW := &viewerWindow{identity: "main", title: "Main", lastOpts: &optsMain}
		inspW := &viewerWindow{identity: "inspector", title: "Inspector", lastOpts: &optsInsp}
		v.mainWin = mainW
		v.reusable = []*viewerWindow{mainW, inspW}

		// Exact Identity match wins even for non-first window.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 2, Identity: "inspector", Title: "Renamed"}, false); got != inspW {
			t.Fatalf("Identity match got %p, want inspW %p", got, inspW)
		}
		// Different non-empty Identity does NOT hijack mainW.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 1, Identity: "other", Title: "Main"}, true); got != nil {
			t.Fatalf("different Identity hijacked %p, want nil", got)
		}
		// Empty Identity does NOT hijack Identity-keyed mainW even on isFirst=true.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 1, Identity: "", Title: "Main"}, true); got != nil {
			t.Fatalf("empty Identity hijacked Identity-keyed mainWin %p, want nil", got)
		}
	})

	t.Run("empty Identity claims mainWin first then Title match", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		opts1 := placeholder
		opts2 := placeholder
		opts3 := placeholder
		mainW := &viewerWindow{identity: "", title: "OldMain", lastOpts: &opts1}
		toolW := &viewerWindow{identity: "", title: "Tools", lastOpts: &opts2}
		keyedW := &viewerWindow{identity: "palette", title: "Palette", lastOpts: &opts3}
		v.mainWin = mainW
		v.reusable = []*viewerWindow{mainW, toolW, keyedW}

		// First window with empty Identity claims mainW even if title changed.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 1, Title: "NewMain"}, true); got != mainW {
			t.Fatalf("first empty-Identity window got %p, want mainW %p", got, mainW)
		}
		// Secondary window with empty Identity matches exact Title among empty-Identity candidates.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 2, Title: "Tools"}, false); got != toolW {
			t.Fatalf("title fallback got %p, want toolW %p", got, toolW)
		}
		// Empty Identity must not match a keyed reusable window by title.
		if got := v.matchReusable(&remote.OpenWindow{WindowID: 3, Title: "Palette"}, false); got != nil {
			t.Fatalf("empty Identity matched keyed window %p, want nil", got)
		}
	})
}

func TestParkStaleWindowsIdempotentAndAttachClearsCloseSecondary(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	a1 := &app{pid: 1}
	a2 := &app{pid: 2}
	opts := placeholder
	opts.MousePassthrough = true
	w1 := &viewerWindow{owner: a1, id: 1, lastOpts: &opts}
	w2 := &viewerWindow{owner: a2, id: 2}
	v.wins[1] = w1
	v.wins[2] = w2

	v.parkStaleWindows(a2)
	v.parkStaleWindows(a2) // second call must be a no-op

	if _, ok := v.wins[1]; ok {
		t.Fatal("stale window 1 still in v.wins")
	}
	if w1.owner != nil || w1.id != 0 {
		t.Fatalf("stale window 1 not unbound: owner=%v id=%d", w1.owner, w1.id)
	}
	if w1.lastOpts.MousePassthrough {
		t.Fatal("stale window 1 kept MousePassthrough=true")
	}
	if len(v.reusable) != 1 || v.reusable[0] != w1 {
		t.Fatalf("reusable = %v, want [w1]", v.reusable)
	}
	if v.wins[2] != w2 || w2.owner != a2 || w2.id != 2 {
		t.Fatal("active window 2 was disturbed by parkStaleWindows")
	}

	// noteClosed without user close asks closeSecondary; attaching a new app clears it.
	c1Viewer, c1App := unixPair(t)
	defer c1App.Close()
	a1.conn = remote.NewConn(c1Viewer)
	v.mu.Lock()
	v.cur = a1
	clear(v.closeAskedIDs)
	v.mu.Unlock()

	v.noteClosed(a1)
	v.mu.Lock()
	gotCloseSec, gotClose := v.req.closeSecondary, v.req.close
	v.mu.Unlock()
	if !gotCloseSec || gotClose {
		t.Fatalf("App.Quit noteClosed: closeSecondary=%t close=%t, want true, false", gotCloseSec, gotClose)
	}

	c2Viewer, c2App := unixPair(t)
	defer c2App.Close()
	a2.conn = remote.NewConn(c2Viewer)
	a2.opts = placeholder
	v.attach(a2, true)
	v.mu.Lock()
	afterAttach := v.req.closeSecondary
	v.mu.Unlock()
	if afterAttach {
		t.Fatal("attach did not clear stale closeSecondary from previous app")
	}

	// Closing a secondary window via [X] records closeAskedIDs[2], and receiving
	// CloseWindow{2} clears it so a later App.Quit (Closed) does NOT close the viewer.
	vw2 := &viewerWindow{owner: a2, id: 2}
	if !v.askClose(vw2) {
		t.Fatal("askClose(vw2) returned false")
	}
	v.request(a2, &remote.CloseWindow{WindowID: 2})
	v.noteClosed(a2)
	v.mu.Lock()
	gotCloseSec, gotClose = v.req.closeSecondary, v.req.close
	v.mu.Unlock()
	if !gotCloseSec || gotClose {
		t.Fatalf("App.Quit after secondary [X] CloseWindow: closeSecondary=%t close=%t, want true, false", gotCloseSec, gotClose)
	}

	// When user requested close on a bound window that did not send CloseWindow
	// (last window [X] or [X] -> App.Quit), noteClosed sets close=true.
	vw1 := &viewerWindow{owner: a2, id: 1}
	if !v.askClose(vw1) {
		t.Fatal("askClose(vw1) returned false")
	}
	v.noteClosed(a2)
	v.mu.Lock()
	gotClose = v.req.close
	v.mu.Unlock()
	if !gotClose {
		t.Fatal("user-initiated noteClosed did not set close=true")
	}
}

func TestReviewRegressions(t *testing.T) {
	t.Run("matchReusable matches initial lastOpts.Title after runtime SetTitle", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		initOpts := placeholder
		initOpts.Title = "Inspector"
		vw := &viewerWindow{title: "Inspector — main.go", lastOpts: &initOpts}
		v.reusable = []*viewerWindow{vw}

		if got := v.matchReusable(&remote.OpenWindow{WindowID: 2, Title: "Inspector"}, false); got != vw {
			t.Fatalf("matchReusable after runtime SetTitle = %p, want %p", got, vw)
		}
	})

	t.Run("notePresented for superseded app does not clear overlay or reap timer", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		a1 := &app{pid: 1}
		a2 := &app{pid: 2}
		v.mu.Lock()
		v.cur = a2
		v.ov = overlay{kind: overlayBuilding}
		v.armReapLocked(a2, time.Hour)
		v.mu.Unlock()
		defer v.quit()

		v.notePresented(a1)
		v.mu.Lock()
		ovKind := v.ov.kind
		reapApp := v.reapApp
		v.mu.Unlock()
		if ovKind != overlayBuilding {
			t.Fatalf("superseded notePresented cleared overlay: got %v", ovKind)
		}
		if reapApp != a2 {
			t.Fatalf("superseded notePresented cancelled a2 reapTimer: reapApp=%v", reapApp)
		}
	})

	t.Run("forward drops input from stale owner between attach and pump", func(t *testing.T) {
		v := newSession(options{}, &events{w: &bytes.Buffer{}})
		cViewer, cApp := unixPair(t)
		defer cApp.Close()
		a1 := &app{pid: 1}
		a2 := &app{pid: 2, conn: remote.NewConn(cViewer)}
		v.mu.Lock()
		v.cur = a2
		v.mu.Unlock()

		v.forward(a1, remote.Input{WindowID: 1, Kind: remote.InputKey, Key: int(ggwd.KeyA), Pressed: true})
		// Nothing should be sent on a2's connection.
		_ = cApp.SetReadDeadline(time.Now().Add(40 * time.Millisecond))
		buf := make([]byte, 16)
		if n, err := cApp.Read(buf); err == nil && n > 0 {
			t.Fatalf("stale owner input leaked %d bytes to active app a2", n)
		}
	})

	t.Run("planOptions uses SetPositionOn when MonitorID is set", func(t *testing.T) {
		oldFind := findMonitor
		var dummy ggwd.Monitor
		findMonitor = func(id string) *ggwd.Monitor {
			if id == "mon-2" {
				return &dummy
			}
			return nil
		}
		defer func() { findMonitor = oldFind }()

		next := appOptions(func(o *remote.OpenWindow) {
			o.Width, o.Height = 400, 300
			o.PositionSet, o.X, o.Y = true, 50, 60
			o.MonitorID = "mon-2"
		})
		var w fakeWindow
		planOptions(nil, &next, "app", false).apply(&w)
		got := w.reset()
		if !slices.Contains(got, "position-on [50,60]") {
			t.Fatalf("planOptions with MonitorID calls = %q, want position-on [50,60]", got)
		}
	})
}

func TestPromoteMainWinPreservesPersistGeomAndSkipsExcluded(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	// Fake non-nil distinct *ggwd.Window pointers aren't safe to dereference for RequestFrame,
	// so test promoteMainWin selection when win == nil vs non-nil exclusion cleanly via nil wins
	// and verify persistGeom on mainWin is never transferred.
	mainW := &viewerWindow{id: 1, persistGeom: true}
	secW := &viewerWindow{id: 2, persistGeom: false}
	v.mainWin = mainW
	v.wins[1] = mainW
	v.wins[2] = secW

	// With nil native handles, promoteMainWin skips nil handles and clears mainWin without panic.
	v.promoteMainWin(mainW)
	if v.mainWin != nil {
		t.Fatalf("promoteMainWin with nil native handles picked %+v, want nil", v.mainWin)
	}
	if secW.persistGeom {
		t.Fatal("persistGeom was transferred to secondary window")
	}
}

func TestPumpWinOpsElidesOpenAndCloseInSamePump(t *testing.T) {
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	cur := &app{pid: 99}
	v.pumpWinOps(cur, []winReq{
		{app: cur, msg: &remote.OpenWindow{WindowID: 7, Title: "Transient", Width: 200, Height: 100}},
		{app: cur, msg: &remote.UpdateWindow{WindowID: 7, Options: remote.OpenWindow{WindowID: 7, Title: "StillTransient"}}},
		{app: cur, msg: &remote.CloseWindow{WindowID: 7}},
	})
	if _, ok := v.wins[7]; ok {
		t.Fatal("elided window 7 was registered in v.wins")
	}
	if _, closed := v.closedIDs[7]; !closed {
		t.Fatal("elided window 7 was not recorded in closedIDs")
	}
}

func TestCommandQuitSynchronous(t *testing.T) {
	dir := t.TempDir()
	v := newSession(options{project: "/proj"}, &events{w: &bytes.Buffer{}})
	v.statePath = statePath(dir, "/proj")
	v.saveDelay = time.Hour
	v.remember(func(g *geometry) { *g = geometry{X: 1, Y: 2, Width: 300, Height: 200} })

	a := &app{pid: 77}
	v.mu.Lock()
	v.cur = a
	v.armReapLocked(a, time.Hour)
	v.mu.Unlock()

	// cmdQuit must synchronously close quitting, set req.close, and stop timers
	// without spawning a background goroutine.
	v.command(command{Type: cmdQuit})

	select {
	case <-v.quitting:
	default:
		t.Fatal("cmdQuit did not synchronously close v.quitting")
	}
	v.mu.Lock()
	reqClose := v.req.close
	saveTimer := v.saveTimer
	reapTimer := v.reapTimer
	reapApp := v.reapApp
	v.mu.Unlock()
	if !reqClose {
		t.Fatal("cmdQuit did not synchronously set v.req.close")
	}
	if saveTimer != nil || reapTimer != nil || reapApp != nil {
		t.Fatalf("cmdQuit left timers active: saveTimer=%v reapTimer=%v reapApp=%v", saveTimer, reapTimer, reapApp)
	}

	// Repeated cmdQuit and quit() must be idempotent.
	v.command(command{Type: cmdQuit})
	v.quit()
}

func TestSessionSaveStateConcurrent(t *testing.T) {
	dir := t.TempDir()
	v1 := newSession(options{project: "/proj-1"}, &events{w: &bytes.Buffer{}})
	v1.statePath = statePath(dir, "/proj-1")
	v1.saveDelay = time.Hour
	defer v1.quit()

	v2 := newSession(options{project: "/proj-2"}, &events{w: &bytes.Buffer{}})
	v2.statePath = statePath(dir, "/proj-2")
	v2.saveDelay = time.Hour
	defer v2.quit()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 5 {
				g := geometry{X: float64(i * 10), Y: float64(j * 10), Width: 640 + float64(i), Height: 480 + float64(j)}
				v1.remember(func(dst *geometry) { *dst = g })
				v1.saveState()
				v2.remember(func(dst *geometry) { *dst = g })
				v2.saveState()
			}
		})
	}
	wg.Wait()

	final1 := geometry{X: 100, Y: 200, Width: 800, Height: 600}
	final2 := geometry{X: 300, Y: 400, Width: 1024, Height: 768}
	v1.remember(func(dst *geometry) { *dst = final1 })
	v2.remember(func(dst *geometry) { *dst = final2 })
	v1.saveState()
	v2.saveState()

	if got, ok := loadState(v1.statePath, "/proj-1"); !ok || got != final1 {
		t.Fatalf("v1 loadState = (%+v, %t), want (%+v, true)", got, ok, final1)
	}
	if got, ok := loadState(v2.statePath, "/proj-2"); !ok || got != final2 {
		t.Fatalf("v2 loadState = (%+v, %t), want (%+v, true)", got, ok, final2)
	}
}

func TestInitialWindowOptionsAndPlanOptionsIdentity(t *testing.T) {
	saved := geometry{X: 11, Y: 22, Width: 900, Height: 700}

	unnamed := appOptions(func(o *remote.OpenWindow) {
		o.Width, o.Height = 400, 300
		o.PositionSet, o.X, o.Y = true, 50, 60
	})
	wo, useSaved := initialWindowOptions(&unnamed, saved, true)
	if !useSaved || wo.Width != 900 || wo.Height != 700 || wo.Position == nil || wo.Position.X != 11 || wo.Position.Y != 22 {
		t.Fatalf("unnamed initialWindowOptions = useSaved=%v wo=%+v, want saved 900x700 (11,22)", useSaved, wo)
	}

	named := appOptions(func(o *remote.OpenWindow) {
		o.Identity = "editor"
		o.Width, o.Height = 400, 300
		o.PositionSet, o.X, o.Y = true, 50, 60
	})
	wo, useSaved = initialWindowOptions(&named, saved, true)
	if useSaved || wo.Width != 400 || wo.Height != 300 || wo.Position == nil || wo.Position.X != 50 || wo.Position.Y != 60 {
		t.Fatalf("named initialWindowOptions = useSaved=%v wo=%+v, want app 400x300 (50,60)", useSaved, wo)
	}

	// Claiming a restored placeholder window with a named window must honor
	// the named window's geometry instead of keeping the viewer's generic cache.
	var fw fakeWindow
	planOptions(nil, &named, "ggviewer", true).apply(&fw)
	got := fw.reset()
	if !slices.Contains(got, "size [400,300]") || !slices.Contains(got, "position [50,60]") {
		t.Fatalf("named planOptions(restored=true) calls = %q, want size [400,300] and position [50,60]", got)
	}
}

func TestViewerShowContextMenuForwarding(t *testing.T) {
	c1, c2 := unixPair(t)
	defer c1.Close()
	defer c2.Close()

	fb := newFakeMenuBar()
	fb.popupFn = func(_ *ggwd.Window, x, y float64, items []nativemenu.Item) (int, bool) {
		if x != 15 || y != 25 || len(items) != 1 || items[0].ID != 7 {
			t.Errorf("popup args = (%.0f,%.0f) items=%+v", x, y, items)
		}
		return 7, true
	}

	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	v.menu = fb
	v.runOnMain = func(fn func()) { fn() }

	a := &app{pid: 1, conn: remote.NewConn(c1)}
	v.cur = a
	vw := &viewerWindow{owner: a, id: 2}
	v.wins[2] = vw
	peer := remote.NewConn(c2)

	v.handleShowContextMenu(a, &remote.ShowContextMenu{
		WindowID: 2,
		Seq:      9,
		X:        15,
		Y:        25,
		Items:    []remote.MenuItem{{Title: "Copy", ID: 7, Enabled: true}},
	})
	m, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	res, ok := m.(*remote.ContextMenuResult)
	if !ok || res.Seq != 9 || res.ActionID != 7 || !res.Supported {
		t.Fatalf("ContextMenuResult = %#v, want Seq=9 ActionID=7 Supported=true", m)
	}

	// WindowID=0 and unowned/missing windows must return Supported=false.
	for _, tc := range []struct {
		winID uint32
		seq   uint64
	}{
		{0, 10},
		{99, 11},
	} {
		v.handleShowContextMenu(a, &remote.ShowContextMenu{WindowID: tc.winID, Seq: tc.seq})
		m, err = peer.Receive()
		if err != nil {
			t.Fatalf("Receive(win=%d): %v", tc.winID, err)
		}
		res, ok = m.(*remote.ContextMenuResult)
		if !ok || res.Seq != tc.seq || res.Supported {
			t.Fatalf("ContextMenuResult(win=%d) = %#v, want Supported=false", tc.winID, m)
		}
	}
}

type fakeDialogHost struct {
	fn func(win *ggwd.Window, ok bool, m *remote.ShowDialog) remote.DialogResult
}

func (f fakeDialogHost) ShowDialog(onMain func(func()), resolve func() (*ggwd.Window, bool), m *remote.ShowDialog) remote.DialogResult {
	var res remote.DialogResult
	onMain(func() {
		win, ok := resolve()
		res = f.fn(win, ok, m)
	})
	return res
}

func TestViewerShowDialogForwarding(t *testing.T) {
	c1, c2 := unixPair(t)
	defer c1.Close()
	defer c2.Close()

	stub := &platform.StubFilePicker{Paths: []string{"/tmp/chosen.txt"}, Button: 1}
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	v.runOnMain = func(fn func()) { fn() }
	v.dialogs = fakeDialogHost{fn: func(_ *ggwd.Window, ok bool, m *remote.ShowDialog) remote.DialogResult {
		if !ok {
			return remote.DialogResult{Seq: m.Seq, Status: remote.DialogError, Error: "window not found"}
		}
		return runDialogRequest(stub, m)
	}}

	a := &app{pid: 2, conn: remote.NewConn(c1)}
	v.cur = a
	v.wins[3] = &viewerWindow{owner: a, id: 3}
	peer := remote.NewConn(c2)

	// Window-owned file dialog.
	v.handleShowDialog(a, &remote.ShowDialog{
		WindowID: 3,
		Seq:      1,
		Kind:     remote.DialogOpenFile,
		Title:    "Pick",
		Filters:  []remote.DialogFilter{{Name: "Text", Extensions: []string{"txt"}}},
	})
	m, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(file): %v", err)
	}
	res := m.(*remote.DialogResult)
	if res.Seq != 1 || res.Status != remote.DialogOK || !slices.Equal(res.Paths, []string{"/tmp/chosen.txt"}) {
		t.Fatalf("DialogResult(file) = %+v", res)
	}

	// Unowned message dialog (WindowID=0).
	v.handleShowDialog(a, &remote.ShowDialog{
		WindowID:    0,
		Seq:         2,
		Kind:        remote.DialogMessage,
		MessageKind: remote.DialogMessageQuestion,
		Title:       "Confirm",
		Buttons:     []string{"Yes", "No"},
	})
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(msg): %v", err)
	}
	res = m.(*remote.DialogResult)
	if res.Seq != 2 || res.Status != remote.DialogOK || res.Button != 1 {
		t.Fatalf("DialogResult(msg) = %+v", res)
	}

	// Cancel status mapping.
	stub.Err = platform.ErrCanceled
	v.handleShowDialog(a, &remote.ShowDialog{WindowID: 3, Seq: 3, Kind: remote.DialogPickFolder})
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(cancel): %v", err)
	}
	if res = m.(*remote.DialogResult); res.Seq != 3 || res.Status != remote.DialogCanceled {
		t.Fatalf("DialogResult(cancel) = %+v", res)
	}

	// Missing window returns DialogError.
	stub.Err = nil
	v.handleShowDialog(a, &remote.ShowDialog{WindowID: 99, Seq: 4, Kind: remote.DialogOpenFile})
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(missing): %v", err)
	}
	if res = m.(*remote.DialogResult); res.Seq != 4 || res.Status != remote.DialogError {
		t.Fatalf("DialogResult(missing) = %+v", res)
	}

	// Concurrent ShowDialog calls must be serialized so modal sheets never overlap.
	entered := make(chan struct{})
	release := make(chan struct{})
	var (
		inFlight int
		maxSeen  int
		serMu    sync.Mutex
	)
	v.dialogs = fakeDialogHost{fn: func(_ *ggwd.Window, _ bool, m *remote.ShowDialog) remote.DialogResult {
		serMu.Lock()
		inFlight++
		if inFlight > maxSeen {
			maxSeen = inFlight
		}
		first := m.Seq == 10
		serMu.Unlock()
		if first {
			close(entered)
			<-release
		}
		serMu.Lock()
		inFlight--
		serMu.Unlock()
		return remote.DialogResult{Seq: m.Seq, Status: remote.DialogOK, Button: int32(m.Seq)}
	}}
	var wg sync.WaitGroup
	wg.Go(func() { v.handleShowDialog(a, &remote.ShowDialog{WindowID: 3, Seq: 10, Kind: remote.DialogMessage}) })
	<-entered
	wg.Go(func() { v.handleShowDialog(a, &remote.ShowDialog{WindowID: 3, Seq: 11, Kind: remote.DialogMessage}) })
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	r1, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(serial 1): %v", err)
	}
	r2, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(serial 2): %v", err)
	}
	if maxSeen != 1 {
		t.Fatalf("max concurrent ShowDialog = %d, want 1", maxSeen)
	}
	if r1.(*remote.DialogResult).Seq != 10 || r2.(*remote.DialogResult).Seq != 11 {
		t.Fatalf("serialized dialog results = %+v, %+v", r1, r2)
	}
}

type fakeFileDragHost struct {
	fn func(win *ggwd.Window, paths []string, icon image.Image, onEnd func(bool)) error
}

func (f fakeFileDragHost) Start(win *ggwd.Window, paths []string, icon image.Image, onEnd func(bool)) error {
	return f.fn(win, paths, icon, onEnd)
}

func TestViewerStartFileDragForwarding(t *testing.T) {
	c1, c2 := unixPair(t)
	defer c1.Close()
	defer c2.Close()

	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	v.runOnMain = func(fn func()) { fn() }

	a := &app{pid: 3, conn: remote.NewConn(c1)}
	v.cur = a
	v.wins[1] = &viewerWindow{owner: a, id: 1}
	peer := remote.NewConn(c2)

	// Encode a tiny valid PNG icon.
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.SetRGBA(0, 0, color.RGBA{0xff, 0, 0, 0xff})
	var iconBuf bytes.Buffer
	if err := png.Encode(&iconBuf, img); err != nil {
		t.Fatal(err)
	}

	// Immediate onEnd inside Start must still send FileDragStarted BEFORE FileDragEnded.
	v.drags = fakeFileDragHost{fn: func(_ *ggwd.Window, paths []string, icon image.Image, onEnd func(bool)) error {
		if !slices.Equal(paths, []string{"/tmp/a.txt"}) || icon == nil || icon.Bounds().Dx() != 2 {
			return errors.New("bad drag args")
		}
		onEnd(true)
		return nil
	}}
	v.handleStartFileDrag(a, &remote.StartFileDrag{
		WindowID: 1,
		Seq:      5,
		Paths:    []string{"/tmp/a.txt"},
		IconPNG:  iconBuf.Bytes(),
	})
	m1, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(started): %v", err)
	}
	st, ok := m1.(*remote.FileDragStarted)
	if !ok || st.Seq != 5 || st.Status != remote.FileDragOK {
		t.Fatalf("first message = %#v, want FileDragStarted OK", m1)
	}
	m2, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(ended): %v", err)
	}
	ed, ok := m2.(*remote.FileDragEnded)
	if !ok || ed.Seq != 5 || !ed.Dropped {
		t.Fatalf("second message = %#v, want FileDragEnded Dropped=true", m2)
	}

	// Error status mapping.
	v.drags = fakeFileDragHost{fn: func(*ggwd.Window, []string, image.Image, func(bool)) error {
		return filedrag.ErrNoDragGesture
	}}
	v.handleStartFileDrag(a, &remote.StartFileDrag{WindowID: 1, Seq: 6, Paths: []string{"/tmp/a.txt"}})
	m3, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(nogesture): %v", err)
	}
	if st = m3.(*remote.FileDragStarted); st.Seq != 6 || st.Status != remote.FileDragNoGesture {
		t.Fatalf("FileDragStarted(nogesture) = %+v", st)
	}
}

type fakeAXBridge struct {
	mu        sync.Mutex
	active    bool
	act       func(a11y.NodeID, a11y.Action)
	onQuery   func()
	published []*a11y.SemTree
	notices   [][]a11y.Announcement
	always    []bool
	resets    int
	closed    bool
}

func (f *fakeAXBridge) Start(act func(a11y.NodeID, a11y.Action), _ a11y.Mode) {
	f.mu.Lock()
	f.act = act
	f.mu.Unlock()
}
func (f *fakeAXBridge) SetWindow(*ggwd.Window) {}
func (f *fakeAXBridge) SetOnQuery(fn func()) {
	f.mu.Lock()
	f.onQuery = fn
	f.mu.Unlock()
}
func (f *fakeAXBridge) PollActive() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}
func (f *fakeAXBridge) PollActiveNow() bool {
	return f.PollActive()
}
func (f *fakeAXBridge) Publish(t *a11y.SemTree, notices []a11y.Announcement, always bool) {
	f.mu.Lock()
	f.published = append(f.published, t)
	f.notices = append(f.notices, notices)
	f.always = append(f.always, always)
	f.mu.Unlock()
}
func (f *fakeAXBridge) Reset() {
	f.mu.Lock()
	f.resets++
	f.mu.Unlock()
}
func (f *fakeAXBridge) Close() {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
}

func TestViewerSemanticsBridging(t *testing.T) {
	c1, c2 := unixPair(t)
	defer c1.Close()
	defer c2.Close()

	fax := &fakeAXBridge{active: true}
	v := newSession(options{}, &events{w: &bytes.Buffer{}})
	v.newAX = func() axBridge { return fax }

	a := &app{pid: 4, conn: remote.NewConn(c1)}
	v.cur = a
	vw := &viewerWindow{owner: a, id: 1}
	v.wins[1] = vw
	v.initWindowAX(vw)
	vw.setAXBinding(a, 1)
	peer := remote.NewConn(c2)

	// Transition false -> true emits SemanticsWanted(true); repeat poll is deduplicated.
	v.syncSemanticsWanted(vw)
	v.syncSemanticsWanted(vw)
	m, err := peer.Receive()
	if err != nil {
		t.Fatalf("Receive(wanted true): %v", err)
	}
	if sw, ok := m.(*remote.SemanticsWanted); !ok || sw.WindowID != 1 || !sw.Active {
		t.Fatalf("SemanticsWanted(true) = %#v", m)
	}

	// SetSemantics decodes and publishes into vw.ax.
	tree := a11y.Build([]a11y.SemNode{
		{
			Parent: -1,
			ID:     a11y.NodeID{ID: "ok", Role: a11y.RoleButton, Rect: a11y.Rct(a11y.Pt(1, 2), a11y.Sz(50, 20))},
			Node:   a11y.Node{Role: a11y.RoleButton, Name: "OK", Actions: a11y.ActionPress},
			Rect:   a11y.Rct(a11y.Pt(1, 2), a11y.Sz(50, 20)),
			Full:   a11y.Rct(a11y.Pt(1, 2), a11y.Sz(50, 20)),
		},
	}, 0)
	snap := a11y.EncodeSnapshot(tree, []a11y.Announcement{{Text: "Hi", Politeness: a11y.Polite}}, []uint64{42}, false)
	v.applySetSemantics(&remote.SetSemantics{WindowID: 1, Data: snap})
	fax.mu.Lock()
	if len(fax.published) != 1 || fax.published[0].Len() != 1 || fax.published[0].At(0).ID.ID != uint64(42) || len(fax.notices[0]) != 1 {
		fax.mu.Unlock()
		t.Fatalf("published mismatch: len=%d", len(fax.published))
	}
	actFn := fax.act
	decID := fax.published[0].At(0).ID
	fax.mu.Unlock()

	// Invoking an accessibility action sends PerformAction to the bound app.
	actFn(decID, a11y.Action{Kind: a11y.ActionPress})
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(action): %v", err)
	}
	pa, ok := m.(*remote.PerformAction)
	if !ok || pa.WindowID != 1 {
		t.Fatalf("PerformAction = %#v", m)
	}
	tok, _, act, err := a11y.DecodeAction(pa.Data)
	if err != nil || tok != 42 || act.Kind != a11y.ActionPress {
		t.Fatalf("DecodeAction = tok=%d act=%+v err=%v", tok, act, err)
	}

	// Transition true -> false emits SemanticsWanted(false).
	fax.mu.Lock()
	fax.active = false
	fax.mu.Unlock()
	v.syncSemanticsWanted(vw)
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(wanted false): %v", err)
	}
	if sw, ok := m.(*remote.SemanticsWanted); !ok || sw.WindowID != 1 || sw.Active {
		t.Fatalf("SemanticsWanted(false) = %#v", m)
	}

	// OS accessibility query on an idle window triggers requestAXSync -> pump -> SemanticsWanted(true).
	fax.mu.Lock()
	fax.active = true
	qfn := fax.onQuery
	fax.mu.Unlock()
	if qfn == nil {
		t.Fatal("initWindowAX did not install SetOnQuery hook")
	}
	qfn()
	v.pump()
	m, err = peer.Receive()
	if err != nil {
		t.Fatalf("Receive(wanted via onQuery): %v", err)
	}
	if sw, ok := m.(*remote.SemanticsWanted); !ok || sw.WindowID != 1 || !sw.Active {
		t.Fatalf("SemanticsWanted(via onQuery) = %#v", m)
	}

	// Parking stale windows resets vw.ax and clears its binding.
	v.parkStaleWindows(nil)
	fax.mu.Lock()
	resets := fax.resets
	fax.mu.Unlock()
	if resets != 1 || vw.axWanted {
		t.Fatalf("after parkStaleWindows: resets=%d axWanted=%v", resets, vw.axWanted)
	}
}
