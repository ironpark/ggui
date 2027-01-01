package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
)

// framesEnv is the environment variable that has a ggui app log its
// frames, ggui's framestats.LogEnv.
const framesEnv = "GGUI_FRAMELOG"

var framesCmd = &command{
	name:    "frames",
	args:    "[log...]",
	summary: "read a frame log: what an app painted, how, and why",
	help: `Frames reads the frame log a ggui app writes when it runs with
GGUI_FRAMELOG set to a path, or one it started with inspect.StartFrameLog,
and prints what the app's windows painted between its lines: how many
frames a second, how many of them were painted whole, in part, within a
scroll, or not at all, and what each kind cost; what asked for them;
why frames that could have been painted in part were painted whole, and
the code that wrote the signals or asked for the regions that made them
so; what moved with time, and what moved where a frame could not tell.

The log is a line of counters every 10 seconds, each counted since the
app started, so any two lines give what happened between them. With no
log named, frames reads the one GGUI_FRAMELOG names, or frames.jsonl. A
log moved aside as it grew, log.1, is read before the log. Lines of
another run of the app, or of one that restarted, begin again.

--since keeps the end of the log alone, as 10m for its last ten minutes;
--every prints a line for each interval of that length too, as 1m, to
see when frames were painted and for what; --top sets how many of each
list are printed.`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		f := &framesFlags{}
		f.since = fs.Duration("since", 0, "read the last `duration` of the log alone, as 10m; 0 reads it all")
		f.every = fs.Duration("every", 0, "print a line for each `interval`, as 1m, besides the summary")
		f.top = fs.Int("top", 8, "print the first `n` of each list")
		return f.run
	},
}

// framesFlags are the flags of ggui frames.
type framesFlags struct {
	since, every *time.Duration
	top          *int
}

// frameRecord is a line of a frame log: ggui's framestats.Record. Keep the
// two alike; contract_test.go checks their JSON tags.
type frameRecord struct {
	At  time.Time `json:"at"`
	PID int       `json:"pid"`

	Frames    int64 `json:"frames"`
	BusyNS    int64 `json:"busyNs"`
	Submitted int64 `json:"submitted"`

	Whole       int64 `json:"whole"`
	Partial     int64 `json:"partial"`
	Contained   int64 `json:"contained"`
	Skipped     int64 `json:"skipped"`
	Pointer     int64 `json:"pointer"`
	WholeNS     int64 `json:"wholeNs"`
	PartialNS   int64 `json:"partialNs"`
	ContainedNS int64 `json:"containedNs"`
	SkippedNS   int64 `json:"skippedNs"`

	For         map[string]int64 `json:"for"`
	PartialArea []int64          `json:"partialArea"`
	AreaShares  []float64        `json:"areaShares"`

	IntervalGapNS int64 `json:"intervalGapNs"`

	Refusals map[string]int64 `json:"refusals,omitempty"`
	Dirtiers map[string]int64 `json:"dirtiers,omitempty"`
	Moved    map[string]int64 `json:"moved,omitempty"`
	Lost     map[string]int64 `json:"lost,omitempty"`
	Movers   []string         `json:"movers,omitempty"`

	Offloaded      int64            `json:"offloaded,omitempty"`
	OffloadRefused map[string]int64 `json:"offloadRefused,omitempty"`

	TextureBytes int64 `json:"textureBytes"`
}

func (f *framesFlags) run(_ context.Context, pos, _ []string) error {
	paths := pos
	if len(paths) == 0 {
		paths = []string{cmp.Or(os.Getenv(framesEnv), "frames.jsonl")}
	}
	var recs []frameRecord
	bad := 0
	for _, path := range withRotated(paths) {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		got, n, err := readFrameLog(file)
		file.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		recs = append(recs, got...)
		bad += n
	}
	if *f.top < 1 {
		return fmt.Errorf("--top %d: want 1 or more: %w", *f.top, errUsage)
	}
	ivs := frameIntervals(recs)
	if *f.since > 0 && len(ivs) > 0 {
		ivs = intervalsSince(ivs, ivs[len(ivs)-1].to.Add(-*f.since))
	}
	if len(ivs) == 0 {
		return errors.New("the log has no two lines of one run to compare: let the app run past its first line (10s)")
	}
	w := os.Stdout
	if bad > 0 {
		fmt.Fprintf(os.Stderr, "ggui frames: %d lines were not records, and were left out\n", bad)
	}
	if *f.every > 0 {
		printFrameBuckets(w, bucketIntervals(ivs, *f.every))
		fmt.Fprintln(w)
	}
	printFrameSummary(w, sumIntervals(ivs), *f.top)
	return nil
}

