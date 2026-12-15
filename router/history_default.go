//go:build !(js && wasm)

package router

// HashHistory keeps history entries in memory on non-browser builds so
// cross-platform apps can construct Hash() without build tags.
type HashHistory struct{ *MemoryHistory }

// Hash returns a hash-based history on js/wasm, and an in-memory history
// starting at "/" on native and headless builds.
func Hash() *HashHistory {
	return &HashHistory{MemoryHistory: Memory("/")}
}

// BrowserHistory keeps history entries in memory on non-browser builds so
// cross-platform apps can construct Browser() without build tags.
type BrowserHistory struct {
	*MemoryHistory
	base string
}

// Browser returns a path-based browser history on js/wasm, and an in-memory
// history starting at "/" on native and headless builds. An optional basePath
// (such as "/" or "/app") may be supplied and is validated identically across
// all platforms.
func Browser(basePath ...string) *BrowserHistory {
	if len(basePath) > 1 {
		panic("router: Browser accepts at most one base path")
	}
	base := ""
	if len(basePath) == 1 {
		base = cleanBase(basePath[0])
	}
	return &BrowserHistory{MemoryHistory: Memory("/"), base: base}
}

// Auto returns the platform-appropriate default history: Memory("/") on native
// and headless builds, and Hash() on js/wasm.
func Auto() History { return Memory("/") }

func defaultHistory() History { return Auto() }
