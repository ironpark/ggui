package sumtree

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func hasPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func, reflect.Slice, reflect.String, reflect.Interface:
		return true
	case reflect.Array:
		return t.Len() > 0 && hasPointers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if hasPointers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

func TestArenaNodeLayoutsArePointerFree(t *testing.T) {
	t.Parallel()
	types := []struct {
		name string
		typ  reflect.Type
	}{
		{"extentInternal", reflect.TypeFor[extentInternal]()},
		{"extentLeaf", reflect.TypeFor[extentLeaf]()},
		{"Summary", reflect.TypeFor[Summary]()},
		{"LineEntry", reflect.TypeFor[LineEntry]()},
		{"lineLeaf", reflect.TypeFor[lineLeaf]()},
		{"lineInternal", reflect.TypeFor[lineInternal]()},
		{"Span", reflect.TypeFor[Span]()},
		{"visLeaf", reflect.TypeFor[visLeaf]()},
		{"visInternal", reflect.TypeFor[visInternal]()},
	}
	for _, tc := range types {
		if hasPointers(tc.typ) {
			t.Errorf("%s must be pointer-free (ptrdata == 0) for GC noscan", tc.name)
		}
	}
	// Verify dense ExtentTree leaf footprint stays compact (~8.5 B/row at 32 slots).
	if sz := unsafe.Sizeof(extentLeaf{}); sz > 280 {
		t.Errorf("sizeof(extentLeaf) = %d, expected <= 280 (~8.5 B/row)", sz)
	}
}

func TestExtentTreeMemoryAndSparsity(t *testing.T) {
	t.Parallel()
	var et ExtentTree
	et.Reset(1_000_000, 40, 4)
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if et.Len() != 1_000_000 || et.MeasuredCount() != 0 || et.MarkerCount() != 0 {
		t.Fatalf("unexpected counts: len=%d meas=%d mark=%d", et.Len(), et.MeasuredCount(), et.MarkerCount())
	}
	memBytes := unsafe.Sizeof(et) +
		uintptr(cap(et.nodes))*unsafe.Sizeof(extentInternal{}) +
		uintptr(cap(et.leaves))*unsafe.Sizeof(extentLeaf{})
	if memBytes >= 1024 {
		t.Fatalf("1,000,000 unmeasured rows used %d bytes, want < 1024 bytes", memBytes)
	}

	// Verify analytical queries on 1M unmeasured rows.
	wantTotal := 1_000_000*40.0 + 999_999*4.0
	if got := et.Total(); got != wantTotal {
		t.Fatalf("Total() = %v, want %v", got, wantTotal)
	}
	if start, ok := et.Start(500_000); !ok || start != 500_000*44.0 {
		t.Fatalf("Start(500000) = (%v, %v), want (%v, true)", start, ok, 500_000*44.0)
	}
	if row := et.RowAt(500_000*44.0 + 10); row != 500_000 {
		t.Fatalf("RowAt = %d, want 500000", row)
	}

	// Measure 50 visible rows around 500,000: memory must stay tiny.
	for i := 500_000; i < 500_050; i++ {
		et.MeasureAt(i, 60)
	}
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate after sparse measure: %v", err)
	}
	if et.MeasuredCount() != 50 {
		t.Fatalf("MeasuredCount = %d, want 50", et.MeasuredCount())
	}
	sparseMem := unsafe.Sizeof(et) +
		uintptr(len(et.nodes))*unsafe.Sizeof(extentInternal{}) +
		uintptr(len(et.leaves))*unsafe.Sizeof(extentLeaf{})
	if sparseMem > 4096 {
		t.Fatalf("50 measured rows in 1M list used %d bytes, expected <= 4096", sparseMem)
	}

	// Clear all 50 measurements: tree should collapse back to a single RLE leaf.
	for i := 500_000; i < 500_050; i++ {
		if !et.ClearMeasureAt(i) {
			t.Fatalf("ClearMeasureAt(%d) = false, want true", i)
		}
	}
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate after clear: %v", err)
	}
	if et.height != 0 || isDenseLeaf(et.root) || et.MeasuredCount() != 0 {
		t.Fatalf("tree did not collapse back to single RLE leaf: height=%d dense=%v meas=%d",
			et.height, isDenseLeaf(et.root), et.MeasuredCount())
	}
	if got := et.Total(); got != wantTotal {
		t.Fatalf("Total after clear = %v, want %v", got, wantTotal)
	}

	// Dense 100% measured footprint check (10,000 rows should be ~9.3 B/row).
	const denseN = 10_000
	var dense ExtentTree
	dense.Reset(denseN, 40, 0)
	for i := range denseN {
		dense.MeasureAt(i, float64(20+i%50))
	}
	if err := dense.Validate(); err != nil {
		t.Fatalf("dense Validate: %v", err)
	}
	denseUsed := uintptr(len(dense.nodes))*unsafe.Sizeof(extentInternal{}) +
		uintptr(len(dense.leaves))*unsafe.Sizeof(extentLeaf{})
	bytesPerRow := float64(denseUsed) / float64(denseN)
	if bytesPerRow > 11.0 {
		t.Fatalf("100%% measured ExtentTree used %.2f B/row, want <= 11.0 B/row", bytesPerRow)
	}
}

