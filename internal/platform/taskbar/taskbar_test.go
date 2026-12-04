package taskbar

import (
	"bufio"
	"bytes"
	"image"
	"math"
	"net"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func TestNormalizeProgress(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   float64
		want float64
	}{
		{math.NaN(), 0},
		{math.Inf(-1), 0},
		{-0.5, 0},
		{0, 0},
		{0.35, 0.35},
		{1, 1},
		{1.5, 1},
		{math.Inf(1), 1},
	}
	for _, tc := range cases {
		got := NormalizeProgress(tc.in)
		if got != tc.want {
			t.Errorf("NormalizeProgress(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseBadgeCount(t *testing.T) {
	t.Parallel()
	cases := []struct {
		label string
		want  int64
		ok    bool
	}{
		{"", 0, false},
		{"   ", 0, false},
		{"3", 3, true},
		{"0", 0, true},
		{"99+", 99, true},
		{" 42 unread", 42, true},
		{"new", 0, false},
		{"•", 0, false},
		{"-3", 0, false},
		{"99999999999999999999999999", math.MaxInt64, true},
	}
	for _, tc := range cases {
		got, ok := ParseBadgeCount(tc.label)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParseBadgeCount(%q) = (%d, %v), want (%d, %v)", tc.label, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRenderBadgeRGBAAndBGRA(t *testing.T) {
	t.Parallel()

	if img := RenderBadgeRGBA("", 16); img != nil {
		t.Fatalf("empty label rendered %v, want nil", img)
	}
	if img := RenderBadgeRGBA("   ", 16); img != nil {
		t.Fatalf("whitespace label rendered %v, want nil", img)
	}

	for _, label := range []string{"3", "42", "99+", "NEW", "•", "1000"} {
		for _, size := range []int{16, 24, 32, 48} {
			img := RenderBadgeRGBA(label, size)
			if img == nil {
				t.Fatalf("RenderBadgeRGBA(%q, %d) = nil", label, size)
			}
			if img.Bounds().Dx() != size || img.Bounds().Dy() != size {
				t.Fatalf("RenderBadgeRGBA(%q, %d) bounds = %v", label, size, img.Bounds())
			}
			bgra := RenderBadgeBGRA(label, size)
			if len(bgra) != size*size*4 {
				t.Fatalf("RenderBadgeBGRA(%q, %d) len = %d, want %d", label, size, len(bgra), size*size*4)
			}

			var opaqueCount, whiteCount, redCount int
			for i := 0; i < len(img.Pix); i += 4 {
				r, g, b, a := img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]
				// Premultiplied invariant: channels must not exceed alpha.
				if r > a || g > a || b > a {
					t.Fatalf("RenderBadgeRGBA(%q, %d) non-premultiplied pixel rgba=(%d,%d,%d,%d)", label, size, r, g, b, a)
				}
				// BGRA channel order check.
				if bgra[i] != b || bgra[i+1] != g || bgra[i+2] != r || bgra[i+3] != a {
					t.Fatalf("RenderBadgeBGRA(%q, %d) mismatch at byte %d", label, size, i)
				}
				if a > 200 {
					opaqueCount++
					if r > 220 && g > 220 && b > 220 {
						whiteCount++
					}
					if r > 180 && g < 100 && b < 100 {
						redCount++
					}
				}
			}
			if opaqueCount == 0 || whiteCount == 0 || redCount == 0 {
				t.Errorf("RenderBadgeRGBA(%q, %d) missing expected badge pixels: opaque=%d white=%d red=%d",
					label, size, opaqueCount, whiteCount, redCount)
			}
		}
	}
}

func TestRenderDockProgress(t *testing.T) {
	t.Parallel()

	base := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for i := 0; i < len(base.Pix); i += 4 {
		base.Pix[i], base.Pix[i+1], base.Pix[i+2], base.Pix[i+3] = 40, 40, 40, 255
	}

	none := RenderDockProgress(base, ProgressNone, 0.5, 0)
	if !bytes.Equal(none.Pix, base.Pix) {
		t.Fatal("ProgressNone modified base pixels")
	}
	none.Pix[0] = 0
	if base.Pix[0] != 40 {
		t.Fatal("RenderDockProgress aliased base pixel buffer")
	}

	normal := RenderDockProgress(base, ProgressNormal, 0.75, 0)
	paused := RenderDockProgress(base, ProgressPaused, 0.75, 0)
	errImg := RenderDockProgress(base, ProgressError, 0.75, 0)

	// Sample inside the left half of the progress bar (x=40, y=108).
	sample := func(img *image.RGBA) (r, g, b, a uint8) {
		off := img.PixOffset(40, 108)
		return img.Pix[off], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3]
	}

	nr, ng, nb, na := sample(normal)
	if na != 255 || !(nb > nr && nb > ng) {
		t.Fatalf("ProgressNormal bar pixel = (%d,%d,%d,%d), want blue", nr, ng, nb, na)
	}
	pr, pg, pb, pa := sample(paused)
	if pa != 255 || !(pr > pg && pg > pb && pr > 200) {
		t.Fatalf("ProgressPaused bar pixel = (%d,%d,%d,%d), want amber", pr, pg, pb, pa)
	}
	er, eg, eb, ea := sample(errImg)
	if ea != 255 || !(er > 200 && eg < 100 && eb < 100) {
		t.Fatalf("ProgressError bar pixel = (%d,%d,%d,%d), want red", er, eg, eb, ea)
	}

	// Indeterminate bar animates across phases.
	ind0 := RenderDockProgress(base, ProgressIndeterminate, 0, 0.0)
	ind1 := RenderDockProgress(base, ProgressIndeterminate, 0, 0.5)
	if bytes.Equal(ind0.Pix, ind1.Pix) {
		t.Fatal("ProgressIndeterminate phase 0.0 and 0.5 produced identical pixels")
	}
}

func TestLauncherEntryDBusSignal(t *testing.T) {
	t.Parallel()

	client, server := net.Pipe()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
	})

	sigCh := make(chan *dbus.Message, 2)
	go func() {
		r := bufio.NewReader(server)
		// Perform minimal EXTERNAL auth + Hello server handshake.
		_, _ = r.ReadByte() // NUL
		line, err := r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "AUTH EXTERNAL") {
			return
		}
		_, _ = server.Write([]byte("OK 0123456789abcdef\r\n"))
		line, err = r.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "BEGIN") {
			return
		}
		// Read Hello call and respond with unique name.
		hello, err := dbus.ReadMessage(r)
		if err != nil {
			return
		}
		reply := &dbus.Message{
			Type:        dbus.MsgReturn,
			ReplySerial: hello.Serial,
			Sig:         "s",
			Body:        []any{":1.99"},
		}
		raw, _ := reply.Marshal(1)
		_, _ = server.Write(raw)

		// Read incoming LauncherEntry Update signal.
		for {
			m, err := dbus.ReadMessage(r)
			if err != nil {
				return
			}
			if m.Type == dbus.MsgSignal {
				sigCh <- m
			}
		}
	}()

	conn, err := dbus.NewConn(client, nil)
	if err != nil {
		t.Fatalf("dbus.NewConn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := emitLauncherEntryUpdate(conn, "com.example.demo", "99+", ProgressNormal, 0.6); err != nil {
		t.Fatalf("emitLauncherEntryUpdate: %v", err)
	}

	msg := <-sigCh
	if msg.Path != unityLauncherPath || msg.Interface != unityLauncherInterface || msg.Member != unityLauncherMember || msg.Sig != unityLauncherSig {
		t.Fatalf("unexpected signal header: %+v", msg)
	}
	if len(msg.Body) != 2 || msg.Body[0] != "application://com.example.demo.desktop" {
		t.Fatalf("unexpected signal body: %+v", msg.Body)
	}
	got := map[string]dbus.Variant{}
	for _, item := range msg.Body[1].([]any) {
		de := item.(dbus.DictEntry)
		got[de.Key.(string)] = de.Val.(dbus.Variant)
	}
	if got["count"].Val != int64(99) || got["count-visible"].Val != true {
		t.Fatalf("badge dict entries = %+v, want count=99 visible=true", got)
	}
	if got["progress"].Val != 0.6 || got["progress-visible"].Val != true {
		t.Fatalf("progress dict entries = %+v, want progress=0.6 visible=true", got)
	}
}
