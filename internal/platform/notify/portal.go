package notify

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/platform/dbus"
	"github.com/ironpark/ggui/internal/platform/portal"
)

const (
	portalActionMatchRule = "type='signal',sender='org.freedesktop.portal.Desktop',path='/org/freedesktop/portal/desktop',interface='org.freedesktop.portal.Notification',member='ActionInvoked'"
	maxPortalSent         = 256
)

func newPortalNonce() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b[:])
}

// portalNotificationArgs builds the a{sv} vardict for
// org.freedesktop.portal.Notification.AddNotification(id, notification).
//
// Version 2 fields (such as "sound") are only emitted when version >= 2,
// because v1 portals (<=1.18) reject unknown keys with InvalidArgs. Action
// names avoid the "app." prefix so clicks are delivered back over the portal's
// ActionInvoked signal rather than requiring org.freedesktop.Application D-Bus
// activation.
func portalNotificationArgs(n Notification, o Options, version uint32) []dbus.DictEntry {
	entries := []dbus.DictEntry{
		{Key: "title", Val: dbus.Variant{Sig: "s", Val: n.Title}},
		{Key: "body", Val: dbus.Variant{Sig: "s", Val: joinSubtitle(n)}},
		{Key: "default-action", Val: dbus.Variant{Sig: "s", Val: fdDefaultAction}},
	}
	if o.Icon != "" {
		// Serialized GThemedIcon: ("themed", <['icon-name']>)
		entries = append(entries, dbus.DictEntry{
			Key: "icon",
			Val: dbus.Variant{
				Sig: "(sv)",
				Val: []any{"themed", dbus.Variant{Sig: "as", Val: []string{o.Icon}}},
			},
		})
	}
	if len(n.Actions) > 0 {
		buttons := make([]any, 0, len(n.Actions))
		for _, a := range n.Actions {
			buttons = append(buttons, []dbus.DictEntry{
				{Key: "label", Val: dbus.Variant{Sig: "s", Val: a.Title}},
				{Key: "action", Val: dbus.Variant{Sig: "s", Val: fdActionPrefix + a.ID}},
			})
		}
		entries = append(entries, dbus.DictEntry{
			Key: "buttons",
			Val: dbus.Variant{Sig: "aa{sv}", Val: buttons},
		})
	}
	if version >= 2 {
		sound := "silent"
		if n.Sound {
			sound = "default"
		}
		entries = append(entries, dbus.DictEntry{
			Key: "sound",
			Val: dbus.Variant{Sig: "s", Val: sound},
		})
	}
	return entries
}

// portalSentStore tracks recently posted portal notifications so ActionInvoked
// signals can recover the caller's original ID, Data, and Foreground metadata.
// Because org.freedesktop.portal.Notification has no NotificationClosed signal,
// the store is bounded to maxPortalSent entries with FIFO eviction.
type portalSentStore struct {
	mu      sync.Mutex
	seq     uint64
	evicted bool
	order   []string
	entries map[string]portalSentEntry
}

type portalSentEntry struct {
	gen  uint64
	sent fdSent
}

type portalRollback struct {
	gen     uint64
	hadPrev bool
	prev    portalSentEntry
}

func (s *portalSentStore) nextSeq() uint64 {
	s.mu.Lock()
	s.seq++
	n := s.seq
	s.mu.Unlock()
	return n
}

// put inserts or replaces key and returns a rollback token that restores the
// previous entry (if any) when AddNotification fails.
func (s *portalSentStore) put(key string, sent fdSent) portalRollback {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]portalSentEntry)
	}
	s.seq++
	gen := s.seq
	prev, hadPrev := s.entries[key]
	if hadPrev {
		if idx := slices.Index(s.order, key); idx >= 0 {
			s.order = append(s.order[:idx], s.order[idx+1:]...)
		}
	}
	s.entries[key] = portalSentEntry{gen: gen, sent: sent}
	s.order = append(s.order, key)
	for len(s.order) > maxPortalSent {
		oldest := s.order[0]
		s.order = s.order[1:]
		delete(s.entries, oldest)
		s.evicted = true
	}
	return portalRollback{gen: gen, hadPrev: hadPrev, prev: prev}
}