func TestExtentTreeZeroDriftUnderRepeatedUpdates(t *testing.T) {
	t.Parallel()
	const n = 256
	var et ExtentTree
	et.Reset(n, 30, 2)
	want := make([]float64, n)
	for i := range n {
		want[i] = float64(i+1) * 0.25
		et.MeasureAt(i, want[i])
	}

	// Hammer 10,000 updates alternating huge (1e12) and tiny (0.125) values
	// that would catastrophically destroy a delta-accumulating Fenwick tree.
	for step := range 10_000 {
		idx := (step * 73) % n
		if step%2 == 0 {
			want[idx] = 1e12 + float64(step)
		} else {
			want[idx] = 0.125 * float64(1+(step%7))
		}
		et.MeasureAt(idx, want[idx])
	}
	// Reset all rows back to tiny exact fractions.
	for i := range n {
		want[i] = 0.125
		et.MeasureAt(i, want[i])
	}
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	expectedTotal := float64(n)*0.125 + float64(n-1)*2.0
	if got := et.Total(); got != expectedTotal {
		t.Fatalf("float drift detected: Total() = %.17g, want %.17g (diff=%g)", got, expectedTotal, got-expectedTotal)
	}
	for i := 0; i <= n; i++ {
		wantStart := float64(i) * (0.125 + 2.0)
		if got, ok := et.Start(i); !ok || got != wantStart {
			t.Fatalf("Start(%d) = (%v, %v), want (%v, true)", i, got, ok, wantStart)
		}
	}
}

