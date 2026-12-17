package webview

import (
	"image"
	"sync"
	"testing"
)

type mockDCompHost struct {
	mu      sync.Mutex
	device  uintptr
	nextVis uintptr
	visuals map[uintptr]mockDCompVisual
	commits int
}

type mockDCompVisual struct {
	bounds  image.Rectangle
	clip    image.Rectangle
	visible bool
}

func newMockDCompHost(device uintptr) *mockDCompHost {
	return &mockDCompHost{
		device:  device,
		nextVis: 0x1000,
		visuals: make(map[uintptr]mockDCompVisual),
	}
}

func (m *mockDCompHost) DCompDevice() uintptr { return m.device }

func (m *mockDCompHost) CreateUnderlayVisual() (uintptr, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextVis += 0x10
	v := m.nextVis
	m.visuals[v] = mockDCompVisual{}
	return v, nil
}

func (m *mockDCompHost) SetUnderlayVisualBounds(visual uintptr, bounds, clip image.Rectangle, visible bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.visuals[visual] = mockDCompVisual{bounds: bounds, clip: clip, visible: visible}
	return nil
}

func (m *mockDCompHost) RemoveUnderlayVisual(visual uintptr) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.visuals, visual)
}

func (m *mockDCompHost) CommitDComp() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.commits++
	return nil
}

func TestDCompHostRegistryLifecycle(t *testing.T) {
	const hwnd uintptr = 0xfeedbeef
	h1 := newMockDCompHost(0x1111)
	h2 := newMockDCompHost(0x2222)
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	if LookupDCompHost(0) != nil {
		t.Fatal("LookupDCompHost(0) should be nil")
	}
	RegisterDCompHost(0, h1)
	RegisterDCompHost(hwnd, nil)
	if LookupDCompHost(hwnd) != nil {
		t.Fatal("nil host should not register")
	}

	RegisterDCompHost(hwnd, h1)
	if got := LookupDCompHost(hwnd); got != h1 {
		t.Fatalf("LookupDCompHost = %v, want h1", got)
	}

	// Exercise DCompHost visual lifecycle.
	vis, err := h1.CreateUnderlayVisual()
	if err != nil || vis == 0 {
		t.Fatalf("CreateUnderlayVisual: vis=%x err=%v", vis, err)
	}
	b := image.Rect(10, 20, 410, 320)
	c := image.Rect(10, 20, 400, 300)
	if err := h1.SetUnderlayVisualBounds(vis, b, c, true); err != nil {
		t.Fatal(err)
	}
	if err := h1.CommitDComp(); err != nil {
		t.Fatal(err)
	}
	h1.RemoveUnderlayVisual(vis)
	if len(h1.visuals) != 0 || h1.commits != 1 {
		t.Fatalf("unexpected visual state: visuals=%d commits=%d", len(h1.visuals), h1.commits)
	}

	// Replace with h2; UnregisterDCompHostIf(h1) must NOT clobber h2.
	RegisterDCompHost(hwnd, h2)
	UnregisterDCompHostIf(hwnd, h1)
	if got := LookupDCompHost(hwnd); got != h2 {
		t.Fatalf("UnregisterDCompHostIf(h1) clobbered h2: got %v", got)
	}

	UnregisterDCompHostIf(hwnd, h2)
	if got := LookupDCompHost(hwnd); got != nil {
		t.Fatalf("expected nil after UnregisterDCompHostIf(h2), got %v", got)
	}

	// Concurrent stress under -race.
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(id uintptr) {
			defer wg.Done()
			key := hwnd + id + 1
			h := newMockDCompHost(id + 1)
			for range 100 {
				RegisterDCompHost(key, h)
				_ = LookupDCompHost(key)
				UnregisterDCompHostIf(key, h)
			}
		}(uintptr(i))
	}
	wg.Wait()
}
