package ggui

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/platform"
)

func TestProbeStartFileDragAndFileDrags(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	fileA := filepath.Join(dir, "alpha.txt")
	if err := os.WriteFile(fileA, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(dir, "folder")
	if err := os.Mkdir(subDir, 0o700); err != nil {
		t.Fatal(err)
	}

	p := NewProbe(Empty(), Sz(200, 200))
	defer p.Close()

	// Relative path resolves to absolute; caller slice mutation does not affect snapshot.
	rel, err := filepath.Rel(".", fileA)
	if err != nil {
		rel = fileA
	}
	icon := image.NewRGBA(image.Rect(0, 0, 16, 16))
	inputPaths := []string{rel, subDir}

	endCalls := 0
	lastDropped := false
	err = p.StartFileDrag(FileDrag{
		Paths: inputPaths,
		Icon:  icon,
		OnEnd: func(dropped bool) {
			endCalls++
			lastDropped = dropped
		},
	})
	if err != nil {
		t.Fatalf("StartFileDrag failed: %v", err)
	}

	// Mutate caller's slice to verify snapshot isolation.
	inputPaths[0] = "/mutated"

	// Async contract: OnEnd must NOT have run synchronously.
	if endCalls != 0 {
		t.Fatalf("OnEnd ran synchronously (%d calls); want 0 before Frame", endCalls)
	}

	// Starting a second drag while the first is pending must fail with ErrDragActive.
	secondEndCalled := false
	err = p.StartFileDrag(FileDrag{
		Paths: []string{fileA},
		OnEnd: func(bool) { secondEndCalled = true },
	})
	if !errors.Is(err, ErrDragActive) {
		t.Fatalf("second StartFileDrag err = %v, want ErrDragActive", err)
	}
	if secondEndCalled {
		t.Fatal("rejected StartFileDrag invoked OnEnd")
	}

	// Verify recorded snapshot.
	drags := p.FileDrags()
	if len(drags) != 1 {
		t.Fatalf("len(FileDrags) = %d, want 1", len(drags))
	}
	if len(drags[0].Paths) != 2 || drags[0].Paths[0] != fileA || drags[0].Paths[1] != subDir {
		t.Fatalf("recorded paths = %v, want [%q, %q]", drags[0].Paths, fileA, subDir)
	}
	if drags[0].Icon != icon {
		t.Fatal("recorded Icon mismatch")
	}
	// Mutate returned copy and verify internal store is unaffected.
	drags[0].Paths[0] = "/changed"
	if got := p.FileDrags()[0].Paths[0]; got != fileA {
		t.Fatalf("stored path mutated to %q, want %q", got, fileA)
	}

	// Next Frame delivers async completion.
	p.Frame()
	if endCalls != 1 || !lastDropped {
		t.Fatalf("after Frame: endCalls=%d lastDropped=%v, want 1/true", endCalls, lastDropped)
	}

	// Once completed, another drag can start.
	if err := p.StartFileDrag(FileDrag{Paths: []string{fileA}}); err != nil {
		t.Fatalf("StartFileDrag after completion failed: %v", err)
	}
	if len(p.FileDrags()) != 2 {
		t.Fatalf("len(FileDrags) = %d, want 2", len(p.FileDrags()))
	}
}

func TestStartFileDragValidation(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	existing := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(existing, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "nope.txt")

	p := NewProbe(Empty(), Sz(100, 100))
	defer p.Close()

	cases := []struct {
		name      string
		paths     []string
		wantExist bool
	}{
		{name: "nil paths", paths: nil},
		{name: "empty slice", paths: []string{}},
		{name: "empty element", paths: []string{existing, ""}},
		{name: "missing file", paths: []string{missing}, wantExist: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			err := p.StartFileDrag(FileDrag{
				Paths: tc.paths,
				OnEnd: func(bool) { called = true },
			})
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if tc.wantExist && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected os.ErrNotExist, got %v", err)
			}
			if called {
				t.Fatal("OnEnd must never be called when StartFileDrag returns an error")
			}
		})
	}
	if got := len(p.FileDrags()); got != 0 {
		t.Fatalf("failed validations recorded %d drags, want 0", got)
	}

	// Broken symlink must pass validation (os.Lstat does not follow symlinks).
	if runtime.GOOS != "windows" {
		broken := filepath.Join(dir, "broken-link")
		if err := os.Symlink(filepath.Join(dir, "nonexistent-target"), broken); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		if err := p.StartFileDrag(FileDrag{Paths: []string{broken}}); err != nil {
			t.Fatalf("broken symlink should pass Lstat validation, got %v", err)
		}
		p.Frame()
	}
}

