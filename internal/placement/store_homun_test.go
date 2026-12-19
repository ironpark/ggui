package placement

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sim"
)

func mountPlacementDisk(t testing.TB) (string, *sim.Disk, func()) {
	t.Helper()
	dir := t.TempDir()
	d := sim.NewDisk(sim.DiskConfig{})
	unmount := sim.MountDisk(dir, d)
	return dir, d, unmount
}

func isPlacementOSInjected(t *testing.T) bool {
	t.Helper()
	dir, d, unmount := mountPlacementDisk(t)
	defer unmount()
	const name = ".homun-placement-probe"
	if err := d.WriteFile("/"+name, []byte(`{"p":{"width":123,"height":456}}`), 0o600); err != nil {
		t.Fatalf("write probe: %v", err)
	}
	if err := d.SyncDir("/"); err != nil {
		t.Fatalf("sync probe dir: %v", err)
	}
	rec, ok, err := Load(filepath.Join(dir, name), "p")
	if err != nil || !ok || rec.Width != 123 {
		return false
	}
	// Verify Save (via internal/robustio) is also instrumented, not just store.Load.
	const saveName = ".homun-placement-save-probe"
	if err := Save(filepath.Join(dir, saveName), "s", Record{Width: 321, Height: 654}); err != nil {
		return false
	}
	_, err = d.Stat("/" + saveName)
	return err == nil
}

func requirePlacementInjectedOS(t *testing.T) {
	t.Helper()
	if !isPlacementOSInjected(t) {
		t.Skip("requires homun test -inject=os with internal/robustio instrumented (e.g. ./internal/robustio ./internal/placement or -inject-deps)")
	}
}

func drawCoord(t *homun.T, name string) float64 {
	kind := t.Draw(name+"_kind", gen.IntRange(0, 7))
	switch kind {
	case 0:
		return float64(t.Draw(name+"_neg", gen.IntRange(-4000, -1)))
	case 1:
		return float64(t.Draw(name+"_zero", gen.IntRange(0, 40)))
	case 2:
		return t.Draw(name+"_normal", gen.FloatRange[float64](-2000, 4000))
	case 3:
		return math.NaN()
	case 4:
		return math.Inf(1)
	case 5:
		return math.Inf(-1)
	case 6:
		return float64(t.Draw(name+"_huge", gen.IntRange(10000, 100000)))
	default:
		return float64(t.Draw(name+"_pos", gen.IntRange(1, 2000)))
	}
}

func drawLength(t *homun.T, name string) float64 {
	kind := t.Draw(name+"_kind", gen.IntRange(0, 7))
	switch kind {
	case 0:
		return 0
	case 1:
		return -100
	case 2:
		return math.NaN()
	case 3:
		return math.Inf(1)
	case 4:
		return math.Inf(-1)
	case 5:
		return 1e20
	case 6:
		return float64(t.Draw(name+"_small", gen.IntRange(1, 60)))
	default:
		return t.Draw(name+"_normal", gen.FloatRange[float64](1, 4000))
	}
}

func drawLimit(t *homun.T, name string) int {
	kind := t.Draw(name+"_kind", gen.IntRange(0, 3))
	switch kind {
	case 0:
		return 0
	case 1:
		return t.Draw(name+"_neg", gen.IntRange(-10, -1))
	case 2:
		return t.Draw(name+"_small", gen.IntRange(1, 200))
	default:
		return t.Draw(name+"_pos", gen.IntRange(201, 2200))
	}
}