// withRotated is paths with each one's rotated log, path.1, before it
// where there is one and it was not named.
func withRotated(paths []string) []string {
	var out []string
	for _, p := range paths {
		old := p + ".1"
		if !slices.Contains(paths, old) {
			if _, err := os.Stat(old); err == nil {
				out = append(out, old)
			}
		}
		out = append(out, p)
	}
	return out
}

// readFrameLog reads the records of a log, and counts the lines that are
// not one, as a line cut short when the app was killed is not.
func readFrameLog(r io.Reader) (recs []frameRecord, bad int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var rec frameRecord
		if json.Unmarshal(line, &rec) != nil || rec.At.IsZero() {
			bad++
			continue
		}
		recs = append(recs, rec)
	}
	return recs, bad, sc.Err()
}

// frameInterval is what happened between two lines of one run.
type frameInterval struct {
	from, to time.Time
	d        frameRecord // the counters' differences; Movers and IntervalGapNS are the later line's
}

// frameIntervals is the intervals between each line and the one before
// of the same run. A line of another process, or with fewer frames than
// the one before, as after a restart that kept the process's id, begins
// again; so does a line that is not after the one before.
func frameIntervals(recs []frameRecord) []frameInterval {
	var out []frameInterval
	for i := 1; i < len(recs); i++ {
		a, b := recs[i-1], recs[i]
		if a.PID != b.PID || b.Frames < a.Frames || !b.At.After(a.At) {
			continue
		}
		out = append(out, frameInterval{from: a.At, to: b.At, d: diffRecords(a, b)})
	}
	return out
}

// diffRecords is b's counters less a's.
func diffRecords(a, b frameRecord) frameRecord {
	d := frameRecord{
		At: b.At, PID: b.PID,
		Frames: b.Frames - a.Frames, BusyNS: b.BusyNS - a.BusyNS, Submitted: b.Submitted - a.Submitted,
		Whole: b.Whole - a.Whole, Partial: b.Partial - a.Partial, Contained: b.Contained - a.Contained,
		Skipped: b.Skipped - a.Skipped, Pointer: b.Pointer - a.Pointer,
		WholeNS: b.WholeNS - a.WholeNS, PartialNS: b.PartialNS - a.PartialNS,
		ContainedNS: b.ContainedNS - a.ContainedNS, SkippedNS: b.SkippedNS - a.SkippedNS,
		For: diffCounts(a.For, b.For), Refusals: diffCounts(a.Refusals, b.Refusals),
		Dirtiers: diffCounts(a.Dirtiers, b.Dirtiers), Moved: diffCounts(a.Moved, b.Moved), Lost: diffCounts(a.Lost, b.Lost),
		Offloaded: b.Offloaded - a.Offloaded, OffloadRefused: diffCounts(a.OffloadRefused, b.OffloadRefused),
		AreaShares: b.AreaShares, IntervalGapNS: b.IntervalGapNS, Movers: b.Movers, TextureBytes: b.TextureBytes,
	}
	d.PartialArea = make([]int64, len(b.PartialArea))
	for i, n := range b.PartialArea {
		if i < len(a.PartialArea) {
			n -= a.PartialArea[i]
		}
		d.PartialArea[i] = n
	}
	return d
}

// diffCounts is what each count of b grew by from a's, those that grew.
func diffCounts(a, b map[string]int64) map[string]int64 {
	out := map[string]int64{}
	for k, n := range b {
		if n -= a[k]; n > 0 {
			out[k] = n
		}
	}
	return out
}

// intervalsSince is the intervals that end after t.
func intervalsSince(ivs []frameInterval, t time.Time) []frameInterval {
	i, _ := slices.BinarySearchFunc(ivs, t, func(iv frameInterval, t time.Time) int { return iv.to.Compare(t) })
	for i < len(ivs) && !ivs[i].to.After(t) {
		i++
	}
	return ivs[i:]
}