func TestWindowStartFileDragUnopenedAndClosed(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	existing := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(existing, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := New(Config{Width: 200, Height: 200}, func() Widget { return Empty() })
	called := false
	err := app.MainWindow().StartFileDrag(FileDrag{
		Paths: []string{existing},
		OnEnd: func(bool) { called = true },
	})
	if !errors.Is(err, platform.ErrNotRunning) {
		t.Fatalf("unopened Window.StartFileDrag err = %v, want platform.ErrNotRunning", err)
	}
	if called {
		t.Fatal("OnEnd called on error")
	}

	app.Close()
	err = app.MainWindow().StartFileDrag(FileDrag{
		Paths: []string{existing},
		OnEnd: func(bool) { called = true },
	})
	if !errors.Is(err, platform.ErrNotRunning) {
		t.Fatalf("closed Window.StartFileDrag err = %v, want platform.ErrNotRunning", err)
	}
	if called {
		t.Fatal("OnEnd called on error")
	}
}

// testFileDragWidget is a minimal widget registering a HitDrag region and
// optional HitPointer region to test drag.go promotion and reentrancy.
type testFileDragWidget struct {
	widgetseal.Impl
	rect     Rect
	valFn    func() any
	onMoved  func(at, grab Point)
	onEnded  func(dropped bool)
	moved    int
	ended    int
	dropped  bool
	ptrUp    int
	ptrTap   int
	takeDown bool
}

func (w *testFileDragWidget) Layout(c Constraints, _ Env) Size { return w.rect.Size }

func (w *testFileDragWidget) Paint(c *Canvas, _ Rect) {
	c.HitDrag(w.rect, w)
	if w.takeDown {
		c.HitPointer(w.rect, w)
	}
}

func (w *testFileDragWidget) DragValue() any { return w.valFn() }
func (w *testFileDragWidget) DragMoved(at, grab Point) {
	w.moved++
	if w.onMoved != nil {
		w.onMoved(at, grab)
	}
}
func (w *testFileDragWidget) DragEnded(dropped bool) {
	w.ended++
	w.dropped = dropped
	if w.onEnded != nil {
		w.onEnded(dropped)
	}
}

func (w *testFileDragWidget) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerDown:
		return true
	case PointerUp:
		w.ptrUp++
		return true
	case PointerTap:
		w.ptrTap++
		return true
	}
	return false
}

type testDropTargetWidget struct {
	widgetseal.Impl
	rect        Rect
	hoverEvents []bool
	dropOvers   int
	drops       int
}

func (w *testDropTargetWidget) Layout(c Constraints, _ Env) Size { return w.rect.Size }
func (w *testDropTargetWidget) Paint(c *Canvas, _ Rect)          { c.HitPointer(w.rect, w) }
func (w *testDropTargetWidget) HandlePointer(PointerEvent) bool {
	return false
}
func (w *testDropTargetWidget) AcceptsDrop(any) bool { return true }
func (w *testDropTargetWidget) DropHover(over bool)  { w.hoverEvents = append(w.hoverEvents, over) }
func (w *testDropTargetWidget) DropOver(any, Point)  { w.dropOvers++ }
func (w *testDropTargetWidget) Drop(any, Point)      { w.drops++ }

type testStackWidget struct {
	widgetseal.Impl
	children []Widget
}

func (s *testStackWidget) Layout(c Constraints, env Env) Size {
	for _, ch := range s.children {
		MeasureWidget(ch, c, env)
	}
	return c.Max()
}

func (s *testStackWidget) Paint(c *Canvas, r Rect) {
	for _, ch := range s.children {
		c.Paint(ch, r)
	}
}

