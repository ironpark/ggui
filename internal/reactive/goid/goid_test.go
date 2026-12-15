package goid

import (
	"runtime"
	"testing"
)

func TestIDMatchesTheStack(t *testing.T) {
	switch runtime.GOARCH {
	case "amd64", "arm64", "386", "arm", "wasm":
		if !Fast() || offset < 0 {
			t.Fatalf("goroutine ID verification failed on %s (offset %d)", runtime.GOARCH, offset)
		}
		t.Logf("verified goroutine ID offset %d on %s", offset, runtime.GOARCH)
	}
	if Shared() {
		t.Fatal("goroutines share an ID")
	}
	check := func() int64 {
		id, gid, want := ID(), GoroutineID(), slowID()
		if want <= 0 || id != want || gid != want {
			t.Errorf("ID = %d, GoroutineID = %d, stack ID = %d", id, gid, want)
		}
		return id
	}
	seen := map[int64]bool{check(): true}
	ids := make(chan int64)
	for range 64 {
		go func() { ids <- check() }()
	}
	for range 64 {
		id := <-ids
		if seen[id] {
			t.Errorf("duplicate goroutine ID %d", id)
		}
		seen[id] = true
	}
}

func BenchmarkID(b *testing.B) {
	for b.Loop() {
		ID()
	}
}

func BenchmarkSlowID(b *testing.B) {
	for b.Loop() {
		slowID()
	}
}