func TestExtentTreeEdgeCasesAndMarkers(t *testing.T) {
	t.Parallel()
	// Zero-value empty tree matches virtual.Estimate edge cases.
	var et ExtentTree
	if et.Len() != 0 || et.Total() != 0 || et.MeasuredCount() != 0 || et.MarkerCount() != 0 {
		t.Fatal("zero ExtentTree non-empty")
	}
	if s, ok := et.Start(0); !ok || s != 0 {
		t.Fatalf("empty Start(0) = (%v, %v), want (0, true)", s, ok)
	}
	if _, ok := et.Start(-1); ok {
		t.Fatal("Start(-1) should be false")
	}
	if _, ok := et.Start(1); ok {
		t.Fatal("empty Start(1) should be false")
	}
	if et.RowAt(0) != 0 || et.RowAt(-5) != 0 || et.RowAt(math.NaN()) != 0 || et.RowAt(math.Inf(1)) != 0 {
		t.Fatal("empty RowAt broken")
	}
	if et.MarkerBefore(0) != -1 || et.MarkerAfter(0) != -1 || et.HasMarker(0) {
		t.Fatal("empty markers broken")
	}

	// MeasureAt equal to current estimate records measurement but reports changed=false.
	et.Reset(10, 40, 5)
	if et.MeasureAt(3, 40) {
		t.Fatal("MeasureAt with value == estimate should return changed=false")
	}
	if sz, ok := et.MeasuredAt(3); !ok || sz != 40 {
		t.Fatalf("MeasuredAt(3) = (%v, %v), want (40, true)", sz, ok)
	}
	if et.MeasuredCount() != 1 {
		t.Fatalf("MeasuredCount = %d, want 1", et.MeasuredCount())
	}
	// Changing estimate preserves row 3's measured size of 40.
	et.SetEstimateGap(100, 5)
	if got := et.SizeAt(3); got != 40 {
		t.Fatalf("SizeAt(3) after SetEstimateGap = %v, want 40", got)
	}
	if got := et.SizeAt(4); got != 100 {
		t.Fatalf("SizeAt(4) after SetEstimateGap = %v, want 100", got)
	}

	// RowAt special floats (NaN, -Inf, +Inf, negative, exact boundaries).
	if got := et.RowAt(math.NaN()); got != 10 {
		t.Fatalf("RowAt(NaN) = %d, want 10", got)
	}
	if got := et.RowAt(math.Inf(-1)); got != 0 {
		t.Fatalf("RowAt(-Inf) = %d, want 0", got)
	}
	if got := et.RowAt(-0.001); got != 0 {
		t.Fatalf("RowAt(-0.001) = %d, want 0", got)
	}
	if got := et.RowAt(math.Inf(1)); got != 10 {
		t.Fatalf("RowAt(+Inf) = %d, want 10", got)
	}
	endAll, _ := et.Start(10)
	if got := et.RowAt(endAll); got != 10 {
		t.Fatalf("RowAt(Start(n)) = %d, want 10", got)
	}
	if got := et.RowAt(math.Nextafter(endAll, 0)); got != 9 {
		t.Fatalf("RowAt(endAll-eps) = %d, want 9", got)
	}

	// Zero-size rows with zero gap: RowAt(0) advances past leading zero-extent rows.
	et.Reset(4, 0, 0)
	et.MeasureAt(2, 10)
	if got := et.RowAt(0); got != 2 {
		t.Fatalf("zero-extent RowAt(0) = %d, want 2", got)
	}
	if got := et.Total(); got != 10 {
		t.Fatalf("Total = %v, want 10", got)
	}

	// Total clamping when single row size < gap.
	et.Reset(1, 0, 10)
	if got := et.Total(); got != 0 {
		t.Fatalf("clamped Total = %v, want 0", got)
	}

	// Markers across multiple RLE + dense sections, Append/Prepend/DropPrefix/Splice.
	et.Reset(1000, 20, 0)
	marks := []int{0, 5, 31, 32, 250, 777, 999}
	for _, m := range marks {
		et.SetMarker(m, true)
	}
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate after markers: %v", err)
	}
	if et.MarkerCount() != len(marks) {
		t.Fatalf("MarkerCount = %d, want %d", et.MarkerCount(), len(marks))
	}
	if got := et.MarkerBefore(249); got != 32 {
		t.Fatalf("MarkerBefore(249) = %d, want 32", got)
	}
	if got := et.MarkerBefore(250); got != 250 {
		t.Fatalf("MarkerBefore(250) = %d, want 250", got)
	}
	if got := et.MarkerBefore(5000); got != 999 {
		t.Fatalf("MarkerBefore(5000) = %d, want 999", got)
	}
	if got := et.MarkerAfter(33); got != 250 {
		t.Fatalf("MarkerAfter(33) = %d, want 250", got)
	}
	if got := et.MarkerAfter(-10); got != 0 {
		t.Fatalf("MarkerAfter(-10) = %d, want 0", got)
	}
	if got := et.MarkerAfter(1000); got != -1 {
		t.Fatalf("MarkerAfter(1000) = %d, want -1", got)
	}

	et.Prepend(10)
	et.Append(20)
	if et.Len() != 1030 || et.MarkerAfter(0) != 10 || et.MarkerBefore(1029) != 1009 {
		t.Fatalf("after Prepend/Append: len=%d first=%d last=%d", et.Len(), et.MarkerAfter(0), et.MarkerBefore(1029))
	}
	et.DropPrefix(16) // drops indices 0..15, including shifted markers at 10 and 15
	if et.Len() != 1014 || et.MarkerAfter(0) != 25 {
		t.Fatalf("after DropPrefix: len=%d first=%d", et.Len(), et.MarkerAfter(0))
	}
	if err := et.Validate(); err != nil {
		t.Fatalf("Validate after DropPrefix: %v", err)
	}
}

