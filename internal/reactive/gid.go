package reactive

import "github.com/ironpark/ggui/internal/reactive/goid"

// GoroutineID returns the calling goroutine's ID for callback ownership checks.
func GoroutineID() int64 { return goid.GoroutineID() }

func goroutineID() int64 { return goid.GoroutineID() }
