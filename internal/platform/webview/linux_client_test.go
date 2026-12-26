//go:build unix && !js

package webview

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd"
)

func testLinuxClient(t *testing.T) (*linuxHelperClient, *ipcConn) {
	t.Helper()
	a, b, err := newUnixIPCConnPair()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close(); b.Close() })
	c := &linuxHelperClient{driver: &linuxDriver{}, conn: a, out: make(chan IPCMessage, 32), done: make(chan struct{}), views: make(map[uint64]*linuxView)}
	c.ready.Store(true)
	return c, b
}

func testLinuxMsg(t *testing.T, method string, p any) IPCMessage {
	t.Helper()
	msg, err := makeIPCMessage(method, 0, p)
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestLinuxPaintAndSnapshot(t *testing.T) {
	c, _ := testLinuxClient(t)
	uploads, releases, wakes := 0, 0, 0
	d := c.driver
	d.upload = func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
		uploads++
		if frame.Pix[0] != 3 {
			t.Error("wrong RGBA")
		}
		if existing != nil {
			return existing
		}
		return new(ggfx.Image)
	}
	d.release = func(*ggfx.Image) { releases++ }
	v := c.registerView(1, Config{}, HostTarget{}, Callbacks{OnInvalidate: func(uint64) { wakes++ }})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := v.Snapshot(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	fd, err := createSHMMemfd([]byte{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	c.dispatchEvent(testLinuxMsg(t, EventFrameSHM, IPCFrameSHM{ViewID: 1, Seq: 11, Width: 1, Height: 1, Stride: 4, SHMSize: 4}), []int{fd})
	if uploads != 0 || wakes != 1 || v.Presentable() || len(c.out) != 0 {
		t.Fatal("reader touched graphics or failed to wake")
	}
	snap, err := v.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	snap.Pix[0] = 0
	d.DrainOnPaint()
	if uploads != 1 || !v.Presentable() || len(c.out) != 1 {
		t.Fatal("frame missing")
	}
	ack, err := decodeIPCParams[IPCFrameAck](<-c.out)
	if err != nil || ack.Seq != 11 {
		t.Fatal(ack, err)
	}
	done := make(chan struct{})
	go func() { v.Close(); close(done) }()
	<-done
	if releases != 0 || v.Presentable() {
		t.Fatal("close touched graphics")
	}
	d.DrainOnPaint()
	if releases != 0 {
		t.Fatal("retired before submission")
	}
	d.DrainOnPaint()
	d.DrainOnPaint()
	if releases != 1 {
		t.Fatal(releases)
	}
}

func TestLinuxTimeoutAndGuard(t *testing.T) {
	d := &linuxDriver{probe: func() bool { return true }, timeout: 15 * time.Millisecond}
	t.Setenv(helperMarker, "1")
	if d.Available() {
		t.Fatal("recursive startup")
	}
	t.Setenv(helperMarker, "")
	for range 3 {
		a, b, err := newUnixIPCConnPair()
		if err != nil {
			t.Fatal(err)
		}
		killed := make(chan struct{})
		crash := make(chan bool, 1)
		d.spawn = func(string) (linuxIPC, func(), error) { return a, func() { close(killed) }, nil }
		v, err := d.Create(Config{}, HostTarget{}, Callbacks{OnCrashed: func(_ uint64, fatal bool, _ string) { crash <- fatal }})
		if err != nil || v.(Presenter).Presentable() {
			t.Fatal(err)
		}
		select {
		case fatal := <-crash:
			if !fatal {
				t.Fatal("nonfatal")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("timeout missing")
		}
		select {
		case <-killed:
		default:
			t.Fatal("no kill")
		}
		b.Close()
	}
	if d.Available() {
		t.Fatal("restart loop")
	}
}

func TestLinuxReadyAndInput(t *testing.T) {
	a, b, err := newUnixIPCConnPair()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	b.uc.SetDeadline(time.Now().Add(3 * time.Second))
	token := make(chan string, 1)
	d := &linuxDriver{probe: func() bool { return true }, timeout: time.Second, spawn: func(s string) (linuxIPC, func(), error) { token <- s; return a, nil, nil }}
	view, err := d.Create(Config{}, HostTarget{}, Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Send(testLinuxMsg(t, EventReady, IPCReady{Proto: ipcVersion, WebKitVersion: "2.50", Nonce: <-token}), nil); err != nil {
		t.Fatal(err)
	}
	if msg, _, err := b.Recv(); err != nil || msg.Method != MethodCreateView {
		t.Fatal(msg.Method, err)
	}
	v := view.(*linuxView)
	v.SendPointer(PointerInput{Kind: PointerEnter})
	v.SendWheel(WheelInput{DeltaY: 1})
	if !v.SendKey(KeyInput{Key: ggwd.KeyA, Pressed: true}) {
		t.Fatal("KeyA dropped")
	}
	v.SendText("한")
	for i, method := range []string{MethodInputPointer, MethodInputWheel, MethodInputKey, MethodInputKey, MethodInputKey} {
		m, _, err := b.Recv()
		if err != nil || m.Method != method {
			t.Fatal(m.Method, err)
		}
		if i >= 2 {
			p, _ := decodeIPCParams[IPCInputKey](m)
			if i == 2 && p.KeyVal != 'a' || i > 2 && p.KeyVal != 0x01000000|'한' {
				t.Fatal(p)
			}
		}
	}
}

func TestLinuxPopupReplay(t *testing.T) {
	c, _ := testLinuxClient(t)
	var child View
	parent := c.registerView(1, Config{}, HostTarget{}, Callbacks{OnPopup: func(_ uint64, v View, _ string) { child = v }})
	popup := testLinuxMsg(t, EventPopup, IPCPopup{ViewID: 1, ChildViewID: 2})
	c.dispatchEvent(popup, nil)
	if child == nil {
		t.Fatal("missing popup")
	}
	c.dispatchEvent(testLinuxMsg(t, EventTitle, IPCTitle{ViewID: 2, Title: "hello"}), nil)
	var title string
	if err := child.Reparent(HostTarget{}, Callbacks{OnTitle: func(_ uint64, s string) { title = s }}); err != nil || title != "hello" {
		t.Fatal(title, err)
	}
	c.dispatchEvent(testLinuxMsg(t, EventClosed, IPCViewID{ViewID: 2}), nil)
	closed := 0
	child.(PopupCloseBinder).BindPopupClose(func() { closed++ })
	child.Reparent(HostTarget{}, Callbacks{OnClosed: func(uint64) { closed++ }})
	if closed != 2 {
		t.Fatal(closed)
	}
	parent.Close()
	<-c.out
	c.dispatchEvent(popup, nil)
	if len(c.out) != 1 || (<-c.out).Method != MethodCloseView {
		t.Fatal("orphaned popup")
	}
}

func TestLinuxSchemeBody(t *testing.T) {
	c, peer := testLinuxClient(t)
	peer.uc.SetDeadline(time.Now().Add(10 * time.Second))
	c.registerView(1, Config{CustomSchemes: map[string]http.Handler{"app": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" {
			panic("missing header")
		}
		w.Header().Add("X-Test", "ok")
		w.WriteHeader(201)
		w.WriteHeader(400)
		io.Copy(w, r.Body)
	})}}, HostTarget{}, Callbacks{})
	body := bytes.Repeat([]byte("test"), 5<<20)
	p := IPCSchemeRequest{ViewID: 1, ReqID: 7, URL: "app://x/", Method: "POST", Body: body, Headers: http.Header{"X-Test": {"yes"}}}
	fds, err := encodeBody(&p.Body, &p.BodySize)
	if err != nil {
		t.Fatal(err)
	}
	if err := peer.Send(testLinuxMsg(t, EventSchemeRequest, p), fds); err != nil {
		t.Fatal(err)
	}
	closeFDs(fds)
	m, fds, err := c.conn.Recv()
	if err != nil {
		t.Fatal(err)
	}
	c.dispatchEvent(m, fds)
	m, fds, err = peer.Recv()
	if err != nil || len(fds) != 1 {
		t.Fatal(err, len(fds))
	}
	defer closeFDs(fds)
	res, err := decodeIPCParams[IPCSchemeResponse](m)
	if err != nil || res.Status != 201 || http.Header(res.Headers).Get("X-Test") != "ok" {
		t.Fatal(res.Status, err)
	}
	got, err := readPayload(fds[0], res.BodySize)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatal("body mismatch", err)
	}
	p.Headers = nil
	p.BodySize = 0
	c.serveSchemeRequest(p)
	m, _, err = peer.Recv()
	res, _ = decodeIPCParams[IPCSchemeResponse](m)
	if err != nil || res.Status != 500 {
		t.Fatal(res, err)
	}
}

type failedSchemeIPC struct{ linuxIPC }

func (failedSchemeIPC) Send(IPCMessage, []int) error { return io.ErrShortWrite }

func TestLinuxSchemeSendFailure(t *testing.T) {
	c, _ := testLinuxClient(t)
	c.conn = failedSchemeIPC{c.conn}
	c.respond(IPCSchemeResponse{ReqID: 5})
	if len(c.out) != 1 {
		t.Fatal("no fallback")
	}
	p, _ := decodeIPCParams[IPCSchemeResponse](<-c.out)
	if p.ReqID != 5 || p.Error == "" {
		t.Fatal(p)
	}
}

func TestLinuxFrameAndTextureReuseAndResize(t *testing.T) {
	c, _ := testLinuxClient(t)
	d := c.driver

	type texSize struct{ w, h int }
	texSizes := map[*ggfx.Image]texSize{}
	var allocs, reuses, releases int
	seenPix := map[*byte]struct{}{}

	d.upload = func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
		seenPix[&frame.Pix[0]] = struct{}{}
		w, h := frame.Rect.Dx(), frame.Rect.Dy()
		if existing != nil && texSizes[existing] == (texSize{w, h}) {
			reuses++
			return existing
		}
		allocs++
		img := new(ggfx.Image)
		texSizes[img] = texSize{w, h}
		return img
	}
	d.release = func(*ggfx.Image) { releases++ }

	v := c.registerView(1, Config{}, HostTarget{}, Callbacks{})

	sendFrame := func(seq uint64, w, h int, fill byte) {
		t.Helper()
		raw := bytes.Repeat([]byte{fill, fill, fill, 255}, w*h)
		fd, err := createSHMMemfd(raw)
		if err != nil {
			t.Fatal(err)
		}
		c.dispatchEvent(testLinuxMsg(t, EventFrameSHM, IPCFrameSHM{
			ViewID:  1,
			Seq:     seq,
			Width:   w,
			Height:  h,
			Stride:  w * 4,
			SHMSize: int64(len(raw)),
		}), []int{fd})
	}

	// Five steady-state 2x2 frames must reuse both the texture (1 alloc, 4 reuses,
	// 0 releases) and the RGBA ping-pong buffer (at most 2 backing slices).
	var firstTex *ggfx.Image
	for i := uint64(1); i <= 5; i++ {
		sendFrame(i, 2, 2, byte(10+i))
		d.DrainOnPaint()
		<-c.out // drain MethodFrameAck
		if i == 1 {
			firstTex = v.Texture()
		} else if v.Texture() != firstTex {
			t.Fatalf("frame %d allocated a new texture instead of reusing existing", i)
		}
	}
	if allocs != 1 || reuses != 4 || releases != 0 {
		t.Fatalf("steady state: allocs=%d reuses=%d releases=%d, want 1/4/0", allocs, reuses, releases)
	}
	if len(seenPix) > 2 {
		t.Fatalf("RGBA buffers allocated = %d, want <= 2 ping-pong buffers", len(seenPix))
	}

	// Resizing to 3x2 allocates a new texture and defers releasing the old one.
	sendFrame(6, 3, 2, 99)
	d.DrainOnPaint()
	<-c.out
	secondTex := v.Texture()
	if secondTex == nil || secondTex == firstTex {
		t.Fatal("resize did not replace texture")
	}
	if allocs != 2 || releases != 0 {
		t.Fatalf("after resize drain: allocs=%d releases=%d, want 2/0", allocs, releases)
	}
	d.DrainOnPaint()
	d.DrainOnPaint()
	if releases != 1 {
		t.Fatalf("old resized texture releases = %d, want 1", releases)
	}

	// Close racing during a reused-texture upload must release the texture once, not twice.
	closeInUpload := false
	d.upload = func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
		if !closeInUpload {
			closeInUpload = true
			v.Close()
		}
		return existing
	}
	sendFrame(7, 3, 2, 120)
	d.DrainOnPaint()
	d.DrainOnPaint()
	d.DrainOnPaint()
	if releases != 2 {
		t.Fatalf("after close during reused upload: releases=%d, want 2", releases)
	}
}

