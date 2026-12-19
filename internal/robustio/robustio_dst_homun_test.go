package robustio

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sim"
)

func mountTestDisk(t testing.TB) (string, *sim.Disk, func()) {
	t.Helper()
	dir := t.TempDir()
	d := sim.NewDisk(sim.DiskConfig{})
	unmount := sim.MountDisk(dir, d)
	return dir, d, unmount
}

func isOSInjected(t *testing.T) bool {
	t.Helper()
	dir, d, unmount := mountTestDisk(t)
	defer unmount()
	const name = ".homun-inject-probe"
	if err := ReplaceFile(filepath.Join(dir, name), []byte("ok"), 0o600); err != nil {
		return false
	}
	_, err := d.Stat("/" + name)
	return err == nil
}

func requireInjectedOS(t *testing.T) {
	t.Helper()
	if !isOSInjected(t) {
		t.Skip("requires homun test -inject=os")
	}
}

func validRelPath(t *homun.T) string {
	depth := t.Draw("depth", gen.IntRange(0, 2))
	parts := make([]string, 0, depth+1)
	for i := range depth {
		parts = append(parts, t.Draw(fmt.Sprintf("dir_%d", i), gen.StringAlphaNum(1, 8)))
	}
	base := t.Draw("base", gen.StringAlphaNum(1, 12)) + ".json"
	parts = append(parts, base)
	return filepath.Join(parts...)
}

func checkMode(mode fs.FileMode) bool {
	return runtime.GOOS != "windows" && runtime.GOOS != "js"
}

func TestReplaceFileRoundTripHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		root := t.TempDir()
		rel := validRelPath(t)
		path := filepath.Join(root, rel)
		writes := t.Draw("writes", gen.IntRange(1, 3))
		mode := t.Draw("mode", gen.OneOf(fs.FileMode(0o600), fs.FileMode(0o644)))

		var last []byte
		for i := range writes {
			bucket := t.Draw(fmt.Sprintf("bucket_%d", i), gen.OneOf("empty", "small", "large"))
			var payload []byte
			switch bucket {
			case "empty":
				payload = nil
			case "small":
				payload = t.Draw(fmt.Sprintf("data_%d", i), gen.Bytes(1, 128))
			case "large":
				payload = t.Draw(fmt.Sprintf("data_%d", i), gen.Bytes(129, 1024))
			}
			if err := ReplaceFile(path, payload, mode); err != nil {
				t.Fatalf("ReplaceFile(%q) write %d: %v", rel, i, err)
			}
			last = payload
		}

		t.CoverOneOf("payload_bucket", 5, payloadBucket(len(last)), "empty", "small", "large")
		t.CoverBool("overwrite", 20, 10, writes > 1)

		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", rel, err)
		}
		if !bytes.Equal(got, last) {
			t.Fatalf("content mismatch: got %d bytes, want %d bytes", len(got), len(last))
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
			t.Fatalf("unexpected directory entries: %v", entryNames(entries))
		}
		if checkMode(mode) {
			fi, err := os.Stat(path)
			if err != nil {
				t.Fatalf("Stat(%q): %v", rel, err)
			}
			if fi.Mode().Perm() != mode {
				t.Fatalf("mode = %o, want %o", fi.Mode().Perm(), mode)
			}
		}
	}, homun.WithChecks(25))
}

