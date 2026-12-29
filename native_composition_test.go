package ggui

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggwd/native"
)

// fakeComposition is the surface of a window that makes visuals.
type fakeComposition struct {
	log     *[]string
	next    uintptr
	visuals []uintptr
}

func (c *fakeComposition) say(format string, args ...any) {
	*c.log = append(*c.log, fmt.Sprintf(format, args...))
}
func (c *fakeComposition) DCompDevice() uintptr { return 7 }
func (c *fakeComposition) CreateUnderlayVisual() (uintptr, error) {
	c.next++
	c.visuals = append(c.visuals, c.next)
	return c.next, nil
}
func (c *fakeComposition) SetUnderlayVisualBounds(v uintptr, bounds, clip image.Rectangle, visible bool) error {
	c.say("visual %d %v %v %v", v, bounds, clip, visible)
	return nil
}
func (c *fakeComposition) RemoveUnderlayVisual(v uintptr) {
	c.say("remove %d", v)
	c.visuals = slices.DeleteFunc(c.visuals, func(o uintptr) bool { return o == v })
}
func (c *fakeComposition) CommitDComp() error { c.say("commit"); return nil }

// composedView is a NativeView that writes down what it is asked.
type composedView struct {
	log  *[]string
	at   NativeAttachment
	p    NativePlacement
	fail error
}

func (v *composedView) Attach(at NativeAttachment) error {
	v.at = at
	*v.log = append(*v.log, fmt.Sprintf("attach %d", at.Visual))
	return v.fail
}
func (v *composedView) Place(p NativePlacement) { v.p = p; *v.log = append(*v.log, "place") }
func (v *composedView) Detach()                 { *v.log = append(*v.log, "detach") }

// composed is a view on a window of a composition, with a handle of its own.
type composed struct {
	*testing.T
	log  []string
	view *composedView
	host *NativeHost
	refs map[uintptr]int
}

func newComposed(t *testing.T) *composed {
	c := &composed{T: t, refs: map[uintptr]int{}}
	c.view = &composedView{log: &c.log}
	c.host = NewNativeHost(c.view)
	retain, release := retainCOM, releaseCOM
	retainCOM = func(o uintptr) { c.refs[o]++ }
	releaseCOM = func(o uintptr) { c.refs[o]-- }
	t.Cleanup(func() {
		c.host.Close()
		for o, n := range c.refs {
			if n != 0 {
				t.Errorf("%d references to %d are left", n, o)
			}
		}
		retainCOM, releaseCOM = retain, release
	})
	return c
}

func (c *composed) surface(hwnd uintptr) *fakeComposition {
	f := &fakeComposition{log: &c.log, next: hwnd * 100}
	webview.RegisterDCompHost(hwnd, f)
	c.Cleanup(func() { webview.UnregisterDCompHostIf(hwnd, f) })
	return f
}

func (c *composed) attach(w *Window, hwnd uintptr) bool {
	_, _, _, ok := c.host.h.attach(w, nativeTarget{platform: native.PlatformWin32, windowHandle: hwnd, scale: 1.5}, true)
	return ok
}

func (c *composed) want(when string, want ...string) {
	c.Helper()
	if !slices.Equal(c.log, want) {
		c.Errorf("%s: %q, want %q", when, c.log, want)
	}
	c.log = nil
}

func composedWindow(t *testing.T) *Window {
	p := NewWindowProbe(func() Widget { return nil }, Sz(200, 150))
	t.Cleanup(p.Close)
	return p.Window()
}

// ggui makes the visual, puts it on whole pixels, commits what the view did
// to it, and takes it away once the view is hidden.
func TestNativeViewInAVisual(t *testing.T) {
	c := newComposed(t)
	w := composedWindow(t)
	s := c.surface(1)
	if !c.attach(w, 1) {
		t.Fatal("the view is not attached")
	}
	if c.view.at.Window != 1 || c.view.at.Device != 7 {
		t.Errorf("attached to %+v", c.view.at)
	}
	c.want("attached", "attach 101")
	h := c.host.h
	h.view.nativePlace(nativePlacement{bounds: image.Rect(1, 1, 11, 21), clip: image.Rect(1, 3, 11, 21), scale: 1.5, visible: true})
	c.want("placed", "visual 101 (1,1)-(17,32) (1,4)-(17,32) true", "place", "commit")
	if want := image.Rect(1, 1, 17, 32); c.view.p.Pixels != want {
		t.Errorf("its pixels are %v, want %v", c.view.p.Pixels, want)
	}
	h.view.nativePlace(nativePlacement{bounds: image.Rect(1, 1, 11, 21), clip: image.Rect(1, 3, 11, 21), scale: 1.5})
	c.want("not presentable", "visual 101 (1,1)-(17,32) (1,4)-(17,32) false", "place", "commit")

	h.detachFrom(w)
	c.want("gone", "detach", "visual 101 (0,0)-(0,0) (0,0)-(0,0) false", "place", "remove 101", "commit")
	if !c.attach(w, 1) {
		t.Fatal("the view is not attached again")
	}
	c.want("back", "attach 102")
	c.host.Close()
	c.want("closed", "remove 102", "commit")
	if len(s.visuals) != 0 {
		t.Errorf("visuals %v are left", s.visuals)
	}
}

// A hide that comes late, once another window has the view, leaves its visual.
func TestNativeViewMovesToAnotherVisual(t *testing.T) {
	c := newComposed(t)
	a, b := composedWindow(t), composedWindow(t)
	c.surface(1)
	in := c.surface(2)
	c.attach(a, 1)
	c.attach(b, 2)
	c.want("moved", "attach 101", "remove 101", "commit", "attach 201")
	c.host.h.view.nativePlace(nativePlacement{})
	if len(in.visuals) != 1 {
		t.Error("a late hide took the visual of the window that has the view")
	}
}

// A view that fails to attach leaves nothing behind.
func TestNativeViewFailsInAVisual(t *testing.T) {
	c := newComposed(t)
	w := composedWindow(t)
	if c.attach(w, 1) {
		t.Error("the view is attached to a window that has no composition")
	}
	c.want("no composition")
	s := c.surface(1)
	c.view.fail = errors.New("not now")
	if c.attach(w, 1) || len(s.visuals) != 0 {
		t.Errorf("a view that failed is attached, or left visuals %v", s.visuals)
	}
}

// A window that loses its surface detaches the view, whose visual stays valid
// until then, and attaches it to the next surface.
func TestNativeViewOutlivesItsSurface(t *testing.T) {
	c := newComposed(t)
	w := composedWindow(t)
	s := c.surface(1)
	c.attach(w, 1)
	c.log = nil
	webview.UnregisterDCompHostIf(1, s)
	if c.refs[101] != 1 || c.refs[7] != 1 {
		t.Errorf("the view's visual is gone before it is told: %v", c.refs)
	}
	c.want("before the window's turn")
	w.runPosted()
	c.want("the surface gone", "detach")
	if c.view.at.Lease.Live() || c.attach(w, 1) {
		t.Error("the view is attached to a surface that is gone")
	}
	c.surface(1).next = 110
	if !c.attach(w, 1) {
		t.Fatal("the view is not attached to the new surface")
	}
	if c.refs[101] != 0 || c.refs[111] != 1 {
		t.Errorf("references: %v", c.refs)
	}
	c.want("the next surface", "remove 101", "commit", "attach 111")
}
