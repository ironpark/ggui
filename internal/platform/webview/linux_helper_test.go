//go:build linux

package webview

import (
	"context"
	"errors"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ggstaxx/ggfx"
	"golang.org/x/sys/unix"
)

func TestWPECopyAndAck(t *testing.T) {
	a, b, err := newUnixIPCConnPair()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	defer b.Close()
	b.uc.SetDeadline(time.Now().Add(time.Second))
	var refs, imports int
	data := []byte{1, 2, 3, 4}
	libs := &wpeLibs{
		gObjectRef:        func(v uintptr) uintptr { refs++; return v },
		gObjectUnref:      func(uintptr) { refs-- },
		wpeBufferGetWidth: func(uintptr) int32 { return 1 }, wpeBufferGetHeight: func(uintptr) int32 { return 1 },
		wpeBufferImportToPixels: func(buf uintptr, _ *uintptr) uintptr { imports++; return buf },
		gBytesGetData:           func(b uintptr, n *uintptr) *byte { *n = 4; data[0] = byte(b); return &data[0] },
		gBytesUnref:             func(uintptr) { t.Fatal("borrowed bytes released") },
	}
	h := newWPEHelper(libs, a)
	h.views[1] = &wpeHelperView{viewID: 1}
	read := func(seq uint64, pixel byte) {
		m, fds, err := b.Recv()
		if err != nil || len(fds) != 1 {
			t.Fatal(err)
		}
		defer closeFDs(fds)
		p, err := decodeIPCParams[IPCFrameSHM](m)
		if err != nil || p.Seq != seq {
			t.Fatal(p, err)
		}
		seals, err := unix.FcntlInt(uintptr(fds[0]), unix.F_GET_SEALS, 0)
		const want = unix.F_SEAL_WRITE | unix.F_SEAL_GROW | unix.F_SEAL_SHRINK | unix.F_SEAL_SEAL
		if err != nil || seals&want != want {
			t.Fatal(seals, err)
		}
		got, err := readPayload(fds[0], 4)
		if err != nil || got[0] != pixel {
			t.Fatal(got, err)
		}
	}
	h.onBufferRendered(1, 1, 1)
	read(1, 1)
	h.onBufferRendered(1, 1, 2)
	h.onBufferRendered(1, 1, 3)
	h.handleRPC(testLinuxMsg(t, MethodFrameAck, IPCFrameAck{ViewID: 1, Seq: 9}), nil)
	if refs != 1 || imports != 1 {
		t.Fatal(refs, imports)
	}
	h.handleRPC(testLinuxMsg(t, MethodFrameAck, IPCFrameAck{ViewID: 1, Seq: 1}), nil)
	read(2, 3)
	h.destroyView(1)
	if refs != 0 || imports != 2 {
		t.Fatal(refs, imports)
	}
}

func TestWPEQuitBeforeRun(t *testing.T) {
	var id uintptr
	quit := false
	h := newWPEHelper(&wpeLibs{gIdleAddFull: func(priority int32, _, data, _ uintptr) uint32 {
		if priority != -100 {
			t.Fatal(priority)
		}
		id = data
		return 1
	}, gMainLoopQuit: func(uintptr) { quit = true }}, nil)
	h.quit()
	if quit || id == 0 {
		t.Fatal("quit was not queued")
	}
	h.runIdle(id)
	if !quit {
		t.Fatal("quit lost")
	}
}

func TestWPEProxyAndAuth(t *testing.T) {
	retry := int32(0)
	libs := &wpeLibs{webkitNetSessionNewEphemeral: func() uintptr { return 1 }, gObjectUnref: func(uintptr) {},
		webkitNetProxySettingsNew: func(*byte, **byte) uintptr { return 0 },
		webkitAuthReqIsForProxy:   func(uintptr) int32 { return 1 }, webkitAuthReqGetHost: func(uintptr) *byte { return nil }, webkitAuthReqGetPort: func(uintptr) uint32 { return 80 },
		authRetry: func(uintptr) int32 { return retry }, webkitAuthReqCancel: func(uintptr) {}}
	h := newWPEHelper(libs, nil)
	h.display = 1
	if err := h.createView(IPCCreateView{ProxyURL: "http://proxy:80"}, 0); !errors.Is(err, ErrInvalidProxyURL) {
		t.Fatal(err)
	}
	v := &wpeHelperView{authFails: 3}
	h.views[1] = v
	h.onAuthenticate(1, 1)
	if v.authFails != 0 {
		t.Fatal(v.authFails)
	}
	retry = 1
	h.onAuthenticate(1, 1)
	if v.authFails != 1 {
		t.Fatal(v.authFails)
	}
}

func TestWPEDestroyPending(t *testing.T) {
	refs, finished, ignored := 2, 0, 0
	h := newWPEHelper(&wpeLibs{gQuarkFromString: func(*byte) uint32 { return 1 }, gErrorNewLiteral: func(uint32, int32, *byte) uintptr { return 1 }, gErrorFree: func(uintptr) {}, gObjectUnref: func(uintptr) { refs-- }, webkitPolicyDecisionIgnore: func(uintptr) { ignored++ }, webkitSchemeReqFinishError: func(uintptr, uintptr) { finished++ }}, nil)
	h.views[1] = &wpeHelperView{}
	h.pendingNav[1] = pendingObject{1, 2}
	h.pendingScheme[2] = pendingObject{1, 3}
	h.destroyView(1)
	if refs != 0 || finished != 1 || ignored != 1 || len(h.pendingNav)+len(h.pendingScheme) != 0 {
		t.Fatal(refs, finished, ignored)
	}
}