func TestDragPromotionAtThreshold(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	fileA := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(fileA, []byte("pdf"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, asPointer := range []bool{false, true} {
		name := "value"
		if asPointer {
			name = "pointer"
		}
		t.Run(name, func(t *testing.T) {
			var onEndCalls int
			var onEndDropped bool
			src := &testFileDragWidget{
				rect:     Rect{Origin: Pt(0, 0), Size: Sz(100, 100)},
				takeDown: true,
				valFn: func() any {
					fd := FileDrag{
						Paths: []string{fileA},
						OnEnd: func(dropped bool) {
							onEndCalls++
							onEndDropped = dropped
						},
					}
					if asPointer {
						return &fd
					}
					return fd
				},
			}
			p := NewProbe(src, Sz(200, 200))
			defer p.Close()

			p.Press(Pt(10, 10))
			// Below dragThreshold (4px): must not promote yet.
			p.Move(Pt(12, 10))
			if len(p.FileDrags()) != 0 {
				t.Fatalf("promoted below threshold: %v", p.FileDrags())
			}

			// Cross threshold: promotes immediately to StartFileDrag without DragMoved.
			p.Move(Pt(20, 10))
			if src.moved != 0 {
				t.Fatalf("DragMoved called %d times on promoted FileDrag, want 0", src.moved)
			}
			if src.ptrUp != 1 || src.ptrTap != 0 {
				t.Fatalf("press release on promotion: ptrUp=%d ptrTap=%d, want 1/0", src.ptrUp, src.ptrTap)
			}
			if len(p.FileDrags()) != 1 || p.FileDrags()[0].Paths[0] != fileA {
				t.Fatalf("unexpected FileDrags after promotion: %v", p.FileDrags())
			}
			if onEndCalls != 0 || src.ended != 0 {
				t.Fatalf("completion fired synchronously: onEndCalls=%d src.ended=%d", onEndCalls, src.ended)
			}

			// Next Frame completes the simulated drag and fires both OnEnd and DragEnded.
			p.Frame()
			if onEndCalls != 1 || !onEndDropped {
				t.Fatalf("OnEnd = (%d, %v), want (1, true)", onEndCalls, onEndDropped)
			}
			if src.ended != 1 || !src.dropped {
				t.Fatalf("DragEnded = (%d, %v), want (1, true)", src.ended, src.dropped)
			}
		})
	}

	t.Run("promotion failure calls DragEnded(false) without OnEnd", func(t *testing.T) {
		onEndCalled := false
		src := &testFileDragWidget{
			rect: Rect{Origin: Pt(0, 0), Size: Sz(100, 100)},
			valFn: func() any {
				return FileDrag{
					Paths: []string{filepath.Join(dir, "missing.txt")},
					OnEnd: func(bool) { onEndCalled = true },
				}
			},
		}
		p := NewProbe(src, Sz(200, 200))
		defer p.Close()

		p.Press(Pt(10, 10))
		p.Move(Pt(25, 10))

		if onEndCalled {
			t.Fatal("OnEnd must not run when promoted StartFileDrag fails")
		}
		if src.ended != 1 || src.dropped {
			t.Fatalf("DragEnded = (%d, %v), want (1, false)", src.ended, src.dropped)
		}
		if len(p.FileDrags()) != 0 {
			t.Fatalf("failed promotion recorded drags: %v", p.FileDrags())
		}
	})
}

func TestStartFileDragInsideDragMovedReentrancySafety(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	fileA := filepath.Join(dir, "item.txt")
	if err := os.WriteFile(fileA, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("first move does not leak DropHover(true)", func(t *testing.T) {
		target := &testDropTargetWidget{rect: Rect{Origin: Pt(0, 0), Size: Sz(200, 200)}}
		var startErr error
		src := &testFileDragWidget{
			rect:  Rect{Origin: Pt(0, 0), Size: Sz(100, 100)},
			valFn: func() any { return "in-app-payload" },
			onMoved: func(at, grab Point) {
				host, ok := CurrentHost().(FileDragHost)
				if !ok {
					t.Error("CurrentHost does not implement FileDragHost")
					return
				}
				startErr = host.StartFileDrag(FileDrag{Paths: []string{fileA}})
			},
		}

		p := NewProbe(&testStackWidget{children: []Widget{src, target}}, Sz(200, 200))
		defer p.Close()

		p.Press(Pt(10, 10))
		p.Move(Pt(20, 10))

		if startErr != nil {
			t.Fatalf("StartFileDrag in DragMoved failed: %v", startErr)
		}
		if len(p.FileDrags()) != 1 {
			t.Fatalf("len(FileDrags) = %d, want 1", len(p.FileDrags()))
		}
		if len(target.hoverEvents) != 0 {
			t.Fatalf("orphaned DropTarget received DropHover events: %v", target.hoverEvents)
		}
		if target.dropOvers != 0 || target.drops != 0 {
			t.Fatalf("orphaned DropTarget received dropOvers=%d drops=%d", target.dropOvers, target.drops)
		}
		if src.ended != 1 || src.dropped {
			t.Fatalf("cancelled in-app drag DragEnded = (%d, %v), want (1, false)", src.ended, src.dropped)
		}

		// Subsequent release must not drop on the orphaned target either.
		p.Release(Pt(20, 10))
		if len(target.hoverEvents) != 0 || target.drops != 0 {
			t.Fatalf("after Release: hoverEvents=%v drops=%d", target.hoverEvents, target.drops)
		}
	})

	t.Run("already hovered target receives DropHover(false) and is not re-hovered", func(t *testing.T) {
		target := &testDropTargetWidget{rect: Rect{Origin: Pt(0, 0), Size: Sz(200, 200)}}
		src := &testFileDragWidget{
			rect:  Rect{Origin: Pt(0, 0), Size: Sz(100, 100)},
			valFn: func() any { return "in-app-payload" },
		}
		src.onMoved = func(at, grab Point) {
			if src.moved == 2 {
				if err := CurrentHost().(FileDragHost).StartFileDrag(FileDrag{Paths: []string{fileA}}); err != nil {
					t.Errorf("StartFileDrag failed: %v", err)
				}
			}
		}

		p := NewProbe(&testStackWidget{children: []Widget{src, target}}, Sz(200, 200))
		defer p.Close()

		p.Press(Pt(10, 10))
		// Move 1: enters target normally -> DropHover(true).
		p.Move(Pt(20, 10))
		if len(target.hoverEvents) != 1 || !target.hoverEvents[0] {
			t.Fatalf("after move 1: hoverEvents = %v, want [true]", target.hoverEvents)
		}

		// Move 2: DragMoved calls StartFileDrag -> DropHover(false), and NO re-hover!
		p.Move(Pt(30, 10))
		if len(target.hoverEvents) != 2 || !target.hoverEvents[0] || target.hoverEvents[1] {
			t.Fatalf("after move 2: hoverEvents = %v, want [true, false]", target.hoverEvents)
		}
	})

	t.Run("package StartFileDrag helper", func(t *testing.T) {
		// Outside any running host -> platform.ErrNotRunning.
		if err := StartFileDrag(FileDrag{Paths: []string{fileA}}); !errors.Is(err, platform.ErrNotRunning) {
			t.Fatalf("StartFileDrag outside host = %v, want ErrNotRunning", err)
		}

		var gotErr error
		p := NewProbe(FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Size{}) }, func(*Canvas, Rect) {}), Sz(100, 100))
		defer p.Close()
		p.Post(func() {
			gotErr = StartFileDrag(FileDrag{Paths: []string{fileA}})
		})
		p.Frame()
		if gotErr != nil {
			t.Fatalf("StartFileDrag inside Probe = %v, want nil", gotErr)
		}
		if drags := p.FileDrags(); len(drags) != 1 || len(drags[0].Paths) != 1 {
			t.Fatalf("Probe.FileDrags = %+v, want 1 drag", drags)
		}
	})

	t.Run("enum String methods", func(t *testing.T) {
		if got := ProgressNormal.String(); got != "Normal" {
			t.Fatalf("ProgressNormal.String() = %q", got)
		}
		if got := PowerBattery.String(); got != "Battery" {
			t.Fatalf("PowerBattery.String() = %q", got)
		}
		if got := PowerResume.String(); got != "Resume" {
			t.Fatalf("PowerResume.String() = %q", got)
		}
		if got := platform.SleepDisplay.String(); got != "Display" {
			t.Fatalf("SleepDisplay.String() = %q", got)
		}
	})
}

