package updater

import (
	"math"
	"time"
)

// isRolloutEligible reports whether a host with deterministic rollout bucket in
// [0, 1) is eligible at now for a release published at pubDate with a Sparkle 2
// phased rollout interval.
func isRolloutEligible(now, pubDate time.Time, interval time.Duration, bucket float64) bool {
	if interval <= 0 || pubDate.IsZero() {
		return true
	}
	if math.IsNaN(bucket) {
		bucket = 1
	} else if bucket < 0 {
		bucket = 0
	} else if bucket > 1 {
		bucket = 1
	}
	var offset time.Duration
	switch {
	case bucket <= 0:
		offset = 0
	case bucket >= 1:
		offset = interval
	default:
		scaled := bucket * float64(interval)
		if scaled >= float64(interval) || scaled >= float64(math.MaxInt64) {
			offset = interval
		} else {
			offset = time.Duration(scaled)
			if offset < 0 || offset > interval {
				offset = interval
			}
		}
	}
	threshold := pubDate.Add(offset)
	return !now.Before(threshold)
}
