package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// -----------------------------------------------------------------------------
// Suite 2A: Adversarial Archive Extraction & Helpers Property Suite
// -----------------------------------------------------------------------------

type advEntryKind int

const (
	advReg advEntryKind = iota
	advDir
	advSymlink
	advHardlink
)

type advArchiveEntry struct {
	Kind       advEntryKind
	Name       string
	LinkTarget string
	Body       []byte
	Mode       fs.FileMode
}

func genAdvArchiveEntries() homun.Gen[[]advArchiveEntry] {
	safeNames := gen.OneOf(
		"app", "a/b.txt", "a/c.txt", "dir/", "dir/sub/file.bin",
		"App.app/Contents/Info.plist", "App.app/Contents/MacOS/app",
		"ro/file.txt", "dup.txt",
	)
	evilNames := gen.OneOf(
		"../escape.txt",
		"a/../../escape.txt",
		"/abs_escape.txt",
		`\win_escape.txt`,
		`C:\evil.txt`,
		`a\..\b`,
		`sub\`,
		"bad\x00name",
		"..",
		".",
		"",
		"a/b/c",
	)
	nameGen := gen.Weighted(
		gen.Weight(5, safeNames),
		gen.Weight(3, evilNames),
	)
	linkTargetGen := gen.Weighted(
		gen.Weight(3, gen.OneOf("b.txt", "../a/b.txt", "dir/sub/file.bin", "nonexistent")),
		gen.Weight(4, gen.OneOf(
			"../outside.txt",
			"../../outside.txt",
			"/etc/passwd",
			`\Windows\System32`,
			`C:\evil.exe`,
			`foo\bar/../../..`,
			`a\b/../../../outside`,
			"bad\x00target",
			"",
		)),
	)
	modeGen := gen.OneOf(
		fs.FileMode(0o644),
		fs.FileMode(0o755),
		fs.FileMode(0o444),
		fs.FileMode(0o555),
		fs.FileMode(0o000),
	)

	entryGen := homun.Custom(func(s *homun.Source) advArchiveEntry {
		kind := s.Draw(gen.OneOf(advReg, advReg, advDir, advSymlink, advHardlink))
		name := s.Draw(nameGen)
		var link string
		var body []byte
		switch kind {
		case advReg:
			body = s.Draw(gen.Bytes(0, 256))
		case advSymlink, advHardlink:
			link = s.Draw(linkTargetGen)
		}
		return advArchiveEntry{
			Kind:       kind,
			Name:       name,
			LinkTarget: link,
			Body:       body,
			Mode:       s.Draw(modeGen),
		}
	})
	return gen.SliceOf(entryGen, 1, 10)
}

func buildAdvZip(path string, entries []advArchiveEntry, truncateAt int) error {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		hdr := &zip.FileHeader{
			Name:   e.Name,
			Method: zip.Deflate,
		}
		switch e.Kind {
		case advDir:
			hdr.SetMode(fs.ModeDir | e.Mode)
			if _, err := zw.CreateHeader(hdr); err != nil {
				return err
			}
		case advSymlink:
			if strings.HasSuffix(hdr.Name, "/") {
				hdr.Name = strings.TrimRight(hdr.Name, "/")
			}
			hdr.SetMode(fs.ModeSymlink | 0o777)
			w, err := zw.CreateHeader(hdr)
			if err != nil {
				return err
			}
			if _, err := w.Write([]byte(e.LinkTarget)); err != nil {
				return err
			}
		default:
			if strings.HasSuffix(hdr.Name, "/") {
				hdr.Name = strings.TrimRight(hdr.Name, "/")
			}
			hdr.SetMode(e.Mode)
			w, err := zw.CreateHeader(hdr)
			if err != nil {
				return err
			}
			if _, err := w.Write(e.Body); err != nil {
				return err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	raw := buf.Bytes()
	if truncateAt >= 0 && truncateAt < len(raw) {
		raw = raw[:truncateAt]
	}
	return os.WriteFile(path, raw, 0o600)
}

func buildAdvTarGz(path string, entries []advArchiveEntry, truncateAt int) error {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for _, e := range entries {
		hdr := &tar.Header{
			Name: e.Name,
			Mode: int64(e.Mode),
		}
		switch e.Kind {
		case advDir:
			hdr.Typeflag = tar.TypeDir
		case advSymlink:
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = e.LinkTarget
		case advHardlink:
			hdr.Typeflag = tar.TypeLink
			hdr.Linkname = e.LinkTarget
		default:
			hdr.Typeflag = tar.TypeReg
			hdr.Size = int64(len(e.Body))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			// Invalid tar headers (e.g. NUL bytes in tar header) can be rejected by archive/tar writer; skip cleanly.
			continue
		}
		if hdr.Typeflag == tar.TypeReg && len(e.Body) > 0 {
			if _, err := tw.Write(e.Body); err != nil {
				return err
			}
		}
	}
	_ = tw.Close()
	_ = gw.Close()
	raw := buf.Bytes()
	if truncateAt >= 0 && truncateAt < len(raw) {
		raw = raw[:truncateAt]
	}
	return os.WriteFile(path, raw, 0o600)
}

// verifyPosixSymlinkContained resolves symlink targets using strict OS-native
// separator semantics (on POSIX, '\' is a literal filename character, NOT a path
// separator!) so a target like `foo\bar/../../..` cannot trick the depth counter.
func verifyPosixSymlinkContained(realRoot, linkPath string) error {
	rel, err := filepath.Rel(realRoot, linkPath)
	if err != nil {
		return err
	}
	queue := strings.Split(filepath.ToSlash(rel), "/")
	var comps []string
	hops := 0
	for len(queue) > 0 {
		seg := queue[0]
		queue = queue[1:]
		switch seg {
		case "", ".":
			continue
		case "..":
			if len(comps) == 0 {
				return fmt.Errorf("symlink %q escapes root under POSIX separator rules", linkPath)
			}
			comps = comps[:len(comps)-1]
			continue
		}
		cand := filepath.Join(append([]string{realRoot}, append(comps, seg)...)...)
		fi, err := os.Lstat(cand)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				comps = append(comps, seg)
				continue
			}
			return err
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			hops++
			if hops > maxSymlinkHops {
				return errors.New("too many symlink hops")
			}
			lt, err := os.Readlink(cand)
			if err != nil {
				return err
			}
			if strings.HasPrefix(lt, "/") || filepath.IsAbs(lt) {
				return fmt.Errorf("absolute symlink target %q", lt)
			}
			// On POSIX, DO NOT split on '\'! Only split on '/'.
			parts := strings.Split(lt, "/")
			next := make([]string, 0, len(parts)+len(queue))
			next = append(next, parts...)
			next = append(next, queue...)
			queue = next
			continue
		}
		comps = append(comps, seg)
	}
	return nil
}

// auditExtracted checks that every symlink under dir stays inside it, by POSIX
// rules, and returns the size of the regular files there.
func auditExtracted(dir string) (int64, error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return 0, err
	}
	// An archive may leave directories its owner cannot enter. Open them all
	// before following a link: one may point into a directory the audit's own
	// walk has yet to reach. WalkDir calls this before it reads the directory.
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(p, 0o700)
		}
		return nil
	})
	var size int64
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if runtime.GOOS != "windows" {
				return verifyPosixSymlinkContained(root, p)
			}
			return nil
		}
		if info, err := os.Lstat(p); err == nil && info.Mode().IsRegular() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

func checkApplyArchiveAdversarial(t *homun.T) {
	entries := t.Draw("entries", genAdvArchiveEntries())
	isTar := t.Draw("is_tar", gen.Bool())
	truncate := t.Draw("truncate", gen.Weighted(
		gen.Weight(5, gen.Const(-1)),
		gen.Weight(1, gen.IntRange(0, 128)),
	))
	maxBytes := t.Draw("max_bytes", gen.Weighted(
		gen.Weight(4, gen.IntRange[int64](32, 4096)),
		gen.Weight(1, gen.Const(int64(math.MaxInt64))),
	))

	parent := t.TempDir()
	sentinelPath := filepath.Join(parent, "sentinel.txt")
	sentinelBody := []byte("DO-NOT-TOUCH-SENTINEL")
	if err := os.WriteFile(sentinelPath, sentinelBody, 0o600); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}
	dstDir := filepath.Join(parent, "extract")
	archiveName := "archive.zip"
	if isTar {
		archiveName = "archive.tar.gz"
	}
	archivePath := filepath.Join(parent, archiveName)

	var buildErr error
	if isTar {
		buildErr = buildAdvTarGz(archivePath, entries, truncate)
	} else {
		buildErr = buildAdvZip(archivePath, entries, truncate)
	}
	if buildErr != nil {
		t.Fatalf("build archive: %v", buildErr)
	}

	var extractErr error
	if isTar {
		extractErr = extractTarGzSafeWithLimit(archivePath, dstDir, maxBytes)
	} else {
		extractErr = extractZipSafeWithLimit(archivePath, dstDir, maxBytes)
	}

	t.Cover("extract_ok", 10, extractErr == nil)
	t.Cover("extract_err", 30, extractErr != nil)
	t.Cover("format_tar", 20, isTar)
	t.Cover("format_zip", 20, !isTar)

	// INVARIANT 1: Sentinel in parent dir is untouched and NO extra files exist outside dstDir!
	gotSentinel, err := os.ReadFile(sentinelPath)
	if err != nil || !bytes.Equal(gotSentinel, sentinelBody) {
		t.Fatalf("sentinel tampered! err=%v got=%q", err, gotSentinel)
	}
	parentEntries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatalf("readdir parent: %v", err)
	}
	for _, pe := range parentEntries {
		name := pe.Name()
		if name != "sentinel.txt" && name != "extract" && name != archiveName {
			t.Fatalf("EXTRACTION ESCAPED dstDir: unexpected entry %q in parent dir! (extractErr=%v)", name, extractErr)
		}
	}

	// INVARIANT 2: On successful extraction, verify every symlink is strictly contained
	// under POSIX native rules AND total extracted bytes <= maxBytes.
	if extractErr == nil {
		totalSize, err := auditExtracted(dstDir)
		if err != nil {
			t.Fatalf("post-extraction symlink containment audit failed: %v", err)
		}
		if totalSize > maxBytes {
			t.Fatalf("extracted size %d exceeds maxBytes %d", totalSize, maxBytes)
		}
	}

	// INVARIANT 3: removeAllForce MUST cleanly remove dstDir even with 0000/0444/0555 modes.
	if err := removeAllForce(dstDir); err != nil {
		t.Fatalf("removeAllForce(dstDir) failed: %v", err)
	}
	if _, err := os.Lstat(dstDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dstDir still exists after removeAllForce: err=%v", err)
	}

	// Bonus helper checks: parseCommandArgs & parsePlistBundleID & quoteWin32Arg never panic.
	rawCmd := t.Draw("raw_cmd", gen.StringUTF8Edge(0, 40))
	_ = parseCommandArgs(rawCmd)
	rawPlist := t.Draw("raw_plist", gen.StringUTF8Edge(0, 64))
	_, _ = parsePlistBundleID([]byte(rawPlist))

	// quoteWin32Arg -> parseCommandArgs round-trip for safe (non-control) args.
	winArg := t.Draw("win_arg", gen.StringOf(gen.RuneFrom([]rune(`abc 123\'"/-_.`)), 0, 20))
	quoted, qErr := quoteWin32Arg(winArg)
	if qErr != nil {
		t.Fatalf("quoteWin32Arg(%q) unexpected error: %v", winArg, qErr)
	}
	if strings.ContainsAny(quoted, "\x00\r\n") {
		t.Fatalf("quoteWin32Arg(%q) produced control chars: %q", winArg, quoted)
	}
}

func TestApplyArchiveAdversarialHomun(t *testing.T) {
	homun.Check(t, checkApplyArchiveAdversarial,
		homun.WithPropID("ship_updater_apply_archive"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(120),
	)
}

func FuzzApplyArchiveAdversarialHomun(f *testing.F) {
	homun.Fuzz(f, checkApplyArchiveAdversarial,
		homun.WithPropID("ship_updater_apply_archive"),
	)
}

// -----------------------------------------------------------------------------
// Suite 2B: Stateful Swap / Rollback / Crash-Consistency & StateStore Suite
// -----------------------------------------------------------------------------

type applyStatefulSUT struct {
	root        string
	appDir      string // <root>/apps/Demo.app
	winDir      string // <root>/win
	linuxDir    string // <root>/linux/usr
	stateDir    string // <root>/state
	store       *stateStore
	nextVersion int
}

type applyStatefulModel struct {
	appVer      int
	winFiles    map[string]string // basename -> content
	linuxExe    string
	linuxLibs   map[string]string // lib name -> content
	skipped     string
	autoCheck   bool
	lastCheck   time.Time
	rolloutSeed float64
	stepCount   int
}

func writeFakeAppBundle(dir, bundleID string, ver int, readOnly bool) error {
	contents := filepath.Join(dir, "Contents")
	macos := filepath.Join(contents, "MacOS")
	res := filepath.Join(contents, "Resources")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(res, 0o755); err != nil {
		return err
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>CFBundleIdentifier</key><string>%s</string>
  <key>CFBundleVersion</key><string>%d</string>
</dict></plist>`, bundleID, ver)
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(macos, "Demo"), []byte(fmt.Sprintf("bin-v%d", ver)), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(res, "data.txt"), []byte(fmt.Sprintf("res-v%d", ver)), 0o644); err != nil {
		return err
	}
	if readOnly {
		_ = os.Chmod(filepath.Join(res, "data.txt"), 0o444)
		_ = os.Chmod(res, 0o555)
	}
	return nil
}

func verifyAppBundleIntact(dir string, wantVer int) error {
	binData, err := os.ReadFile(filepath.Join(dir, "Contents", "MacOS", "Demo"))
	if err != nil {
		return fmt.Errorf("missing Demo binary: %w", err)
	}
	resData, err := os.ReadFile(filepath.Join(dir, "Contents", "Resources", "data.txt"))
	if err != nil {
		return fmt.Errorf("missing Resources/data.txt: %w", err)
	}
	wantBin := fmt.Sprintf("bin-v%d", wantVer)
	wantRes := fmt.Sprintf("res-v%d", wantVer)
	if string(binData) != wantBin || string(resData) != wantRes {
		return fmt.Errorf("bundle half-replaced! bin=%q(want %q) res=%q(want %q)", binData, wantBin, resData, wantRes)
	}
	id, err := readBundleID(dir)
	if err != nil || id != "com.example.demo" {
		return fmt.Errorf("bundle ID corrupted: id=%q err=%v", id, err)
	}
	return nil
}

type swapBundleFault int

const (
	swapFaultNone swapBundleFault = iota
	swapFaultBackupRename
	swapFaultSwapRename
	swapFaultBundleIDMismatch
	swapFaultCrossDeviceCopyFail
	swapFaultSelfSwap
	swapFaultNestedInsideCurrent
)

type swapBundleArgs struct {
	SameParent bool
	ReadOnly   bool
	Fault      swapBundleFault
}

type portableFault int

const (
	portableFaultNone portableFault = iota
	portableFaultFailSecond
	portableFaultMissingSrc
	portableFaultStaleOldFile
	portableFaultStaleOldDir
	portableFaultDuplicateDst
)

type portableArgs struct {
	AddNewDLL bool
	Fault     portableFault
}

type linuxFault int

const (
	linuxFaultNone linuxFault = iota
	linuxFaultCopyLibFail
	linuxFaultCopyLibPartialThenFail
	linuxFaultReplaceBinFail
	linuxFaultExistingLibIsSymlink
	linuxFaultExistingLibIsDir
)

type linuxArgs struct {
	AddNewLib bool
	Fault     linuxFault
}

type stateOpKind int

const (
	stateOpSkip stateOpKind = iota
	stateOpAutoCheck
	stateOpLastCheck
	stateOpRolloutSeed
	stateOpCorruptAndReload
	stateOpReadOnlyDirFail
)

type stateOpArgs struct {
	Kind       stateOpKind
	StrVal     string
	BoolVal    bool
	FloatVal   float64
	CorruptRaw string
}

func runApplyStateful(t *homun.T) {
	baseTmp := t.TempDir()

	newSUT := func() *applyStatefulSUT {
		root, err := os.MkdirTemp(baseTmp, "run-*")
		if err != nil {
			panic(err)
		}
		appDir := filepath.Join(root, "apps", "Demo.app")
		if err := writeFakeAppBundle(appDir, "com.example.demo", 1, false); err != nil {
			panic(err)
		}
		winDir := filepath.Join(root, "win")
		if err := os.MkdirAll(winDir, 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(winDir, "demo.exe"), []byte("exe-v1"), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(winDir, "driver.dll"), []byte("dll-v1"), 0o644); err != nil {
			panic(err)
		}

		linuxDir := filepath.Join(root, "linux", "usr")
		if err := os.MkdirAll(filepath.Join(linuxDir, "bin"), 0o755); err != nil {
			panic(err)
		}
		if err := os.MkdirAll(filepath.Join(linuxDir, "lib", "demo"), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(linuxDir, "bin", "demo"), []byte("elf-v1"), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(linuxDir, "lib", "demo", "libdriver.so"), []byte("so-v1"), 0o755); err != nil {
			panic(err)
		}

		stateDir := filepath.Join(root, "state")
		store, err := loadState(stateDir)
		if err != nil {
			panic(err)
		}
		return &applyStatefulSUT{
			root:        root,
			appDir:      appDir,
			winDir:      winDir,
			linuxDir:    linuxDir,
			stateDir:    stateDir,
			store:       store,
			nextVersion: 2,
		}
	}

	closeSUT := func(s *applyStatefulSUT) {
		_ = os.Chmod(s.stateDir, 0o755)
		_ = removeAllForce(s.root)
	}

	newModel := func() applyStatefulModel {
		return applyStatefulModel{
			appVer: 1,
			winFiles: map[string]string{
				"demo.exe":   "exe-v1",
				"driver.dll": "dll-v1",
			},
			linuxExe: "elf-v1",
			linuxLibs: map[string]string{
				"libdriver.so": "so-v1",
			},
			autoCheck:   true,
			rolloutSeed: -1, // synced on first check
		}
	}

	type swapRes struct {
		ver int
		err error
	}
	swapRule := stateful.StaticRule("SwapAppBundle", 4,
		homun.Custom(func(s *homun.Source) swapBundleArgs {
			return swapBundleArgs{
				SameParent: s.Draw(gen.Bool()),
				ReadOnly:   s.Draw(gen.Bool()),
				Fault: s.Draw(gen.OneOf(
					swapFaultNone,
					swapFaultNone,
					swapFaultBackupRename,
					swapFaultSwapRename,
					swapFaultBundleIDMismatch,
					swapFaultSelfSwap,
					swapFaultNestedInsideCurrent,
				)),
			}
		}),
		func(sut *applyStatefulSUT, a swapBundleArgs) swapRes {
			ver := sut.nextVersion
			sut.nextVersion++

			var newApp string
			switch a.Fault {
			case swapFaultSelfSwap:
				newApp = sut.appDir
			case swapFaultNestedInsideCurrent:
				nested := filepath.Join(sut.appDir, "Contents", "Helpers", "Demo.app")
				if err := writeFakeAppBundle(nested, "com.example.demo", ver, false); err != nil {
					return swapRes{ver: ver, err: err}
				}
				newApp = nested
			default:
				if a.SameParent {
					newApp = filepath.Join(filepath.Dir(sut.appDir), fmt.Sprintf(".new-v%d.app", ver))
					defer removeAllForce(newApp)
				} else {
					stageParent, err := os.MkdirTemp(sut.root, "stage-app-*")
					if err != nil {
						return swapRes{ver: ver, err: err}
					}
					defer removeAllForce(stageParent)
					newApp = filepath.Join(stageParent, "Demo.app")
				}
				bid := "com.example.demo"
				if a.Fault == swapFaultBundleIDMismatch {
					bid = "com.evil.other"
				}
				if err := writeFakeAppBundle(newApp, bid, ver, a.ReadOnly); err != nil {
					return swapRes{ver: ver, err: err}
				}
			}

			calls := 0
			renameFn := func(oldp, newp string) error {
				calls++
				if a.Fault == swapFaultBackupRename && calls == 1 {
					return errors.New("injected backup rename error")
				}
				if a.Fault == swapFaultSwapRename && calls == 2 {
					return errors.New("injected swap rename error")
				}
				return os.Rename(oldp, newp)
			}

			err := replaceAppBundleWithRename(sut.appDir, newApp, renameFn)
			if a.Fault == swapFaultNestedInsideCurrent {
				// Check that the nested helper inside currentApp was NOT ripped out of currentApp!
				if err == nil {
					return swapRes{ver: ver, err: nil}
				}
				if _, statErr := os.Stat(filepath.Join(sut.appDir, "Contents", "Helpers", "Demo.app")); statErr != nil {
					// Record mutation bug via sentinel error!
					_ = removeAllForce(filepath.Join(sut.appDir, "Contents", "Helpers"))
					return swapRes{ver: ver, err: fmt.Errorf("BUG_MUTATED_CURRENT_APP: %w", statErr)}
				}
				_ = removeAllForce(filepath.Join(sut.appDir, "Contents", "Helpers"))
			}
			return swapRes{ver: ver, err: err}
		},
		func(m *applyStatefulModel, a swapBundleArgs, r swapRes) error {
			m.stepCount++
			if r.err != nil && strings.Contains(r.err.Error(), "BUG_MUTATED_CURRENT_APP") {
				return r.err
			}
			if a.Fault == swapFaultNone {
				if r.err != nil {
					return fmt.Errorf("expected clean SwapAppBundle to succeed, got %v", r.err)
				}
				m.appVer = r.ver
				return nil
			}
			if r.err == nil {
				return fmt.Errorf("expected SwapAppBundle fault %v to fail, got nil", a.Fault)
			}
			return nil
		},
	)

	type portableRes struct {
		ver      int
		err      error
		oldFiles []string
	}
	portableRule := stateful.StaticRule("ReplacePortable", 4,
		homun.Custom(func(s *homun.Source) portableArgs {
			return portableArgs{
				AddNewDLL: s.Draw(gen.Bool()),
				Fault: s.Draw(gen.OneOf(
					portableFaultNone,
					portableFaultNone,
					portableFaultFailSecond,
					portableFaultMissingSrc,
					portableFaultStaleOldFile,
					portableFaultStaleOldDir,
					portableFaultDuplicateDst,
				)),
			}
		}),
		func(sut *applyStatefulSUT, a portableArgs) portableRes {
			ver := sut.nextVersion
			sut.nextVersion++

			stageDir, err := os.MkdirTemp(sut.root, "stage-win-*")
			if err != nil {
				return portableRes{ver: ver, err: err}
			}
			defer removeAllForce(stageDir)

			exeSrc := filepath.Join(stageDir, "demo.exe")
			dllSrc := filepath.Join(stageDir, "driver.dll")
			_ = os.WriteFile(exeSrc, []byte(fmt.Sprintf("exe-v%d", ver)), 0o755)
			_ = os.WriteFile(dllSrc, []byte(fmt.Sprintf("dll-v%d", ver)), 0o644)

			repls := []portableReplacement{
				{Src: exeSrc, Dst: filepath.Join(sut.winDir, "demo.exe")},
				{Src: dllSrc, Dst: filepath.Join(sut.winDir, "driver.dll")},
			}
			if a.AddNewDLL {
				extraSrc := filepath.Join(stageDir, "extra.dll")
				_ = os.WriteFile(extraSrc, []byte(fmt.Sprintf("extra-v%d", ver)), 0o644)
				repls = append(repls, portableReplacement{Src: extraSrc, Dst: filepath.Join(sut.winDir, "extra.dll")})
			}

			switch a.Fault {
			case portableFaultMissingSrc:
				repls = append(repls, portableReplacement{
					Src: filepath.Join(stageDir, "does-not-exist.dll"),
					Dst: filepath.Join(sut.winDir, "ghost.dll"),
				})
			case portableFaultStaleOldFile:
				_ = os.WriteFile(filepath.Join(sut.winDir, "demo.exe.old"), []byte("stale-old"), 0o644)
			case portableFaultStaleOldDir:
				_ = os.MkdirAll(filepath.Join(sut.winDir, "demo.exe.old", "nested"), 0o755)
			case portableFaultDuplicateDst:
				// Duplicate Dst followed by a failure on the 3rd file tests whether
				// duplicate Dst overwrites the original .old backup before rollback!
				exeSrc2 := filepath.Join(stageDir, "demo2.exe")
				_ = os.WriteFile(exeSrc2, []byte(fmt.Sprintf("exe-dup-v%d", ver)), 0o755)
				repls = []portableReplacement{
					{Src: exeSrc, Dst: filepath.Join(sut.winDir, "demo.exe")},
					{Src: exeSrc2, Dst: filepath.Join(sut.winDir, "demo.exe")},
					{Src: filepath.Join(stageDir, "missing.dll"), Dst: filepath.Join(sut.winDir, "driver.dll")},
				}
			}

			calls := 0
			installFn := func(src, dst string) error {
				calls++
				if a.Fault == portableFaultFailSecond && calls == 2 {
					return errors.New("injected portable install failure on 2nd file")
				}
				return installReplacementFile(src, dst)
			}

			oldFiles, err := replacePortableFilesWithInstaller(repls, installFn)
			// Clean up returned .old backups on success (simulating delayed helper cleanup).
			for _, f := range oldFiles {
				_ = removeAllForce(f)
			}
			_ = removeAllForce(filepath.Join(sut.winDir, "demo.exe.old"))
			return portableRes{ver: ver, err: err, oldFiles: oldFiles}
		},
		func(m *applyStatefulModel, a portableArgs, r portableRes) error {
			m.stepCount++
			switch a.Fault {
			case portableFaultNone, portableFaultStaleOldFile, portableFaultStaleOldDir:
				if r.err != nil {
					return fmt.Errorf("expected ReplacePortable(%v) to succeed, got %v", a.Fault, r.err)
				}
				m.winFiles["demo.exe"] = fmt.Sprintf("exe-v%d", r.ver)
				m.winFiles["driver.dll"] = fmt.Sprintf("dll-v%d", r.ver)
				if a.AddNewDLL {
					m.winFiles["extra.dll"] = fmt.Sprintf("extra-v%d", r.ver)
				}
			default:
				if r.err == nil {
					return fmt.Errorf("expected ReplacePortable(%v) to fail, got nil", a.Fault)
				}
			}
			return nil
		},
	)

	type linuxRes struct {
		ver int
		err error
	}
	linuxRule := stateful.StaticRule("ReplaceLinuxArchive", 4,
		homun.Custom(func(s *homun.Source) linuxArgs {
			return linuxArgs{
				AddNewLib: s.Draw(gen.Bool()),
				Fault: s.Draw(gen.OneOf(
					linuxFaultNone,
					linuxFaultNone,
					linuxFaultCopyLibFail,
					linuxFaultCopyLibPartialThenFail,
					linuxFaultReplaceBinFail,
					linuxFaultExistingLibIsSymlink,
					linuxFaultExistingLibIsDir,
				)),
			}
		}),
		func(sut *applyStatefulSUT, a linuxArgs) linuxRes {
			ver := sut.nextVersion
			sut.nextVersion++

			stageDir, err := os.MkdirTemp(sut.root, "stage-linux-*")
			if err != nil {
				return linuxRes{ver: ver, err: err}
			}
			defer removeAllForce(stageDir)

			newBin := filepath.Join(stageDir, "demo")
			newLib := filepath.Join(stageDir, "libdriver.so")
			_ = os.WriteFile(newBin, []byte(fmt.Sprintf("elf-v%d", ver)), 0o755)
			_ = os.WriteFile(newLib, []byte(fmt.Sprintf("so-v%d", ver)), 0o755)

			targetExe := filepath.Join(sut.linuxDir, "bin", "demo")
			libDst := filepath.Join(sut.linuxDir, "lib", "demo", "libdriver.so")
			libs := []portableReplacement{{Src: newLib, Dst: libDst}}
			if a.AddNewLib {
				extraSrc := filepath.Join(stageDir, "libextra.so")
				_ = os.WriteFile(extraSrc, []byte(fmt.Sprintf("extra-so-v%d", ver)), 0o755)
				libs = append(libs, portableReplacement{
					Src: extraSrc,
					Dst: filepath.Join(sut.linuxDir, "lib", "demo", "libextra.so"),
				})
			}

			// Optionally place a symlink or directory at an extra lib path and then trigger rollback!
			dirLibDst := filepath.Join(sut.linuxDir, "lib", "demo", "libweird.so")
			if a.Fault == linuxFaultExistingLibIsSymlink {
				_ = removeAllForce(dirLibDst)
				_ = os.Symlink("libdriver.so", dirLibDst)
				weirdSrc := filepath.Join(stageDir, "libweird.so")
				_ = os.WriteFile(weirdSrc, []byte("weird-new"), 0o755)
				libs = append(libs, portableReplacement{Src: weirdSrc, Dst: dirLibDst})
			} else if a.Fault == linuxFaultExistingLibIsDir {
				_ = removeAllForce(dirLibDst)
				_ = os.MkdirAll(filepath.Join(dirLibDst, "inner"), 0o755)
				weirdSrc := filepath.Join(stageDir, "libweird.so")
				_ = os.WriteFile(weirdSrc, []byte("weird-new"), 0o755)
				libs = append(libs, portableReplacement{Src: weirdSrc, Dst: dirLibDst})
			}

			copyCount := 0
			copyLibFn := func(src, dst string, mode os.FileMode) error {
				copyCount++
				if a.Fault == linuxFaultCopyLibFail && copyCount == len(libs) {
					return errors.New("injected copyLib error")
				}
				if a.Fault == linuxFaultCopyLibPartialThenFail && copyCount == len(libs) {
					// Simulate a copyLibFn that writes a partial file and returns an error.
					_ = os.WriteFile(dst, []byte("partial-garbage"), mode)
					return errors.New("injected partial copyLib error")
				}
				return copyFileAtomic(src, dst, mode)
			}
			replaceBinFn := func(tExe, nBin string) error {
				if a.Fault == linuxFaultReplaceBinFail || a.Fault == linuxFaultExistingLibIsDir || a.Fault == linuxFaultExistingLibIsSymlink {
					return errors.New("injected replaceBin error")
				}
				return replaceLinuxBinary(tExe, nBin)
			}

			err = replaceLinuxArchiveFiles(libs, targetExe, newBin, copyLibFn, replaceBinFn)
			if a.Fault == linuxFaultExistingLibIsDir {
				// Verify rollback restored dirLibDst as a directory with "inner" intact!
				fi, stErr := os.Lstat(dirLibDst)
				if stErr != nil || !fi.IsDir() {
					_ = removeAllForce(dirLibDst)
					return linuxRes{ver: ver, err: fmt.Errorf("BUG_DIR_ROLLBACK_FAILED: stat=%v isDir=%v", stErr, fi != nil && fi.IsDir())}
				}
				_ = removeAllForce(dirLibDst)
			} else if a.Fault == linuxFaultExistingLibIsSymlink {
				fi, stErr := os.Lstat(dirLibDst)
				if stErr != nil || fi.Mode()&fs.ModeSymlink == 0 {
					_ = removeAllForce(dirLibDst)
					return linuxRes{ver: ver, err: fmt.Errorf("BUG_SYMLINK_ROLLBACK_FAILED: stat=%v", stErr)}
				}
				_ = removeAllForce(dirLibDst)
			}
			return linuxRes{ver: ver, err: err}
		},
		func(m *applyStatefulModel, a linuxArgs, r linuxRes) error {
			m.stepCount++
			if r.err != nil && (strings.Contains(r.err.Error(), "BUG_DIR_ROLLBACK_FAILED") || strings.Contains(r.err.Error(), "BUG_SYMLINK_ROLLBACK_FAILED")) {
				return r.err
			}
			if a.Fault == linuxFaultNone {
				if r.err != nil {
					return fmt.Errorf("expected ReplaceLinuxArchive to succeed, got %v", r.err)
				}
				m.linuxExe = fmt.Sprintf("elf-v%d", r.ver)
				m.linuxLibs["libdriver.so"] = fmt.Sprintf("so-v%d", r.ver)
				if a.AddNewLib {
					m.linuxLibs["libextra.so"] = fmt.Sprintf("extra-so-v%d", r.ver)
				}
				return nil
			}
			if r.err == nil {
				return fmt.Errorf("expected ReplaceLinuxArchive(%v) to fail, got nil", a.Fault)
			}
			return nil
		},
	)

	type stateRes struct {
		err      error
		reloaded *persistentState
	}
	stateRule := stateful.StaticRule("StateStoreOp", 4,
		homun.Custom(func(s *homun.Source) stateOpArgs {
			return stateOpArgs{
				Kind: s.Draw(gen.OneOf(
					stateOpSkip,
					stateOpAutoCheck,
					stateOpLastCheck,
					stateOpRolloutSeed,
					stateOpCorruptAndReload,
					stateOpReadOnlyDirFail,
				)),
				StrVal:   s.Draw(gen.OneOf("", "1.2.0", "2.0.0-beta.1", "3.0.0")),
				BoolVal:  s.Draw(gen.Bool()),
				FloatVal: s.Draw(gen.OneOf(0.0, 0.25, 0.5, 0.999, -0.5, 1.5, math.NaN(), math.Inf(1))),
				CorruptRaw: s.Draw(gen.OneOf(
					"{bad json",
					"",
					`{"rollout_seed": -5, "has_rollout_seed": true}`,
					`{"rollout_seed": 2.0, "has_rollout_seed": true}`,
					`{"skipped_version": "9.9.9", "has_rollout_seed": false}`,
				)),
			}
		}),
		func(sut *applyStatefulSUT, a stateOpArgs) stateRes {
			switch a.Kind {
			case stateOpSkip:
				return stateRes{err: sut.store.setSkippedVersion(a.StrVal)}
			case stateOpAutoCheck:
				return stateRes{err: sut.store.setAutoCheck(a.BoolVal)}
			case stateOpLastCheck:
				ts := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
				return stateRes{err: sut.store.setLastCheck(ts)}
			case stateOpRolloutSeed:
				return stateRes{err: sut.store.setRolloutSeed(a.FloatVal)}
			case stateOpCorruptAndReload:
				_ = os.MkdirAll(sut.stateDir, 0o750)
				_ = os.WriteFile(filepath.Join(sut.stateDir, stateFileName), []byte(a.CorruptRaw), 0o600)
				ns, err := loadState(sut.stateDir)
				if err != nil {
					return stateRes{err: err}
				}
				sut.store = ns
				cp := ns.state
				return stateRes{reloaded: &cp}
			case stateOpReadOnlyDirFail:
				// Make stateDir read-only (on non-root POSIX) to inject a saveLocked failure,
				// then restore permissions and verify in-memory vs disk consistency!
				if runtime.GOOS == "windows" || os.Geteuid() == 0 {
					return stateRes{}
				}
				_ = os.Chmod(sut.stateDir, 0o500)
				err := sut.store.setSkippedVersion("should-not-persist")
				_ = os.Chmod(sut.stateDir, 0o750)
				return stateRes{err: err}
			}
			return stateRes{}
		},
		func(m *applyStatefulModel, a stateOpArgs, r stateRes) error {
			m.stepCount++
			switch a.Kind {
			case stateOpSkip:
				if r.err != nil {
					return fmt.Errorf("setSkippedVersion failed: %v", r.err)
				}
				m.skipped = a.StrVal
			case stateOpAutoCheck:
				if r.err != nil {
					return fmt.Errorf("setAutoCheck failed: %v", r.err)
				}
				m.autoCheck = a.BoolVal
			case stateOpLastCheck:
				if r.err != nil {
					return fmt.Errorf("setLastCheck failed: %v", r.err)
				}
				m.lastCheck = time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
			case stateOpRolloutSeed:
				if math.IsNaN(a.FloatVal) || math.IsInf(a.FloatVal, 0) {
					if r.err == nil {
						return fmt.Errorf("setRolloutSeed(%v) unexpectedly succeeded", a.FloatVal)
					}
					return nil
				}
				if r.err != nil {
					return fmt.Errorf("setRolloutSeed(%v) failed: %v", a.FloatVal, r.err)
				}
				if a.FloatVal >= 0 && a.FloatVal < 1 {
					m.rolloutSeed = a.FloatVal
				} else {
					m.rolloutSeed = -1
				}
			case stateOpCorruptAndReload:
				if r.err != nil {
					return fmt.Errorf("loadState after corruption failed: %v", r.err)
				}
				if r.reloaded == nil || !r.reloaded.HasRolloutSeed || math.IsNaN(r.reloaded.RolloutSeed) || r.reloaded.RolloutSeed < 0 || r.reloaded.RolloutSeed >= 1 {
					return fmt.Errorf("loadState returned invalid rollout seed: %+v", r.reloaded)
				}
				m.skipped = r.reloaded.SkippedVersion
				if r.reloaded.AutoCheck == nil {
					m.autoCheck = true
				} else {
					m.autoCheck = *r.reloaded.AutoCheck
				}
				m.lastCheck = r.reloaded.LastCheck
				m.rolloutSeed = r.reloaded.RolloutSeed
			case stateOpReadOnlyDirFail:
				if runtime.GOOS != "windows" && os.Geteuid() != 0 && r.err == nil {
					return errors.New("expected setSkippedVersion on read-only stateDir to fail")
				}
			}
			return nil
		},
	)

	checkInvariant := func(sut *applyStatefulSUT, m applyStatefulModel) error {
		// 1. macOS .app bundle completely intact & no leaked .staging-*/.backup-* dirs.
		if err := verifyAppBundleIntact(sut.appDir, m.appVer); err != nil {
			return err
		}
		appParentEntries, err := os.ReadDir(filepath.Dir(sut.appDir))
		if err != nil {
			return err
		}
		for _, e := range appParentEntries {
			if strings.Contains(e.Name(), ".staging-") || strings.Contains(e.Name(), ".backup-") {
				return fmt.Errorf("leaked staging/backup dir in apps parent: %s", e.Name())
			}
		}

		// 2. Windows portable directory matches model exactly (no half-updated files, no leaked newly-created files).
		winEntries, err := os.ReadDir(sut.winDir)
		if err != nil {
			return err
		}
		gotWin := make(map[string]string, len(winEntries))
		for _, e := range winEntries {
			if strings.Contains(e.Name(), ".old") {
				continue
			}
			data, rErr := os.ReadFile(filepath.Join(sut.winDir, e.Name()))
			if rErr != nil {
				return fmt.Errorf("reading win file %s: %w", e.Name(), rErr)
			}
			gotWin[e.Name()] = string(data)
		}
		if !maps.Equal(gotWin, m.winFiles) {
			return fmt.Errorf("win portable files mismatch:\n got=%v\nwant=%v", gotWin, m.winFiles)
		}

		// 3. Linux exe + bundled libs match model exactly & zero leaked .old-*/.new-* files!
		gotExe, err := os.ReadFile(filepath.Join(sut.linuxDir, "bin", "demo"))
		if err != nil {
			return fmt.Errorf("reading linux exe: %w", err)
		}
		if string(gotExe) != m.linuxExe {
			return fmt.Errorf("linux exe mismatch: got %q want %q", gotExe, m.linuxExe)
		}
		binEntries, err := os.ReadDir(filepath.Join(sut.linuxDir, "bin"))
		if err != nil {
			return err
		}
		for _, e := range binEntries {
			if strings.Contains(e.Name(), ".new-") {
				return fmt.Errorf("leaked linux staging binary: %s", e.Name())
			}
		}
		libDir := filepath.Join(sut.linuxDir, "lib", "demo")
		libEntries, err := os.ReadDir(libDir)
		if err != nil {
			return err
		}
		gotLibs := make(map[string]string, len(libEntries))
		for _, e := range libEntries {
			if strings.Contains(e.Name(), ".old-") {
				return fmt.Errorf("leaked linux backup lib: %s", e.Name())
			}
			data, rErr := os.ReadFile(filepath.Join(libDir, e.Name()))
			if rErr != nil {
				return fmt.Errorf("reading linux lib %s: %w", e.Name(), rErr)
			}
			gotLibs[e.Name()] = string(data)
		}
		if !maps.Equal(gotLibs, m.linuxLibs) {
			return fmt.Errorf("linux libs mismatch:\n got=%v\nwant=%v", gotLibs, m.linuxLibs)
		}

		// 4. StateStore in-memory MUST match model AND must not hold NaN/Inf rolloutSeed,
		// AND reloading from disk must match in-memory skipped/autoCheck/lastCheck!
		if got := sut.store.skippedVersion(); got != m.skipped {
			return fmt.Errorf("in-memory skippedVersion=%q != model=%q", got, m.skipped)
		}
		if got := sut.store.autoCheck(); got != m.autoCheck {
			return fmt.Errorf("in-memory autoCheck=%v != model=%v", got, m.autoCheck)
		}
		if seed := sut.store.rolloutSeed(); math.IsNaN(seed) || math.IsInf(seed, 0) {
			return fmt.Errorf("in-memory rolloutSeed corrupted to %v", seed)
		}
		reloaded, err := loadState(sut.stateDir)
		if err != nil {
			return fmt.Errorf("reload stateStore: %w", err)
		}
		if reloaded.skippedVersion() != sut.store.skippedVersion() {
			return fmt.Errorf("stateStore in-memory/disk drift: mem.skipped=%q disk.skipped=%q",
				sut.store.skippedVersion(), reloaded.skippedVersion())
		}
		if reloaded.autoCheck() != sut.store.autoCheck() {
			return fmt.Errorf("stateStore in-memory/disk drift: mem.autoCheck=%v disk.autoCheck=%v",
				sut.store.autoCheck(), reloaded.autoCheck())
		}
		return nil
	}

	stateful.Property(stateful.Config[*applyStatefulSUT, applyStatefulModel]{
		NewSUT:         newSUT,
		CloseSUT:       closeSUT,
		NewModel:       newModel,
		Actions:        []stateful.ActionSpec[*applyStatefulSUT, applyStatefulModel]{swapRule, portableRule, linuxRule, stateRule},
		CheckInvariant: checkInvariant,
		MaxSteps:       10,
	})(t)
}

func TestApplyStatefulHomun(t *testing.T) {
	homun.Check(t, runApplyStateful,
		homun.WithPropID("ship_updater_apply_stateful"),
		homun.WithSwarm(),
		homun.WithChecks(35),
	)
}

func FuzzApplyStatefulHomun(f *testing.F) {
	homun.Fuzz(f, runApplyStateful,
		homun.WithPropID("ship_updater_apply_stateful"),
	)
}

func TestPosixBackslashSymlinkEscapeRegression(t *testing.T) {
	// Shrunk token: HOMUN_REPLAY=v1:1105d69f:12:a49a855db6cf4b8c:000300010105000000000000
	// On POSIX, `\` is a literal filename character, so `foo\bar/../../..` traverses
	// 3 levels up after only 1 descent (escaping root from depth 1).
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "evil.zip")
	err := buildAdvZip(zipPath, []advArchiveEntry{
		{Kind: advSymlink, Name: "a/b.txt", LinkTarget: `foo\bar/../../..`, Mode: 0o644},
	}, -1)
	if err != nil {
		t.Fatalf("buildAdvZip: %v", err)
	}
	if err := extractZipSafe(zipPath, filepath.Join(dir, "out-zip")); err == nil {
		t.Fatalf("extractZipSafe accepted POSIX backslash symlink escape")
	}

	tgzPath := filepath.Join(dir, "evil.tar.gz")
	err = buildAdvTarGz(tgzPath, []advArchiveEntry{
		{Kind: advSymlink, Name: "a/b.txt", LinkTarget: `foo\bar/../../..`, Mode: 0o644},
	}, -1)
	if err != nil {
		t.Fatalf("buildAdvTarGz: %v", err)
	}
	if err := extractTarGzSafe(tgzPath, filepath.Join(dir, "out-tgz")); err == nil {
		t.Fatalf("extractTarGzSafe accepted POSIX backslash symlink escape")
	}
}

// A link sorts before the directory it points into, which the archive leaves
// without the owner's x: the audit once followed the link before opening it.
func TestAuditExtractedOpensDirectoriesFirst(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "a.zip")
	err := buildAdvZip(zipPath, []advArchiveEntry{
		{Kind: advDir, Name: "dir/", Mode: 0o644},
		{Kind: advSymlink, Name: "app", LinkTarget: "dir/sub/file.bin", Mode: 0o644},
	}, -1)
	if err != nil {
		t.Fatalf("buildAdvZip: %v", err)
	}
	out := filepath.Join(dir, "out")
	defer removeAllForce(out)
	if err := extractZipSafe(zipPath, out); err != nil {
		t.Fatalf("extractZipSafe: %v", err)
	}
	if _, err := auditExtracted(out); err != nil {
		t.Fatalf("auditExtracted: %v", err)
	}
}

func TestApplyStatefulRegressions(t *testing.T) {
	tokens := []struct {
		name  string
		token string
	}{
		{"nested_app_bundle_swap", "v1:90b0646b:5:80d120e9bec48ce1:0100000006"},
		{"linux_hardlink_backup_leak", "v1:90b0646b:4:3c5412c567abc3c0:01020002"},
		{"linux_dir_rollback_enotdir", "v1:90b0646b:4:3c5412c567abc3c0:01020006"},
		{"portable_duplicate_dst_brick", "v1:90b0646b:4:3c5412c567abc3c0:01010006"},
		{"state_store_save_fail_drift", "v1:90b0646b:7:5351c6fe7e45cb43:01030500000000"},
		{"linux_inplace_partial_write_backup", "v1:90b0646b:4:3c5412c567abc3c0:01020003"},
	}
	for _, tc := range tokens {
		t.Run(tc.name, func(t *testing.T) {
			homun.Replay(t, tc.token, runApplyStateful, homun.WithPropID("ship_updater_apply_stateful"))
		})
	}
}
