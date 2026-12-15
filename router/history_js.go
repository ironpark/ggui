//go:build js && wasm

package router

import (
	"fmt"
	"strings"
	"sync"
	"syscall/js"
)

// Browser history state keys. Entries keep any other state a page stored.
const (
	stateID    = "gguiRouterID"
	stateIndex = "gguiRouterIndex"
)

// HashHistory keeps the application URL in the browser's fragment, such as
// /#/settings/profile, so static hosting needs no server fallback.
type HashHistory struct{ session }

// Hash returns a history backed by the browser URL's fragment. The first
// entry is the current fragment, or "/" when it is empty.
func Hash() *HashHistory {
	h := &HashHistory{}
	h.init(fragmentURL, func(url string) string { return "#" + url })
	return h
}

// fragmentURL reads the application URL from location.hash.
func fragmentURL() string {
	s := strings.TrimPrefix(js.Global().Get("location").Get("hash").String(), "#")
	if !strings.HasPrefix(s, "/") {
		return "/" + s
	}
	return s
}

// BrowserHistory keeps the application URL in the browser's path, below a
// base path. The host must answer every route URL with the application's
// entry page; see Browser.
type BrowserHistory struct{ session }

// Browser returns a history backed by clean browser paths below basePath,
// such as "/" or "/app": the application URL /settings is shown as
// /app/settings, and the first entry is the path the page was loaded at.
//
// A reload or a typed address asks the host for that path, so the host must
// serve the entry page for every URL below basePath, and the page must load
// its assets relative to basePath rather than to the route, for example
// with <base href="/app/">. A path outside basePath is taken whole, and
// usually shows a not-found screen.
func Browser(basePath ...string) *BrowserHistory {
	if len(basePath) > 1 {
		panic("router: Browser accepts at most one base path")
	}
	base := ""
	if len(basePath) == 1 {
		base = cleanBase(basePath[0])
	}
	h := &BrowserHistory{}
	h.init(func() string {
		loc := js.Global().Get("location")
		return appURL(base, loc.Get("pathname").String()) + loc.Get("search").String() + loc.Get("hash").String()
	}, func(url string) string { return base + url })
	return h
}

// session drives the document's history for both browser adapters, which
// differ only in where the application URL sits in the browser's.
type session struct {
	history   js.Value
	read      func() string           // the application URL the browser shows
	write     func(url string) string // the browser URL for an application URL
	current   Entry
	index     int
	length    int
	nextID    uint64
	post      func(func())
	subs      subscribers
	listen    js.Func
	listening bool
}

func (h *session) init(read func() string, write func(string) string) {
	h.history = js.Global().Get("history")
	h.read, h.write = read, write
	h.index = -1 // so an untagged first entry lands at 0
	h.adopt(h.history.Get("state"))
}

// adopt records the entry the browser is showing. An entry this document
// tagged keeps its ID and index; an untagged one (the first load, or an
// address the user typed) is tagged now as the entry after the current.
func (h *session) adopt(state js.Value) {
	url := h.read()
	if state.Type() == js.TypeObject && state.Get(stateID).Type() == js.TypeNumber {
		h.index = state.Get(stateIndex).Int()
		h.current = Entry{URL: url, ID: uint64(state.Get(stateID).Float())}
		if h.current.ID > h.nextID {
			h.nextID = h.current.ID
		}
		if h.index >= h.length {
			h.length = h.index + 1
		}
		return
	}
	h.index++
	h.length = h.index + 1
	if e, err := h.tag(url, "replaceState", state, h.index); err == nil {
		h.current = e
	} else {
		h.nextID++
		h.current = Entry{URL: url, ID: h.nextID}
	}
}

// callHistory invokes history.pushState or history.replaceState, recovering
// browser DOMExceptions such as SecurityError as a Go error.
func (h *session) callHistory(method string, state js.Value, target string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if je, ok := r.(error); ok {
				err = je
			} else {
				err = fmt.Errorf("router: history.%s: %v", method, r)
			}
		}
	}()
	h.history.Call(method, state, "", target)
	return nil
}

// tag writes an entry with our keys merged into the page's state.
func (h *session) tag(url, method string, prev js.Value, index int) (Entry, error) {
	id := h.nextID + 1
	state := js.Global().Get("Object").New()
	if prev.Type() == js.TypeObject {
		js.Global().Get("Object").Call("assign", state, prev)
	}
	state.Set(stateID, float64(id))
	state.Set(stateIndex, index)
	if err := h.callHistory(method, state, h.write(url)); err != nil {
		return Entry{}, err
	}
	h.nextID = id
	return Entry{URL: url, ID: id}, nil
}

func (h *session) Current() Entry { return h.current }

func (h *session) Push(url string) (Entry, error) {
	nextIndex := h.index + 1
	e, err := h.tag(url, "pushState", js.Null(), nextIndex)
	if err != nil {
		return Entry{}, err
	}
	h.index = nextIndex
	h.length = h.index + 1
	h.current = e
	return h.current, nil
}

func (h *session) Replace(url string) (Entry, error) {
	e, err := h.tag(url, "replaceState", h.history.Get("state"), h.index)
	if err != nil {
		return Entry{}, err
	}
	h.current = e
	return h.current, nil
}

// Go asks the browser to traverse; the result arrives as a popstate event.
func (h *session) Go(delta int) {
	if delta != 0 {
		h.history.Call("go", delta)
	}
}

// Position counts only entries this document created or visited; the
// browser does not reveal the others.
func (h *session) Position() (index, length int) { return h.index, h.length }

// Subscribe listens for popstate. Events are handed to the dispatcher the
// router installs, so subscribers run on the UI thread.
func (h *session) Subscribe(fn func(Entry)) (stop func()) {
	id := h.subs.add(fn)
	if !h.listening {
		h.listen = js.FuncOf(func(this js.Value, args []js.Value) any {
			state := args[0].Get("state")
			deliver := func() {
				h.adopt(state)
				h.subs.notify(h.current)
			}
			if h.post != nil {
				h.post(deliver)
			} else {
				deliver()
			}
			return nil
		})
		js.Global().Call("addEventListener", "popstate", h.listen)
		h.listening = true
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			delete(h.subs.fns, id)
			if len(h.subs.fns) == 0 && h.listening {
				h.listening = false
				js.Global().Call("removeEventListener", "popstate", h.listen)
				h.listen.Release()
			}
		})
	}
}

func (h *session) setDispatch(post func(func())) { h.post = post }

// Auto returns the platform-appropriate default history: Hash() on js/wasm,
// and Memory("/") on native and headless builds.
func Auto() History { return Hash() }

func defaultHistory() History { return Auto() }
