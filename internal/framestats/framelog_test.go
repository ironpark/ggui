package framestats

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// readRecords reads every line of the log at path.
func readRecords(t *testing.T, path string) []Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Record
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var r Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("line %d: %v", len(out)+1, err)
		}
		out = append(out, r)
	}
	return out
}

// Two lines of the log give what was painted between them.
func TestTheLogsLinesGiveWhatWasPaintedBetweenThem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "frames.jsonl")
	l, err := StartLog(path, LogOptions{Every: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	FramePainted(Whole, 4*time.Millisecond)
	Refuse("log test refusal")
	RecordOffload()
	RefuseOffload(0, 0, "log offload refusal")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	recs := readRecords(t, path)
	if len(recs) != 2 {
		t.Fatalf("%d lines, want the first and the last", len(recs))
	}
	first, last := recs[0], recs[1]
	if last.Whole-first.Whole < 1 || last.WholeNS-first.WholeNS < int64(4*time.Millisecond) {
		t.Fatalf("whole frames from %d (%dns) to %d (%dns)", first.Whole, first.WholeNS, last.Whole, last.WholeNS)
	}
	if last.Refusals["log test refusal"]-first.Refusals["log test refusal"] != 1 {
		t.Fatalf("refusals from %v to %v", first.Refusals, last.Refusals)
	}
	if last.Offloaded-first.Offloaded < 1 {
		t.Fatalf("offloaded from %d to %d, want increase", first.Offloaded, last.Offloaded)
	}
	if last.OffloadRefused["log offload refusal ?"]-first.OffloadRefused["log offload refusal ?"] != 1 {
		t.Fatalf("offloadRefused from %v to %v", first.OffloadRefused, last.OffloadRefused)
	}
	if last.PID != os.Getpid() || len(last.PartialArea) != len(last.AreaShares) {
		t.Fatalf("record %+v", last)
	}
}

// A log past its size is moved aside and begun again, so it never grows
// past twice the size.
func TestTheLogIsMovedAsidePastItsSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "frames.jsonl")
	l, err := StartLog(path, LogOptions{Every: time.Hour, MaxBytes: 1})
	if err != nil {
		t.Fatal(err)
	}
	l.Write()
	l.Write()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if n := len(readRecords(t, path)); n != 1 {
		t.Fatalf("%d lines in the log, want the last alone", n)
	}
	if n := len(readRecords(t, path+".1")); n != 1 {
		t.Fatalf("%d lines moved aside, want one", n)
	}
}

// A log that cannot be opened says so rather than run writing nothing.
func TestALogThatCannotBeOpenedFails(t *testing.T) {
	if _, err := StartLog(filepath.Join(t.TempDir(), "missing", "frames.jsonl"), LogOptions{}); err == nil {
		t.Fatal("no error")
	}
}
