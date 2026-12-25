package framestats

import (
	"image"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
)

// The counters are the process's, so the tests read what they add.

func TestReadCountsWhatWasAdded(t *testing.T) {
	before := Read()
	Frame(3 * time.Millisecond)
	For(Animation)
	For(Input)
	For(Input)
	CountPartial()
	CountSkipped()
	CountContained()
	CountPointer()
	FramePainted(Whole, 5*time.Millisecond)
	FramePainted(Partial, time.Millisecond)
	CountPartialArea(.01)
	CountPartialArea(.5)
	CountPartialArea(.9) // past every share, counted with the largest
	got := Read()
	if got.Whole-before.Whole != 1 || got.WholeBusy-before.WholeBusy != 5*time.Millisecond ||
		got.PartialBusy-before.PartialBusy != time.Millisecond ||
		got.PartialArea[0]-before.PartialArea[0] != 1 || got.PartialArea[3]-before.PartialArea[3] != 2 {
		t.Fatalf("kinds and areas from %+v to %+v", before, got)
	}
	// A painted frame counts among all frames too.
	before.Frames += 2
	before.Busy += 6 * time.Millisecond
	if got.Frames-before.Frames != 1 || got.Busy-before.Busy != 3*time.Millisecond ||
		got.ForAnimation-before.ForAnimation != 1 || got.ForInput-before.ForInput != 2 ||
		got.ForTime != before.ForTime || got.Partial-before.Partial != 1 ||
		got.Skipped-before.Skipped != 1 || got.Contained-before.Contained != 1 ||
		got.Pointer-before.Pointer != 1 {
		t.Fatalf("from %+v to %+v", before, got)
	}
}

func TestReportNamesWhatRefusedAndDirtied(t *testing.T) {
	Refuse("")
	Refuse("test refusal")
	Refuse("test refusal")
	pc := reflect.ValueOf(TestReportNamesWhatRefusedAndDirtied).Pointer()
	Dirtied("dirty(test)", pc)
	SetMovers([]string{"a", "b"})
	r := ReadReport()
	if r.Refusals["test refusal"] != 2 || r.Refusals[""] != 0 {
		t.Fatalf("refusals %v", r.Refusals)
	}
	// A site is named by its function, file and line.
	name := "dirty(test) " + "github.com/ironpark/ggui/internal/framestats.TestReportNamesWhatRefusedAndDirtied @framestats_test.go:"
	if !hasKeyPrefix(r.Dirtiers, name) {
		t.Fatalf("dirtiers %v, want %q", r.Dirtiers, name)
	}
	if strings.Join(r.Movers, ",") != "a,b" {
		t.Fatalf("movers %v", r.Movers)
	}
	Lost("Spinner", "transform")
	if again := ReadReport(); again.Lost["Spinner (transform)"] == 0 || again.Moved["a"] == 0 {
		t.Fatalf("lost %v, moved %v", again.Lost, again.Moved)
	}
	// The report is a copy.
	r.Movers[0], r.Refusals["test refusal"] = "x", 0
	if again := ReadReport(); again.Movers[0] != "a" || again.Refusals["test refusal"] != 2 {
		t.Fatal("the report shares the counters")
	}
}

func TestDirtiersStopGrowingPastTheirBound(t *testing.T) {
	// The table is the process's, and full it counts no other test's
	// dirtier: what this one filled it with goes when it is done.
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for k := range dirtiers {
			if k.why == "dirty(bound)" {
				delete(dirtiers, k)
			}
		}
	})
	for pc := range uintptr(mostDirtiers + 10) {
		Dirtied("dirty(bound)", pc+1)
	}
	mu.Lock()
	n := len(dirtiers)
	mu.Unlock()
	if n > mostDirtiers {
		t.Fatalf("%d dirtiers kept, bound %d", n, mostDirtiers)
	}
}

// Windows on several goroutines count at once: run with -race.
func TestConcurrentCounting(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				Frame(time.Microsecond)
				Refuse("concurrent")
				Dirtied("dirty(concurrent)", 1)
				SetMovers([]string{"m"})
				_ = ReadReport()
			}
		})
	}
	wg.Wait()
	if ReadReport().Refusals["concurrent"] != 800 {
		t.Fatal("refusals lost")
	}
}

// Every frame counts itself and why it was asked for.
func BenchmarkFrame(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Frame(time.Millisecond)
		For(Time)
	}
}

// Each running animation counts where it was started, every frame.
func BenchmarkDirtied(b *testing.B) {
	pc := reflect.ValueOf(BenchmarkDirtied).Pointer()
	b.ReportAllocs()
	for b.Loop() {
		Dirtied("dirty(anim)", pc)
	}
}