// sumIntervals adds intervals up into one, from the first's start to the
// last's end, with the longest gap of any and the last's movers.
func sumIntervals(ivs []frameInterval) frameInterval {
	if len(ivs) == 0 {
		return frameInterval{}
	}
	sum := frameInterval{from: ivs[0].from, to: ivs[len(ivs)-1].to}
	s := &sum.d
	s.For, s.Refusals, s.Dirtiers, s.Moved, s.Lost, s.OffloadRefused = map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}
	for _, iv := range ivs {
		d := iv.d
		s.Frames += d.Frames
		s.BusyNS += d.BusyNS
		s.Submitted += d.Submitted
		s.Whole += d.Whole
		s.Partial += d.Partial
		s.Contained += d.Contained
		s.Skipped += d.Skipped
		s.Pointer += d.Pointer
		s.WholeNS += d.WholeNS
		s.PartialNS += d.PartialNS
		s.ContainedNS += d.ContainedNS
		s.SkippedNS += d.SkippedNS
		addCounts(s.For, d.For)
		addCounts(s.Refusals, d.Refusals)
		addCounts(s.Dirtiers, d.Dirtiers)
		addCounts(s.Moved, d.Moved)
		addCounts(s.Lost, d.Lost)
		s.Offloaded += d.Offloaded
		addCounts(s.OffloadRefused, d.OffloadRefused)
		if len(s.PartialArea) < len(d.PartialArea) {
			s.PartialArea = slices.Grow(s.PartialArea, len(d.PartialArea)-len(s.PartialArea))[:len(d.PartialArea)]
		}
		for i, n := range d.PartialArea {
			s.PartialArea[i] += n
		}
		if len(d.AreaShares) > 0 {
			s.AreaShares = d.AreaShares
		}
		s.IntervalGapNS = max(s.IntervalGapNS, d.IntervalGapNS)
		s.Movers, s.TextureBytes, s.PID = d.Movers, d.TextureBytes, d.PID
	}
	return sum
}

// addCounts adds b's counts to a's.
func addCounts(a, b map[string]int64) {
	for k, n := range b {
		a[k] += n
	}
}

// bucketIntervals sums intervals into buckets every long, by when each
// ends.
func bucketIntervals(ivs []frameInterval, every time.Duration) []frameInterval {
	var out []frameInterval
	for start := 0; start < len(ivs); {
		end := ivs[start].to.Truncate(every).Add(every)
		stop := start + 1
		for stop < len(ivs) && ivs[stop].to.Before(end) {
			stop++
		}
		out = append(out, sumIntervals(ivs[start:stop]))
		start = stop
	}
	return out
}

// perSecond is n over d, in a second.
func perSecond(n int64, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(n) / d.Seconds()
}

// msEach is ns spread over n, in milliseconds.
func msEach(ns, n int64) float64 {
	if n == 0 {
		return 0
	}
	return float64(ns) / float64(n) / 1e6
}

// share is n of all, in percent.
func share(n, all int64) float64 {
	if all == 0 {
		return 0
	}
	return 100 * float64(n) / float64(all)
}

func printFrameBuckets(w io.Writer, buckets []frameInterval) {
	o := termui.For(w)
	fmt.Fprintln(w, o.Bold(fmt.Sprintf("%-8s %7s %7s %7s %7s %7s %8s %6s  %s", "end", "fps", "whole", "partial", "contain", "skip", "busy/s", "gap", "most refused for")))
	for _, b := range buckets {
		d, span := b.d, b.to.Sub(b.from)
		top := "-"
		if why := topCounts(d.Refusals, 1); len(why) > 0 {
			top = fmt.Sprintf("%s ×%d", why[0].name, why[0].n)
		}
		fmt.Fprintf(w, "%-8s %7.1f %7d %7d %7d %7d %6.0fms %5.1fs  %s\n",
			b.to.Local().Format("15:04:05"), perSecond(d.Frames, span), d.Whole, d.Partial, d.Contained, d.Skipped,
			perSecond(d.BusyNS, span)/1e6, time.Duration(d.IntervalGapNS).Seconds(), top)
	}
}

