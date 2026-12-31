package a11y

import (
	"reflect"
	"testing"
)

func TestWireSnapshotRoundTrip(t *testing.T) {
	t.Parallel()

	textVal := "hello 😀 world\nline2"
	nodes := []SemNode{
		{
			Parent: -1,
			ID:     NodeID{ID: "root-win", Role: RoleWindow, Rect: Rct(Pt(0, 0), Sz(800, 600))},
			Node: Node{
				Role:        RoleWindow,
				Name:        "Main Window",
				Description: "Primary workspace",
				Actions:     ActionFocus,
			},
			Rect: Rct(Pt(0, 0), Sz(800, 600)),
			Full: Rct(Pt(0, 0), Sz(800, 600)),
		},
		{
			Parent: 0,
			ID:     NodeID{ID: "editor", Role: RoleTextField, Rect: Rct(Pt(10, 20), Sz(300, 80))},
			Node: Node{
				Role:     RoleTextField,
				Name:     "Editor",
				Value:    textVal,
				SelStart: 6,
				SelEnd:   10,
				Actions:  ActionFocus | ActionSetValue | ActionSetSelection,
				Runs: []TextRun{
					{
						Rect:  Rct(Pt(12, 22), Sz(200, 20)),
						Start: 0,
						End:   16,
						Stops: []TextStop{{Byte: 0, X: 0}, {Byte: 6, X: 40}, {Byte: 10, X: 60}, {Byte: 16, X: 100}},
					},
					{
						Rect:  Rct(Pt(12, 42), Sz(80, 20)),
						Start: 17,
						End:   len(textVal),
						Stops: []TextStop{{Byte: 17, X: 0}, {Byte: len(textVal), X: 50}},
					},
				},
			},
			Rect: Rct(Pt(10, 20), Sz(300, 80)),
			Full: Rct(Pt(10, 20), Sz(300, 120)),
		},
		{
			Parent: 0,
			// Unidentified node (token 0) with differing ID.Role and ID.Rect.
			ID: NodeID{ID: nil, Role: RoleRow, Rect: Rct(Pt(10, 110), Sz(200, 30))},
			Node: Node{
				Role:      RoleTreeItem,
				Name:      "Folder",
				Level:     2,
				Min:       0,
				Max:       10,
				Now:       3.5,
				Checked:   TriMixed,
				Expanded:  ExpandOpen,
				Selected:  true,
				Disabled:  true,
				Offscreen: true,
				Actions:   ActionPress | ActionExpand | ActionCollapse | ActionSelect,
			},
			Rect: Rct(Pt(0, 0), Sz(0, 0)),
			Full: Rct(Pt(10, 110), Sz(200, 30)),
		},
	}
	tree := Build(nodes, 1)
	tokens := []uint64{101, 202, 0}
	notices := []Announcement{
		{Text: "Saved", Politeness: Polite},
		{Text: "Disk full", Politeness: Assertive},
	}

	raw := EncodeSnapshot(tree, notices, tokens, true)
	gotTree, gotNotices, always, err := DecodeSnapshot(raw)
	if err != nil {
		t.Fatalf("DecodeSnapshot: %v", err)
	}
	if !always {
		t.Fatal("always = false, want true")
	}
	if gotTree.Len() != tree.Len() || gotTree.FocusIndex() != 1 {
		t.Fatalf("decoded len=%d focus=%d, want %d, 1", gotTree.Len(), gotTree.FocusIndex(), tree.Len())
	}
	if !reflect.DeepEqual(gotTree.Roots(), tree.Roots()) {
		t.Fatalf("roots = %v, want %v", gotTree.Roots(), tree.Roots())
	}
	if !reflect.DeepEqual(gotNotices, notices) {
		t.Fatalf("notices = %+v, want %+v", gotNotices, notices)
	}

	// Verify node 0 token and children.
	n0 := gotTree.At(0)
	if n0.ID.ID != uint64(101) || !reflect.DeepEqual(n0.Children, []int{1, 2}) || n0.Description != "Primary workspace" {
		t.Fatalf("node 0 mismatch: %+v", n0)
	}

	// Verify text node runs and reconstructed UTF-16 runUnits.
	n1 := gotTree.At(1)
	if n1.ID.ID != uint64(202) || n1.Value != textVal || n1.SelStart != 6 || n1.SelEnd != 10 {
		t.Fatalf("node 1 mismatch: %+v", n1)
	}
	if len(n1.Runs) != 2 || len(n1.Runs[0].Stops) != 4 || n1.ID.Rect != Rct(Pt(10, 20), Sz(300, 80)) {
		t.Fatalf("node 1 runs/idRect mismatch: %+v", n1)
	}
	if got, want := CharCount(n1.Node), CharCount(tree.At(1).Node); got != want {
		t.Fatalf("CharCount = %d, want %d", got, want)
	}

	// Verify unidentified node keeps nil ID, explicit ID.Role, flags, range, and level.
	n2 := gotTree.At(2)
	if n2.ID.ID != nil || n2.ID.Role != RoleRow || n2.Role != RoleTreeItem ||
		n2.Checked != TriMixed || n2.Expanded != ExpandOpen ||
		!n2.Selected || !n2.Disabled || !n2.Offscreen ||
		n2.Level != 2 || n2.Min != 0 || n2.Max != 10 || n2.Now != 3.5 {
		t.Fatalf("node 2 mismatch: %+v", n2)
	}
}