func TestRopeUTF8LineBreaksUTF16AndCoWClone(t *testing.T) {
	t.Parallel()
	// Nil & zero-value Rope safety.
	var nilRope *Rope
	if nilRope.Len() != 0 || nilRope.LineCount() != 1 || nilRope.UTF16Len() != 0 || nilRope.String() != "" {
		t.Fatal("nil Rope queries broken")
	}
	var zeroRope Rope
	if zeroRope.Len() != 0 || zeroRope.LineCount() != 1 || zeroRope.UTF16Len() != 0 || zeroRope.LineString(0) != "" {
		t.Fatal("zero Rope queries broken")
	}
	if err := zeroRope.Validate(); err != nil {
		t.Fatalf("zero Validate: %v", err)
	}

	// Hard line break semantics: \n, \r\n, standalone \r, \v, \f, U+0085, U+2028, U+2029.
	sample := "a\r\nb\nc\rd\ve\ff\u0085g\u2028h\u2029i\n"
	r := FromString(sample)
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	wantLines := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", ""}
	if r.LineCount() != len(wantLines) {
		t.Fatalf("LineCount = %d, want %d", r.LineCount(), len(wantLines))
	}
	for i, w := range wantLines {
		if got := r.LineString(i); got != w {
			t.Fatalf("LineString(%d) = %q, want %q", i, got, w)
		}
	}
	// Check offset inside CRLF: "a\r\nb": 'a'=0, '\r'=1, '\n'=2, 'b'=3.
	if r.LineStart(0) != 0 || r.LineEnd(0) != 1 || r.LineEndWithBreak(0) != 3 || r.LineStart(1) != 3 {
		t.Fatalf("CRLF line 0 bounds: start=%d end=%d endBrk=%d nextStart=%d",
			r.LineStart(0), r.LineEnd(0), r.LineEndWithBreak(0), r.LineStart(1))
	}
	if r.ByteToLine(0) != 0 || r.ByteToLine(1) != 0 || r.ByteToLine(2) != 0 || r.ByteToLine(3) != 1 {
		t.Fatalf("ByteToLine across CRLF: [0]=%d [1]=%d [2]=%d [3]=%d",
			r.ByteToLine(0), r.ByteToLine(1), r.ByteToLine(2), r.ByteToLine(3))
	}

	// UTF-16 surrogate pairs (astral emoji 😀 U+1F600 = 4 UTF-8 bytes, 2 UTF-16 units) + BMP Korean 한 (3 bytes, 1 UTF-16).
	u := FromString("a😀한b")
	if u.Len() != 9 || u.UTF16Len() != 5 {
		t.Fatalf("Len=%d UTF16Len=%d, want 9, 5", u.Len(), u.UTF16Len())
	}
	wantB2U := []int{0, 1, 1, 1, 1, 3, 3, 3, 4, 5}
	for off, want := range wantB2U {
		if got := u.ByteToUTF16(off); got != want {
			t.Fatalf("ByteToUTF16(%d) = %d, want %d", off, got, want)
		}
	}
	wantU2B := []int{0, 1, 1, 5, 8, 9}
	for u16, want := range wantU2B {
		if got := u.UTF16ToByte(u16); got != want {
			t.Fatalf("UTF16ToByte(%d) = %d, want %d", u16, got, want)
		}
	}

	// Cross-chunk CRLF joining: build > 2KB text with "\r" right at split boundary, then insert "\n" or delete between "\r" and "\n".
	base := strings.Repeat("x", 900) + "\r" + "MID" + "\n" + strings.Repeat("y", 900)
	cr := FromString(base)
	if cr.LineCount() != 3 {
		t.Fatalf("before delete LineCount = %d, want 3", cr.LineCount())
	}
	cr.Delete(901, 904) // deletes "MID", fusing "\r" and "\n" into single "\r\n"
	if err := cr.Validate(); err != nil {
		t.Fatalf("Validate after CRLF fusion: %v", err)
	}
	if cr.LineCount() != 2 {
		t.Fatalf("after CRLF fusion LineCount = %d, want 2", cr.LineCount())
	}
	if cr.LineEnd(0) != 900 || cr.LineStart(1) != 902 {
		t.Fatalf("after CRLF fusion: end0=%d start1=%d, want 900, 902", cr.LineEnd(0), cr.LineStart(1))
	}

	// Copy-on-Write Clone snapshot independence over a 64 KB document with 50 edits.
	doc := strings.Repeat("line of text with 😀 emoji and 한글\r\n", 1500)
	live := FromString(doc)
	type snap struct {
		r    *Rope
		text string
	}
	snaps := []snap{{r: live.Clone(), text: doc}}
	curText := doc
	for step := range 50 {
		pos := (step * 997) % (len(curText) + 1)
		// Snap pos to ASCII boundary for clean editing.
		for pos > 0 && curText[pos-1] >= 0x80 {
			pos--
		}
		ins := "EDIT😀\r\n"
		live.Insert(pos, ins)
		curText = curText[:pos] + ins + curText[pos:]
		if step%5 == 0 {
			snaps = append(snaps, snap{r: live.Clone(), text: curText})
		}
		if step%7 == 0 && len(curText) > 200 {
			lo := (step * 313) % (len(curText) - 100)
			hi := lo + 50
			live.Delete(lo, hi)
			curText = curText[:lo] + curText[hi:]
		}
	}
	if err := live.Validate(); err != nil {
		t.Fatalf("live Validate: %v", err)
	}
	if live.String() != curText {
		t.Fatal("live text mismatch")
	}
	for i, s := range snaps {
		if err := s.r.Validate(); err != nil {
			t.Fatalf("snapshot %d Validate: %v", i, err)
		}
		if s.r.String() != s.text {
			t.Fatalf("snapshot %d corrupted by later edits", i)
		}
	}

	// ForEachChunk early exit + AppendSlice.
	var chunks []string
	live.ForEachChunk(10, 5000, func(c string) bool {
		chunks = append(chunks, c)
		return len(chunks) < 2
	})
	if len(chunks) != 2 {
		t.Fatalf("ForEachChunk early stop visited %d chunks, want 2", len(chunks))
	}
	gotSlice := live.AppendSlice([]byte("HDR:"), 10, 1200)
	if string(gotSlice) != "HDR:"+curText[10:1200] {
		t.Fatal("AppendSlice mismatch")
	}

	// Pathological invalid UTF-8 run (2500 raw 0x80 continuation bytes): must terminate cleanly and stay balanced.
	bad := strings.Repeat("\x80", 2500)
	br := FromString(bad)
	if err := br.Validate(); err != nil {
		t.Fatalf("invalid UTF-8 Validate: %v", err)
	}
	br.Insert(1200, "\x80\x80\x80")
	br.Delete(500, 1500)
	if err := br.Validate(); err != nil {
		t.Fatalf("invalid UTF-8 after edits Validate: %v", err)
	}
	if br.Len() != 1503 || br.UTF16Len() != 1503 {
		t.Fatalf("invalid UTF-8 Len=%d UTF16Len=%d, want 1503, 1503", br.Len(), br.UTF16Len())
	}
}