func printFrameSummary(w io.Writer, sum frameInterval, top int) {
	o := termui.For(w)
	d, span := sum.d, sum.to.Sub(sum.from)
	fmt.Fprintf(w, "%s %s to %s (%s), pid %d\n", o.Bold("Frames"),
		sum.from.Local().Format("2006-01-02 15:04:05"), sum.to.Local().Format("15:04:05"), span.Round(time.Second), d.PID)
	fmt.Fprintf(w, "  %.2f frames/s, %.0f ms/s busy, %.2f submitted/s; longest rest %.1fs; textures %.1f MiB",
		perSecond(d.Frames, span), perSecond(d.BusyNS, span)/1e6, perSecond(d.Submitted, span),
		time.Duration(d.IntervalGapNS).Seconds(), float64(d.TextureBytes)/(1<<20))
	if d.Offloaded > 0 {
		fmt.Fprintf(w, "; offloaded %d", d.Offloaded)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w)

	fmt.Fprintln(w, o.Bold("Painted"))
	painted := d.Whole + d.Partial + d.Contained + d.Skipped
	for _, k := range []struct {
		name  string
		n, ns int64
	}{{"whole", d.Whole, d.WholeNS}, {"partial", d.Partial, d.PartialNS}, {"contained", d.Contained, d.ContainedNS}, {"skipped", d.Skipped, d.SkippedNS}} {
		fmt.Fprintf(w, "  %-10s %8d %5.1f%%  %6.2f ms each  %5.1f%% of busy\n", k.name, k.n, share(k.n, painted), msEach(k.ns, k.n), share(k.ns, d.BusyNS))
	}
	if d.Pointer > 0 {
		fmt.Fprintf(w, "  %d of the partial frames painted what reads the pointer\n", d.Pointer)
	}
	if len(d.PartialArea) > 0 && d.Partial > 0 {
		fmt.Fprint(w, "  partial frames by the share of the window they painted:")
		for i, n := range d.PartialArea {
			label := "more"
			if i < len(d.AreaShares) && i < len(d.PartialArea)-1 {
				label = fmt.Sprintf("≤%.0f%%", 100*d.AreaShares[i])
			}
			fmt.Fprintf(w, " %s %d", label, n)
		}
		fmt.Fprintln(w)
	}
	printCounts(w, o, "Asked for by the frame before", d.For, top)
	printCounts(w, o, "Painted whole, though it could have been in part, as", d.Refusals, top)
	printCounts(w, o, "Code that made frames whole (posted work by its first write; asked by who asked)", d.Dirtiers, top)
	printCounts(w, o, "Moved with time, frames each", d.Moved, top)
	printCounts(w, o, "Moved where a frame could not tell, making the next whole", d.Lost, top)
	printCounts(w, o, "Motion painted by frames instead of the compositor", d.OffloadRefused, top)
	if len(d.Movers) > 0 {
		fmt.Fprintf(w, "\n%s\n  %s\n", o.Bold("Moving in the last partial frame"), strings.Join(d.Movers, ", "))
	}
}

// frameCount is a name and its count.
type frameCount struct {
	name string
	n    int64
}

// topCounts is the n largest counts of m, largest first.
func topCounts(m map[string]int64, n int) []frameCount {
	cs := make([]frameCount, 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if m[k] > 0 {
			cs = append(cs, frameCount{k, m[k]})
		}
	}
	slices.SortStableFunc(cs, func(a, b frameCount) int { return cmp.Compare(b.n, a.n) })
	return cs[:min(n, len(cs))]
}

func printCounts(w io.Writer, o *termui.Output, title string, m map[string]int64, top int) {
	cs := topCounts(m, top)
	if len(cs) == 0 {
		return
	}
	fmt.Fprintf(w, "\n%s\n", o.Bold(title))
	for _, c := range cs {
		fmt.Fprintf(w, "  %8d  %s\n", c.n, c.name)
	}
	if rest := len(m) - len(cs); rest > 0 {
		fmt.Fprintf(w, "  %8s  (%d more)\n", "", rest)
	}
}