// rollback restores the entry replaced by put (or deletes key if it was new),
// only if no newer post has overwritten key in the meantime.
func (s *portalSentStore) rollback(key string, rb portalRollback) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.entries[key]
	if !ok || cur.gen != rb.gen {
		return
	}
	if rb.hadPrev {
		s.entries[key] = rb.prev
		return
	}
	delete(s.entries, key)
	if idx := slices.Index(s.order, key); idx >= 0 {
		s.order = append(s.order[:idx], s.order[idx+1:]...)
	}
}

func (s *portalSentStore) delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[key]; !ok {
		return
	}
	delete(s.entries, key)
	if idx := slices.Index(s.order, key); idx >= 0 {
		s.order = append(s.order[:idx], s.order[idx+1:]...)
	}
}

func (s *portalSentStore) lookup(key string) (fdSent, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[key]
	if !ok {
		return fdSent{}, false
	}
	return e.sent, true
}

func (s *portalSentStore) mayExist(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[key]; ok {
		return true
	}
	return s.evicted
}

// portalNotifier runs org.freedesktop.portal.Notification over a D-Bus
// connection. Kept portable so its full wire behavior is tested on every OS.
//
// Each notifier uses a random per-instance nonce prefix on every wire
// notification ID ("ggui-<nonce>-id-<userID>" / "ggui-<nonce>-anon-<seq>") so
// xdg-desktop-portal >= 1.21's broadcast ActionInvoked signals never trigger
// another ggui process's handlers, and anonymous notifications from a new run
// never overwrite notifications left from an earlier run.
type portalNotifier struct {
	conn       *dbus.Conn
	nonce      string
	wirePrefix string
	appID      string

	mu         sync.Mutex
	version    uint32
	owner      string
	needReinit bool

	reinitMu sync.Mutex
	store    portalSentStore
}

func newPortalNotifier(ctx context.Context, conn *dbus.Conn, appID string) (*portalNotifier, error) {
	if conn == nil {
		return nil, portal.ErrUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}

	// Register match rules BEFORE querying GetNameOwner so owner changes
	// during startup cannot be missed.
	if err := addPortalMatch(ctx, conn, portalActionMatchRule); err != nil {
		return nil, err
	}
	if err := addPortalMatch(ctx, conn, portal.NameOwnerChangedMatchRule); err != nil {
		return nil, err
	}

	ver, err := portal.Version(ctx, conn, portal.NotificationInterface)
	if err != nil {
		return nil, err
	}
	if ver < 1 {
		return nil, portal.ErrUnavailable
	}

	ownerCtx, cancelOwner := context.WithTimeout(ctx, portal.DefaultCallTimeout)
	rep, err := conn.Call(ownerCtx, portal.DBusDest, portal.DBusPath, portal.DBusInterface, "GetNameOwner", "s", portal.Dest)
	cancelOwner()
	if err != nil {
		if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
		}
		return nil, err
	}
	var owner string
	if len(rep.Body) > 0 {
		owner, _ = rep.Body[0].(string)
	}
	if owner == "" {
		return nil, portal.ErrUnavailable
	}

	portal.RegisterHostApp(ctx, conn, appID)

	nonce := newPortalNonce()
	return &portalNotifier{
		conn:       conn,
		nonce:      nonce,
		wirePrefix: "ggui-" + nonce + "-",
		appID:      appID,
		version:    ver,
		owner:      owner,
	}, nil
}

func addPortalMatch(ctx context.Context, conn *dbus.Conn, rule string) error {
	matchCtx, cancel := context.WithTimeout(ctx, portal.DefaultCallTimeout)
	defer cancel()
	err := conn.AddMatch(matchCtx, rule)
	if err != nil && ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", portal.ErrUnavailable, err)
	}
	return err
}

func (p *portalNotifier) wireKey(userID string) string {
	if userID != "" {
		return p.wirePrefix + "id-" + userID
	}
	return p.wirePrefix + "anon-" + strconv.FormatUint(p.store.nextSeq(), 10)
}

// ensureReinit refreshes interface version and host Registry registration after
// xdg-desktop-portal restarts under a new unique bus name.
func (p *portalNotifier) ensureReinit(ctx context.Context) {
	p.reinitMu.Lock()
	defer p.reinitMu.Unlock()

	p.mu.Lock()
	if !p.needReinit || p.owner == "" {
		p.mu.Unlock()
		return
	}
	seenOwner := p.owner
	appID := p.appID
	p.mu.Unlock()

	if ver, err := portal.Version(ctx, p.conn, portal.NotificationInterface); err == nil && ver >= 1 {
		p.mu.Lock()
		p.version = ver
		p.mu.Unlock()
	}
	portal.RegisterHostApp(ctx, p.conn, appID)

	p.mu.Lock()
	if p.owner == seenOwner {
		p.needReinit = false
	}
	p.mu.Unlock()
}