func TestLineTreeEdgeCases(t *testing.T) {
	t.Parallel()
	var lt LineTree
	if lt.HardLineCount() != 0 || lt.VisLineCount() != 0 || lt.TotalBytes() != 0 || lt.MaxWidth() != 0 {
		t.Fatal("zero LineTree non-empty")
	}
	if _, _, _, ok := lt.HardLineAt(0); ok {
		t.Fatal("empty HardLineAt should be false")
	}
	if idx, _, _, _ := lt.HardLineForByte(0); idx != -1 {
		t.Fatalf("empty HardLineForByte = %d, want -1", idx)
	}
	if idx, _, _, _ := lt.HardLineForVisLine(0); idx != -1 {
		t.Fatalf("empty HardLineForVisLine = %d, want -1", idx)
	}

	// Trailing empty line (ByteLen == 0) like "abc\n".
	lt.Splice(0, 0, []LineEntry{
		{ByteLen: 4, VisLines: 2, MaxWidth: 120.5, Handle: 1},
		{ByteLen: 0, VisLines: 1, MaxWidth: 0, Handle: 2},
	})
	if err := lt.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if hi, bs, vs, e := lt.HardLineForByte(3); hi != 0 || bs != 0 || vs != 0 || e.Handle != 1 {
		t.Fatalf("HardLineForByte(3) = (%d, %d, %d, %+v)", hi, bs, vs, e)
	}
	if hi, bs, vs, e := lt.HardLineForByte(4); hi != 1 || bs != 4 || vs != 2 || e.Handle != 2 {
		t.Fatalf("HardLineForByte(4) = (%d, %d, %d, %+v)", hi, bs, vs, e)
	}
	if hi, bs, vs, e := lt.HardLineForVisLine(1); hi != 0 || bs != 0 || vs != 0 || e.Handle != 1 {
		t.Fatalf("HardLineForVisLine(1) = (%d, %d, %d, %+v)", hi, bs, vs, e)
	}
	if hi, bs, vs, e := lt.HardLineForVisLine(2); hi != 1 || bs != 4 || vs != 2 || e.Handle != 2 {
		t.Fatalf("HardLineForVisLine(2) = (%d, %d, %d, %+v)", hi, bs, vs, e)
	}

	// Shrinking widest line recomputes exact MaxWidth.
	lt.Update(0, LineEntry{ByteLen: 4, VisLines: 1, MaxWidth: 42.25, Handle: 1})
	if lt.MaxWidth() != 42.25 || lt.VisLineCount() != 2 {
		t.Fatalf("after Update: maxW=%v vis=%d, want 42.25, 2", lt.MaxWidth(), lt.VisLineCount())
	}
	if err := lt.Validate(); err != nil {
		t.Fatalf("Validate after Update: %v", err)
	}
}

