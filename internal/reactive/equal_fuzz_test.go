package reactive

import (
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func TestWatchDoesNotTrackReadsInsideCallback(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	watched := State(1)
	unwatched := State(10)

	var seen []int
	dispose := rt.Root(func() {
		Watch(watched, func(v int) {
			seen = append(seen, v+Get(unwatched))
		})
	})
	defer dispose()

	// Initial user-effect pass delivers the initial value of watched.
	rt.FlushUsers(nil)
	if len(seen) != 1 || seen[0] != 11 {
		t.Fatalf("after initial FlushUsers, seen = %v, want [11]", seen)
	}

	// Updating a signal that was only read inside Watch's callback must NOT re-run Watch.
	Set(unwatched, 20)
	rt.FlushUsers(nil)
	if len(seen) != 1 {
		t.Fatalf("Watch re-ran when signal read inside callback changed: seen = %v, want [11]", seen)
	}

	// Updating the watched signal fires the callback once and reads the updated unwatched value.
	Set(watched, 2)
	rt.FlushUsers(nil)
	if len(seen) != 2 || seen[1] != 22 {
		t.Fatalf("after watched.Set(2), seen = %v, want [11 22]", seen)
	}

	// Another unwatched update still must NOT trigger Watch.
	Set(unwatched, 30)
	rt.FlushUsers(nil)
	if len(seen) != 2 {
		t.Fatalf("Watch re-ran on second unwatched write: seen = %v, want [11 22]", seen)
	}
}

type ptrEqualItem struct {
	id int
}

// Equal intentionally dereferences both receiver and argument to verify that
// ComparableEqual guards both nil operands before invoking Equal.
func (p *ptrEqualItem) Equal(other *ptrEqualItem) bool {
	return p.id == other.id
}

type ifaceEqual interface {
	Equal(ifaceEqual) bool
}

type ifaceEqualImpl struct {
	id int
}

func (p *ifaceEqualImpl) Equal(other ifaceEqual) bool {
	return p.id == other.(*ifaceEqualImpl).id
}

func TestComparableEqualGuardsBothNil(t *testing.T) {
	t.Parallel()
	eqPtr := ComparableEqual[*ptrEqualItem]()
	a := &ptrEqualItem{id: 1}
	b := &ptrEqualItem{id: 1}
	c := &ptrEqualItem{id: 2}

	if !eqPtr(nil, nil) {
		t.Fatal("eqPtr(nil, nil) = false, want true")
	}
	if eqPtr(nil, a) {
		t.Fatal("eqPtr(nil, a) = true, want false")
	}
	if eqPtr(a, nil) {
		t.Fatal("eqPtr(a, nil) = true, want false")
	}
	if !eqPtr(a, b) {
		t.Fatal("eqPtr(a, b) = false, want true")
	}
	if eqPtr(a, c) {
		t.Fatal("eqPtr(a, c) = true, want false")
	}

	// Also verify interface nil safety symmetrically.
	eqIface := ComparableEqual[ifaceEqual]()
	var nilIface ifaceEqual
	var typedNilIface ifaceEqual = (*ifaceEqualImpl)(nil)
	nonNilIface := ifaceEqual(&ifaceEqualImpl{id: 7})

	if !eqIface(nilIface, nilIface) {
		t.Fatal("eqIface(nil, nil) = false, want true")
	}
	if eqIface(nilIface, nonNilIface) || eqIface(nonNilIface, nilIface) {
		t.Fatal("eqIface with nil interface returned true")
	}
	if eqIface(typedNilIface, nonNilIface) || eqIface(nonNilIface, typedNilIface) {
		t.Fatal("eqIface with typed-nil interface returned true")
	}
	if !eqIface(nonNilIface, ifaceEqual(&ifaceEqualImpl{id: 7})) {
		t.Fatal("eqIface equal values returned false")
	}

	// Verify State transitions to/from nil do not panic.
	s := State[*ptrEqualItem](a)
	Set(s, nil)
	if Get(s) != nil {
		t.Fatalf("after Set(nil), got %v, want nil", Get(s))
	}
	Set(s, a)
	if Get(s) != a {
		t.Fatalf("after Set(a), got %v, want %v", Get(s), a)
	}
}

func TestComparableEqualNilSafetyPBT(t *testing.T) {
	homun.Check(t, comparableEqualNilSafety, homun.WithChecks(300))
}

func FuzzComparableEqualNilSafety(f *testing.F) {
	homun.Fuzz(f, comparableEqualNilSafety)
}

func comparableEqualNilSafety(t *homun.T) {
	aSet, bSet := t.Draw("a set", gen.Bool()), t.Draw("b set", gen.Bool())
	aID, bID := t.Draw("a", gen.Int()), t.Draw("b", gen.Int())
	if t.Draw("same ID", gen.Bool()) {
		bID = aID
	}
	t.Cover("both nil", 5, !aSet && !bSet)
	t.Cover("nil left", 5, !aSet && bSet)
	t.Cover("nil right", 5, aSet && !bSet)
	t.Cover("equal values", 2, aSet && bSet && aID == bID)
	t.Cover("different values", 2, aSet && bSet && aID != bID)
	eq := ComparableEqual[*ptrEqualItem]()
	var a, b *ptrEqualItem
	if aSet {
		a = &ptrEqualItem{id: aID}
	}
	if bSet {
		b = &ptrEqualItem{id: bID}
	}
	ab := eq(a, b)
	ba := eq(b, a)
	if ab != ba {
		t.Fatalf("symmetry violated: eq(%v, %v)=%v != eq(%v, %v)=%v", a, b, ab, b, a, ba)
	}
	if !eq(a, a) || !eq(b, b) {
		t.Fatalf("reflexivity violated for a=%v b=%v", a, b)
	}
	want := (!aSet && !bSet) || (aSet && bSet && aID == bID)
	if ab != want {
		t.Fatalf("eq(%v, %v) = %v, want %v", a, b, ab, want)
	}
}