func checkRestoreGeometry(t *homun.T) {
	nScreens := t.Draw("n_screens", gen.IntRange(0, 4))
	screens := make([]Display, nScreens)
	for i := range nScreens {
		id := fmt.Sprintf("m%d", i)
		if t.Draw(fmt.Sprintf("empty_id_%d", i), gen.Chance(1, 10)) {
			id = ""
		}
		ox := drawCoord(t, fmt.Sprintf("s%d_ox", i))
		oy := drawCoord(t, fmt.Sprintf("s%d_oy", i))
		sw := drawLength(t, fmt.Sprintf("s%d_sw", i))
		sh := drawLength(t, fmt.Sprintf("s%d_sh", i))
		screens[i] = Display{ID: id, Area: layout.Rct(layout.Pt(ox, oy), layout.Sz(sw, sh))}
	}

	limits := Limits{
		MinWidth:  drawLimit(t, "min_w"),
		MinHeight: drawLimit(t, "min_h"),
		MaxWidth:  drawLimit(t, "max_w"),
		MaxHeight: drawLimit(t, "max_h"),
	}
	w := drawLength(t, "rec_w")
	h := drawLength(t, "rec_h")
	var pos *layout.Point
	if t.Draw("has_pos", gen.Bool()) {
		p := layout.Pt(drawCoord(t, "px"), drawCoord(t, "py"))
		pos = &p
	}
	var mon *Monitor
	screenChoice := t.Draw("screen_choice", gen.IntRange(0, 3))
	switch screenChoice {
	case 1:
		mon = &Monitor{ID: ""}
	case 2:
		mon = &Monitor{ID: "missing"}
	case 3:
		if nScreens > 0 {
			idx := t.Draw("mon_idx", gen.IntRange(0, nScreens-1))
			mon = &Monitor{ID: screens[idx].ID, Name: "Display"}
		}
	}
	rec := Record{
		Position:  pos,
		Width:     w,
		Height:    h,
		Maximized: t.Draw("max", gen.Bool()),
		Screen:    mon,
	}
	origPosVal := layout.Pt(77, 88)
	cfg := Request{
		Width:    640,
		Height:   480,
		Screen:   t.Draw("cfg_screen", gen.OneOf("", "m0", "m1", "other")),
		Position: &origPosVal,
	}
	posSupported := t.Draw("pos_supported", gen.Bool())

	t.CoverBool("pos_supported", 20, 20, posSupported)
	t.CoverOneOf("screens_bucket", 10, screensBucket(nScreens), "zero", "one", "multi")

	got := Restore(cfg, limits, rec, screens, posSupported)

	// Input cfg.Position pointer must not be mutated through aliasing.
	if origPosVal != layout.Pt(77, 88) {
		t.Fatalf("%s", homun.WithFailureID("placement:input_aliased", fmt.Errorf("cfg.Position mutated to %v", origPosVal)))
	}

	if nScreens == 0 || !validLength(w) || !validLength(h) {
		if !got.Same(cfg) {
			t.Fatalf("%s", homun.WithFailureID("placement:invalid_changed_cfg", fmt.Errorf("expected unchanged cfg %+v, got %+v", cfg, got)))
		}
		return
	}

	if got.Width < 1 || got.Width > math.MaxInt32 || got.Height < 1 || got.Height > math.MaxInt32 {
		t.Fatalf("%s", homun.WithFailureID("placement:size_out_of_range", fmt.Errorf("Restore returned invalid size %dx%d (w=%g h=%g limits=%+v screens=%+v)", got.Width, got.Height, w, h, limits, screens)))
	}

	saved, connected := rec.Screen.among(screens)
	target := saved
	if !connected {
		target = screenWithID(cfg.Screen, screens)
	}
	area := target.Area
	if limits.MinWidth >= 1 && got.Width < limits.MinWidth {
		t.Fatalf("%s", homun.WithFailureID("placement:below_min_width", fmt.Errorf("width %d < min %d", got.Width, limits.MinWidth)))
	}
	if limits.MinHeight >= 1 && got.Height < limits.MinHeight {
		t.Fatalf("%s", homun.WithFailureID("placement:below_min_height", fmt.Errorf("height %d < min %d", got.Height, limits.MinHeight)))
	}
	if limits.MaxWidth > 0 && limits.MinWidth <= limits.MaxWidth && got.Width > limits.MaxWidth {
		t.Fatalf("%s", homun.WithFailureID("placement:above_max_width", fmt.Errorf("width %d > max %d", got.Width, limits.MaxWidth)))
	}
	if limits.MaxHeight > 0 && limits.MinHeight <= limits.MaxHeight && got.Height > limits.MaxHeight {
		t.Fatalf("%s", homun.WithFailureID("placement:above_max_height", fmt.Errorf("height %d > max %d", got.Height, limits.MaxHeight)))
	}

	if posSupported && connected && rec.Position != nil && got.Position != nil && got.Position != cfg.Position {
		if !isFinite(rec.Position.X) || !isFinite(rec.Position.Y) {
			t.Fatalf("%s", homun.WithFailureID("placement:accepted_nonfinite_input_pos", fmt.Errorf("Restore accepted non-finite input position %v as %v", *rec.Position, *got.Position)))
		}
		if !isFinite(got.Position.X) || !isFinite(got.Position.Y) {
			t.Fatalf("%s", homun.WithFailureID("placement:nonfinite_position", fmt.Errorf("Restore returned non-finite position %v (rec.Position=%v area=%+v size=%dx%d)", *got.Position, *rec.Position, area, got.Width, got.Height)))
		}
		if isFinite(area.Origin.X) && isFinite(area.Origin.Y) && isFinite(area.Size.W) && isFinite(area.Size.H) &&
			area.Size.W >= placementReach && area.Size.H >= placementReach {
			sz := layout.Sz(fitLength(rec.Width, area.Size.W, limits.MinWidth, limits.MaxWidth), fitLength(rec.Height, area.Size.H, limits.MinHeight, limits.MaxHeight))
			if sz.W >= placementReach && sz.H >= placementReach && !reachable(*got.Position, sz, area) {
				t.Fatalf("%s", homun.WithFailureID("placement:unreachable_position", fmt.Errorf("pos=%v size=%v area=%+v not reachable", *got.Position, sz, area)))
			}
			// Idempotence when re-restored with the finite output.
			rec2 := Record{
				Position:  got.Position,
				Width:     sz.W,
				Height:    sz.H,
				Maximized: got.Maximized,
				Screen:    &Monitor{ID: got.Screen},
			}
			got2 := Restore(Request{}, limits, rec2, screens, true)
			if got2.Position == nil || *got2.Position != *got.Position || got2.Screen != got.Screen {
				t.Fatalf("%s", homun.WithFailureID("placement:not_idempotent", fmt.Errorf("first=%+v (%v) second=%+v (%v)", got, *got.Position, got2, got2.Position)))
			}
		}
	}
}

