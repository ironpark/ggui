package wdfx

import (
	"errors"
	"image"
	"os"
	"os/exec"
	"testing"

	"github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/renderer"
	"github.com/ironpark/ggwd/renderer/renderertest"
)

type transport struct {
	screens []remote.ScreenDesc
}

func (tr *transport) Send(batch []byte, present bool) error {
	if !present {
		return nil
	}
	screens, err := remote.ScreenSizes(batch)
	tr.screens = screens
	return err
}

func (*transport) ReadPixels([]byte, uint32, []image.Rectangle, [][]byte) error {
	return errors.New("unexpected readback")
}

func TestRemoteRenderer(t *testing.T) {
	// ggfx can be initialized only once per process, even under go test -count.
	if os.Getenv("WDFX_REMOTE_TEST") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRemoteRenderer$")
		cmd.Env = append(os.Environ(), "WDFX_REMOTE_TEST=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	info, err := (remote.Info{MaxImageSize: 4096, A8: true}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	tr := &transport{}
	r := New(nil)
	needs, err := r.Start(renderer.Env{SingleThread: true, Remote: &renderer.RemoteLink{DriverInfo: info, Transport: tr}})
	if err != nil {
		t.Fatal(err)
	}
	if needs.GL != renderer.GLNone || needs.NoRedirectionBitmap {
		t.Errorf("unexpected remote needs: %+v", needs)
	}
	makeSurface := func(id uint32) renderer.Surface {
		t.Helper()
		s, err := r.NewSurface(renderer.Target{Platform: renderer.PlatformRemote, RemoteID: id}, false)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := makeSurface(3), makeSurface(7)
	checkViews(t, r, a, b)
	if len(tr.screens) != 2 {
		t.Fatalf("presented screens = %+v, want two", tr.screens)
	}
	for i, want := range []remote.ScreenDesc{
		{SurfaceID: 3, Width: 12, Height: 8},
		{SurfaceID: 7, Width: 10, Height: 9},
	} {
		got := tr.screens[i]
		if got.SurfaceID != want.SurfaceID || got.Width != want.Width || got.Height != want.Height {
			t.Errorf("presented screen %d = %+v, want surface %d at %dx%d", i, got, want.SurfaceID, want.Width, want.Height)
		}
	}
	renderertest.CheckFrames(t, r, a, b)
	renderertest.CheckStop(t, r)
}

func TestInvalidDriverInfo(t *testing.T) {
	link := &renderer.RemoteLink{DriverInfo: []byte("bad"), Transport: &transport{}}
	if _, err := New(nil).Start(renderer.Env{Remote: link}); err == nil {
		t.Fatal("Start accepted invalid driver info")
	}
}

// Both screens stay available until the shared remote frame ends.
func checkViews(t *testing.T, r renderer.Renderer, a, b renderer.Surface) {
	t.Helper()
	f, err := r.BeginFrame()
	if err != nil {
		t.Fatal(err)
	}
	if !f.Prepare(a, 12, 8) || !f.Prepare(b, 10, 9) {
		t.Fatal("remote surface unavailable")
	}
	ea, eb := ggwd.FrameEvent{Surface: a}, ggwd.FrameEvent{Surface: b}
	va, oka := Frame(ea)
	vb, okb := Frame(eb)
	if !oka || !okb || va.Screen.Bounds() != image.Rect(0, 0, 12, 8) || vb.Screen.Bounds() != image.Rect(0, 0, 10, 9) {
		t.Fatal("Frame did not return the prepared screens")
	}
	if va.Kept || va.SetDamage == nil || va.SetMotion != nil || va.HasMotionSprite != nil {
		t.Fatal("unexpected first remote frame capabilities")
	}
	va.SetDamage([]image.Rectangle{va.Screen.Bounds()})
	if err := f.End(); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []ggwd.FrameEvent{ea, eb} {
		if _, ok := Frame(ev); ok {
			t.Error("screen still available after End")
		}
	}
	if _, err := r.Submit(true); err != nil {
		t.Fatal(err)
	}
}

func TestFrameWithoutView(t *testing.T) {
	fake := &renderertest.Fake{}
	s, err := fake.NewSurface(renderer.Target{}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range []ggwd.FrameEvent{{}, {Surface: s}} {
		if v, ok := Frame(ev); ok || v.Screen != nil || v.Kept || v.SetDamage != nil || v.SetMotion != nil || v.HasMotionSprite != nil {
			t.Error("expected empty view for absent or foreign surface")
		}
	}
}
