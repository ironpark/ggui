package virtual

import "testing"

func TestPrependAndSpliceFlushPendingMeasures(t *testing.T) {
	t.Parallel()
	var e Estimate[string]
	keys := []string{"a", "b", "c"}
	e.Place(keys, 20, 0)

	// Record a pending measurement on index 0 ("a" = 100), then prepend 2 rows
	// BEFORE calling Place. Without flushing pending before Prepend, "a"'s 100px
	// height would be misapplied to the newly prepended row at index 0.
	e.MeasureAt(0, "a", 100)
	e.Prepend(2)
	keys = []string{"p0", "p1", "a", "b", "c"}
	e.Place(keys, 20, 0)

	// Expected heights: p0=20, p1=20, a=100, b=20, c=20 -> offsets 0, 20, 40, 140, 160.
	if got, _ := e.Start(0); got != 0 {
		t.Fatalf("Start(0) = %v, want 0", got)
	}
	if got, _ := e.Start(1); got != 20 {
		t.Fatalf("Start(1) = %v, want 20 (p0 should stay 20, not 100)", got)
	}
	if got, _ := e.Start(2); got != 40 {
		t.Fatalf("Start(2) = %v, want 40", got)
	}
	if got, _ := e.Start(3); got != 140 {
		t.Fatalf("Start(3) = %v, want 140 ('a' should have shifted to index 2 with size 100)", got)
	}
	if got := e.Total(); got != 180 {
		t.Fatalf("Total() = %v, want 180", got)
	}
}
