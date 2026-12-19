package ggui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/devstate"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

type keepDoc struct {
	Tab   string            `json:"tab"`
	Count int               `json:"count"`
	Tags  []string          `json:"tags"`
	Meta  map[string]string `json:"meta"`
}

func TestKeepDispatchLifecycleHomun(t *testing.T) {
	homun.Exhaust(t, func(t *homun.T) {
		if devstate.Dispatch == nil {
			t.Fatalf("keep.go init did not install devstate.Dispatch")
		}
		prev := runningApp.Load()
		defer runningApp.Store(prev)

		hasApp := t.Draw("has_app", gen.Bool())
		if !hasApp {
			runningApp.Store(nil)
		} else {
			runningApp.Store(&App{})
		}
		ran := false
		ok := devstate.Dispatch(func() { ran = true })
		if ok || ran {
			t.Fatalf("Dispatch(hasApp=%v) = (%v, ran=%v), want (false, false)", hasApp, ok, ran)
		}

		activeBefore := DevKeepActive()
		end := devstate.Begin(devstate.State{})
		activeDuring := DevKeepActive()
		end()
		activeAfter := DevKeepActive()
		if activeBefore || !activeDuring || activeAfter {
			t.Fatalf("DevKeepActive lifecycle = (%v, %v, %v), want (false, true, false)", activeBefore, activeDuring, activeAfter)
		}
	})
}

func TestKeepSaveRestoreHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		prevErr := devstate.Stderr
		var errBuf bytes.Buffer
		devstate.Stderr = &errBuf
		defer func() { devstate.Stderr = prevErr }()

		mode := t.Draw("mode", gen.OneOf("roundtrip", "corrupt", "large", "replace", "unclaimed"))
		t.CoverOneOf("keep_mode", 10, mode, "roundtrip", "corrupt", "large", "replace", "unclaimed")

		key := fmt.Sprintf("keep.homun.%s", mode)
		switch mode {
		case "roundtrip":
			initTags := []string{"init"}
			initMeta := map[string]string{"k": "v"}
			tab := t.Draw("tab", gen.StringAlphaNum(0, 16))
			count := t.Draw("count", gen.IntRange(-1000, 1000))
			tag := t.Draw("tag", gen.StringAlphaNum(0, 12))

			end1 := devstate.Begin(devstate.State{})
			s1 := State(keepDoc{Tab: "start", Count: 0, Tags: initTags, Meta: initMeta}).DevKeep(key)
			reactive.Set(s1, keepDoc{Tab: tab, Count: count, Tags: []string{tag}, Meta: map[string]string{"a": tab}})
			snap := devstate.Snapshot()
			end1()

			// Fresh restart handed the snapshot from the first run.
			end2 := devstate.Begin(snap)
			s2InitTags := []string{"default"}
			s2InitMeta := map[string]string{"orig": "yes"}
			s2 := State(keepDoc{Tab: "default", Count: -1, Tags: s2InitTags, Meta: s2InitMeta}).DevKeep(key)
			got := reactive.Get(s2)
			end2()

			if got.Tab != tab || got.Count != count || len(got.Tags) != 1 || got.Tags[0] != tag || got.Meta["a"] != tab {
				t.Fatalf("%s", homun.WithFailureID("keep:roundtrip_mismatch", fmt.Errorf("got=%+v want tab=%q count=%d tag=%q", got, tab, count, tag)))
			}
			// Initial backing slice/map must not be aliased by restored value.
			got.Tags[0] = "mutated"
			if s2InitTags[0] != "default" {
				t.Fatalf("%s", homun.WithFailureID("keep:aliased_slice", fmt.Errorf("initial slice mutated to %v", s2InitTags)))
			}
			if s2InitMeta["orig"] != "yes" {
				t.Fatalf("%s", homun.WithFailureID("keep:aliased_map", fmt.Errorf("initial map mutated to %v", s2InitMeta)))
			}

		case "corrupt":
			bad := t.Draw("bad", gen.OneOf("{", "123", `"wrong"`, "", "null", `{"count":"str"}`))
			ckey := key + "." + fmt.Sprintf("%d", len(bad))
			end := devstate.Begin(devstate.State{ckey: json.RawMessage(bad)})
			s := State(keepDoc{Tab: "fallback", Count: 7}).DevKeep(ckey)
			got := reactive.Get(s)
			// Claimed corrupt value must not be re-offered to a second DevKeep.
			s2 := State(keepDoc{Tab: "second", Count: 9}).DevKeep(ckey)
			got2 := reactive.Get(s2)
			end()
			if bad != "null" && (got.Tab != "fallback" || got.Count != 7) {
				t.Fatalf("%s", homun.WithFailureID("keep:corrupt_clobbered", fmt.Errorf("bad=%q got=%+v want fallback/7", bad, got)))
			}
			if got2.Tab != "second" || got2.Count != 9 {
				t.Fatalf("%s", homun.WithFailureID("keep:corrupt_reoffered", fmt.Errorf("bad=%q second=%+v want second/9", bad, got2)))
			}

		case "large":
			sizeKB := t.Draw("size_kb", gen.IntRange(64, 512))
			payload := strings.Repeat("x", sizeKB*1024)
			end1 := devstate.Begin(devstate.State{})
			s1 := State("").DevKeep(key)
			reactive.Set(s1, payload)
			snap := devstate.Snapshot()
			end1()

			end2 := devstate.Begin(snap)
			s2 := State("").DevKeep(key)
			got := reactive.Get(s2)
			end2()
			if len(got) != len(payload) || got != payload {
				t.Fatalf("%s", homun.WithFailureID("keep:large_truncated", fmt.Errorf("got len=%d want len=%d", len(got), len(payload))))
			}

		case "replace":
			v1 := t.Draw("v1", gen.IntRange(1, 100))
			v2 := t.Draw("v2", gen.IntRange(101, 200))
			end := devstate.Begin(devstate.State{})
			rt := reactive.NewRuntime()
			var rel1, rel2 func()
			rel1 = rt.Root(func() {
				s1 := State(v1).DevKeep(key)
				_ = s1
			})
			rel2 = rt.Root(func() {
				s2 := State(v2).DevKeep(key)
				_ = s2
			})
			snap1 := devstate.Snapshot()
			if string(snap1[key]) != fmt.Sprintf("%d", v2) {
				rel1()
				rel2()
				end()
				t.Fatalf("%s", homun.WithFailureID("keep:replace_wrong_winner", fmt.Errorf("got %s want %d", snap1[key], v2)))
			}
			rel1()
			// Releasing the replaced entry must leave the newer key intact.
			snapAfterOldRel := devstate.Snapshot()
			if string(snapAfterOldRel[key]) != fmt.Sprintf("%d", v2) {
				rel2()
				end()
				t.Fatalf("%s", homun.WithFailureID("keep:stale_release_deleted_winner", fmt.Errorf("got %s want %d", snapAfterOldRel[key], v2)))
			}
			rel2()
			snap2 := devstate.Snapshot()
			end()
			if _, ok := snap2[key]; ok {
				t.Fatalf("%s", homun.WithFailureID("keep:cleanup_leaked_key", fmt.Errorf("released key still in snapshot: %s", snap2[key])))
			}

		case "unclaimed":
			raw := `{"tab":"kept-for-later","count":55}`
			end := devstate.Begin(devstate.State{key: json.RawMessage(raw)})
			snap := devstate.Snapshot()
			end()
			if string(snap[key]) != raw {
				t.Fatalf("%s", homun.WithFailureID("keep:lost_unclaimed", fmt.Errorf("got %q want %q", snap[key], raw)))
			}
		}
	}, homun.WithWorkers(1), homun.WithChecks(60))
}
