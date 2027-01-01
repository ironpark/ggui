package framestats

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// LogEnv names the environment variable that, set to a path, has every
// ggui app log its frames there as it runs; see StartLog. The ggui
// command's frames subcommand reads the log.
const LogEnv = "GGUI_FRAMELOG"

// Record is one line of a frame log: the process's counters when it was
// written, each counted since the program started, so that two lines give
// what happened between them, and a line lost or a log cut short costs
// nothing of the lines after. IntervalGapNS alone is of the interval
// since the line before: the longest time no window submitted a frame.
//
// The ggui command reads it with a copy of its own; keep the two alike.
type Record struct {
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

	// For counts the frames a frame before asked for, by why.
	For map[string]int64 `json:"for"`
	// PartialArea counts the frames painted in part by the share of the
	// window they painted, under each of AreaShares.
	PartialArea []int64   `json:"partialArea"`
	AreaShares  []float64 `json:"areaShares"`

	IntervalGapNS int64 `json:"intervalGapNs"`

	Refusals map[string]int64 `json:"refusals,omitempty"`
	Dirtiers map[string]int64 `json:"dirtiers,omitempty"`
	Moved    map[string]int64 `json:"moved,omitempty"`
	Lost     map[string]int64 `json:"lost,omitempty"`
	// Movers is what moved in the last frame painted in part.
	Movers []string `json:"movers,omitempty"`

	Offloaded      int64            `json:"offloaded,omitempty"`
	OffloadRefused map[string]int64 `json:"offloadRefused,omitempty"`

	TextureBytes int64 `json:"textureBytes"`
}

// ReadRecord reports the counters now as a line of a frame log, with the
// interval's longest gap left zero.
func ReadRecord() Record {
	s, r := Read(), ReadReport()
	return Record{
		At: time.Now(), PID: os.Getpid(),
		Frames: s.Frames, BusyNS: int64(s.Busy), Submitted: s.Submitted,
		Whole: s.Whole, Partial: s.Partial, Contained: s.Contained, Skipped: s.Skipped, Pointer: s.Pointer,
		WholeNS: int64(s.WholeBusy), PartialNS: int64(s.PartialBusy),
		ContainedNS: int64(s.ContainedBusy), SkippedNS: int64(s.SkippedBusy),
		For: map[string]int64{
			"animation": s.ForAnimation, "time": s.ForTime, "callback": s.ForCallback,
			"posted": s.ForPosted, "input": s.ForInput, "layout": s.ForLayout,
		},
		PartialArea: s.PartialArea[:], AreaShares: partialShares[:],
		Refusals: r.Refusals, Dirtiers: r.Dirtiers, Moved: r.Moved, Lost: r.Lost, Movers: r.Movers,
		Offloaded: s.Offloaded, OffloadRefused: OffloadRefusalCounts(),
		TextureBytes: ReadTextures().Total(),
	}
}

// LogOptions are how a frame log is written. The zero value writes a line
// every 10 s and keeps the log under 64 MiB.
type LogOptions struct {
	// Every is how often a line is written.
	Every time.Duration
	// MaxBytes is how large the log grows before it is moved aside, to
	// the path with ".1" after it, replacing what was there, and begun
	// again.
	MaxBytes int64
}

// Log writes the frame counters to a file, a line of JSON every so often;
// see StartLog.
type Log struct {
	path string
	opts LogOptions
	idle *IdleSampler

	mu     sync.Mutex
	f      *os.File
	size   int64
	closed bool
	err    error

	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

// StartLog starts a frame log at path, appended to if it is there, and
// writes its first line now. Close stops it, writing a last line.
func StartLog(path string, opts LogOptions) (*Log, error) {
	if opts.Every <= 0 {
		opts.Every = 10 * time.Second
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 64 << 20
	}
	l := &Log{path: path, opts: opts, idle: NewIdleSampler(), stop: make(chan struct{}), done: make(chan struct{})}
	if err := l.open(); err != nil {
		l.idle.Close()
		return nil, err
	}
	l.Write()
	if err := l.Err(); err != nil {
		l.f.Close()
		l.idle.Close()
		return nil, err
	}
	go l.run()
	return l, nil
}

func (l *Log) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.f, l.size = f, info.Size()
	return nil
}

func (l *Log) run() {
	defer close(l.done)
	t := time.NewTicker(l.opts.Every)
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		case <-t.C:
			l.Write()
		}
	}
}

// Write writes a line now, besides those written every so often: a test
// or a debugging session marks the moment something happened so.
func (l *Log) Write() {
	rec := ReadRecord()
	rec.IntervalGapNS = int64(l.idle.Sample().LongestGap)
	line, err := json.Marshal(rec)
	if err != nil {
		l.fail(err)
		return
	}
	line = append(line, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	if l.size > 0 && l.size+int64(len(line)) > l.opts.MaxBytes {
		if err := l.rotateLocked(); err != nil {
			l.err = err
			return
		}
	}
	n, err := l.f.Write(line)
	l.size += int64(n)
	if err != nil {
		l.err = err
	}
}

// rotateLocked moves the log aside and begins it again.
func (l *Log) rotateLocked() error {
	if err := l.f.Close(); err != nil {
		return err
	}
	if err := os.Rename(l.path, l.path+".1"); err != nil {
		return err
	}
	return l.open()
}

func (l *Log) fail(err error) {
	l.mu.Lock()
	l.err = err
	l.mu.Unlock()
}

// Err reports the last error writing the log, which does not stop it.
func (l *Log) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Path is where the log is written.
func (l *Log) Path() string { return l.path }

// Close writes a last line and stops the log. Calls after the first do
// nothing and report what it did.
func (l *Log) Close() error {
	l.closeOnce.Do(func() {
		close(l.stop)
		<-l.done
		l.Write()
		l.mu.Lock()
		defer l.mu.Unlock()
		l.closed = true
		l.idle.Close()
		l.closeErr = errors.Join(l.err, l.f.Close())
	})
	return l.closeErr
}

// envLog is the log LogEnv started, if any.
var (
	envOnce sync.Once
	envLog  *Log
)

// StartEnvLog starts the frame log LogEnv names, once per process, and
// reports why it could not; it does nothing when LogEnv is not set.
func StartEnvLog() error {
	var err error
	envOnce.Do(func() {
		path := os.Getenv(LogEnv)
		if path == "" {
			return
		}
		envLog, err = StartLog(path, LogOptions{})
		if err != nil {
			err = fmt.Errorf("ggui: %s: %w", LogEnv, err)
		}
	})
	return err
}

// StopEnvLog writes the last line of the log LogEnv started and stops it.
func StopEnvLog() {
	if envLog != nil {
		envLog.Close()
	}
}