func TestLinuxFrameReuseConcurrentRace(t *testing.T) {
	c, _ := testLinuxClient(t)
	d := c.driver
	d.upload = func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image {
		// Read every pixel to catch any data race with spare recycling under -race.
		var sum byte
		for _, b := range frame.Pix {
			sum ^= b
		}
		_ = sum
		if existing != nil {
			return existing
		}
		return new(ggfx.Image)
	}
	d.release = func(*ggfx.Image) {}

	v := c.registerView(1, Config{}, HostTarget{}, Callbacks{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := uint64(1); i <= 40; i++ {
			raw := bytes.Repeat([]byte{byte(i), 2, 3, 255}, 16)
			fd, err := createSHMMemfd(raw)
			if err != nil {
				t.Errorf("createSHMMemfd: %v", err)
				return
			}
			c.dispatchEvent(testLinuxMsg(t, EventFrameSHM, IPCFrameSHM{
				ViewID: 1, Seq: i, Width: 4, Height: 4, Stride: 16, SHMSize: int64(len(raw)),
			}), []int{fd})
			if len(c.out) > 16 {
				<-c.out
			}
		}
	}()
	for range 60 {
		d.DrainOnPaint()
		_, _ = v.Snapshot(t.Context())
	}
	<-done
	v.Close()
	d.DrainOnPaint()
	d.DrainOnPaint()
}

func TestLinuxDriverUnavailableReason(t *testing.T) {
	var _ UnavailableReasoner = (*linuxDriver)(nil)

	missing := &linuxDriver{probe: func() bool { return false }}
	if missing.Available() {
		t.Fatal("driver without the library reports available")
	}
	if err := missing.UnavailableReason(); !errors.Is(err, ErrWPENotFound) {
		t.Fatalf("reason without the library = %v, want ErrWPENotFound", err)
	}

	d := &linuxDriver{probe: func() bool { return true }}
	if err := d.UnavailableReason(); err != nil {
		t.Fatalf("reason of an available driver = %v, want nil", err)
	}
	d.failures = 3
	if d.Available() {
		t.Fatal("driver whose helper failed three times reports available")
	}
	if err := d.UnavailableReason(); !errors.Is(err, errLinuxHelperFailed) {
		t.Fatalf("reason after helper failures = %v, want errLinuxHelperFailed", err)
	}
}
