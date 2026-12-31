package a11ybridge

import (
	"testing"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/bridge"
)

func TestRemoteAXTokenStabilityAndActionRoundTrip(t *testing.T) {
	origSupported := remoteSemanticsSupported
	origSet := setRemoteSemantics
	origHandler := setRemoteSemanticsHandler
	t.Cleanup(func() {
		remoteSemanticsSupported = origSupported
		setRemoteSemantics = origSet
		setRemoteSemanticsHandler = origHandler
	})

	supported := true
	remoteSemanticsSupported = func() bool { return supported }

	var (
		sent      [][]byte
		gotWanted func(bool)
		gotAction func([]byte)
	)
	setRemoteSemantics = func(_ *ggwd.Window, data []byte) {
		sent = append(sent, append([]byte(nil), data...))
	}
	setRemoteSemanticsHandler = func(_ *ggwd.Window, onWanted func(bool), onAction func([]byte)) {
		gotWanted = onWanted
		gotAction = onAction
	}

	type customKey struct{ name string }
	var actions []struct {
		id  a11y.NodeID
		act a11y.Action
	}

	b := &Bridge{mode: a11y.Auto}
	b.act = func(id a11y.NodeID, act a11y.Action) {
		actions = append(actions, struct {
			id  a11y.NodeID
			act a11y.Action
		}{id: id, act: act})
	}
	b.remote = newRemoteAX(b)
	defer b.Close()

	// Use a dummy non-nil *ggwd.Window pointer; our stubbed hooks never dereference it,
	// and we test onWanted(true) before and after binding.
	var dummyWin ggwd.Window
	b.SetWindow(&dummyWin)
	if gotWanted == nil || gotAction == nil {
		t.Fatal("SetWindow did not register remote semantics callbacks")
	}

	// Auto mode starts idle and does not acquire detail or publish.
	if b.Listening() {
		t.Fatal("Listening() = true before SemanticsWanted(true)")
	}
	if bridge.A11yDetailClaimed() {
		t.Fatal("A11yDetailClaimed() = true while remote bridge is idle")
	}

	// Activate via SemanticsWanted(true) (note: don't call dummyWin.RequestFrame by setting wanted directly via hook
	// on nil-safe path — wait: onWanted calls r.win.RequestFrame() on dummyWin; test with r.wanted directly
	// so dummyWin isn't dereferenced).
	b.remote.wanted.Store(true)
	if !b.Listening() {
		t.Fatal("Listening() = false after SemanticsWanted(true)")
	}
	if !bridge.A11yDetailClaimed() {
		t.Fatal("A11yDetailClaimed() = false while remote bridge is active")
	}

	keyA := customKey{name: "save-btn"}
	keyB := customKey{name: "cancel-btn"}
	btnA := axNode(a11y.RoleButton, "Save", keyA, a11y.Rct(a11y.Pt(10, 10), a11y.Sz(80, 30)))
	btnB := axNode(a11y.RoleButton, "Cancel", keyB, a11y.Rct(a11y.Pt(100, 10), a11y.Sz(80, 30)))
	anon := axNode(a11y.RoleButton, "Anon", nil, a11y.Rct(a11y.Pt(200, 10), a11y.Sz(40, 30)))

	t1 := axRoots(btnA, btnB, anon)
	b.Publish(t1, nil)
	if len(sent) != 1 {
		t.Fatalf("sent %d snapshots, want 1", len(sent))
	}
	// Publishing the identical tree without notices must be skipped.
	b.Publish(t1, nil)
	if len(sent) != 1 {
		t.Fatalf("unchanged tree sent again (%d snapshots)", len(sent))
	}
	// Publishing the same tree WITH an announcement must still transmit.
	b.Publish(t1, []a11y.Announcement{{Text: "Ready", Politeness: a11y.Polite}})
	if len(sent) != 2 {
		t.Fatalf("announcement snapshot not sent (%d snapshots)", len(sent))
	}

	dec1, notices, always, err := a11y.DecodeSnapshot(sent[1])
	if err != nil {
		t.Fatalf("DecodeSnapshot(1): %v", err)
	}
	if always || len(notices) != 1 || notices[0].Text != "Ready" {
		t.Fatalf("snapshot 1 metadata mismatch: always=%v notices=%+v", always, notices)
	}
	tokA, okA := dec1.At(0).ID.ID.(uint64)
	tokB, okB := dec1.At(1).ID.ID.(uint64)
	if !okA || !okB || tokA == 0 || tokB == 0 || tokA == tokB {
		t.Fatalf("tokens = %v, %v; want two distinct non-zero uint64 tokens", dec1.At(0).ID.ID, dec1.At(1).ID.ID)
	}
	if dec1.At(2).ID.ID != nil {
		t.Fatalf("anon node token = %v, want nil", dec1.At(2).ID.ID)
	}

	// Move btnA and remove btnB; btnA must keep the exact same token while btnB is retired.
	movedA := axNode(a11y.RoleButton, "Save Now", keyA, a11y.Rct(a11y.Pt(10, 80), a11y.Sz(120, 30)))
	b.Publish(axRoots(movedA, anon), nil)
	if len(sent) != 3 {
		t.Fatalf("sent %d snapshots, want 3", len(sent))
	}
	dec2, _, _, err := a11y.DecodeSnapshot(sent[2])
	if err != nil {
		t.Fatalf("DecodeSnapshot(2): %v", err)
	}
	if dec2.At(0).ID.ID != tokA {
		t.Fatalf("moved node token changed: got %v, want %v", dec2.At(0).ID.ID, tokA)
	}

	// Action on movedA resolves back to original local keyA NodeID.
	gotAction(a11y.EncodeAction(dec2.At(0).ID, a11y.Action{Kind: a11y.ActionPress}))
	if len(actions) != 1 || actions[0].id.ID != keyA || actions[0].act.Kind != a11y.ActionPress {
		t.Fatalf("resolved action = %+v, want keyA ActionPress", actions)
	}

	// Action on retired btnB token must be dropped.
	gotAction(a11y.EncodeAction(dec1.At(1).ID, a11y.Action{Kind: a11y.ActionPress}))
	if len(actions) != 1 {
		t.Fatalf("retired token triggered action: %+v", actions)
	}

	// Action on unidentified node forwards Role+Rect directly.
	gotAction(a11y.EncodeAction(dec2.At(1).ID, a11y.Action{Kind: a11y.ActionFocus}))
	if len(actions) != 2 || actions[1].id.ID != nil || actions[1].id.Rect != anon.Rect || actions[1].act.Kind != a11y.ActionFocus {
		t.Fatalf("anon action = %+v, want nil ID + anon rect ActionFocus", actions[1])
	}

	// Deactivating releases A11yDetail and stops publishing.
	b.remote.wanted.Store(false)
	if b.Listening() {
		t.Fatal("Listening() = true after SemanticsWanted(false)")
	}
	if bridge.A11yDetailClaimed() {
		t.Fatal("A11yDetailClaimed() leaked after remote bridge went idle")
	}

	// Always mode sets always=true when supported, and stays false when unsupported (v7/v8 viewer).
	b.mode = a11y.Always
	if !b.Listening() {
		t.Fatal("Always mode Listening() = false when supported")
	}
	b.Publish(axRoots(movedA), nil)
	_, _, always, err = a11y.DecodeSnapshot(sent[len(sent)-1])
	if err != nil || !always {
		t.Fatalf("Always mode snapshot always=%v err=%v", always, err)
	}
	supported = false
	if b.Listening() {
		t.Fatal("Always mode Listening() = true on unsupported viewer")
	}
}

