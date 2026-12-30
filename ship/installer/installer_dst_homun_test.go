package installer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sim"
	"github.com/ironpark/homun/stateful"
)

const (
	propPathModifyID        = "installer:modify_path_list"
	propPayloadValidationID = "installer:payload_validation"
)

// --- 1. Path normalization & modifyPathList (PBT + Fuzz) ---

func propPathModify(t *homun.T) {
	segGen := gen.OneOf(
		"Windows",
		"Tools",
		"MyApp",
		"Bin",
		"Program Files",
		"sub",
		"app-v2",
	)
	buildDir := func(label string, drive string, useSlash bool, addTrailing bool, addDotDot bool, quote bool, flipCase bool) string {
		n := t.Draw(label+"_depth", gen.IntRange(1, 3))
		parts := make([]string, 0, n+2)
		for i := range n {
			parts = append(parts, t.Draw(fmt.Sprintf("%s_seg_%d", label, i), segGen))
		}
		if addDotDot {
			parts = append(parts, "tmp", "..")
		}
		sep := `\`
		if useSlash {
			sep = "/"
		}
		p := drive + `:` + sep + strings.Join(parts, sep)
		if addTrailing {
			p += sep
		}
		if flipCase {
			p = strings.ToLower(p)
		}
		if quote {
			p = `"` + p + `"`
		}
		return p
	}

	mode := t.Draw("mode", gen.OneOf("roundtrip_add_remove", "duplicate_variant", "empty_or_whitespace", "drive_root"))
	t.CoverOneOf("path_mode", 5, mode, "roundtrip_add_remove", "duplicate_variant", "empty_or_whitespace", "drive_root")
	switch mode {
	case "roundtrip_add_remove":
		drive := t.Draw("drive", gen.OneOf("C", "D"))
		existing := []string{`C:\Windows\System32`, `C:\Program Files\Git\cmd`}
		cur := strings.Join(existing, ";")

		base := buildDir("dir", drive, false, false, false, false, false)
		variant := base
		useSlash := t.Draw("var_slash", gen.Bool())
		addTrail := t.Draw("var_trail", gen.Bool())
		addDotDot := t.Draw("var_dotdot", gen.Bool())
		quote := t.Draw("var_quote", gen.Bool())
		flipCase := t.Draw("var_case", gen.Bool())
		if useSlash {
			variant = strings.ReplaceAll(variant, `\`, "/")
		}
		if addDotDot {
			sep := `\`
			if useSlash {
				sep = "/"
			}
			variant += sep + "extra" + sep + ".."
		}
		if addTrail {
			if useSlash {
				variant += "/"
			} else {
				variant += `\`
			}
		}
		if flipCase {
			variant = strings.ToLower(variant)
		}
		if quote {
			variant = `"` + variant + `"`
		}

		t.CoverBool("variant_dotdot", 4, 4, addDotDot)
		t.CoverBool("variant_slash", 4, 4, useSlash)

		afterAdd, changed := modifyPathList(cur, base, true)
		if !changed {
			t.Fatal(homun.WithFailureID("installer:path_add_missing", fmt.Errorf("expected add %q to %q to change", base, cur)))
		}
		if _, changedAgain := modifyPathList(afterAdd, variant, true); changedAgain {
			t.Fatal(homun.WithFailureID("installer:path_dup_variant", fmt.Errorf("duplicate variant %q was re-added to %q (normBase=%q normVar=%q)", variant, afterAdd, normalizePathEntry(base), normalizePathEntry(variant))))
		}
		afterRem, remChanged := modifyPathList(afterAdd, variant, false)
		if !remChanged {
			t.Fatal(homun.WithFailureID("installer:path_remove_variant", fmt.Errorf("removing variant %q from %q reported changed=false (normBase=%q normVar=%q)", variant, afterAdd, normalizePathEntry(base), normalizePathEntry(variant))))
		}
		if afterRem != cur {
			t.Fatal(homun.WithFailureID("installer:path_preserve_existing", fmt.Errorf("after add+remove got %q, want %q", afterRem, cur)))
		}
		if _, remAgain := modifyPathList(afterRem, base, false); remAgain {
			t.Fatal(homun.WithFailureID("installer:path_remove_idempotent", fmt.Errorf("removing already-removed %q from %q reported changed=true", base, afterRem)))
		}

	case "duplicate_variant":
		drive := t.Draw("dup_drive", gen.OneOf("C", "D"))
		a := buildDir("a", drive, t.Draw("a_slash", gen.Bool()), t.Draw("a_trail", gen.Bool()), t.Draw("a_dd", gen.Bool()), t.Draw("a_q", gen.Bool()), t.Draw("a_c", gen.Bool()))
		b := strings.ReplaceAll(strings.Trim(a, `"`), `/`, `\`)
		b = strings.Replace(b, `\`, `\\`, 1)
		if !strings.EqualFold(normalizePathEntry(a), normalizePathEntry(b)) {
			t.Fatal(homun.WithFailureID("installer:path_double_sep", fmt.Errorf("double separator not normalized: %q (%q) vs %q (%q)", a, normalizePathEntry(a), b, normalizePathEntry(b))))
		}

	case "empty_or_whitespace":
		blank := t.Draw("blank", gen.OneOf(
			"",
			"   ",
			`""`,
			`"   "`,
			"\"\t \"",
		))
		cur := `C:\Windows`
		got, changed := modifyPathList(cur, blank, true)
		if changed || got != cur {
			t.Fatal(homun.WithFailureID("installer:path_blank_added", fmt.Errorf("blank dir %q modified PATH: got=%q changed=%v", blank, got, changed)))
		}

	case "drive_root":
		variant := t.Draw("root_variant", gen.OneOf(
			`C:\`,
			`c:/`,
			`C:\\\`,
			`C:///`,
			`"C:\"`,
		))
		if !strings.EqualFold(normalizePathEntry(variant), `C:\`) {
			t.Fatal(homun.WithFailureID("installer:path_drive_root", fmt.Errorf("normalizePathEntry(%q) = %q, want C:\\", variant, normalizePathEntry(variant))))
		}
		got, changed := modifyPathList(`C:\`, variant, true)
		if changed || got != `C:\` {
			t.Fatal(homun.WithFailureID("installer:path_drive_root_dup", fmt.Errorf("drive root variant %q duplicated C:\\: got=%q changed=%v", variant, got, changed)))
		}
	}
}

func TestPathModifyHomun(t *testing.T) {
	homun.Check(t, propPathModify, homun.WithPropID(propPathModifyID))
}

func FuzzPathModifyHomun(f *testing.F) {
	homun.Fuzz(f, propPathModify, homun.WithPropID(propPathModifyID))
}

// --- 2. Payload & relative path validation (PBT + Fuzz) ---

func isStrictPortableRelPath(rel string) bool {
	if rel == "" || rel == "." || rel == ".." {
		return false
	}
	if strings.ContainsRune(rel, 0) || strings.Contains(rel, `\`) {
		return false
	}
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") || strings.HasSuffix(rel, "/..") {
		return false
	}
	// Windows drive letter prefix (e.g., C:/evil or C:evil).
	if len(rel) >= 2 && ((rel[0] >= 'a' && rel[0] <= 'z') || (rel[0] >= 'A' && rel[0] <= 'Z')) && rel[1] == ':' {
		return false
	}
	return true
}

func buildRawZip(t testing.TB, metaJSON []byte, entries map[string][]byte, dupEntry [2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if metaJSON != nil {
		w, err := zw.Create(metaEntryName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(metaJSON); err != nil {
			t.Fatal(err)
		}
	}
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		w, err := zw.Create(k)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(k, "/") {
			continue
		}
		if _, err := w.Write(entries[k]); err != nil {
			t.Fatal(err)
		}
	}
	if dupEntry[0] != "" {
		w, err := zw.Create(dupEntry[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(dupEntry[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func propPayloadValidation(t *homun.T) {
	mode := t.Draw("mode", gen.OneOf("roundtrip_valid", "reject_unsafe_path", "reject_bad_executable", "dedup_normalized"))
	t.CoverOneOf("payload_mode", 5, mode, "roundtrip_valid", "reject_unsafe_path", "reject_bad_executable", "dedup_normalized")
	baseMeta := Metadata{
		Name:       "ProbeApp",
		ID:         "com.example.probe",
		Version:    "1.0.0",
		Executable: "ProbeApp.exe",
		Scope:      ScopeUser,
	}

	switch mode {
	case "roundtrip_valid":
		n := t.Draw("n_files", gen.IntRange(1, 5))
		files := make(map[string][]byte, n)
		segGen := gen.OneOf("bin", "assets", "app.exe", "data.json", "icon.dat", "sub")
		for i := range n {
			depth := t.Draw(fmt.Sprintf("d_%d", i), gen.IntRange(1, 3))
			segs := make([]string, depth)
			for j := range depth {
				segs[j] = t.Draw(fmt.Sprintf("s_%d_%d", i, j), segGen)
			}
			rel := strings.Join(segs, "/")
			if _, exists := files[rel]; !exists {
				files[rel] = t.Draw(fmt.Sprintf("body_%d", i), gen.Bytes(0, 24))
			}
		}
		t.Assume(len(files) > 0)
		// Avoid file/dir prefix collisions for round-trip check.
		packed, err := PackPayload(baseMeta, nil, files)
		if err != nil {
			t.Fatal(homun.WithFailureID("installer:pack_valid_failed", fmt.Errorf("PackPayload(%v): %w", slices.Sorted(maps.Keys(files)), err)))
		}
		parsed, err := ParsePayload(packed)
		if err != nil {
			t.Fatal(homun.WithFailureID("installer:parse_valid_failed", err))
		}
		if len(parsed.Files) != len(files) {
			t.Fatal(homun.WithFailureID("installer:payload_count_mismatch", fmt.Errorf("got %d files, want %d", len(parsed.Files), len(files))))
		}
		var sum int64
		for i, pf := range parsed.Files {
			if i > 0 && parsed.Files[i-1].RelPath >= pf.RelPath {
				t.Fatal(homun.WithFailureID("installer:payload_unsorted_or_dup", fmt.Errorf("files[%d]=%q files[%d]=%q", i-1, parsed.Files[i-1].RelPath, i, pf.RelPath)))
			}
			if !bytes.Equal(pf.Data, files[pf.RelPath]) {
				t.Fatal(homun.WithFailureID("installer:payload_bytes_mismatch", fmt.Errorf("content mismatch for %q", pf.RelPath)))
			}
			sum += int64(len(pf.Data))
		}
		if parsed.TotalBytes != sum {
			t.Fatal(homun.WithFailureID("installer:payload_total_bytes", fmt.Errorf("TotalBytes=%d want %d", parsed.TotalBytes, sum)))
		}

	case "reject_unsafe_path":
		bad := t.Draw("bad_path", gen.OneOf(
			"../evil.exe",
			"a/../../evil.exe",
			"/etc/passwd",
			`\Windows\System32\evil.exe`,
			"C:/Windows/evil.exe",
			"C:evil.exe",
			"a\x00b.exe",
			"..",
			".",
			"",
		))
		if _, err := PackPayload(baseMeta, nil, map[string][]byte{bad: []byte("x")}); err == nil {
			t.Fatal(homun.WithFailureID("installer:pack_accepted_unsafe", fmt.Errorf("PackPayload accepted unsafe path %q", bad)))
		}
		metaBytes, _ := json.Marshal(baseMeta)
		raw := buildRawZip(t.TB(), metaBytes, map[string][]byte{
			filesPrefix + bad: []byte("x"),
		}, [2]string{})
		if parsed, err := ParsePayload(raw); err == nil {
			for _, pf := range parsed.Files {
				if !isStrictPortableRelPath(pf.RelPath) {
					t.Fatal(homun.WithFailureID("installer:parse_accepted_unsafe", fmt.Errorf("ParsePayload accepted unsafe zip entry %q -> %q", bad, pf.RelPath)))
				}
			}
		}

	case "reject_bad_executable":
		badExe := t.Draw("bad_exe", gen.OneOf(
			"../evil.exe",
			"/usr/bin/evil",
			"C:/Windows/cmd.exe",
			`..\evil.exe`,
			"a\x00.exe",
		))
		meta := baseMeta
		meta.Executable = badExe
		if _, err := PackPayload(meta, nil, map[string][]byte{"app.exe": []byte("x")}); err == nil {
			t.Fatal(homun.WithFailureID("installer:pack_accepted_bad_exe", fmt.Errorf("PackPayload accepted escaping Executable %q", badExe)))
		}
		metaBytes, _ := json.Marshal(meta)
		raw := buildRawZip(t.TB(), metaBytes, map[string][]byte{
			filesPrefix + "app.exe": []byte("x"),
		}, [2]string{})
		if _, err := ParsePayload(raw); err == nil {
			t.Fatal(homun.WithFailureID("installer:parse_accepted_bad_exe", fmt.Errorf("ParsePayload accepted escaping Executable %q", badExe)))
		}

	case "dedup_normalized":
		dupKey := t.Draw("dup_variant", gen.OneOf(
			"a/./b.txt",
			`a\b.txt`,
			"a//b.txt",
		))
		packed, err := PackPayload(baseMeta, nil, map[string][]byte{
			"a/b.txt": []byte("first"),
			dupKey:    []byte("second"),
		})
		if err == nil {
			parsed, perr := ParsePayload(packed)
			if perr != nil {
				t.Fatal(homun.WithFailureID("installer:parse_dup_pack", perr))
			}
			if len(parsed.Files) != 1 {
				t.Fatal(homun.WithFailureID("installer:pack_duplicate_entries", fmt.Errorf("PackPayload with %q and \"a/b.txt\" produced %d duplicate entries: %+v", dupKey, len(parsed.Files), parsed.Files)))
			}
		}
		// Also test raw zip containing duplicate normalized entries.
		metaBytes, _ := json.Marshal(baseMeta)
		raw := buildRawZip(t.TB(), metaBytes, map[string][]byte{
			filesPrefix + "a/b.txt": []byte("first"),
		}, [2]string{filesPrefix + dupKey, "second"})
		if parsed, perr := ParsePayload(raw); perr == nil && len(parsed.Files) != 1 {
			t.Fatal(homun.WithFailureID("installer:parse_duplicate_entries", fmt.Errorf("ParsePayload with duplicate %q produced %d entries", dupKey, len(parsed.Files))))
		}
	}
}

func TestPayloadValidationHomun(t *testing.T) {
	homun.Check(t, propPayloadValidation, homun.WithPropID(propPayloadValidationID))
}

func FuzzPayloadValidationHomun(f *testing.F) {
	homun.Fuzz(f, propPayloadValidation, homun.WithPropID(propPayloadValidationID))
}

// --- 3. Fault-injecting Backend wrapper over PreviewBackend ---

type faultBackend struct {
	*PreviewBackend
	mu              sync.Mutex
	defaultDir      string
	startMenuDir    string
	desktopDir      string
	selfExe         string
	failCreateLnk   int // 0=ok, 1=fail 1st, 2=fail 2nd
	createLnkCalls  int
	failWriteUninst bool
	failSetEnv      bool
	failAddToPath   bool
	failSetReg      bool
	writeUninstErr  error
}

func newFaultBackend(root string, selfExe string) *faultBackend {
	pb := &PreviewBackend{
		root:      root,
		ownedRoot: false,
		shortcuts: map[string]string{},
		env:       map[string]map[string]string{},
		pathDirs:  map[string][]string{},
		registry:  map[RegistryRoot]map[string]map[string]RegistryValue{},
	}
	return &faultBackend{
		PreviewBackend: pb,
		defaultDir:     filepath.Join(root, "Programs", "HomunApp"),
		startMenuDir:   filepath.Join(root, "StartMenu"),
		desktopDir:     filepath.Join(root, "Desktop"),
		selfExe:        selfExe,
	}
}

func (f *faultBackend) DefaultInstallDir(Metadata) string { return f.defaultDir }
func (f *faultBackend) StartMenuDir(string) string        { return f.startMenuDir }
func (f *faultBackend) DesktopDir(string) string          { return f.desktopDir }
func (f *faultBackend) SelfExe() (string, error)          { return f.selfExe, nil }

func (f *faultBackend) CreateShortcut(lnkPath, targetPath, workDir, desc, iconPath string) error {
	f.mu.Lock()
	f.createLnkCalls++
	call := f.createLnkCalls
	failAt := f.failCreateLnk
	f.mu.Unlock()
	if failAt > 0 && call == failAt {
		return errors.New("injected shortcut failure")
	}
	return f.PreviewBackend.CreateShortcut(lnkPath, targetPath, workDir, desc, iconPath)
}

func (f *faultBackend) WriteUninstallEntry(entry UninstallEntry) error {
	f.mu.Lock()
	fail := f.failWriteUninst
	err := f.writeUninstErr
	f.mu.Unlock()
	if fail {
		if err != nil {
			return err
		}
		return errors.New("injected uninstall-entry failure")
	}
	return f.PreviewBackend.WriteUninstallEntry(entry)
}

func (f *faultBackend) SetEnv(scope, name, value string) error {
	f.mu.Lock()
	fail := f.failSetEnv
	f.mu.Unlock()
	if fail {
		return errors.New("injected env failure")
	}
	return f.PreviewBackend.SetEnv(scope, name, value)
}

func (f *faultBackend) AddToPath(scope, dir string) error {
	f.mu.Lock()
	fail := f.failAddToPath
	f.mu.Unlock()
	if fail {
		return errors.New("injected path failure")
	}
	return f.PreviewBackend.AddToPath(scope, dir)
}

func (f *faultBackend) SetRegistryValue(root RegistryRoot, keyPath, name string, val RegistryValue) error {
	f.mu.Lock()
	fail := f.failSetReg
	f.mu.Unlock()
	if fail {
		return errors.New("injected registry failure")
	}
	return f.PreviewBackend.SetRegistryValue(root, keyPath, name, val)
}

func (f *faultBackend) snapshotShortcuts() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return maps.Clone(f.shortcuts)
}

func (f *faultBackend) hasUninstallEntry() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.regEntry != nil
}

func (f *faultBackend) clearFaults() {
	f.mu.Lock()
	f.failCreateLnk = 0
	f.createLnkCalls = 0
	f.failWriteUninst = false
	f.failSetEnv = false
	f.failAddToPath = false
	f.failSetReg = false
	f.writeUninstErr = nil
	f.mu.Unlock()
}

// --- 4. Stateful Lifecycle, Hooks, Rollback & Manifest Corruption (runs under go test -race) ---

type lifecycleSUT struct {
	root       string
	installDir string
	keepFile   string
	outside    string
	fb         *faultBackend
	meta       Metadata
}

type lifecycleModel struct {
	installed            bool
	version              string
	files                map[string]string // relPath -> contents
	hasManifest          bool
	manifestCorrupt      bool
	uninstalledCorrupt   bool
	lostManifestTracking bool
	hasAppPath           bool
	hasAppReg            bool
}

func makePayload(t testing.TB, version string, extra map[string][]byte) *Payload {
	t.Helper()
	files := map[string][]byte{
		"HomunApp.exe":   []byte("exe-v" + version),
		"sub/config.dat": []byte("cfg-v" + version),
	}
	maps.Copy(files, extra)
	meta := Metadata{
		Name:              "HomunApp",
		ID:                "com.example.homunapp",
		Version:           version,
		Executable:        "HomunApp.exe",
		Scope:             ScopeUser,
		StartMenuShortcut: true,
		DesktopShortcut:   true,
	}
	raw, err := PackPayload(meta, nil, files)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParsePayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func snapshotDirFiles(root string) map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		out[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	return out
}

func hasTempArtifacts(files map[string]string) string {
	for rel := range files {
		base := path.Base(rel)
		if strings.HasPrefix(base, ".ggui-install-") || strings.HasPrefix(base, ".ggui-copy-") {
			return rel
		}
	}
	return ""
}

func TestInstallerLifecycleStatefulHomun(t *testing.T) {
	type installArgs struct {
		Version     string
		UseHook     bool
		UseAltCase  bool
		Fault       int // 0=none, 1=BeforeInstall, 2=AfterInstall, 3=WriteUninstallEntry, 4=Shortcut, 5=SetEnv, 6=AddToPath, 7=SetRegistry, 8=CanceledCtx
		StartMenu   bool
		Desktop     bool
		RegTypeIdx  int
		TrackEscape bool
	}

	type installRes struct {
		installErr error
		hookErr    error
	}

	installRule := stateful.StaticRule("Install", 6,
		homun.Custom(func(src *homun.Source) installArgs {
			return installArgs{
				Version:     src.Draw(gen.OneOf("1.0.0", "2.0.0", "3.0.0")),
				UseHook:     src.Draw(gen.Bool()),
				UseAltCase:  src.Draw(gen.Bool()),
				Fault:       src.Draw(gen.IntRange(0, 8)),
				StartMenu:   src.Draw(gen.Bool()),
				Desktop:     src.Draw(gen.Bool()),
				RegTypeIdx:  src.Draw(gen.IntRange(0, 5)),
				TrackEscape: src.Draw(gen.BoolP(0.2)),
			}
		}),
		func(s *lifecycleSUT, a installArgs) installRes {
			s.fb.clearFaults()
			var hookErr error
			p := makePayload(t, a.Version, nil)
			if a.Fault == 4 {
				s.fb.failCreateLnk = 1
			}
			if a.Fault == 3 {
				s.fb.failWriteUninst = true
			}
			if a.Fault == 5 {
				s.fb.failSetEnv = true
			}
			if a.Fault == 6 {
				s.fb.failAddToPath = true
			}
			if a.Fault == 7 {
				s.fb.failSetReg = true
			}

			app := &App{
				Payload: nil,
				Windows: WindowsConfig{
					Scope: ScopeUser,
				},
			}
			if a.UseHook || a.Fault == 1 || a.Fault == 2 || a.Fault == 5 || a.Fault == 6 || a.Fault == 7 {
				app.BeforeInstall = func(ctx *Context) error {
					if a.Fault == 1 {
						return errors.New("before-install fault")
					}
					return nil
				}
				app.AfterInstall = func(ctx *Context) error {
					if a.TrackEscape {
						if err := ctx.WriteFile("../escape.txt", []byte("bad"), 0o644); err == nil {
							hookErr = errors.New("WriteFile allowed escaping path")
							return hookErr
						}
						if err := ctx.TrackFile("a/../../escape.txt"); err == nil {
							hookErr = errors.New("TrackFile allowed escaping path")
							return hookErr
						}
					}
					if err := ctx.WriteFile("extra/hook.txt", []byte("hook-v"+a.Version), 0o644); err != nil {
						return err
					}
					envName := "HOMUN_APP_ENV"
					pathDir := filepath.Join(ctx.Dir(), "bin")
					if a.UseAltCase {
						envName = "homun_app_env"
						pathDir = strings.ToLower(pathDir) + string(os.PathSeparator)
					}
					if err := ctx.SetEnv(envName, "val-"+a.Version); err != nil {
						return err
					}
					if err := ctx.AddToPath(pathDir); err != nil {
						return err
					}
					var rv RegistryValue
					switch a.RegTypeIdx {
					case 0:
						rv = StringValue("v" + a.Version)
					case 1:
						rv = ExpandStringValue("%INSTALL_DIR%")
					case 2:
						rv = DWORDValue(uint32(len(a.Version)))
					case 3:
						rv = QWORDValue(uint64(len(a.Version) * 10))
					case 4:
						rv = BinaryValue([]byte{1, 2, byte(len(a.Version))})
					default:
						rv = MultiStringValue([]string{"%APP_NAME%", "%VERSION%"})
					}
					if err := ctx.SetRegistryValue(RegistryHKCU, `Software\HomunApp\Cfg`, "Val", rv); err != nil {
						return err
					}
					if err := ctx.SetRegistryString(RegistryHKCU, `Software\SharedKey`, "App", "v"+a.Version); err != nil {
						return err
					}
					if a.Fault == 2 {
						return errors.New("after-install fault")
					}
					return nil
				}
			}
			// Inject declarative Windows config on non-hook runs to cover both paths.
			if !a.UseHook && a.Fault == 0 {
				app.Windows.AddToPath = true
				app.Windows.Env = map[string]string{"HOMUN_APP_ENV": "%VERSION%"}
				app.Windows.Registry = []RegistryEntry{
					{Key: `Software\HomunApp\Cfg`, Name: "Val", Value: StringValue("%INSTALL_DIR%")},
				}
			}

			ic := newContext(app, p, CLIOptions{}, s.installDir, false, s.fb)
			ctx := context.Background()
			if a.Fault == 8 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			err := install(ctx, p, InstallOptions{
				InstallDir:        s.installDir,
				StartMenuShortcut: a.StartMenu,
				DesktopShortcut:   a.Desktop,
			}, s.fb, ic, nil)
			return installRes{installErr: err, hookErr: hookErr}
		},
		func(m *lifecycleModel, a installArgs, res installRes) error {
			if res.hookErr != nil {
				return homun.WithFailureID("installer:hook_escape", res.hookErr)
			}
			expectErr := a.Fault == 1 || a.Fault == 2 || a.Fault == 3 ||
				(a.Fault == 4 && (a.StartMenu || a.Desktop)) ||
				a.Fault == 5 || a.Fault == 6 || a.Fault == 7 || a.Fault == 8
			if expectErr {
				if res.installErr == nil {
					return homun.WithFailureID("installer:fault_ignored", fmt.Errorf("fault=%d unexpectedly succeeded", a.Fault))
				}
				return nil
			}
			if res.installErr != nil {
				return homun.WithFailureID("installer:install_failed", res.installErr)
			}
			hadPrevManifest := m.hasManifest && !m.manifestCorrupt
			m.installed = true
			m.version = a.Version
			m.hasManifest = true
			m.manifestCorrupt = false
			m.uninstalledCorrupt = false
			m.files["HomunApp.exe"] = "exe-v" + a.Version
			m.files["sub/config.dat"] = "cfg-v" + a.Version
			m.files[uninstallerExe] = "setup-bin"
			if a.UseHook {
				m.files["extra/hook.txt"] = "hook-v" + a.Version
				m.hasAppPath = true
				m.hasAppReg = true
			} else {
				m.hasAppPath = true
				m.hasAppReg = true
			}
			_ = hadPrevManifest
			return nil
		},
	)

	corruptManifestRule := stateful.StaticRule("CorruptManifest", 2,
		gen.OneOf(
			"truncated",
			"partial_json",
			"wrong_id",
			"escape_files",
		),
		func(s *lifecycleSUT, kind string) error {
			mfPath := filepath.Join(s.installDir, manifestName)
			var data string
			switch kind {
			case "truncated":
				data = `{"id":"com.example.homunapp","files":["sub/config.dat"`
			case "partial_json":
				// Valid prefix populates mf.Files before hitting invalid JSON!
				data = `{"id":"com.example.homunapp","files":["extra/hook.txt"],"env":[INVALID`
			case "wrong_id":
				data = `{"id":"com.other.app","name":"Other","files":["user-notes.txt"],"env":[{"scope":"user","name":"PRE_EXISTING_ENV"}]}`
			case "escape_files":
				data = `{"id":"com.example.homunapp","files":["../outside.txt","a/../../outside.txt","a/..","HomunApp.exe"]}`
			}
			if err := os.MkdirAll(s.installDir, 0o755); err != nil {
				return err
			}
			return os.WriteFile(mfPath, []byte(data), 0o644)
		},
		func(m *lifecycleModel, kind string, err error) error {
			if err != nil {
				return err
			}
			if m.installed || m.hasAppReg {
				m.lostManifestTracking = true
			}
			m.hasManifest = true
			m.manifestCorrupt = true
			return nil
		},
	)

	uninstallRule := stateful.NoArgRuleErr("Uninstall", 3,
		func(s *lifecycleSUT) (struct{}, error) {
			s.fb.clearFaults()
			err := Uninstall(context.Background(), s.meta, s.installDir, s.fb, nil)
			return struct{}{}, err
		},
		func(m *lifecycleModel, _ struct{}, err error) error {
			if err != nil {
				return homun.WithFailureID("installer:uninstall_failed", err)
			}
			if m.manifestCorrupt && (m.installed || m.hasAppReg) {
				m.lostManifestTracking = true
			}
			m.installed = false
			m.uninstalledCorrupt = m.manifestCorrupt
			m.hasManifest = false
			m.manifestCorrupt = false
			m.hasAppPath = false
			m.hasAppReg = false
			m.files = map[string]string{}
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*lifecycleSUT, lifecycleModel]{
		Init: func(t *homun.T) (*lifecycleSUT, lifecycleModel) {
			root := t.TB().TempDir()
			installDir := filepath.Join(root, "Programs", "HomunApp")
			if err := os.MkdirAll(installDir, 0o755); err != nil {
				t.Fatal(err)
			}
			selfExe := filepath.Join(root, "Setup.exe")
			if err := os.WriteFile(selfExe, []byte("setup-bin"), 0o755); err != nil {
				t.Fatal(err)
			}
			keepFile := filepath.Join(installDir, "user-notes.txt")
			if err := os.WriteFile(keepFile, []byte("keep-me"), 0o644); err != nil {
				t.Fatal(err)
			}
			outside := filepath.Join(root, "Programs", "outside.txt")
			if err := os.WriteFile(outside, []byte("untouched"), 0o644); err != nil {
				t.Fatal(err)
			}
			fb := newFaultBackend(root, selfExe)
			_ = fb.SetEnv(ScopeUser, "PRE_EXISTING_ENV", "original")
			_ = fb.SetRegistryValue(RegistryHKCU, `Software\SharedKey`, "Other", StringValue("keep-other"))

			return &lifecycleSUT{
				root:       root,
				installDir: installDir,
				keepFile:   keepFile,
				outside:    outside,
				fb:         fb,
				meta: Metadata{
					Name:       "HomunApp",
					ID:         "com.example.homunapp",
					Version:    "1.0.0",
					Executable: "HomunApp.exe",
					Scope:      ScopeUser,
				},
			}, lifecycleModel{
				files: map[string]string{},
			}
		},
		Actions: []stateful.ActionSpec[*lifecycleSUT, lifecycleModel]{
			installRule,
			corruptManifestRule,
			uninstallRule,
		},
		CheckInvariant: func(s *lifecycleSUT, m lifecycleModel) error {
			// 1. Unrelated user file and outside sentinel must ALWAYS survive intact.
			if got, err := os.ReadFile(s.keepFile); err != nil || string(got) != "keep-me" {
				return homun.WithFailureID("installer:user_file_lost", fmt.Errorf("user-notes.txt got=(%q, %v), want keep-me", string(got), err))
			}
			if got, err := os.ReadFile(s.outside); err != nil || string(got) != "untouched" {
				return homun.WithFailureID("installer:outside_file_touched", fmt.Errorf("outside.txt got=(%q, %v), want untouched", string(got), err))
			}
			// 2. Pre-existing env var and shared registry value must ALWAYS survive intact.
			if v, ok, _ := s.fb.GetEnv(ScopeUser, "PRE_EXISTING_ENV"); !ok || v != "original" {
				return homun.WithFailureID("installer:pre_env_damaged", fmt.Errorf("PRE_EXISTING_ENV=(%q, %v), want original", v, ok))
			}
			if rv, ok, _ := s.fb.GetRegistryValue(RegistryHKCU, `Software\SharedKey`, "Other"); !ok || rv.String != "keep-other" {
				return homun.WithFailureID("installer:shared_reg_damaged", fmt.Errorf("SharedKey.Other=(%+v, %v), want keep-other", rv, ok))
			}
			// 3. No leftover temp files.
			diskFiles := snapshotDirFiles(s.installDir)
			if tmp := hasTempArtifacts(diskFiles); tmp != "" {
				return homun.WithFailureID("installer:temp_file_leaked", fmt.Errorf("leftover temp file %q", tmp))
			}
			// 4. Manifest existence invariant: rolling back a failed upgrade MUST NOT delete a pre-existing manifest!
			_, mfErr := os.Stat(filepath.Join(s.installDir, manifestName))
			if m.hasManifest && mfErr != nil {
				return homun.WithFailureID("installer:manifest_lost_on_rollback", fmt.Errorf("expected %s to exist (installed=%v corrupt=%v), stat err=%v", manifestName, m.installed, m.manifestCorrupt, mfErr))
			}
			// 5. Valid manifest must have NO duplicate Env/Path/Registry entries.
			if m.hasManifest && !m.manifestCorrupt {
				raw, err := os.ReadFile(filepath.Join(s.installDir, manifestName))
				if err != nil {
					return homun.WithFailureID("installer:manifest_missing", err)
				}
				var mf InstallManifest
				if err := json.Unmarshal(raw, &mf); err != nil {
					return homun.WithFailureID("installer:manifest_invalid_json", err)
				}
				seenEnv := map[string]bool{}
				for _, e := range mf.Env {
					k := e.Scope + ":" + strings.ToLower(e.Name)
					if seenEnv[k] {
						return homun.WithFailureID("installer:manifest_dup_env", fmt.Errorf("duplicate env entry %+v in %+v", e, mf.Env))
					}
					seenEnv[k] = true
				}
				seenPath := map[string]bool{}
				for _, pe := range mf.Path {
					k := pe.Scope + ":" + strings.ToLower(normalizePathEntry(pe.Dir))
					if seenPath[k] {
						return homun.WithFailureID("installer:manifest_dup_path", fmt.Errorf("duplicate path entry %+v in %+v", pe, mf.Path))
					}
					seenPath[k] = true
				}
				seenReg := map[string]bool{}
				for _, re := range mf.Registry {
					k := string(re.Root) + ":" + strings.ToLower(re.Key) + ":" + strings.ToLower(re.Name)
					if seenReg[k] {
						return homun.WithFailureID("installer:manifest_dup_reg", fmt.Errorf("duplicate registry entry %+v in %+v", re, mf.Registry))
					}
					seenReg[k] = true
				}
			}
			// 6. When not installed (and no prior manifest was corrupted, which
			// permanently drops tracking for orphaned hook files/env/reg keys),
			// no partial payload files or app hooks remain.
			if !m.installed && !m.manifestCorrupt && !m.uninstalledCorrupt && !m.lostManifestTracking {
				if _, ok := diskFiles["HomunApp.exe"]; ok {
					return homun.WithFailureID("installer:partial_exe_left", errors.New("HomunApp.exe left behind when not installed"))
				}
				if _, ok := diskFiles["extra/hook.txt"]; ok {
					return homun.WithFailureID("installer:partial_hook_left", errors.New("extra/hook.txt left behind when not installed"))
				}
				if _, ok, _ := s.fb.GetEnv(ScopeUser, "HOMUN_APP_ENV"); ok {
					return homun.WithFailureID("installer:env_leaked", errors.New("HOMUN_APP_ENV leaked when not installed"))
				}
				if exists, _ := s.fb.RegistryKeyExists(RegistryHKCU, `Software\HomunApp\Cfg`); exists {
					return homun.WithFailureID("installer:reg_key_leaked", errors.New("Software\\HomunApp\\Cfg leaked when not installed"))
				}
				if len(s.fb.snapshotShortcuts()) != 0 {
					return homun.WithFailureID("installer:shortcut_leaked", fmt.Errorf("shortcuts leaked: %v", s.fb.snapshotShortcuts()))
				}
				if s.fb.hasUninstallEntry() {
					return homun.WithFailureID("installer:uninstall_entry_leaked", errors.New("uninstall entry leaked when not installed"))
				}
			}
			// 7. Even after uninstalling with a corrupted manifest, fallback must remove
			// the executable and manifest itself.
			if !m.installed && m.uninstalledCorrupt {
				if _, ok := diskFiles["HomunApp.exe"]; ok {
					return homun.WithFailureID("installer:fallback_exe_left", errors.New("fallback uninstall left HomunApp.exe behind"))
				}
			}
			// 8. When installed (and manifest isn't corrupted), HomunApp.exe and sub/config.dat
			// must match the exact committed version (never torn mixed-version upgrades).
			if m.installed && !m.manifestCorrupt {
				if got := diskFiles["HomunApp.exe"]; got != "exe-v"+m.version {
					return homun.WithFailureID("installer:torn_upgrade_exe", fmt.Errorf("HomunApp.exe=%q want exe-v%s", got, m.version))
				}
				if got := diskFiles["sub/config.dat"]; got != "cfg-v"+m.version {
					return homun.WithFailureID("installer:torn_upgrade_cfg", fmt.Errorf("sub/config.dat=%q want cfg-v%s", got, m.version))
				}
			}
			return nil
		},
		MaxSteps: 6,
	}, homun.WithChecks(25))
}

func TestReplayMinedPathAndPayloadHomun(t *testing.T) {
	t.Run("path_double_sep", func(t *testing.T) {
		homun.Replay(t, "v1:612ab822:9:5aca0ec58cfc4c55:010000000000000000", propPathModify, homun.WithPropID(propPathModifyID))
	})
	t.Run("payload_unsafe_drive_path", func(t *testing.T) {
		homun.Replay(t, "v1:204df0cb:2:22a388efe303cdcd:0104", propPayloadValidation, homun.WithPropID(propPayloadValidationID))
	})
}

func TestInstallerMinedRegressionsHomun(t *testing.T) {
	setup := func(t *testing.T) (string, string, *faultBackend) {
		t.Helper()
		root := t.TempDir()
		installDir := filepath.Join(root, "Programs", "HomunApp")
		if err := os.MkdirAll(installDir, 0o755); err != nil {
			t.Fatal(err)
		}
		selfExe := filepath.Join(root, "Setup.exe")
		if err := os.WriteFile(selfExe, []byte("setup-bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		return root, installDir, newFaultBackend(root, selfExe)
	}

	// Regression for v1:3bbeb818:5:c72b43bdee6b0600:0101020102 (wrong_id manifest).
	t.Run("wrong_id_manifest_ignored", func(t *testing.T) {
		_, dir, fb := setup(t)
		keep := filepath.Join(dir, "user-notes.txt")
		if err := os.WriteFile(keep, []byte("keep-me"), 0o644); err != nil {
			t.Fatal(err)
		}
		wrongMF := `{"id":"com.other.app","name":"Other","files":["user-notes.txt"]}`
		if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(wrongMF), 0o644); err != nil {
			t.Fatal(err)
		}
		meta := Metadata{Name: "HomunApp", ID: "com.example.homunapp", Executable: "HomunApp.exe"}
		if err := Uninstall(t.Context(), meta, dir, fb, nil); err != nil {
			t.Fatalf("Uninstall: %v", err)
		}
		if got, err := os.ReadFile(keep); err != nil || string(got) != "keep-me" {
			t.Fatalf("user-notes.txt damaged: (%q, %v)", string(got), err)
		}
	})

	// Regression for v1:3bbeb818:20:dcbdc79e5952c749:0100000000000000000001000001010000000000 (manifest_dup_env)
	// and v1:3bbeb818:20:dcbdc79e5952c749:0100000000000000000001000000000000000000 (manifest_dup_reg).
	t.Run("upgrade_manifest_dedup_and_delete_key", func(t *testing.T) {
		_, dir, fb := setup(t)
		p := makePayload(t, "1.0.0", nil)
		app1 := &App{
			Windows: WindowsConfig{
				Scope:     ScopeUser,
				AddToPath: true,
				Env:       map[string]string{"HOMUN_APP_ENV": "v1"},
				Registry:  []RegistryEntry{{Key: `Software\HomunApp\Cfg`, Name: "Val", Value: StringValue("v1")}},
			},
		}
		if err := install(t.Context(), p, InstallOptions{InstallDir: dir}, fb, newContext(app1, p, CLIOptions{}, dir, false, fb), nil); err != nil {
			t.Fatalf("v1 install: %v", err)
		}
		app2 := &App{
			Windows: WindowsConfig{Scope: ScopeUser},
			AfterInstall: func(ctx *Context) error {
				if err := ctx.SetEnv("homun_app_env", "v2"); err != nil {
					return err
				}
				if err := ctx.AddToPath(strings.ToLower(dir) + string(os.PathSeparator)); err != nil {
					return err
				}
				return ctx.SetRegistryString(RegistryHKCU, `Software\HomunApp\Cfg`, "Val", "v2")
			},
		}
		if err := install(t.Context(), p, InstallOptions{InstallDir: dir}, fb, newContext(app2, p, CLIOptions{}, dir, false, fb), nil); err != nil {
			t.Fatalf("v2 upgrade: %v", err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, manifestName))
		if err != nil {
			t.Fatal(err)
		}
		var mf InstallManifest
		if err := json.Unmarshal(raw, &mf); err != nil {
			t.Fatal(err)
		}
		if len(mf.Env) != 1 || len(mf.Path) != 1 || len(mf.Registry) != 1 || !mf.Registry[0].DeleteKey {
			t.Fatalf("unexpected merged manifest: env=%+v path=%+v reg=%+v", mf.Env, mf.Path, mf.Registry)
		}
	})

	// Regression for v1:3bbeb818:20:dcbdc79e5952c749:0100000000000000000001000000000300000000 (manifest_lost_on_rollback)
	// and v1:067f4fd4:10:5378a14b12c32cdf:01000000000100010101 (torn upgrade).
	t.Run("failed_upgrade_preserves_manifest_and_prev_files", func(t *testing.T) {
		_, dir, fb := setup(t)
		p1 := makePayload(t, "1.0.0", nil)
		app1 := &App{
			Windows: WindowsConfig{Scope: ScopeUser},
			AfterInstall: func(ctx *Context) error {
				return ctx.WriteFile("extra/hook.txt", []byte("hook-v1"), 0o644)
			},
		}
		if err := install(t.Context(), p1, InstallOptions{InstallDir: dir, StartMenuShortcut: true}, fb, newContext(app1, p1, CLIOptions{}, dir, false, fb), nil); err != nil {
			t.Fatalf("v1 install: %v", err)
		}
		origMF, err := os.ReadFile(filepath.Join(dir, manifestName))
		if err != nil {
			t.Fatal(err)
		}
		p2 := makePayload(t, "2.0.0", nil)
		fb.failWriteUninst = true
		app2 := &App{
			Windows: WindowsConfig{Scope: ScopeUser},
			AfterInstall: func(ctx *Context) error {
				return ctx.WriteFile("extra/hook.txt", []byte("hook-v2"), 0o644)
			},
		}
		if err := install(t.Context(), p2, InstallOptions{InstallDir: dir}, fb, newContext(app2, p2, CLIOptions{}, dir, false, fb), nil); err == nil {
			t.Fatal("expected WriteUninstallEntry error")
		}
		gotMF, err := os.ReadFile(filepath.Join(dir, manifestName))
		if err != nil || !bytes.Equal(gotMF, origMF) {
			t.Fatalf("manifest not restored on failed upgrade: err=%v got=%q want=%q", err, string(gotMF), string(origMF))
		}
		if got, _ := os.ReadFile(filepath.Join(dir, "HomunApp.exe")); string(got) != "exe-v1.0.0" {
			t.Fatalf("HomunApp.exe torn on failed upgrade: %q", string(got))
		}
		if got, _ := os.ReadFile(filepath.Join(dir, "extra", "hook.txt")); string(got) != "hook-v1" {
			t.Fatalf("extra/hook.txt torn on failed upgrade: %q", string(got))
		}
		if len(fb.snapshotShortcuts()) != 1 {
			t.Fatalf("pre-existing shortcut removed on failed upgrade: %v", fb.snapshotShortcuts())
		}
	})

	// Regression for v1:3bbeb818:22:7a927c0e7fa78d92:01000001000000000000010000000000000000000102 (partial_hook_left).
	t.Run("upgrade_preserves_prior_tracked_files_and_shortcuts", func(t *testing.T) {
		_, dir, fb := setup(t)
		p := makePayload(t, "1.0.0", nil)
		app1 := &App{
			Windows: WindowsConfig{Scope: ScopeUser},
			AfterInstall: func(ctx *Context) error {
				return ctx.WriteFile("extra/hook.txt", []byte("hook-v1"), 0o644)
			},
		}
		if err := install(t.Context(), p, InstallOptions{InstallDir: dir, DesktopShortcut: true}, fb, newContext(app1, p, CLIOptions{}, dir, false, fb), nil); err != nil {
			t.Fatalf("v1 install: %v", err)
		}
		app2 := &App{Windows: WindowsConfig{Scope: ScopeUser}}
		if err := install(t.Context(), p, InstallOptions{InstallDir: dir}, fb, newContext(app2, p, CLIOptions{}, dir, false, fb), nil); err != nil {
			t.Fatalf("v2 upgrade: %v", err)
		}
		if err := Uninstall(t.Context(), p.Meta, dir, fb, nil); err != nil {
			t.Fatalf("Uninstall: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "extra", "hook.txt")); !os.IsNotExist(err) {
			t.Fatalf("extra/hook.txt leaked after upgrade + uninstall")
		}
		if len(fb.snapshotShortcuts()) != 0 {
			t.Fatalf("prior desktop shortcut leaked after upgrade + uninstall: %v", fb.snapshotShortcuts())
		}
	})
}

func TestUninstallPartialCorruptManifestHomun(t *testing.T) {
	// Focused check: partially valid JSON manifest with a type mismatch must
	// NOT act on partially decoded entries (like deleting extra/keep-on-corrupt.txt).
	root := t.TempDir()
	installDir := filepath.Join(root, "App")
	if err := os.MkdirAll(filepath.Join(installDir, "extra"), 0o755); err != nil {
		t.Fatal(err)
	}
	selfExe := filepath.Join(root, "Setup.exe")
	_ = os.WriteFile(selfExe, []byte("setup"), 0o755)
	fb := newFaultBackend(root, selfExe)

	sentinel := filepath.Join(installDir, "extra", "keep-on-corrupt.txt")
	if err := os.WriteFile(sentinel, []byte("important"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Valid JSON syntax, but "env" has wrong type so json.Unmarshal populates
	// Files before returning *json.UnmarshalTypeError.
	partial := `{"id":"com.example.homunapp","files":["extra/keep-on-corrupt.txt"],"env":"not-an-array"}`
	if err := os.WriteFile(filepath.Join(installDir, manifestName), []byte(partial), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := Metadata{Name: "HomunApp", ID: "com.example.homunapp", Executable: "HomunApp.exe"}
	if err := Uninstall(t.Context(), meta, installDir, fb, nil); err != nil {
		t.Fatalf("Uninstall returned unexpected error: %v", err)
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("Uninstall acted on partially decoded corrupt manifest and removed %s", sentinel)
	}
}

// --- 5. Unmodified ship/installer against sim.Disk via homun test -inject=os ---

func isOSInjected(t testing.TB) bool {
	t.Helper()
	dir := t.TempDir()
	d := sim.NewDisk(sim.DiskConfig{})
	unmount := sim.MountDisk(dir, d)
	defer unmount()
	// Probe via production writeFileAtomic because homun -inject=os rewrites
	// production files, not *_test.go.
	if err := writeFileAtomic(context.Background(), filepath.Join(dir, ".homun-inject-probe"), []byte("ok"), 0o600); err != nil {
		return false
	}
	_, err := d.ReadFile(".homun-inject-probe")
	return err == nil
}

type diskSUT struct {
	mountRoot  string
	installDir string
	selfExe    string
	keepRel    string
	disk       *sim.Disk
	fb         *faultBackend
	meta       Metadata
	unmount    func()
}

type diskModel struct {
	installed bool
	version   string
	crashed   bool
}

func verifyDiskInstallState(d *sim.Disk, installRel, keepRel string, expectInstalled bool, version string) error {
	keepPath := path.Join(installRel, keepRel)
	keepData, err := d.ReadFile(keepPath)
	if err != nil || string(keepData) != "user-data-keep" {
		return homun.WithFailureID("installer:disk_user_file_corrupt", fmt.Errorf("%s got=(%q, %v), want user-data-keep", keepPath, string(keepData), err))
	}
	exePath := path.Join(installRel, "HomunApp.exe")
	mfPath := path.Join(installRel, manifestName)
	hookPath := path.Join(installRel, "extra/hook.txt")
	if expectInstalled {
		gotExe, err := d.ReadFile(exePath)
		if err != nil || string(gotExe) != "exe-v"+version {
			return homun.WithFailureID("installer:disk_exe_not_durable", fmt.Errorf("after power loss %s got=(%q, %v), want exe-v%s", exePath, string(gotExe), err, version))
		}
		gotHook, err := d.ReadFile(hookPath)
		if err != nil || string(gotHook) != "hook-v"+version {
			return homun.WithFailureID("installer:disk_hook_not_durable", fmt.Errorf("after power loss %s got=(%q, %v), want hook-v%s", hookPath, string(gotHook), err, version))
		}
		gotMF, err := d.ReadFile(mfPath)
		if err != nil {
			return homun.WithFailureID("installer:disk_manifest_not_durable", fmt.Errorf("after power loss %s missing: %v", mfPath, err))
		}
		var mf InstallManifest
		if err := json.Unmarshal(gotMF, &mf); err != nil {
			return homun.WithFailureID("installer:disk_manifest_corrupt", fmt.Errorf("after power loss %s invalid JSON %q: %v", mfPath, string(gotMF), err))
		}
		if mf.Version != version {
			return homun.WithFailureID("installer:disk_manifest_stale", fmt.Errorf("after power loss manifest version=%q want %q", mf.Version, version))
		}
	} else {
		if _, err := d.ReadFile(exePath); err == nil {
			return homun.WithFailureID("installer:disk_uninstall_resurrected", fmt.Errorf("after power loss %s reappeared", exePath))
		}
		if _, err := d.ReadFile(mfPath); err == nil {
			return homun.WithFailureID("installer:disk_manifest_resurrected", fmt.Errorf("after power loss %s reappeared", mfPath))
		}
	}
	return nil
}

func TestInstallerDiskDSTHomun(t *testing.T) {
	if !isOSInjected(t) {
		t.Skip("requires homun test -inject=os ./ship/installer")
	}

	const installRel = "Programs/HomunApp"
	const keepRel = "user-notes.txt"

	type diskInstallArgs struct {
		Version string
		Fault   int // 0=none, 1=FailNextWrite, 2=FailNextSync, 3=ErrNoSpace, 4=ArmPowerLoss
		After   int
	}
	type diskInstallRes struct {
		dead bool
		err  error
	}

	installAction := stateful.StaticRule("DiskInstall", 5,
		homun.Custom(func(src *homun.Source) diskInstallArgs {
			return diskInstallArgs{
				Version: src.Draw(gen.OneOf("1.0.0", "2.0.0")),
				Fault:   src.Draw(gen.IntRange(0, 4)),
				After:   src.Draw(gen.IntRange(0, 6)),
			}
		}),
		func(s *diskSUT, a diskInstallArgs) diskInstallRes {
			s.disk.ClearFaults()
			s.disk.SetCapacity(0)
			switch a.Fault {
			case 1:
				s.disk.FailNextWrite(a.After%3, 3, errors.New("injected write error"))
			case 2:
				s.disk.FailNextSync(a.After%2, errors.New("injected sync error"))
			case 3:
				// Enough space for existing files, too small for payload + manifest.
				s.disk.SetCapacity(s.disk.UsedBytes() + 32)
			case 4:
				s.disk.ArmPowerLoss(a.After, sim.CrashPlan{})
			}
			p := makePayload(t, a.Version, nil)
			app := &App{
				Windows: WindowsConfig{Scope: ScopeUser},
				AfterInstall: func(ctx *Context) error {
					if err := ctx.WriteFile("extra/hook.txt", []byte("hook-v"+a.Version), 0o644); err != nil {
						return err
					}
					if err := ctx.SetEnv("HOMUN_DISK_ENV", a.Version); err != nil {
						return err
					}
					if err := ctx.AddToPath(ctx.Dir()); err != nil {
						return err
					}
					return ctx.SetRegistryString(RegistryHKCU, `Software\HomunDisk`, "Ver", a.Version)
				},
			}
			ic := newContext(app, p, CLIOptions{}, s.installDir, false, s.fb)
			err := install(context.Background(), p, InstallOptions{
				InstallDir:        s.installDir,
				StartMenuShortcut: true,
				DesktopShortcut:   false,
			}, s.fb, ic, nil)
			dead := s.disk.IsDead()
			if dead {
				s.disk.Reboot()
			}
			s.disk.ClearFaults()
			s.disk.SetCapacity(0)
			return diskInstallRes{dead: dead, err: err}
		},
		func(m *diskModel, a diskInstallArgs, res diskInstallRes) error {
			if res.dead {
				if res.err == nil {
					return homun.WithFailureID("installer:disk_succeeded_after_crash", errors.New("Install returned nil even though disk suffered PowerLoss"))
				}
				m.crashed = true
				return nil
			}
			if res.err != nil {
				return nil
			}
			m.installed = true
			m.version = a.Version
			m.crashed = false
			return nil
		},
	)

	uninstallAction := stateful.NoArgRuleErr("DiskUninstall", 2,
		func(s *diskSUT) (struct{}, error) {
			s.disk.ClearFaults()
			s.disk.SetCapacity(0)
			err := Uninstall(context.Background(), s.meta, s.installDir, s.fb, nil)
			return struct{}{}, err
		},
		func(m *diskModel, _ struct{}, err error) error {
			if err != nil {
				return homun.WithFailureID("installer:disk_uninstall_failed", err)
			}
			m.installed = false
			m.crashed = false
			return nil
		},
	)

	var activeUnmount func()
	stateful.Run(t, stateful.Config[*diskSUT, diskModel]{
		Init: func(t *homun.T) (*diskSUT, diskModel) {
			mountRoot := t.TB().TempDir()
			disk := sim.NewDisk(sim.DiskConfig{SectorSize: 512})
			unmount := sim.MountDisk(mountRoot, disk)
			activeUnmount = unmount
			t.Cleanup(unmount)

			installDir := filepath.Join(mountRoot, "Programs", "HomunApp")
			if err := disk.MkdirAll(installRel, 0o755); err != nil {
				t.Fatal(err)
			}
			selfExe := filepath.Join(mountRoot, "Setup.exe")
			if err := disk.WriteFile("Setup.exe", []byte("setup-bin"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := disk.WriteFile(path.Join(installRel, keepRel), []byte("user-data-keep"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := disk.SyncAll(); err != nil {
				t.Fatal(err)
			}
			fb := newFaultBackend(mountRoot, selfExe)
			return &diskSUT{
				mountRoot:  mountRoot,
				installDir: installDir,
				selfExe:    selfExe,
				keepRel:    keepRel,
				disk:       disk,
				fb:         fb,
				meta: Metadata{
					Name:       "HomunApp",
					ID:         "com.example.homunapp",
					Version:    "1.0.0",
					Executable: "HomunApp.exe",
					Scope:      ScopeUser,
				},
				unmount: unmount,
			}, diskModel{}
		},
		CloseSUT: func(s *diskSUT) {
			if activeUnmount != nil {
				activeUnmount()
				activeUnmount = nil
			}
		},
		Actions: []stateful.ActionSpec[*diskSUT, diskModel]{
			installAction,
			uninstallAction,
		},
		CheckInvariant: func(s *diskSUT, m diskModel) error {
			// Check durability after DropAllDirty power loss whenever Install/Uninstall returned nil.
			crashDisk, _ := s.disk.CloneAfterPowerLoss(sim.CrashPlan{})
			if m.crashed {
				// After an injected mid-operation power loss, user data must survive,
				// and any surviving manifest must be valid JSON (never torn/corrupt).
				keepData, err := crashDisk.ReadFile(path.Join(installRel, s.keepRel))
				if err != nil || string(keepData) != "user-data-keep" {
					return homun.WithFailureID("installer:disk_user_file_corrupt", fmt.Errorf("after mid-op crash %s got=(%q, %v)", s.keepRel, string(keepData), err))
				}
				if mfData, err := crashDisk.ReadFile(path.Join(installRel, manifestName)); err == nil {
					var mf InstallManifest
					if jerr := json.Unmarshal(mfData, &mf); jerr != nil {
						return homun.WithFailureID("installer:disk_manifest_corrupt", fmt.Errorf("after mid-op crash manifest invalid JSON %q: %v", string(mfData), jerr))
					}
				}
				return nil
			}
			return verifyDiskInstallState(crashDisk, installRel, s.keepRel, m.installed, m.version)
		},
		MaxSteps: 5,
	}, homun.WithWorkers(1))
}

func TestInstallerDiskCrashStatesHomun(t *testing.T) {
	if !isOSInjected(t) {
		t.Skip("requires homun test -inject=os ./ship/installer")
	}

	mountRoot := t.TempDir()
	disk := sim.NewDisk(sim.DiskConfig{SectorSize: 512})
	defer sim.MountDisk(mountRoot, disk)()

	const installRel = "Programs/HomunApp"
	const keepRel = "user-notes.txt"
	installDir := filepath.Join(mountRoot, "Programs", "HomunApp")
	if err := disk.MkdirAll(installRel, 0o755); err != nil {
		t.Fatal(err)
	}
	selfExe := filepath.Join(mountRoot, "Setup.exe")
	if err := disk.WriteFile("Setup.exe", []byte("setup-bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := disk.WriteFile(path.Join(installRel, keepRel), []byte("user-data-keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := disk.SyncAll(); err != nil {
		t.Fatal(err)
	}
	fb := newFaultBackend(mountRoot, selfExe)

	runInst := func(ver string) error {
		p := makePayload(t, ver, nil)
		app := &App{
			Windows: WindowsConfig{Scope: ScopeUser},
			AfterInstall: func(ctx *Context) error {
				return ctx.WriteFile("extra/hook.txt", []byte("hook-v"+ver), 0o644)
			},
		}
		ic := newContext(app, p, CLIOptions{}, installDir, false, fb)
		return install(t.Context(), p, InstallOptions{InstallDir: installDir, StartMenuShortcut: true}, fb, ic, nil)
	}

	// 1. Fresh install durability under DropAllDirty.
	if err := runInst("1.0.0"); err != nil {
		t.Fatalf("v1 install: %v", err)
	}
	crashV1, _ := disk.CloneAfterPowerLoss(sim.CrashPlan{})
	if err := verifyDiskInstallState(crashV1, installRel, keepRel, true, "1.0.0"); err != nil {
		t.Fatalf("v1 post-install durability failed: %v", err)
	}

	// 2. Sync baseline, then upgrade to v2 and inspect bounded-exhaustive CrashStates.
	if err := disk.SyncAll(); err != nil {
		t.Fatal(err)
	}
	if err := runInst("2.0.0"); err != nil {
		t.Fatalf("v2 upgrade: %v", err)
	}
	checked := 0
	for plan, cd := range disk.CrashStates(128) {
		checked++
		keepData, err := cd.ReadFile(path.Join(installRel, keepRel))
		if err != nil || string(keepData) != "user-data-keep" {
			t.Fatalf("crash %s damaged user file: (%q, %v)", plan, string(keepData), err)
		}
		exeData, err := cd.ReadFile(path.Join(installRel, "HomunApp.exe"))
		if err != nil || (string(exeData) != "exe-v1.0.0" && string(exeData) != "exe-v2.0.0") {
			t.Fatalf("crash %s produced torn/missing HomunApp.exe: (%q, %v)", plan, string(exeData), err)
		}
		mfData, err := cd.ReadFile(path.Join(installRel, manifestName))
		if err != nil {
			t.Fatalf("crash %s lost %s: %v", plan, manifestName, err)
		}
		var mf InstallManifest
		if err := json.Unmarshal(mfData, &mf); err != nil {
			t.Fatalf("crash %s corrupted %s: %q (%v)", plan, manifestName, string(mfData), err)
		}
	}
	if checked == 0 {
		t.Fatal("CrashStates inspected 0 states")
	}

	// 3. Post-upgrade DropAllDirty must have v2 durably persisted.
	crashV2, _ := disk.CloneAfterPowerLoss(sim.CrashPlan{})
	if err := verifyDiskInstallState(crashV2, installRel, keepRel, true, "2.0.0"); err != nil {
		t.Fatalf("v2 post-upgrade durability failed: %v", err)
	}

	// 4. Uninstall durability under DropAllDirty.
	meta := Metadata{Name: "HomunApp", ID: "com.example.homunapp", Version: "2.0.0", Executable: "HomunApp.exe"}
	if err := Uninstall(t.Context(), meta, installDir, fb, nil); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	crashUninst, _ := disk.CloneAfterPowerLoss(sim.CrashPlan{})
	if err := verifyDiskInstallState(crashUninst, installRel, keepRel, false, ""); err != nil {
		t.Fatalf("post-uninstall durability failed: %v", err)
	}
}