func TestVisTreeNestedCollapseExpand(t *testing.T) {
	t.Parallel()
	var vt VisTree
	if vt.VisibleCount() != 0 {
		t.Fatal("zero VisTree non-empty")
	}
	if _, ok := vt.At(0); ok {
		t.Fatal("empty At(0) should be false")
	}
	if _, ok := vt.RankOf(0); ok {
		t.Fatal("empty RankOf(0) should be false")
	}

	// Pre-order tree of 10 nodes:
	// 0 (root) -> 1 (folder [1,6)) -> 2 (folder [2,5)) -> 3, 4; 5; 6 (folder [6,10)) -> 7, 8, 9.
	vt.Reset(10)
	if err := vt.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if vt.VisibleCount() != 10 {
		t.Fatalf("VisibleCount = %d, want 10", vt.VisibleCount())
	}

	// 1. Collapse nested folder 2 (descendants [3, 5)).
	saved2 := vt.RemoveRange(3, 5)
	if !slices.Equal(saved2, []Span{{3, 5}}) {
		t.Fatalf("saved2 = %v, want [{3 5}]", saved2)
	}
	if vt.VisibleCount() != 8 {
		t.Fatalf("VisibleCount = %d, want 8", vt.VisibleCount())
	}

	// 2. Collapse outer folder 1 (descendants [2, 6)).
	saved1 := vt.RemoveRange(2, 6)
	if !slices.Equal(saved1, []Span{{2, 3}, {5, 6}}) {
		t.Fatalf("saved1 = %v, want [{2 3} {5 6}]", saved1)
	}
	if vt.VisibleCount() != 6 {
		t.Fatalf("VisibleCount = %d, want 6", vt.VisibleCount())
	}
	wantVis := []int32{0, 1, 6, 7, 8, 9}
	for i, w := range wantVis {
		if got, ok := vt.At(i); !ok || got != w {
			t.Fatalf("At(%d) = (%d, %v), want (%d, true)", i, got, ok, w)
		}
		if rk, vis := vt.RankOf(w); !vis || rk != i {
			t.Fatalf("RankOf(%d) = (%d, %v), want (%d, true)", w, rk, vis, i)
		}
	}
	for _, hidden := range []int32{2, 3, 4, 5} {
		if _, vis := vt.RankOf(hidden); vis {
			t.Fatalf("hidden node %d reported visible", hidden)
		}
	}

	// 3. Re-expand outer folder 1: nested folder 2 remains collapsed!
	vt.InsertSpans(saved1)
	if err := vt.Validate(); err != nil {
		t.Fatalf("Validate after expand 1: %v", err)
	}
	wantAfter1 := []int32{0, 1, 2, 5, 6, 7, 8, 9}
	if vt.VisibleCount() != len(wantAfter1) {
		t.Fatalf("VisibleCount = %d, want %d", vt.VisibleCount(), len(wantAfter1))
	}
	for i, w := range wantAfter1 {
		if got, ok := vt.At(i); !ok || got != w {
			t.Fatalf("after expand 1 At(%d) = (%d, %v), want (%d, true)", i, got, ok, w)
		}
	}

	// 4. Re-expand nested folder 2: coalesces completely back into a single span [0, 10).
	vt.InsertSpans(saved2)
	if err := vt.Validate(); err != nil {
		t.Fatalf("Validate after expand 2: %v", err)
	}
	var allSpans []Span
	vt.ForEachSpan(func(sp Span) bool {
		allSpans = append(allSpans, sp)
		return true
	})
	if !slices.Equal(allSpans, []Span{{0, 10}}) {
		t.Fatalf("after full re-expand spans = %v, want [{0 10}]", allSpans)
	}
}