func TestRestoreGeometryHomun(t *testing.T) {
	homun.Check(t, checkRestoreGeometry, homun.WithPropID("placement_restore_geometry"), homun.WithChecks(300))
}

func FuzzRestoreGeometryHomun(f *testing.F) {
	homun.Fuzz(f, checkRestoreGeometry, homun.WithPropID("placement_restore_geometry"))
}

func TestRestoreGeometryRegressionHomun(t *testing.T) {
	// Replay token captured before fix: non-finite display area size.H=NaN and huge 1e20 window size.
	homun.Replay(t, "v1:f57f8386:26:b05c0a204600a722:0100000000000002000000000505010000020000000300000001", checkRestoreGeometry, homun.WithPropID("placement_restore_geometry"))

	infPos := layout.Pt(math.Inf(1), 50)
	got := Restore(Request{Width: 640, Height: 480}, Limits{}, Record{
		Position: &infPos,
		Width:    1e20,
		Height:   1e20,
		Screen:   &Monitor{ID: "d0"},
	}, []Display{{ID: "d0", Area: layout.Rct(layout.Pt(0, 0), layout.Sz(0, 0))}}, true)
	if got.Width != math.MaxInt32 || got.Height != math.MaxInt32 {
		t.Fatalf("huge size = %dx%d, want %dx%d", got.Width, got.Height, math.MaxInt32, math.MaxInt32)
	}
	if got.Position != nil {
		t.Fatalf("Inf position accepted as %v, want nil", *got.Position)
	}
	validPos := layout.Pt(100, 100)
	got2 := Restore(Request{Width: 640, Height: 480}, Limits{}, Record{
		Position: &validPos,
		Width:    800,
		Height:   600,
		Screen:   &Monitor{ID: "d0"},
	}, []Display{{ID: "d0", Area: layout.Rct(layout.Pt(-1, math.NaN()), layout.Sz(0, 0))}}, true)
	if got2.Position != nil {
		t.Fatalf("non-finite display area accepted position %v, want nil", *got2.Position)
	}
}

func TestStoreRoundTripAndCorruptHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		path := filepath.Join(t.TempDir(), "nested", "windows.json")
		if _, ok, err := Load(path, "main"); ok || err != nil {
			t.Fatalf("missing file: ok=%v err=%v", ok, err)
		}

		steps := t.Draw("steps", gen.IntRange(1, 8))
		model := map[string]Record{}
		corrupt := false
		for i := range steps {
			op := t.Draw(fmt.Sprintf("op_%d", i), gen.OneOf("save", "load", "corrupt"))
			name := t.Draw(fmt.Sprintf("name_%d", i), gen.OneOf("main", "settings", "inspector"))
			t.CoverOneOf("store_op", 10, op, "save", "load", "corrupt")
			switch op {
			case "save":
				px := float64(t.Draw(fmt.Sprintf("px_%d", i), gen.IntRange(-2000, 2000)))
				py := float64(t.Draw(fmt.Sprintf("py_%d", i), gen.IntRange(-2000, 2000)))
				pt := layout.Pt(px, py)
				rec := Record{
					Position:  &pt,
					Width:     float64(t.Draw(fmt.Sprintf("w_%d", i), gen.IntRange(1, 3000))),
					Height:    float64(t.Draw(fmt.Sprintf("h_%d", i), gen.IntRange(1, 2000))),
					Maximized: t.Draw(fmt.Sprintf("max_%d", i), gen.Bool()),
					Screen:    &Monitor{ID: t.Draw(fmt.Sprintf("scr_%d", i), gen.OneOf("a", "b"))},
				}
				err := Save(path, name, rec)
				if corrupt {
					if err == nil {
						t.Fatalf("Save on corrupt file returned nil readErr")
					}
					clear(model)
					corrupt = false
				} else if err != nil {
					t.Fatalf("Save(%q): %v", name, err)
				}
				model[name] = rec
			case "load":
				got, ok, err := Load(path, name)
				if corrupt {
					if err == nil {
						t.Fatalf("Load on corrupt file returned nil err")
					}
					continue
				}
				if err != nil {
					t.Fatalf("Load(%q): %v", name, err)
				}
				want, wantOK := model[name]
				if ok != wantOK {
					t.Fatalf("Load(%q) ok=%v, want %v", name, ok, wantOK)
				}
				if ok && (got.Width != want.Width || got.Height != want.Height || got.Maximized != want.Maximized || *got.Position != *want.Position || *got.Screen != *want.Screen) {
					t.Fatalf("Load(%q) = %+v, want %+v", name, got, want)
				}
			case "corrupt":
				bad := t.Draw(fmt.Sprintf("bad_%d", i), gen.OneOf("{", `{"main":`, "[]", `{"main": 42}`))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
					t.Fatal(err)
				}
				corrupt = true
			}
		}

		if !corrupt && len(model) > 0 && runtime.GOOS != "windows" && runtime.GOOS != "js" {
			fi, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != 0o600 {
				t.Fatalf("mode = %o, want 0600", fi.Mode().Perm())
			}
		}
	}, homun.WithChecks(60))
}