type pointerDownDragWidget struct {
	widgetseal.Impl
	filePath     string
	sawLeftDown  bool
	startErr     error
	pointerDrags int
	inState      *inputState
}

func (w *pointerDownDragWidget) Layout(c Constraints, _ Env) Size {
	return c.Constrain(Sz(100, 100))
}

func (w *pointerDownDragWidget) Paint(c *Canvas, bounds Rect) {
	c.HitPointer(bounds, w)
}

func (w *pointerDownDragWidget) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerDown:
		if w.inState != nil {
			w.sawLeftDown = w.inState.dispatchingLeftDown
		}
		w.startErr = StartFileDrag(FileDrag{Paths: []string{w.filePath}})
		return true
	case PointerDrag:
		w.pointerDrags++
		return true
	}
	return false
}

func TestPointerDownStartFileDragDoesNotStickPress(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	fileA := filepath.Join(dir, "down.txt")
	if err := os.WriteFile(fileA, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}

	w := &pointerDownDragWidget{filePath: fileA}
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	w.inState = &p.input

	p.Press(Pt(20, 20))
	if !w.sawLeftDown {
		t.Fatal("expected dispatchingLeftDown == true during left PointerDown handler")
	}
	if w.startErr != nil {
		t.Fatalf("StartFileDrag inside PointerDown = %v, want nil", w.startErr)
	}
	if p.input.pressed != nil {
		t.Fatal("in.pressed must remain nil after PointerDown handler started an OS file drag")
	}
	if p.input.drag != nil {
		t.Fatal("in.drag must remain nil after PointerDown handler started an OS file drag")
	}

	// Subsequent pointer moves without a release must NOT deliver PointerDrag.
	p.Move(Pt(40, 40))
	p.Move(Pt(60, 60))
	if w.pointerDrags != 0 {
		t.Fatalf("received %d PointerDrag events after OS file drag stole press, want 0", w.pointerDrags)
	}
}