func checkReplaceFileCrashDurability(t *homun.T) {
	root, d, unmount := mountTestDisk(t.TB())
	defer unmount()

	nested := t.Draw("nested", gen.Bool())
	rel := "state.json"
	if nested {
		rel = filepath.Join("nested", "state.json")
	}
	path := filepath.Join(root, rel)
	diskPath := "/" + filepath.ToSlash(rel)
	overwrite := t.Draw("overwrite", gen.Bool())
	mode := fs.FileMode(0o600)

	var v1 []byte
	if overwrite {
		v1 = t.Draw("v1", gen.Bytes(1, 256))
		if err := ReplaceFile(path, v1, mode); err != nil {
			t.Fatalf("initial ReplaceFile: %v", err)
		}
		if err := d.SyncAll(); err != nil {
			t.Fatalf("SyncAll: %v", err)
		}
	}
	v2 := t.Draw("v2", gen.Bytes(0, 512))
	plan := sim.CrashPlan{
		Keep: t.Draw("keep", gen.IntRange(0, 12)),
		Skip: t.Draw("skip", gen.IntRange(0, 6)),
		Torn: t.Draw("torn", gen.IntRange(0, 4)),
	}

	t.CoverBool("nested", 20, 20, nested)
	t.CoverBool("overwrite", 20, 20, overwrite)
	t.CoverOneOf("plan_kind", 1, crashKind(plan), "drop_all", "prefix", "skip", "torn")

	if err := ReplaceFile(path, v2, mode); err != nil {
		t.Fatalf("ReplaceFile(v2): %v", err)
	}

	// Every reachable crash state after ReplaceFile returns nil must retain v2 intact.
	for cp, snap := range d.CrashStates(64) {
		got, err := snap.ReadFile(diskPath)
		if err != nil {
			t.Fatalf("%s", homun.WithFailureID("robustio:crash_missing", fmt.Errorf("crash state %s: ReadFile(%s): %w", cp, diskPath, err)))
		}
		if !bytes.Equal(got, v2) {
			t.Fatalf("%s", homun.WithFailureID("robustio:crash_data_mismatch", fmt.Errorf("crash state %s: got %d bytes (%q), want %d bytes (%q)", cp, len(got), truncate(got), len(v2), truncate(v2))))
		}
	}

	d.PowerLoss(plan)
	got, err := d.ReadFile(diskPath)
	if err != nil {
		t.Fatalf("%s", homun.WithFailureID("robustio:powerloss_missing", fmt.Errorf("power loss %s: ReadFile(%s): %w", plan, diskPath, err)))
	}
	if !bytes.Equal(got, v2) {
		t.Fatalf("%s", homun.WithFailureID("robustio:powerloss_data_mismatch", fmt.Errorf("power loss %s: got %d bytes (%q), want %d bytes (%q)", plan, len(got), truncate(got), len(v2), truncate(v2))))
	}
	if checkMode(mode) {
		fi, err := d.Stat(diskPath)
		if err != nil {
			t.Fatalf("Stat(%s): %v", diskPath, err)
		}
		if fi.Mode().Perm() != mode {
			t.Fatalf("%s", homun.WithFailureID("robustio:crash_mode_mismatch", fmt.Errorf("mode = %o, want %o", fi.Mode().Perm(), mode)))
		}
	}
}

func TestReplaceFileCrashDurabilityHomun(t *testing.T) {
	requireInjectedOS(t)
	homun.Check(t, checkReplaceFileCrashDurability, homun.WithWorkers(1), homun.WithChecks(100))
}

func TestReplaceFileCrashDurabilityRegressionHomun(t *testing.T) {
	requireInjectedOS(t)
	// Replay token captured before fix: ReplaceFile lacked f.Sync() and syncDir().
	homun.Replay(t, "v1:71f46756:6:43747f8084aa6cee:000000000000", checkReplaceFileCrashDurability, homun.WithPropID("TestReplaceFileCrashDurabilityHomun"))
}

func checkReplaceFileArmedPowerLossAtomicity(t *homun.T) {
	root, d, unmount := mountTestDisk(t.TB())
	defer unmount()

	path := filepath.Join(root, "sub", "state.json")
	diskPath := "/sub/state.json"
	overwrite := t.Draw("overwrite", gen.Bool())
	var v1 []byte
	if overwrite {
		v1 = t.Draw("v1", gen.Bytes(1, 256))
		if err := ReplaceFile(path, v1, 0o600); err != nil {
			t.Fatalf("initial ReplaceFile: %v", err)
		}
		if err := d.SyncAll(); err != nil {
			t.Fatalf("SyncAll: %v", err)
		}
	}
	v2 := t.Draw("v2", gen.Bytes(1, 512))
	after := t.Draw("after", gen.IntRange(0, 10))
	plan := sim.CrashPlan{
		Keep: t.Draw("keep", gen.IntRange(0, 10)),
		Skip: t.Draw("skip", gen.IntRange(0, 4)),
		Torn: t.Draw("torn", gen.IntRange(0, 4)),
	}
	t.CoverBool("overwrite", 20, 20, overwrite)

	d.ArmPowerLoss(after, plan)
	err := ReplaceFile(path, v2, 0o600)
	if d.IsDead() {
		d.Reboot()
	}

	got, readErr := d.ReadFile(diskPath)
	if err == nil {
		// Completed ReplaceFile must have durable v2 even under later power loss.
		d.PowerLoss(plan)
		got, readErr = d.ReadFile(diskPath)
		if readErr != nil || !bytes.Equal(got, v2) {
			t.Fatalf("%s", homun.WithFailureID("robustio:armed_returned_nil_lost", fmt.Errorf("err=nil but after power loss got=%q readErr=%v want=%q", truncate(got), readErr, truncate(v2))))
		}
		return
	}
	if errors.Is(readErr, fs.ErrNotExist) {
		if overwrite {
			t.Fatalf("%s", homun.WithFailureID("robustio:armed_overwrite_deleted", fmt.Errorf("overwrite failed with %v and deleted target", err)))
		}
		return
	}
	if readErr != nil {
		t.Fatalf("ReadFile(%s): %v (replace err=%v)", diskPath, readErr, err)
	}
	if !bytes.Equal(got, v2) && (!overwrite || !bytes.Equal(got, v1)) {
		t.Fatalf("%s", homun.WithFailureID("robustio:armed_torn_target", fmt.Errorf("after=%d plan=%s replaceErr=%v got %d bytes (%q), want v1 (%d bytes) or v2 (%d bytes)", after, plan, err, len(got), truncate(got), len(v1), len(v2))))
	}
}