func TestZeroAllocHotPaths(t *testing.T) {
	// 1. ExtentTree warm queries & in-place MeasureAt.
	var et ExtentTree
	et.Reset(4096, 40, 4)
	for i := range 4096 {
		et.MeasureAt(i, float64(20+i%60))
		if i%64 == 0 {
			et.SetMarker(i, true)
		}
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_, _ = et.Start(2048)
		_ = et.RowAt(50000)
		_ = et.MeasureAt(2048, 55.5)
		_ = et.MeasureAt(2048, 44.5)
		_, _ = et.MeasuredAt(2048)
		_ = et.SizeAt(2048)
		_ = et.HasMarker(2048)
		_ = et.MarkerBefore(2050)
		_ = et.MarkerAfter(2050)
		et.SetEstimateGap(35, 4)
		_ = et.Total()
	}); allocs != 0 {
		t.Fatalf("ExtentTree warm queries/updates allocated %v times, want 0", allocs)
	}

	// 2. Rope warm read queries.
	r := FromString(strings.Repeat("hello world 😀 line\r\n", 1000))
	if allocs := testing.AllocsPerRun(100, func() {
		_ = r.ByteAt(5000)
		_ = r.ByteToLine(5000)
		_ = r.LineStart(250)
		_ = r.LineEnd(250)
		_ = r.LineEndWithBreak(250)
		_ = r.ByteToUTF16(5000)
		_ = r.UTF16ToByte(4000)
		_ = r.Slice(10, 40) // single chunk zero-alloc slice
		r.ForEachChunk(100, 3000, func(string) bool { return true })
	}); allocs != 0 {
		t.Fatalf("Rope warm queries allocated %v times, want 0", allocs)
	}

	// 3. LineTree warm queries & in-place Update.
	var lt LineTree
	entries := make([]LineEntry, 4096)
	for i := range entries {
		entries[i] = LineEntry{ByteLen: uint32(10 + i%50), VisLines: uint32(1 + i%3), MaxWidth: float64(50 + i%200), Handle: uint32(i)}
	}
	lt.Splice(0, 0, entries)
	if allocs := testing.AllocsPerRun(100, func() {
		_, _, _, _ = lt.HardLineAt(2048)
		_, _, _, _ = lt.HardLineForByte(40000)
		_, _, _, _ = lt.HardLineForVisLine(3000)
		lt.Update(2048, LineEntry{ByteLen: 33, VisLines: 2, MaxWidth: 123.5, Handle: 2048})
		_ = lt.MaxWidth()
	}); allocs != 0 {
		t.Fatalf("LineTree warm queries/updates allocated %v times, want 0", allocs)
	}

	// 4. VisTree warm queries.
	var vt VisTree
	spans := make([]Span, 512)
	for i := range spans {
		lo := int32(i * 100)
		spans[i] = Span{Lo: lo, Hi: lo + 60}
	}
	vt.ResetSpans(spans)
	if allocs := testing.AllocsPerRun(100, func() {
		_, _ = vt.At(15000)
		_, _ = vt.RankOf(25010)
		_, _ = vt.RankOf(25080)
		vt.ForEachSpan(func(Span) bool { return true })
	}); allocs != 0 {
		t.Fatalf("VisTree warm queries allocated %v times, want 0", allocs)
	}
}

