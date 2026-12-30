package hotkey

import (
	"errors"
	"strings"
	"sync"

	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggui/internal/platform/x11"
	"github.com/ironpark/ggwd"
)

func x11DisplaySupported(getenv func(string) string) bool {
	if getenv("WAYLAND_DISPLAY") != "" || getenv("WAYLAND_SOCKET") != "" {
		return false
	}
	if strings.EqualFold(getenv("XDG_SESSION_TYPE"), "wayland") {
		return false
	}
	return getenv("DISPLAY") != ""
}

func x11Modifiers(m ggwd.Mods) uint16 {
	var out uint16
	if m.Shift {
		out |= x11.ModShift
	}
	if m.Ctrl {
		out |= x11.ModControl
	}
	if m.Alt {
		out |= x11.Mod1
	}
	if m.Meta {
		out |= x11.Mod4
	}
	return out
}

func x11LockMasks(base, numLock uint16) []uint16 {
	candidates := []uint16{
		base,
		base | x11.ModLock,
		base | numLock,
		base | x11.ModLock | numLock,
	}
	masks := make([]uint16, 0, 4)
	for _, m := range candidates {
		dup := false
		for _, prev := range masks {
			if prev == m {
				dup = true
				break
			}
		}
		if !dup {
			masks = append(masks, m)
		}
	}
	return masks
}

type x11BindingKey struct {
	keycode uint8
	mods    uint16
}

type x11Manager struct {
	conn    *x11.Conn
	root    uint32
	numLock uint16

	opMu     sync.Mutex // serializes GrabKey/UngrabKey wire operations
	mu       sync.Mutex // guards bindings
	bindings map[x11BindingKey]func()
	done     chan struct{}
}

func newX11Manager(conn *x11.Conn) *x11Manager {
	m := &x11Manager{
		conn:     conn,
		root:     conn.Setup.RootWindow,
		numLock:  conn.NumLockMask(),
		bindings: map[x11BindingKey]func(){},
		done:     make(chan struct{}),
	}
	go m.eventLoop()
	return m
}

func (m *x11Manager) Close() {
	_ = m.conn.Close()
	<-m.done
}

func (m *x11Manager) eventLoop() {
	defer close(m.done)
	var (
		hasLastRelease bool
		lastRelKC      uint8
		lastRelTime    uint32
	)
	const trackedMods = x11.ModShift | x11.ModControl | x11.Mod1 | x11.Mod4

	for ev := range m.conn.Events() {
		switch ev.Type {
		case x11.EventKeyRelease:
			kc, ts, _, _, _ := ev.KeyEventFields()
			hasLastRelease = true
			lastRelKC = kc
			lastRelTime = ts
		case x11.EventKeyPress:
			kc, ts, _, _, state := ev.KeyEventFields()
			// Filter X11 auto-repeat: KeyRelease immediately followed by KeyPress
			// with identical keycode and server timestamp.
			if hasLastRelease && kc == lastRelKC && ts == lastRelTime {
				hasLastRelease = false
				continue
			}
			hasLastRelease = false
			mods := (state &^ (x11.ModLock | m.numLock)) & trackedMods
			m.mu.Lock()
			fn := m.bindings[x11BindingKey{keycode: kc, mods: mods}]
			m.mu.Unlock()
			if fn != nil {
				fn()
			}
		}
	}
}

func (m *x11Manager) Register(spec Spec, fn func()) (Handle, error) {
	sym, ok := x11Keysym(spec.Key)
	if !ok {
		return nil, platerr.ErrUnsupported
	}
	m.opMu.Lock()
	defer m.opMu.Unlock()

	kc, found, err := m.conn.KeycodeForKeysym(sym)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, platerr.ErrUnsupported
	}
	baseMods := x11Modifiers(spec.Mods)
	key := x11BindingKey{keycode: kc, mods: baseMods}

	m.mu.Lock()
	if _, exists := m.bindings[key]; exists {
		m.mu.Unlock()
		return nil, ErrConflict
	}
	m.mu.Unlock()

	masks := x11LockMasks(baseMods, m.numLock)
	grabbed := make([]uint16, 0, len(masks))
	for _, mask := range masks {
		if err := m.conn.GrabKeyChecked(m.root, mask, kc); err != nil {
			for _, gm := range grabbed {
				_ = m.conn.UngrabKey(m.root, gm, kc)
			}
			if len(grabbed) > 0 {
				_ = m.conn.Sync()
			}
			var xerr *x11.Error
			if errors.As(err, &xerr) && xerr.Code == x11.ErrCodeAccess {
				return nil, ErrConflict
			}
			return nil, err
		}
		grabbed = append(grabbed, mask)
	}

	m.mu.Lock()
	m.bindings[key] = fn
	m.mu.Unlock()

	return &x11Handle{
		mgr:     m,
		key:     key,
		grabbed: grabbed,
	}, nil
}

type x11Handle struct {
	once    sync.Once
	mgr     *x11Manager
	key     x11BindingKey
	grabbed []uint16
}

func (h *x11Handle) Remove() {
	h.once.Do(func() {
		h.mgr.opMu.Lock()
		defer h.mgr.opMu.Unlock()

		h.mgr.mu.Lock()
		delete(h.mgr.bindings, h.key)
		h.mgr.mu.Unlock()

		for _, mask := range h.grabbed {
			_ = h.mgr.conn.UngrabKey(h.mgr.root, mask, h.key.keycode)
		}
		_ = h.mgr.conn.Sync()
	})
}
