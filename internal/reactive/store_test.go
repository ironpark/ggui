package reactive

import (
	"slices"
	"testing"
)

type storeModel struct {
	title string
	tags  []string
}

// A Select follows what Update and Changed publish, passes on a change
// only when its part differs, and an Update inside another publishes once.
func TestStoreSelectFollowsPublishedChanges(t *testing.T) {
	rt := NewRuntime()
	store := NewStore(storeModel{title: "a"})
	title := Select(store, func(m *storeModel) string { return m.title })
	tags := Select(store, func(m *storeModel) []string { return slices.Clone(m.tags) }).WithEqual(slices.Equal)
	runs := 0
	dispose := rt.Root(func() { Watch(title, func(string) { runs++ }) })
	defer dispose()
	rt.FlushUsers(nil)
	if got := Peek(title); got != "a" {
		t.Fatalf("title %q", got)
	}
	Edit(store, func(m *storeModel) {
		m.title = "b"
		Edit(store, func(m *storeModel) { m.tags = append(m.tags, "x") })
	})
	if v := Peek(store.version); v != 1 {
		t.Errorf("nested Updates published %d times, want 1", v)
	}
	rt.FlushUsers(nil)
	if got := Peek(title); got != "b" || !slices.Equal(Peek(tags), []string{"x"}) {
		t.Fatalf("after Update: %q %v", got, Peek(tags))
	}
	store.Model().tags = append(store.Model().tags, "y")
	store.Changed()
	rt.FlushUsers(nil)
	if got := Peek(tags); !slices.Equal(got, []string{"x", "y"}) {
		t.Fatalf("after Changed: %v", got)
	}
	if runs != 2 {
		t.Errorf("the title watcher ran %d times, want 2: once at first and once for its change", runs)
	}
}