func TestReplaceFileArmedPowerLossAtomicityHomun(t *testing.T) {
	requireInjectedOS(t)
	homun.Check(t, checkReplaceFileArmedPowerLossAtomicity, homun.WithWorkers(1), homun.WithChecks(120))
}

func TestReplaceFileArmedPowerLossRegressionHomun(t *testing.T) {
	requireInjectedOS(t)
	// Replay token captured before fix: armed power loss after completed ReplaceFile reverted to old data.
	homun.Replay(t, "v1:6da040f0:11:5c24e0c9e80d83c8:0100000000010004000000", checkReplaceFileArmedPowerLossAtomicity, homun.WithPropID("TestReplaceFileArmedPowerLossAtomicityHomun"))
}

func TestReplaceFileIOFaultsHomun(t *testing.T) {
	requireInjectedOS(t)

	homun.Check(t, func(t *homun.T) {
		root, d, unmount := mountTestDisk(t.TB())
		defer unmount()

		path := filepath.Join(root, "state.json")
		diskPath := "/state.json"
		v1 := t.Draw("v1", gen.Bytes(1, 256))
		if err := ReplaceFile(path, v1, 0o600); err != nil {
			t.Fatalf("seed ReplaceFile: %v", err)
		}
		if err := d.SyncAll(); err != nil {
			t.Fatalf("SyncAll: %v", err)
		}
		v2 := t.Draw("v2", gen.Bytes(32, 512))
		fault := t.Draw("fault", gen.OneOf("write", "sync", "nospace", "readonly"))
		t.CoverOneOf("fault", 10, fault, "write", "sync", "nospace", "readonly")

		switch fault {
		case "write":
			torn := t.Draw("torn_bytes", gen.IntRange(0, 16))
			d.FailNextWrite(0, torn, errors.New("injected write error"))
		case "sync":
			d.FailNextSync(0, errors.New("injected sync error"))
		case "nospace":
			d.SetCapacity(int64(len(v1) + 4))
		case "readonly":
			d.SetReadOnly(true)
		}

		err := ReplaceFile(path, v2, 0o600)
		d.ClearFaults()
		d.SetReadOnly(false)
		d.SetCapacity(0)

		if err == nil {
			t.Fatalf("%s", homun.WithFailureID("robustio:fault_swallowed", fmt.Errorf("fault=%s unexpectedly succeeded", fault)))
		}

		got, readErr := d.ReadFile(diskPath)
		if readErr != nil {
			t.Fatalf("target unreadable after fault=%s err=%v: %v", fault, err, readErr)
		}
		if err != nil && !bytes.Equal(got, v1) {
			t.Fatalf("%s", homun.WithFailureID("robustio:fault_corrupted_target", fmt.Errorf("fault=%s err=%v corrupted target: got %q want %q", fault, err, truncate(got), truncate(v1))))
		}

		entries, dirErr := d.ReadDir("/")
		if dirErr != nil {
			t.Fatalf("ReadDir: %v", dirErr)
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".state.json-") {
				t.Fatalf("%s", homun.WithFailureID("robustio:fault_left_temp", fmt.Errorf("fault=%s err=%v left temp file %q", fault, err, e.Name())))
			}
		}
	}, homun.WithWorkers(1), homun.WithChecks(80))
}

func payloadBucket(n int) string {
	switch {
	case n == 0:
		return "empty"
	case n <= 128:
		return "small"
	default:
		return "large"
	}
}

func crashKind(p sim.CrashPlan) string {
	switch {
	case p.Keep == 0:
		return "drop_all"
	case p.Torn > 0:
		return "torn"
	case p.Skip > 0:
		return "skip"
	default:
		return "prefix"
	}
}

func entryNames(entries []fs.DirEntry) []string {
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names
}

func truncate(b []byte) []byte {
	if len(b) > 24 {
		return b[:24]
	}
	return b
}
