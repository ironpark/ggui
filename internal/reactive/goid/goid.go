// Package goid tells goroutines apart. ggui's reactive core keeps what is
// running -- the computation reads subscribe to, the owner new effects join,
// the frame loop Now reads -- per goroutine, so that probes on goroutines of
// their own, as t.Parallel runs them, never see each other's. Go offers no
// goroutine-local storage, so the core keys that state by ID.
//
// ID is read from the runtime's own record of the goroutine, at an offset
// found at start-up by matching it against the id runtime.Stack prints and
// confirmed on goroutines of its own. Where that cannot be done, on an
// architecture without the few lines of assembly that find the record or a
// runtime whose layout no longer matches, ID parses runtime.Stack instead:
// slower, and never wrong.
package goid

import (
	"bytes"
	"math"
	"runtime"
	"sync"
	"unsafe"
)

// ID returns the running goroutine's ID.
func ID() int64 {
	if offset >= 0 {
		return *(*int64)(unsafe.Add(getg(), offset))
	}
	return slowID()
}

// GoroutineID returns the same per-goroutine ID as ID.
func GoroutineID() int64 { return ID() }

// Fast reports whether ID reads the verified runtime field directly.
func Fast() bool { return offset >= 0 }

// Shared reports whether all goroutines share one ID.
func Shared() bool { return false }

// offset is where the id sits in the runtime's record of a goroutine, or -1
// when ID has to parse the stack.
var offset = find()

// scanLimit bounds the search to the start of the record, which the id has
// always been well inside; nothing past the record is read.
const scanLimit = 256

// find returns the offset holding the id on this goroutine and on two more,
// each checked against the id runtime.Stack reports, or -1.
func find() int {
	if !haveGetg {
		return -1
	}
	candidates := matches(nil)
	for range 2 {
		if len(candidates) == 0 {
			return -1
		}
		done := make(chan []uintptr)
		go func() { done <- matches(candidates) }()
		candidates = <-done
	}
	if len(candidates) == 0 {
		return -1
	}
	return int(candidates[0])
}

// matches returns the offsets in within the running goroutine's record that
// hold its id, from every word of the record when within is nil.
func matches(within []uintptr) []uintptr {
	g, id := getg(), slowID()
	if g == nil || id <= 0 {
		return nil
	}
	const word = unsafe.Sizeof(uintptr(0))
	if within == nil {
		for off := uintptr(0); off+8 <= scanLimit; off += word {
			within = append(within, off)
		}
	}
	var out []uintptr
	for _, off := range within {
		if *(*int64)(unsafe.Add(g, off)) == id {
			out = append(out, off)
		}
	}
	return out
}

// Reuse the traceback buffer even on targets without getg.
var stackMu sync.Mutex
var buf [64]byte

// slowID parses the running goroutine's id from the header runtime.Stack
// writes: "goroutine 17 [running]:".
func slowID() int64 {
	stackMu.Lock()
	defer stackMu.Unlock()
	b := buf[:runtime.Stack(buf[:], false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	i := bytes.IndexByte(b, ' ')
	if i < 0 {
		return 0
	}
	var id int64
	for _, c := range b[:i] {
		digit := int64(c - '0')
		if digit > 9 || id > (math.MaxInt64-digit)/10 {
			return 0
		}
		id = id*10 + digit
	}
	return id
}
