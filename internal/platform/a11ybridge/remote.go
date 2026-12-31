package a11ybridge

import (
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/a11y"
)

var (
	remoteSemanticsSupported  = ggwd.RemoteSemanticsSupported
	setRemoteSemantics        = ggwd.SetRemoteSemantics
	setRemoteSemanticsHandler = ggwd.SetRemoteSemanticsHandler
)

// remoteAX bridges an app running under -tags ggwd_remote to the remote
// viewer's real platform accessibility tree. It maps each identified local
// NodeID to a stable monotonic uint64 token across frames so the viewer's
// NSAccessibility / UIA element cache preserves element identity, and maps
// incoming PerformAction tokens back to their original local NodeIDs.
type remoteAX struct {
	bridge *Bridge
	win    *ggwd.Window
	wanted atomic.Bool

	prevTree *a11y.SemTree

	mu            sync.Mutex
	nextToken     uint64
	keyToToken    map[axKey]uint64
	tokenToNodeID map[uint64]a11y.NodeID
}

func newRemoteAX(b *Bridge) *remoteAX {
	return &remoteAX{bridge: b}
}

func (r *remoteAX) setWindow(w *ggwd.Window) {
	if r.win != nil && r.win != w {
		setRemoteSemanticsHandler(r.win, nil, nil)
	}
	r.win = w
	if w == nil {
		return
	}
	setRemoteSemanticsHandler(w, r.onWanted, r.onAction)
}

func (r *remoteAX) onWanted(active bool) {
	prev := r.wanted.Swap(active)
	if active && !prev && r.win != nil {
		r.win.RequestFrame()
	}
}

func (r *remoteAX) onAction(data []byte) {
	tok, fallback, act, err := a11y.DecodeAction(data)
	if err != nil {
		return
	}
	target := fallback
	if tok != 0 {
		r.mu.Lock()
		orig, ok := r.tokenToNodeID[tok]
		r.mu.Unlock()
		if !ok {
			return
		}
		target = orig
	}
	r.bridge.perform(target, act)
}

func (r *remoteAX) listening(mode a11y.Mode) bool {
	if mode == a11y.Off || !remoteSemanticsSupported() {
		return false
	}
	if mode == a11y.Always {
		return true
	}
	return r.wanted.Load()
}

func (r *remoteAX) publish(t *a11y.SemTree, notices []a11y.Announcement, always bool) {
	if r.win == nil {
		return
	}
	if r.prevTree == t && len(notices) == 0 {
		return
	}
	n := 0
	if t != nil {
		n = t.Len()
	}
	var tokens []uint64
	if n > 0 {
		tokens = make([]uint64, n)
	}
	nextKeyToToken := make(map[axKey]uint64, n)
	nextTokenToNodeID := make(map[uint64]a11y.NodeID, n)

	r.mu.Lock()
	for i := range n {
		sn := t.Ref(i)
		k := a11y.Key(sn.ID.ID)
		if k == nil {
			continue
		}
		ak := axKey{id: k, role: sn.ID.Role}
		tok, ok := nextKeyToToken[ak]
		if !ok {
			if prevTok, existed := r.keyToToken[ak]; existed {
				tok = prevTok
			} else {
				r.nextToken++
				tok = r.nextToken
			}
			nextKeyToToken[ak] = tok
			nextTokenToNodeID[tok] = sn.ID
		}
		tokens[i] = tok
	}
	r.keyToToken = nextKeyToToken
	r.tokenToNodeID = nextTokenToNodeID
	r.mu.Unlock()

	r.prevTree = t
	data := a11y.EncodeSnapshot(t, notices, tokens, always)
	setRemoteSemantics(r.win, data)
}

func (r *remoteAX) clear() {
	r.prevTree = nil
	r.mu.Lock()
	r.keyToToken = nil
	r.tokenToNodeID = nil
	r.mu.Unlock()
}

func (r *remoteAX) close() {
	if r.win != nil {
		setRemoteSemanticsHandler(r.win, nil, nil)
		r.win = nil
	}
	r.wanted.Store(false)
	r.clear()
}