// A partial frame notes what moved.
func BenchmarkSetMovers(b *testing.B) {
	m := []string{"Caret", "Spinner", "Progress"}
	b.ReportAllocs()
	for b.Loop() {
		SetMovers(m)
	}
}

func TestTexturesGaugeWhatIsKept(t *testing.T) {
	before := ReadTextures()
	AddTexture(Layers, ImageBytes(10, 10))
	AddTexture(Icons, 64)
	AddTexture(Layers, -ImageBytes(10, 5))
	got := ReadTextures()
	if got.Layers-before.Layers != 200 || got.Icons-before.Icons != 64 || got.Total()-before.Total() != 264 {
		t.Fatalf("from %+v to %+v", before, got)
	}
}

// An alpha image counts a byte a pixel, an RGBA image four.
func TestImageBytesOfFormat(t *testing.T) {
	if got := ImageBytesOf(30, 20, ggfx.PixelFormatAlpha); got != 600 {
		t.Errorf("alpha 30×20: %d bytes, want 600", got)
	}
	if got := ImageBytesOf(30, 20, ggfx.PixelFormatRGBA); got != 2400 || ImageBytes(30, 20) != got {
		t.Errorf("RGBA 30×20: %d bytes, want 2400", got)
	}
	before := ReadTextures().Icons
	b := image.Rect(0, 0, 16, 16)
	KeptOf(Icons, b, ggfx.PixelFormatAlpha)
	if got := ReadTextures().Icons - before; got != 256 {
		t.Errorf("kept a 16×16 alpha image: gauge %d, want 256", got)
	}
	FreedOf(Icons, b, ggfx.PixelFormatAlpha)
	if got := ReadTextures().Icons - before; got != 0 {
		t.Errorf("freed it: gauge %d off", got)
	}
}

func TestIdleGapTrackingPerWindowAndInterval(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	wA := NextWindowID()
	wB := NextWindowID()
	t.Cleanup(func() {
		DropWindow(wA)
		DropWindow(wB)
	})

	sampler := NewIdleSamplerAt(t0)
	defer sampler.Close()

	// Interval 1 [0s, 5s]: wA submits once at 0s then rests; wB submits every 500ms.
	Submitted(wA, t0)
	for i := range 10 {
		Submitted(wB, t0.Add(time.Duration(i)*500*time.Millisecond))
	}

	r1 := sampler.SampleAt(t0.Add(5 * time.Second))
	if r1.Elapsed != 5*time.Second {
		t.Fatalf("r1.Elapsed = %v, want 5s", r1.Elapsed)
	}
	if r1.LongestGap != 500*time.Millisecond {
		t.Fatalf("r1.LongestGap = %v, want 500ms (wB prevented process idle)", r1.LongestGap)
	}
	var gotA, gotB WindowIdle
	for _, w := range r1.Windows {
		switch w.WindowID {
		case wA:
			gotA = w
		case wB:
			gotB = w
		}
	}
	if gotA.LongestGap != 5*time.Second || gotA.Idle != 5*time.Second || gotA.Submitted != 1 {
		t.Fatalf("wA in r1 = %+v, want LongestGap=5s Idle=5s Submitted=1", gotA)
	}
	if gotB.LongestGap != 500*time.Millisecond || gotB.Submitted != 10 {
		t.Fatalf("wB in r1 = %+v, want LongestGap=500ms Submitted=10", gotB)
	}

	// Interval 2 [5s, 8s]: neither window submits anything -> continuous idle >= 2s.
	r2 := sampler.SampleAt(t0.Add(8 * time.Second))
	if r2.Submitted != 0 {
		t.Fatalf("r2.Submitted = %d, want 0", r2.Submitted)
	}
	if r2.LongestGap != 3500*time.Millisecond || r2.Idle != 3500*time.Millisecond {
		t.Fatalf("r2.LongestGap=%v Idle=%v, want 3.5s since last submit at 4.5s", r2.LongestGap, r2.Idle)
	}

	// Cumulative ReadAt / ReadIdleReportAt reflect the recorded windows and DropWindow removes them.
	cum := ReadIdleReportAt(t0.Add(8 * time.Second))
	if cum.LongestGap < 3500*time.Millisecond {
		t.Fatalf("cumulative LongestGap = %v, want >= 3.5s", cum.LongestGap)
	}
	DropWindow(wA)
	afterDrop := ReadIdleReportAt(t0.Add(8 * time.Second))
	for _, w := range afterDrop.Windows {
		if w.WindowID == wA {
			t.Fatalf("dropped window %d still present in ReadIdleReport", wA)
		}
	}
}

// hasKeyPrefix reports whether a key of m with a count begins with prefix.
func hasKeyPrefix(m map[string]int64, prefix string) bool {
	for k, n := range m {
		if n > 0 && strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

func BenchmarkLost(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Lost("Spinner", "transform")
	}
}