func TestRopeBatchCEdgeCoWAndReplace(t *testing.T) {
	base := strings.Repeat("alpha beta gamma delta epsilon 0123456789\r\n", 120)
	r := FromString(base)
	snap := r.Clone()
	want := base

	check := func(op string) {
		t.Helper()
		if err := r.Validate(); err != nil {
			t.Fatalf("%s: Validate failed: %v", op, err)
		}
		if got := r.String(); got != want {
			t.Fatalf("%s: String mismatch (got len %d, want len %d)", op, len(got), len(want))
		}
		if snap.String() != base {
			t.Fatalf("%s: Clone snapshot was mutated", op)
		}
	}

	// BOF insert & delete
	r.Insert(0, "PREFIX:")
	want = "PREFIX:" + want
	check("bof-insert")
	r.Delete(0, 7)
	want = want[7:]
	check("bof-delete")

	// EOF insert & delete (including CRLF join)
	r.Insert(r.Len(), "TAIL\r")
	want += "TAIL\r"
	check("eof-insert-cr")
	r.Insert(r.Len(), "\nEND")
	want += "\nEND"
	check("eof-insert-lf")
	r.Delete(r.Len()-4, r.Len())
	want = want[:len(want)-4]
	check("eof-delete")

	// Interior, BOF, and EOF single-chunk Replace CoW
	r.Replace(0, 5, "OMEGA")
	want = "OMEGA" + want[5:]
	check("bof-replace")
	r.Replace(10, 14, "BETA!")
	want = want[:10] + "BETA!" + want[14:]
	check("interior-replace")
	r.Replace(r.Len()-5, r.Len(), "DONE!")
	want = want[:len(want)-5] + "DONE!"
	check("eof-replace")
}