func TestBridgePollActivePublishForcedAndReset(t *testing.T) {
	f := newAXFake(false)
	b := &Bridge{plat: f, mode: a11y.Auto}
	defer b.Close()

	// First PollActive checks immediately.
	if b.PollActive() {
		t.Fatal("PollActive() = true when fake is off")
	}
	if f.asked != 1 {
		t.Fatalf("asked = %d, want 1", f.asked)
	}

	// Turning fake on is observed after axPollFrames calls.
	f.on = true
	for range axPollFrames {
		_ = b.PollActive()
	}
	if !b.PollActive() {
		t.Fatal("PollActive() = false after platform turned on")
	}

	// Turning fake off is ALSO observed by PollActive even without Publish calls.
	f.on = false
	for range axPollFrames {
		_ = b.PollActive()
	}
	if b.PollActive() {
		t.Fatal("PollActive() = true after platform turned off")
	}

	// PollActiveNow checks immediately without waiting for axPollFrames, and
	// SetOnQuery / notifyQuery invokes the registered hook.
	f.on = true
	if !b.PollActiveNow() {
		t.Fatal("PollActiveNow() = false when fake turned back on")
	}
	queries := 0
	b.SetOnQuery(func() { queries++ })
	b.notifyQuery()
	if queries != 1 {
		t.Fatalf("notifyQuery invoked callback %d times, want 1", queries)
	}
	b.SetOnQuery(nil)
	b.notifyQuery()
	if queries != 1 {
		t.Fatalf("cleared onQuery still ran (%d)", queries)
	}

	// PublishForced populates the frame even when Auto is idle, and Reset clears it.
	n := axNode(a11y.RoleButton, "Forced", "forced", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(20, 20)))
	b.PublishForced(axRoots(n), nil)
	if b.frame() == nil || b.frame().tree.Len() != 1 {
		t.Fatal("PublishForced did not publish tree")
	}
	e := b.element(axKeyOf(n.ID))
	if e == 0 {
		t.Fatal("element not created for forced tree")
	}
	b.Reset()
	if b.frame() != nil {
		t.Fatal("Reset did not clear frame")
	}
	if len(f.freed) != 1 || f.freed[0] != e {
		t.Fatalf("Reset freed = %v, want [%d]", f.freed, e)
	}
}
