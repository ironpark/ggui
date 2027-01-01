package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var frameT0 = time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)

// rec is a record of pid at sec seconds, with frames frames, as many of
// them whole as whole, refused for why that many times.
func rec(pid, sec int, frames, whole int64, why string) frameRecord {
	return frameRecord{
		At: frameT0.Add(time.Duration(sec) * time.Second), PID: pid,
		Frames: frames, Whole: whole, WholeNS: whole * int64(time.Millisecond), BusyNS: frames * int64(time.Millisecond),
		Refusals: map[string]int64{why: whole}, PartialArea: []int64{0, 0, 0, frames - whole}, AreaShares: []float64{.05, .15, .3, .6},
	}
}

func TestIntervalsAreBetweenLinesOfOneRun(t *testing.T) {
	recs := []frameRecord{
		rec(1, 0, 10, 4, "unplaced"),
		rec(1, 10, 30, 10, "unplaced"),
		rec(2, 20, 5, 1, "overlay"), // another run: begins again
		rec(2, 30, 3, 1, "overlay"), // fewer frames: a restart that kept the id
		rec(2, 40, 13, 6, "overlay"),
		rec(2, 40, 14, 6, "overlay"), // not after the line before
	}
	ivs := frameIntervals(recs)
	if len(ivs) != 2 {
		t.Fatalf("%d intervals, want 2: %+v", len(ivs), ivs)
	}
	if d := ivs[0].d; d.Frames != 20 || d.Whole != 6 || d.Refusals["unplaced"] != 6 || d.PartialArea[3] != 14 {
		t.Fatalf("first interval %+v", d)
	}
	sum := sumIntervals(ivs)
	if sum.d.Frames != 30 || sum.d.Whole != 11 || sum.d.Refusals["unplaced"] != 6 || sum.d.Refusals["overlay"] != 5 {
		t.Fatalf("sum %+v", sum.d)
	}
	if !sum.from.Equal(recs[0].At) || !sum.to.Equal(recs[4].At) {
		t.Fatalf("sum from %v to %v", sum.from, sum.to)
	}
}

func TestBucketsAndSinceKeepWhenFramesWerePainted(t *testing.T) {
	var recs []frameRecord
	for i := range 13 { // two minutes, a line every 10s
		recs = append(recs, rec(1, 10*i, int64(100*i), int64(10*i), "x"))
	}
	ivs := frameIntervals(recs)
	buckets := bucketIntervals(ivs, time.Minute)
	total := int64(0)
	for _, b := range buckets {
		total += b.d.Frames
	}
	if total != 1200 || len(buckets) != 3 {
		t.Fatalf("%d buckets of %d frames, want every frame in 3", len(buckets), total)
	}
	last := intervalsSince(ivs, ivs[len(ivs)-1].to.Add(-30*time.Second))
	if len(last) != 3 {
		t.Fatalf("%d intervals in the last 30s, want 3", len(last))
	}
}

func TestReadFrameLogLeavesOutWhatIsNotARecord(t *testing.T) {
	line, _ := json.Marshal(rec(1, 0, 1, 1, "x"))
	in := string(line) + "\n{\"at\":\"2026-01-02T03:04:\n\nnot json\n" + string(line) + "\n"
	recs, bad, err := readFrameLog(strings.NewReader(in))
	if err != nil || len(recs) != 2 || bad != 2 {
		t.Fatalf("%d records, %d bad, %v", len(recs), bad, err)
	}
}

// A log moved aside is read before the log.
func TestTheRotatedLogIsReadFirst(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "frames.jsonl")
	for _, p := range []string{path, path + ".1"} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := withRotated([]string{path})
	if len(got) != 2 || got[0] != path+".1" || got[1] != path {
		t.Fatalf("%v", got)
	}
	if got := withRotated([]string{path + ".1", path}); len(got) != 2 {
		t.Fatalf("named both: %v", got)
	}
}

func TestTheSummaryNamesWhatMadeFramesWhole(t *testing.T) {
	a, b := rec(1, 0, 0, 0, "unplaced"), rec(1, 60, 600, 300, "unplaced")
	b.Dirtiers = map[string]int64{"dirty(signal) app.poll @link.go:42": 7}
	b.Lost = map[string]int64{"Spinner (transform)": 3}
	b.Offloaded = 12
	b.OffloadRefused = map[string]int64{"in a layer ui.(*SpinnerWidget).Paint @spinner.go:150 (in widget.(*OpacityWidget).Paint @composite.go:456)": 4}
	var out bytes.Buffer
	printFrameSummary(&out, sumIntervals(frameIntervals([]frameRecord{a, b})), 5)
	for _, want := range []string{"10.00 frames/s", "whole", "50.0%", "unplaced", "app.poll @link.go:42", "Spinner (transform)", "offloaded 12", "in a layer ui.(*SpinnerWidget).Paint"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("summary lacks %q:\n%s", want, out.String())
		}
	}
}

// Whatever a log holds, reading it neither panics nor counts less than
// nothing.
func FuzzReadFrameLog(f *testing.F) {
	a, _ := json.Marshal(rec(1, 0, 10, 2, "x"))
	b, _ := json.Marshal(rec(1, 10, 20, 5, "y"))
	f.Add(string(a) + "\n" + string(b) + "\n")
	f.Add(string(b) + "\n" + string(a) + "\n")
	f.Add(`{"at":"2026-01-02T03:04:00Z","pid":1,"frames":5,"partialArea":[1,2]}` + "\n" + `{"at":"2026-01-02T03:05:00Z","pid":1,"frames":9}`)
	f.Fuzz(func(t *testing.T, in string) {
		recs, _, err := readFrameLog(strings.NewReader(in))
		if err != nil {
			return
		}
		ivs := frameIntervals(recs)
		sum := sumIntervals(ivs)
		if sum.d.Frames < 0 {
			t.Fatalf("%d frames", sum.d.Frames)
		}
		for _, m := range []map[string]int64{sum.d.Refusals, sum.d.Dirtiers, sum.d.Lost} {
			for k, n := range m {
				if n < 0 {
					t.Fatalf("%s: %d", k, n)
				}
			}
		}
		for _, bk := range bucketIntervals(ivs, time.Second) {
			if bk.to.Before(bk.from) {
				t.Fatalf("bucket %v to %v", bk.from, bk.to)
			}
		}
		var out bytes.Buffer
		printFrameSummary(&out, sum, 3)
		printFrameBuckets(&out, bucketIntervals(ivs, time.Minute))
	})
}
