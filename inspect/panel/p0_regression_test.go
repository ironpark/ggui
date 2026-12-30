//go:build ggui_inspector

package panel

import (
	"testing"

	"github.com/ironpark/ggui/inspect"
)

func TestKeyOfGuardsNonComparableNodeID(t *testing.T) {
	t.Parallel()
	n := &inspect.Node{
		Name:     "Custom",
		Path:     "/0/1",
		ID:       []string{"not-comparable"},
		Instance: map[string]int{"also-not-comparable": 1},
	}
	k := keyOf(n)
	if k.id != nil || k.stable {
		t.Fatalf("keyOf kept non-comparable ID: %+v", k)
	}
	m := map[inspectKey]bool{}
	m[foldKey(k)] = true
	if !m[foldKey(k)] {
		t.Fatal("foldKey lookup failed")
	}
}