func (p *portalNotifier) post(ctx context.Context, n Notification, o Options) error {
	p.ensureReinit(ctx)

	wireID := p.wireKey(n.ID)
	sent := fdSent{id: n.ID, data: n.Data, foreground: foregroundIDs(n.Actions)}
	// Record before AddNotification so an immediate ActionInvoked signal is
	// never missed; roll back to the prior entry if the RPC fails.
	rb := p.store.put(wireID, sent)

	p.mu.Lock()
	ver := p.version
	p.mu.Unlock()

	callCtx, cancel := context.WithTimeout(ctx, portal.DefaultCallTimeout)
	defer cancel()
	_, err := p.conn.Call(callCtx, portal.Dest, portal.Path, portal.NotificationInterface, "AddNotification", "sa{sv}", wireID, portalNotificationArgs(n, o, ver))
	if err != nil {
		p.store.rollback(wireID, rb)
		if portal.IsDenied(err) {
			return fmt.Errorf("%w: %w", ErrDenied, err)
		}
		return fmt.Errorf("portal notification: %w", err)
	}
	return nil
}

func (p *portalNotifier) remove(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	wireID := p.wireKey(id)
	if !p.store.mayExist(wireID) {
		return nil
	}
	callCtx, cancel := context.WithTimeout(ctx, portal.DefaultCallTimeout)
	defer cancel()
	if _, err := p.conn.Call(callCtx, portal.Dest, portal.Path, portal.NotificationInterface, "RemoveNotification", "s", wireID); err != nil {
		return err
	}
	p.store.delete(wireID)
	return nil
}

// handleSignal processes NameOwnerChanged (for portal restarts) and
// org.freedesktop.portal.Notification.ActionInvoked signals. It returns the
// decoded Response if m matched a tracked notification belonging to this
// notifier instance.
func (p *portalNotifier) handleSignal(m *dbus.Message) (Response, bool) {
	if m == nil || m.Type != dbus.MsgSignal {
		return Response{}, false
	}
	if m.Interface == portal.DBusInterface && m.Member == "NameOwnerChanged" {
		if (m.Sender != "" && m.Sender != portal.DBusDest) || len(m.Body) != 3 {
			return Response{}, false
		}
		name, ok1 := m.Body[0].(string)
		_, ok2 := m.Body[1].(string)
		newOwner, ok3 := m.Body[2].(string)
		if !ok1 || !ok2 || !ok3 || name != portal.Dest {
			return Response{}, false
		}
		p.mu.Lock()
		changed := p.owner != newOwner
		p.owner = newOwner
		if newOwner != "" && changed {
			p.needReinit = true
		}
		p.mu.Unlock()
		if newOwner != "" && changed {
			go p.ensureReinit(context.Background())
		}
		return Response{}, false
	}

	if m.Path != portal.Path || m.Interface != portal.NotificationInterface || m.Member != "ActionInvoked" {
		return Response{}, false
	}
	p.mu.Lock()
	owner := p.owner
	p.mu.Unlock()
	// Fail-closed: never accept ActionInvoked unless m.Sender matches the
	// authenticated unique bus owner of org.freedesktop.portal.Desktop.
	if owner == "" || m.Sender != owner {
		return Response{}, false
	}
	if (m.Sig != "" && m.Sig != "ssav") || len(m.Body) != 3 {
		return Response{}, false
	}
	wireID, ok1 := m.Body[0].(string)
	key, ok2 := m.Body[1].(string)
	if _, ok3 := m.Body[2].([]any); !ok1 || !ok2 || !ok3 {
		return Response{}, false
	}
	if !strings.HasPrefix(wireID, p.wirePrefix) {
		return Response{}, false
	}
	sent, ok := p.store.lookup(wireID)
	if !ok {
		return Response{}, false
	}
	action, ok := fdAction(key)
	if !ok {
		return Response{}, false
	}
	return Response{
		ID:         sent.id,
		Data:       sent.data,
		Action:     action,
		Foreground: action == "" || slices.Contains(sent.foreground, action),
	}, true
}