func TestWPEHeadlessSmoke(t *testing.T) {
	if os.Getenv("GGUI_WPE_SMOKE") != "1" {
		t.Skip("requires WPEWebKit and headless rendering")
	}
	d := &linuxDriver{probe: wpeLibrariesAvailable, spawn: spawnLinuxHelper, timeout: 10 * time.Second,
		upload: func(existing *ggfx.Image, _ *image.RGBA) *ggfx.Image {
			if existing != nil {
				return existing
			}
			return new(ggfx.Image)
		}, release: func(*ggfx.Image) {}}
	wakes := make(chan struct{}, 1)
	cfg := Config{Ephemeral: true, CustomSchemes: map[string]http.Handler{
		"gguitest": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Header().Add("X-Test", "ok")
			io.WriteString(w, "<body style='background:blue'>second</body>")
		}),
	}}
	v, err := d.Create(cfg, HostTarget{}, Callbacks{
		OnInvalidate: func(uint64) {
			select {
			case wakes <- struct{}{}:
			default:
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	v.SetBounds(image.Rect(0, 0, 320, 240), image.Rectangle{}, 1)
	v.SetVisible(false)
	v.LoadHTML("<body style='background:red'>first</body>", "")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	waitColor := func(red, blue uint8) {
		t.Helper()
		for {
			select {
			case <-wakes:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			frame, err := v.Snapshot(ctx)
			if err != nil {
				t.Fatal(err)
			}
			d.DrainOnPaint()
			c := frame.RGBAAt(160, 120)
			if frame.Bounds() == image.Rect(0, 0, 320, 240) && c.R == red && c.B == blue && c.G == 0 && c.A == 255 {
				return
			}
		}
	}
	waitColor(255, 0)
	v.LoadURL("gguitest://host/page")
	waitColor(0, 255)
	v.Focus()
	if _, err := v.EvalJS(ctx, "document.body.innerHTML='<input>';document.querySelector('input').focus()"); err != nil {
		t.Fatal(err)
	}
	kv := v.(KeyInputView)
	kv.SendKey(KeyInput{Pressed: true})
	kv.SendText("a")
	kv.SendKey(KeyInput{})
	kv.SendText("한")
	for {
		text, err := v.EvalJS(ctx, "document.querySelector('input').value")
		if err != nil {
			t.Fatal(err)
		}
		if text == "a한" {
			break
		}
		if text != "" && text != "a" {
			t.Fatalf("typed %q", text)
		}
		time.Sleep(10 * time.Millisecond)
	}

}

func TestLoaderFindsLibrary(t *testing.T) {
	if !loaderFinds("libc.so.6", 10*time.Second) {
		t.Fatal("the loader does not find libc.so.6")
	}
	if loaderFinds("libggui-no-such-library.so.9", 10*time.Second) {
		t.Fatal("the loader finds a library that does not exist")
	}
}

// Prefer the libc mapped by this process. On a multiarch installation the
// first match under /lib may belong to a different architecture.
func testLibc() string {
	maps, _ := os.ReadFile("/proc/self/maps")
	for _, line := range strings.Split(string(maps), "\n") {
		if i := strings.IndexByte(line, '/'); i >= 0 {
			path := line[i:]
			name := filepath.Base(path)
			if name == "libc.so.6" || (strings.HasPrefix(name, "libc-") && strings.HasSuffix(name, ".so")) {
				return path
			}
		}
	}
	for _, pat := range []string{"/lib/*-linux-gnu/libc.so.6", "/usr/lib/libc.so.6", "/lib64/libc.so.6", "/usr/lib64/libc.so.6", "/lib/libc.so.6"} {
		if m, _ := filepath.Glob(pat); len(m) > 0 {
			return m[0]
		}
	}
	return ""
}

// A library only LD_LIBRARY_PATH leads to is in none of the known places,
// and the loader finds it.
func TestLoaderFindsLibraryOnLibraryPath(t *testing.T) {
	const soname = "libggui-probe-test.so.1"
	libc := testLibc()
	if libc == "" {
		t.Skip("no shared library to stand in")
	}
	dir := t.TempDir()
	if err := os.Symlink(libc, filepath.Join(dir, soname)); err != nil {
		t.Fatal(err)
	}
	if libraryInKnownPlace(soname) {
		t.Fatal("the stand-in is in a known place")
	}
	if loaderFinds(soname, 10*time.Second) {
		t.Fatal("the loader finds the stand-in before it is on the path")
	}
	path := dir
	if old := os.Getenv("LD_LIBRARY_PATH"); old != "" {
		path += ":" + old
	}
	t.Setenv("LD_LIBRARY_PATH", path)
	if !loaderFinds(soname, 10*time.Second) {
		t.Fatalf("the loader did not find %s on LD_LIBRARY_PATH (%s -> %s)", soname, filepath.Join(dir, soname), libc)
	}
}