func checkStoreCrashDurability(t *homun.T) {
	root, d, unmount := mountPlacementDisk(t.TB())
	defer unmount()

	path := filepath.Join(root, "cfg", "windows.json")
	diskPath := "/cfg/windows.json"
	p1 := layout.Pt(float64(t.Draw("p1x", gen.IntRange(-1000, 1000))), float64(t.Draw("p1y", gen.IntRange(-1000, 1000))))
	r1 := Record{Position: &p1, Width: 800, Height: 600, Screen: &Monitor{ID: "m0"}}
	if err := Save(path, "main", r1); err != nil {
		t.Fatalf("Save(main): %v", err)
	}
	if err := d.SyncAll(); err != nil {
		t.Fatalf("SyncAll: %v", err)
	}

	p2 := layout.Pt(float64(t.Draw("p2x", gen.IntRange(-1000, 1000))), float64(t.Draw("p2y", gen.IntRange(-1000, 1000))))
	r2 := Record{Position: &p2, Width: 1024, Height: 768, Screen: &Monitor{ID: "m1"}}
	if err := Save(path, "other", r2); err != nil {
		t.Fatalf("Save(other): %v", err)
	}

	for cp, snap := range d.CrashStates(64) {
		data, err := snap.ReadFile(diskPath)
		if err != nil {
			t.Fatalf("%s", homun.WithFailureID("placement:crash_missing", fmt.Errorf("crash %s: ReadFile: %w", cp, err)))
		}
		tmpDisk := sim.NewDisk(sim.DiskConfig{})
		tmpDir := t.TempDir()
		if err := tmpDisk.WriteFile("/windows.json", data, 0o600); err != nil {
			t.Fatal(err)
		}
		un := sim.MountDisk(tmpDir, tmpDisk)
		got1, ok1, err1 := Load(filepath.Join(tmpDir, "windows.json"), "main")
		got2, ok2, err2 := Load(filepath.Join(tmpDir, "windows.json"), "other")
		un()
		if err1 != nil || err2 != nil || !ok1 || !ok2 {
			t.Fatalf("%s", homun.WithFailureID("placement:crash_lost_record", fmt.Errorf("crash %s: main=(%v,%v) other=(%v,%v)", cp, ok1, err1, ok2, err2)))
		}
		if got1.Width != 800 || got2.Width != 1024 {
			t.Fatalf("%s", homun.WithFailureID("placement:crash_bad_record", fmt.Errorf("crash %s: main=%+v other=%+v", cp, got1, got2)))
		}
	}

	// CorruptByte followed by Save must report the read error and repair the file.
	raw, err := d.ReadFile(diskPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > 2 && d.CorruptByte(diskPath, 0, 0xFF) {
		if err := Save(path, "repaired", Record{Width: 500, Height: 400}); err == nil {
			t.Fatalf("Save after CorruptByte returned nil error")
		}
		got, ok, err := Load(path, "repaired")
		if err != nil || !ok || got.Width != 500 {
			t.Fatalf("Load after repair: got=%+v ok=%v err=%v", got, ok, err)
		}
	}

	// Armed power loss during Save must never leave windows.json corrupted.
	d.SyncAll()
	after := t.Draw("after", gen.IntRange(0, 8))
	plan := sim.CrashPlan{Keep: t.Draw("keep", gen.IntRange(0, 8)), Torn: t.Draw("torn", gen.IntRange(0, 3))}
	d.ArmPowerLoss(after, plan)
	saveErr := Save(path, "third", Record{Width: 900, Height: 700})
	if d.IsDead() {
		d.Reboot()
	}
	_, okRep, loadErr := Load(path, "repaired")
	if loadErr != nil || !okRep {
		t.Fatalf("%s", homun.WithFailureID("placement:armed_corrupt", fmt.Errorf("after=%d plan=%s saveErr=%v loadErr=%v okRep=%v", after, plan, saveErr, loadErr, okRep)))
	}
	if saveErr == nil {
		d.PowerLoss(plan)
		_, okThird, errThird := Load(path, "third")
		if errThird != nil || !okThird {
			t.Fatalf("%s", homun.WithFailureID("placement:armed_lost_saved", fmt.Errorf("saveErr=nil but after power loss ok=%v err=%v", okThird, errThird)))
		}
	}
}

func TestStoreCrashDurabilityHomun(t *testing.T) {
	requirePlacementInjectedOS(t)
	homun.Check(t, checkStoreCrashDurability, homun.WithWorkers(1), homun.WithChecks(60))
}

func TestStoreCrashDurabilityRegressionHomun(t *testing.T) {
	requirePlacementInjectedOS(t)
	// Deterministic regression for pre-fix failure v1:07e1ee41:4:488bf54e169c2ff1:00000000:
	// placement.Save lost "other" on drop-all-dirty via robustio.ReplaceFile lacking fsync/syncDir.
	// (The original 4-draw token stopped before after/keep were drawn in checkStoreCrashDurability.)
	root, d, unmount := mountPlacementDisk(t)
	defer unmount()
	path := filepath.Join(root, "cfg", "windows.json")
	if err := Save(path, "main", Record{Width: 800, Height: 600, Screen: &Monitor{ID: "m0"}}); err != nil {
		t.Fatalf("Save(main): %v", err)
	}
	if err := d.SyncAll(); err != nil {
		t.Fatalf("SyncAll: %v", err)
	}
	if err := Save(path, "other", Record{Width: 1024, Height: 768, Screen: &Monitor{ID: "m1"}}); err != nil {
		t.Fatalf("Save(other): %v", err)
	}
	d.PowerLoss(sim.CrashPlan{})
	_, okMain, errMain := Load(path, "main")
	_, okOther, errOther := Load(path, "other")
	if errMain != nil || !okMain || errOther != nil || !okOther {
		t.Fatalf("after drop-all-dirty: main=(%v,%v) other=(%v,%v), want both present", okMain, errMain, okOther, errOther)
	}
}

func screensBucket(n int) string {
	switch {
	case n == 0:
		return "zero"
	case n == 1:
		return "one"
	default:
		return "multi"
	}
}
