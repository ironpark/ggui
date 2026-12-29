package reactive

import (
	"sync"
	"sync/atomic"
	"testing"
)

// A goroutine finds its scope however many others have one, also as it is
// moved to an inline slot that another left.
func TestScopeIsFoundWhileOthersLeave(t *testing.T) {
	// Not t.Parallel: it fills the slots every goroutine shares.
	const over = 16 // scopes there is no slot for
	rounds := 1500
	if testing.Short() {
		rounds = 100
	}
	lost := 0
	for range rounds {
		var slotted, all, out sync.WaitGroup
		var moved atomic.Bool
		var missed atomic.Int64
		slotted.Add(activeInlineSlots)
		all.Add(over)
		for range activeInlineSlots {
			out.Go(func() {
				sc := pushScope(nil)
				slotted.Done()
				all.Wait()
				popScope(sc)
				if ActiveScopeCount() <= over {
					moved.Store(true)
				}
			})
		}
		slotted.Wait()
		for range over {
			out.Go(func() {
				sc := pushScope(nil)
				all.Done()
				for !moved.Load() {
					if peekCurrent() != sc {
						missed.Add(1)
						break
					}
				}
				popScope(sc)
			})
		}
		out.Wait()
		lost += int(missed.Load())
	}
	if lost != 0 {
		t.Errorf("a goroutine lost its scope %d times in %d rounds", lost, rounds)
	}
}
