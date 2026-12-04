//go:build js

package syspref

import (
	"sync"
	"sync/atomic"
	"syscall/js"
)

const (
	mediaReducedMotion = "(prefers-reduced-motion: reduce)"
	mediaContrastMore  = "(prefers-contrast: more)"
	mediaForcedColors  = "(forced-colors: active)"
)

func matchMedia(query string) js.Value {
	win := js.Global().Get("window")
	if win.IsUndefined() || win.IsNull() {
		return js.Undefined()
	}
	mm := win.Get("matchMedia")
	if mm.Type() != js.TypeFunction {
		return js.Undefined()
	}
	mql := win.Call("matchMedia", query)
	if mql.IsUndefined() || mql.IsNull() {
		return js.Undefined()
	}
	return mql
}

func hasSyncRead() bool { return true }

func readSnapshot() Snapshot {
	var snap Snapshot
	if mql := matchMedia(mediaReducedMotion); !mql.IsUndefined() {
		snap.ReducedMotion = mql.Get("matches").Bool()
	}
	hc := false
	if mql := matchMedia(mediaContrastMore); !mql.IsUndefined() && mql.Get("matches").Bool() {
		hc = true
	}
	if !hc {
		if mql := matchMedia(mediaForcedColors); !mql.IsUndefined() && mql.Get("matches").Bool() {
			hc = true
		}
	}
	snap.HighContrast = hc
	return snap
}

type mediaListener struct {
	mql js.Value
	fn  js.Func
}

func watch(onChange func(Snapshot)) func() {
	var stopped atomic.Bool
	queries := []string{mediaReducedMotion, mediaContrastMore, mediaForcedColors}
	listeners := make([]mediaListener, 0, len(queries))
	for _, q := range queries {
		mql := matchMedia(q)
		if mql.IsUndefined() || mql.Get("addEventListener").Type() != js.TypeFunction {
			continue
		}
		fn := js.FuncOf(func(js.Value, []js.Value) any {
			if !stopped.Load() {
				onChange(readSnapshot())
			}
			return nil
		})
		mql.Call("addEventListener", "change", fn)
		listeners = append(listeners, mediaListener{mql: mql, fn: fn})
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			stopped.Store(true)
			for _, l := range listeners {
				if l.mql.Get("removeEventListener").Type() == js.TypeFunction {
					l.mql.Call("removeEventListener", "change", l.fn)
				}
				l.fn.Release()
			}
			listeners = nil
		})
	}
}
