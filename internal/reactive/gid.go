package reactive

import (
	"math/bits"
	"runtime"
	"sync/atomic"
)

// Fixed pool of 64 stack buffers so GoroutineID allocates zero heap memory
// even under -race (where sync.Pool randomly drops entries).
var (
	stackBufs    [64][64]byte
	stackBufMask atomic.Uint64
)

func acquireStackBuf() ([]byte, int) {
	for {
		used := stackBufMask.Load()
		free := ^used
		if free == 0 {
			return make([]byte, 64), -1
		}
		i := bits.TrailingZeros64(free)
		if stackBufMask.CompareAndSwap(used, used|(uint64(1)<<i)) {
			return stackBufs[i][:], i
		}
	}
}

func releaseStackBuf(slot int) {
	if slot >= 0 {
		stackBufMask.And(^(uint64(1) << slot))
	}
}

// GoroutineID returns the calling goroutine's numeric ID parsed from
// runtime.Stack into a static pooled 64-byte buffer. It uses zero assembly,
// zero unsafe, and zero steady-state heap allocations (including under -race).
func GoroutineID() int64 {
	return goroutineID()
}

func goroutineID() int64 {
	buf, slot := acquireStackBuf()
	n := runtime.Stack(buf, false)
	// runtime.Stack begins with: "goroutine <N> [<state>]:\n..."
	const prefix = "goroutine "
	var id int64
	if n > len(prefix) {
		for i := len(prefix); i < n; i++ {
			c := buf[i]
			if c < '0' || c > '9' {
				break
			}
			id = id*10 + int64(c-'0')
		}
	}
	releaseStackBuf(slot)
	return id
}
