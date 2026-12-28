// Copyright 2024 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package text

import (
	"sync"

	"github.com/ironpark/ggui/wcache"
)

// maxAge is how many ticks, frames, an entry may go unused before a cache
// lets it go however few entries it has, and sweepEvery how often, in
// ticks, a cache checks for aged entries. A window draws tens of frames a
// second while active, so an entry goes after ~20 seconds of active use
// without it, or several minutes at rest.
const (
	maxAge     = 1200
	sweepEvery = 300
)

type cache[Key comparable, Value any] struct {
	// softLimit indicates the soft limit of the number of values in the cache.
	softLimit int

	store *wcache.Cache[Key, Value]

	// atime is the last time when the cache was accessed.
	atime int64

	// swept is when entries were last looked over for age (see maxAge).
	swept int64

	// own, when set, returns a key that shares no memory with the one
	// asked for. A key holding a substring keeps the whole string it was
	// cut from alive for as long as the entry lives: an editor's every
	// keystroke makes a new copy of its document, and the lines shaped
	// from each would keep one copy apiece. own runs only on a miss, so a
	// hit costs nothing.
	own func(Key) Key

	// onEvict, when set, is called outside c.m for each value removed from
	// the cache during aging, eviction, invalidation, or clear.
	onEvict func(Value)

	// evicted collects values evicted under c.m so onEvict runs unlocked.
	evicted []Value

	// valid, when set, reports whether a cached value is still usable.
	// An invalid entry is treated as a miss, removed, and passed to onEvict.
	valid func(Value) bool

	m sync.Mutex
}

func newCache[Key comparable, Value any](softLimit int) *cache[Key, Value] {
	c := &cache[Key, Value]{
		softLimit: softLimit,
	}
	c.store = wcache.New(wcache.Config[Key, Value]{
		MinEvictAge:         2,
		CountPinnedInBudget: true,
		OnEvict: func(_ Key, v Value) {
			if c.onEvict != nil {
				c.evicted = append(c.evicted, v)
			}
		},
	})
	return c
}

func (c *cache[Key, Value]) hardLimit() int {
	return max(2*c.softLimit, c.softLimit+64)
}

func (c *cache[Key, Value]) has(key Key) bool {
	c.m.Lock()
	defer c.m.Unlock()
	return c.store != nil && c.store.Has(key)
}

func (c *cache[Key, Value]) len() int {
	c.m.Lock()
	defer c.m.Unlock()
	if c.store == nil {
		return 0
	}
	return c.store.Len()
}

func (c *cache[Key, Value]) takeEvictedLocked() ([]Value, func(Value)) {
	if len(c.evicted) == 0 || c.onEvict == nil {
		return nil, nil
	}
	evicted := c.evicted
	c.evicted = nil
	return evicted, c.onEvict
}

func (c *cache[Key, Value]) getOrCreate(key Key, create func() (Value, bool)) Value {
	n := currentTick()

	c.m.Lock()
	c.store.SetTick(n)

	if val, ok := c.store.Get(key); ok {
		if c.valid == nil || c.valid(val) {
			if n-c.swept >= sweepEvery {
				c.swept = n
				c.store.EvictOlderThan(n - maxAge)
			}
			evicted, onEvict := c.takeEvictedLocked()
			c.m.Unlock()
			for _, v := range evicted {
				onEvict(v)
			}
			return val
		}
		c.store.Delete(key)
	}

	ent, canExpire := create()
	if c.own != nil {
		key = c.own(key)
	}
	if canExpire {
		c.store.Put(key, ent, 0, 0)
	} else {
		c.store.PutPinned(key, ent, 0, 0)
	}

	// Below the soft limit, entries go only once unused for maxAge: a UI
	// shows the same strings for hours, and those it showed once, a
	// conversation scrolled past, a file closed, are kept for nothing.
	if n-c.swept >= sweepEvery {
		c.swept = n
		c.store.EvictOlderThan(n - maxAge)
	}

	// Clean up old entries once past the soft limit.
	if c.atime < n && c.store.Len() > c.softLimit {
		c.store.EvictOlderThan(n - 60)
	}

	// Enforce a hard S3-FIFO cap so rapid bursts (e.g. scrolling through many
	// CJK glyphs within 60 frames) cannot grow the cache unboundedly.
	// MinEvictAge=2 protects entries accessed on tick n or n-1, and pinned
	// (non-expirable) entries are never evicted.
	if limit := c.hardLimit(); c.store.Len() > limit && !c.store.AgeExhausted() {
		c.store.TrimTo(-1, c.softLimit)
	}

	c.atime = n
	evicted, onEvict := c.takeEvictedLocked()
	c.m.Unlock()

	for _, v := range evicted {
		onEvict(v)
	}
	return ent
}

func (c *cache[Key, Value]) clear() {
	c.m.Lock()
	c.store.Clear()
	evicted, onEvict := c.takeEvictedLocked()
	c.m.Unlock()
	for _, v := range evicted {
		onEvict(v)
	}
}