func TestWireSnapshotEmpty(t *testing.T) {
	t.Parallel()
	raw := EncodeSnapshot(nil, nil, nil, false)
	tree, notices, always, err := DecodeSnapshot(raw)
	if err != nil {
		t.Fatalf("DecodeSnapshot(empty): %v", err)
	}
	if always || tree.Len() != 0 || tree.FocusIndex() != -1 || len(notices) != 0 {
		t.Fatalf("empty decode = len=%d focus=%d notices=%d always=%v", tree.Len(), tree.FocusIndex(), len(notices), always)
	}
}

func TestWireActionRoundTrip(t *testing.T) {
	t.Parallel()
	idTok := NodeID{ID: uint64(99), Role: RoleSlider, Rect: Rct(Pt(5, 6), Sz(100, 20))}
	act := Action{Kind: ActionSetValue, Text: "42", Num: 42.5, SelStart: 1, SelEnd: 2}
	raw := EncodeAction(idTok, act)
	tok, fallback, gotAct, err := DecodeAction(raw)
	if err != nil {
		t.Fatalf("DecodeAction(token): %v", err)
	}
	if tok != 99 || fallback.Role != RoleSlider || fallback.Rect != idTok.Rect || gotAct != act {
		t.Fatalf("DecodeAction(token) = tok=%d fallback=%+v act=%+v", tok, fallback, gotAct)
	}

	idAnon := NodeID{Role: RoleButton, Rect: Rct(Pt(1, 2), Sz(30, 40))}
	rawAnon := EncodeAction(idAnon, Action{Kind: ActionPress})
	tok, fallback, gotAct, err = DecodeAction(rawAnon)
	if err != nil {
		t.Fatalf("DecodeAction(anon): %v", err)
	}
	if tok != 0 || fallback != idAnon || gotAct.Kind != ActionPress {
		t.Fatalf("DecodeAction(anon) = tok=%d fallback=%+v act=%+v", tok, fallback, gotAct)
	}
}

func TestWireDecodeRejectsMalformedPayloads(t *testing.T) {
	t.Parallel()
	valid := EncodeSnapshot(Build([]SemNode{
		{Parent: -1, ID: NodeID{Role: RoleButton}, Node: Node{Role: RoleButton, Name: "OK"}},
	}, 0), []Announcement{{Text: "hi", Politeness: Polite}}, []uint64{7}, false)

	// Every truncated prefix must fail cleanly.
	for cut := range len(valid) {
		if _, _, _, err := DecodeSnapshot(valid[:cut]); err == nil {
			t.Fatalf("DecodeSnapshot accepted truncated prefix of length %d/%d", cut, len(valid))
		}
	}
	// Trailing garbage must fail.
	if _, _, _, err := DecodeSnapshot(append(append([]byte(nil), valid...), 0x00)); err == nil {
		t.Fatal("DecodeSnapshot accepted trailing byte")
	}
	// Bad version must fail.
	badVer := append([]byte(nil), valid...)
	badVer[0] = 99
	if _, _, _, err := DecodeSnapshot(badVer); err == nil {
		t.Fatal("DecodeSnapshot accepted unknown version")
	}

	// Out-of-order parent (>= node index) must fail.
	var w wireWriter
	w.u8(wireVersion)
	w.u8(0)
	w.i32(-1)
	w.uvarint(1)
	w.i32(0) // self-parent cycle
	w.u16(0)
	w.u8(0)
	w.str("button")
	w.rect(Rect{})
	w.rect(Rect{})
	w.uvarint(0)
	if _, _, _, err := DecodeSnapshot(w.buf); err == nil {
		t.Fatal("DecodeSnapshot accepted self-parent node")
	}

	validAct := EncodeAction(NodeID{ID: uint64(3), Role: RoleButton}, Action{Kind: ActionPress})
	for cut := range len(validAct) {
		if _, _, _, err := DecodeAction(validAct[:cut]); err == nil {
			t.Fatalf("DecodeAction accepted truncated prefix %d/%d", cut, len(validAct))
		}
	}
	if _, _, _, err := DecodeAction(append(append([]byte(nil), validAct...), 1)); err == nil {
		t.Fatal("DecodeAction accepted trailing byte")
	}
}
