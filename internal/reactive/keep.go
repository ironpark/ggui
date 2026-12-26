package reactive

import (
	"encoding/json"

	"github.com/ironpark/ggui/internal/devstate"
)

// DevKeep marks s as state ggui dev keeps across the restart that follows
// each rebuild, under key, and returns s, so that it chains onto State:
//
//	tab := ggui.State("general").DevKeep("settings.tab")
//
// Run without ggui dev, or in a release build, DevKeep does nothing and costs
// one check. ggui dev --web keeps the values too, in the page's
// sessionStorage across its reload onto the new build.
func (s *StateValue[T]) DevKeep(key string) *StateValue[T] {
	if !devstate.On() {
		return s
	}
	s.mu.Lock()
	s.version |= versionKeptBit
	s.mu.Unlock()
	release, replaced := devstate.Keep(key, s.restoreKept, s.saveKept)
	if replaced && Debug {
		ReportOnce("keep "+key, "ggui: two states are kept as %q at once; ggui dev keeps the one kept last. Give each a key of its own", key)
	}
	if CurrentOwner() != nil {
		OnCleanup(release)
	}
	return s
}

// restoreKept sets s to the value b holds, decoded over a JSON copy of the
// value s holds now: a copy, so that a map, slice or pointer the initial
// value shares with other code is never decoded into.
func (s *StateValue[T]) restoreKept(b []byte) error {
	s.mu.Lock()
	cur := s.val
	s.mu.Unlock()
	var v T
	if init, err := json.Marshal(cur); err == nil {
		if json.Unmarshal(init, &v) != nil {
			var zero T
			v = zero
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	Set(s, v)
	return nil
}

// saveKept encodes s's value. It reads it under s's lock, without the UI
// thread's check, so that the browser's channel can take it from the
// page's call as well.
func (s *StateValue[T]) saveKept() ([]byte, error) {
	s.mu.Lock()
	v := s.val
	s.mu.Unlock()
	return json.Marshal(v)
}
