package installer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Progress reports installation or uninstallation progress to the UI or CLI.
type Progress struct {
	Fraction float64 // 0.0 to 1.0
	Message  string
}

// InstallOptions controls where and how a payload is installed.
type InstallOptions struct {
	InstallDir        string
	StartMenuShortcut bool
	DesktopShortcut   bool
}

// InstallManifest records the exact files, shortcuts, environment variables,
// PATH entries, and Windows Registry values placed by Install so Uninstall
// removes only what belongs to this application.
type InstallManifest struct {
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	Version   string                  `json:"version"`
	Files     []string                `json:"files"`
	Shortcuts []string                `json:"shortcuts,omitempty"`
	Env       []ManifestEnvEntry      `json:"env,omitempty"`
	Path      []ManifestPathEntry     `json:"path,omitempty"`
	Registry  []ManifestRegistryEntry `json:"registry,omitempty"`
}

// installTx tracks active installation/uninstallation state so hook helpers
// on Context (WriteFile, TrackFile, TrackShortcut, CreateShortcut, SetEnv,
// AddToPath, SetRegistry*, ReportProgress) participate in atomic rollback and
// manifest recording.
type installTx struct {
	absDir           string
	backend          Backend
	report           func(float64, string)
	installedRel     *[]string
	createdFiles     *[]string
	backupFiles      *[]string
	createdShortcuts *[]string
	envEntries       *[]ManifestEnvEntry
	pathEntries      *[]ManifestPathEntry
	regEntries       *[]ManifestRegistryEntry
	rollbackFns      *[]func()
}

// Install extracts payload into opts.InstallDir, copies the running installer
// binary as Uninstall.exe, creates requested shortcuts, writes the install
// manifest, and registers the Windows Uninstall entry. If extraction fails
// partway through, newly written files are rolled back cleanly.
func Install(ctx context.Context, payload *Payload, opts InstallOptions, b Backend, onProgress func(Progress)) error {
	return install(ctx, payload, opts, b, nil, onProgress)
}

func install(ctx context.Context, payload *Payload, opts InstallOptions, b Backend, ic *Context, onProgress func(Progress)) error {
	if payload == nil {
		return errors.New("installer: nil payload")
	}
	if err := validateMetadata(payload.Meta); err != nil {
		return err
	}
	if b == nil {
		b = defaultBackend()
	}
	report := func(f float64, msg string) {
		if onProgress != nil {
			onProgress(Progress{Fraction: f, Message: msg})
		}
	}

	installDir := strings.TrimSpace(opts.InstallDir)
	if installDir == "" {
		return errors.New("install directory cannot be empty")
	}
	absDir, err := filepath.Abs(installDir)
	if err != nil {
		return fmt.Errorf("invalid install directory %q: %w", installDir, err)
	}
	if err := mkdirAllSync(absDir, 0o755); err != nil {
		return fmt.Errorf("creating install directory %s: %w", absDir, err)
	}

	type stagedFile struct {
		tmpName string
		dst     string
		relPath string
		existed bool
		size    int64
	}
	var staged []stagedFile
	var createdFiles []string
	var backupFiles []string
	var createdShortcuts []string
	var installedRel []string
	var envEntries []ManifestEnvEntry
	var pathEntries []ManifestPathEntry
	var regEntries []ManifestRegistryEntry
	var rollbackFns []func()
	rollback := func() {
		for i := len(rollbackFns) - 1; i >= 0; i-- {
			rollbackFns[i]()
		}
		for _, s := range createdShortcuts {
			_ = b.RemoveShortcut(s)
		}
		for i := len(createdFiles) - 1; i >= 0; i-- {
			p := createdFiles[i]
			_ = os.Remove(p)
			_ = syncDir(filepath.Dir(p))
		}
		for i := len(staged) - 1; i >= 0; i-- {
			if staged[i].tmpName != "" {
				_ = os.Remove(staged[i].tmpName)
				_ = syncDir(filepath.Dir(staged[i].tmpName))
				staged[i].tmpName = ""
			}
		}
	}

	if ic != nil {
		ic.beginTx(&installTx{
			absDir:           absDir,
			backend:          b,
			report:           report,
			installedRel:     &installedRel,
			createdFiles:     &createdFiles,
			backupFiles:      &backupFiles,
			createdShortcuts: &createdShortcuts,
			envEntries:       &envEntries,
			pathEntries:      &pathEntries,
			regEntries:       &regEntries,
			rollbackFns:      &rollbackFns,
		})
		defer ic.endTx()
	}

	previewPause := func() error {
		if ic == nil || !ic.isPreview || !ic.hasPost() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(60 * time.Millisecond):
			return nil
		}
	}

	report(0.05, "Preparing installation…")
	if err := previewPause(); err != nil {
		rollback()
		return err
	}

	if ic != nil && ic.app != nil && ic.app.BeforeInstall != nil {
		if err := ic.app.BeforeInstall(ic); err != nil {
			rollback()
			return err
		}
	}

	var writtenBytes int64
	totalBytes := max(payload.TotalBytes, 1)

	// Phase 1: stage all payload files and Uninstall.exe into synced temp files
	// before modifying any existing file in installDir.
	for _, f := range payload.Files {
		if err := ctx.Err(); err != nil {
			rollback()
			return err
		}
		dst := filepath.Join(absDir, filepath.FromSlash(f.RelPath))
		if !validRelPath(f.RelPath) || !isSubpath(absDir, dst) {
			rollback()
			return fmt.Errorf("file %q escapes install directory", f.RelPath)
		}
		if err := checkNoSymlinkPath(absDir, dst); err != nil {
			rollback()
			return err
		}
		report(0.05+0.60*float64(writtenBytes)/float64(totalBytes), "Installing "+f.RelPath+"…")
		tmpName, err := writeFileToTemp(dst, f.Data, 0o755)
		if err != nil {
			rollback()
			return fmt.Errorf("writing %s: %w (close %s if it is currently running and try again)", f.RelPath, err, payload.Meta.Name)
		}
		staged = append(staged, stagedFile{
			tmpName: tmpName,
			dst:     dst,
			relPath: f.RelPath,
			existed: fileExistsNoFollow(dst),
			size:    int64(len(f.Data)),
		})
		writtenBytes += int64(len(f.Data))
		if err := previewPause(); err != nil {
			rollback()
			return err
		}
	}

	// Stage this installer binary as Uninstall.exe inside the install directory.
	uninstallDst := filepath.Join(absDir, uninstallerExe)
	var uninstallBytes int64
	if selfExe, err := b.SelfExe(); err == nil && selfExe != "" && !samePath(selfExe, uninstallDst) {
		if err := checkNoSymlinkPath(absDir, uninstallDst); err != nil {
			rollback()
			return err
		}
		report(0.70, "Writing uninstaller…")
		tmpName, n, err := copyFileToTemp(selfExe, uninstallDst, 0o755)
		if err != nil {
			rollback()
			return fmt.Errorf("writing %s: %w", uninstallerExe, err)
		}
		staged = append(staged, stagedFile{
			tmpName: tmpName,
			dst:     uninstallDst,
			relPath: uninstallerExe,
			existed: fileExistsNoFollow(uninstallDst),
			size:    n,
		})
		uninstallBytes = n
	}

	// Phase 2: commit staged files into place, renaming overwritten files aside
	// into sibling backup files on disk so arbitrarily large binaries (>32 MiB)
	// and locked Windows executables roll back atomically without RAM limits.
	for i := range staged {
		if err := ctx.Err(); err != nil {
			rollback()
			return err
		}
		sf := &staged[i]
		if err := checkNoSymlinkPath(absDir, sf.dst); err != nil {
			rollback()
			return err
		}
		var bakPath string
		if fi, statErr := os.Lstat(sf.dst); statErr == nil {
			if !fi.Mode().IsRegular() {
				rollback()
				return fmt.Errorf("installer: refusing to overwrite non-regular path %q", sf.relPath)
			}
			sf.existed = true
			bakPath = siblingBackupPath(sf.dst)
			if err := renameAtomicReplace(ctx, sf.dst, bakPath); err != nil {
				rollback()
				return fmt.Errorf("backing up %s: %w (close %s if it is currently running and try again)", sf.relPath, err, payload.Meta.Name)
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			rollback()
			return fmt.Errorf("checking %s: %w", sf.relPath, statErr)
		}
		if err := renameAtomicReplace(ctx, sf.tmpName, sf.dst); err != nil {
			if bakPath != "" {
				_ = os.Rename(bakPath, sf.dst)
			}
			rollback()
			return fmt.Errorf("writing %s: %w (close %s if it is currently running and try again)", sf.relPath, err, payload.Meta.Name)
		}
		sf.tmpName = ""
		if !sf.existed {
			createdFiles = append(createdFiles, sf.dst)
		} else if bakPath != "" {
			backupFiles = append(backupFiles, bakPath)
			dstCopy, bakCopy := sf.dst, bakPath
			rollbackFns = append(rollbackFns, func() {
				_ = renameAtomicReplace(context.Background(), bakCopy, dstCopy)
				_ = syncDir(filepath.Dir(dstCopy))
			})
		}
		if err := syncDir(filepath.Dir(sf.dst)); err != nil {
			rollback()
			return fmt.Errorf("syncing %s: %w", sf.relPath, err)
		}
		installedRel = appendUnique(installedRel, sf.relPath)
	}

	exePath := filepath.Join(absDir, filepath.FromSlash(payload.Meta.Executable))
	desc := payload.Meta.Description
	if desc == "" {
		desc = payload.Meta.Name
	}

	report(0.85, "Creating shortcuts…")
	if err := previewPause(); err != nil {
		rollback()
		return err
	}
	if opts.StartMenuShortcut {
		if dir := b.StartMenuDir(payload.Meta.NormalizedScope()); dir != "" {
			lnk := filepath.Join(dir, payload.Meta.Name+".lnk")
			if err := b.CreateShortcut(lnk, exePath, absDir, desc, exePath); err != nil {
				rollback()
				return fmt.Errorf("creating Start Menu shortcut: %w", err)
			}
			createdShortcuts = appendUnique(createdShortcuts, lnk)
		}
	}
	if opts.DesktopShortcut {
		if dir := b.DesktopDir(payload.Meta.NormalizedScope()); dir != "" {
			lnk := filepath.Join(dir, payload.Meta.Name+".lnk")
			if err := b.CreateShortcut(lnk, exePath, absDir, desc, exePath); err != nil {
				rollback()
				return fmt.Errorf("creating Desktop shortcut: %w", err)
			}
			createdShortcuts = appendUnique(createdShortcuts, lnk)
		}
	}

	// Apply declarative WindowsConfig PATH, environment variables, and registry entries.
	if ic != nil && ic.app != nil {
		if err := applyDeclarativeWindowsConfig(ic, payload.Meta, absDir, exePath); err != nil {
			rollback()
			return err
		}
	}

	if ic != nil && ic.app != nil && ic.app.AfterInstall != nil {
		report(0.90, "Running post-install tasks…")
		if err := ic.app.AfterInstall(ic); err != nil {
			rollback()
			return err
		}
	}

	// Preserve validated tracked files, shortcuts, PATH, environment, and
	// registry entries from an earlier manifest for this same application so
	// upgrades keep clean uninstall tracking without trusting tampered paths.
	mfPath := filepath.Join(absDir, manifestName)
	if err := checkNoSymlinkPath(absDir, mfPath); err != nil {
		rollback()
		return err
	}
	prevMfRaw, prevMfErr := os.ReadFile(mfPath)
	manifestShortcuts := slices.Clone(createdShortcuts)
	scope := payload.Meta.NormalizedScope()
	if prevMfErr == nil {
		var prev InstallManifest
		if json.Unmarshal(prevMfRaw, &prev) == nil && prev.ID == payload.Meta.ID {
			for _, pf := range prev.Files {
				if validRelPath(pf) {
					installedRel = appendUnique(installedRel, pf)
				}
			}
			for _, ps := range prev.Shortcuts {
				if isAllowedShortcutPath(ps, payload.Meta, b) {
					manifestShortcuts = appendUnique(manifestShortcuts, ps)
				}
			}
			for _, pe := range prev.Path {
				if isAllowedManifestPath(pe, scope) {
					pathEntries = appendPathUnique(pathEntries, pe)
				}
			}
			for _, ee := range prev.Env {
				if isAllowedManifestEnv(ee, scope) {
					envEntries = appendEnvUnique(envEntries, ee)
				}
			}
			for _, re := range prev.Registry {
				if isAllowedManifestRegistry(re, scope) {
					regEntries = appendRegUnique(regEntries, re)
				}
			}
		}
	}

	// Persist manifest after declarative settings and AfterInstall so extra
	// files, shortcuts, env vars, PATH entries, and registry entries are
	// recorded for clean Uninstall.
	mf := InstallManifest{
		ID:        payload.Meta.ID,
		Name:      payload.Meta.Name,
		Version:   payload.Meta.Version,
		Files:     installedRel,
		Shortcuts: manifestShortcuts,
		Env:       envEntries,
		Path:      pathEntries,
		Registry:  regEntries,
	}
	mfBytes, err := json.MarshalIndent(mf, "", "  ")
	if err != nil {
		rollback()
		return err
	}
	if err := writeFileAtomic(ctx, mfPath, mfBytes, 0o644); err != nil {
		rollback()
		return fmt.Errorf("writing %s: %w", manifestName, err)
	}
	if prevMfErr == nil {
		saved := prevMfRaw
		rollbackFns = append(rollbackFns, func() {
			_ = writeFileAtomic(context.Background(), mfPath, saved, 0o644)
		})
	} else if errors.Is(prevMfErr, os.ErrNotExist) {
		createdFiles = append(createdFiles, mfPath)
	}

	report(0.95, "Registering application…")
	if err := previewPause(); err != nil {
		rollback()
		return err
	}
	sizeKB := uint32((payload.TotalBytes + uninstallBytes + int64(len(mfBytes)) + 1023) / 1024)
	if sizeKB == 0 {
		sizeKB = 1
	}
	entry := UninstallEntry{
		Meta:              payload.Meta,
		InstallDir:        absDir,
		ExecutablePath:    exePath,
		UninstallExePath:  uninstallDst,
		EstimatedSizeKB:   sizeKB,
		UninstallCommand:  fmt.Sprintf(`"%s" --uninstall`, uninstallDst),
		QuietUninstallCmd: fmt.Sprintf(`"%s" --uninstall --silent`, uninstallDst),
	}
	if err := b.WriteUninstallEntry(entry); err != nil {
		rollback()
		return err
	}
	for _, bak := range backupFiles {
		if err := os.Remove(bak); err != nil && !errors.Is(err, os.ErrNotExist) {
			b.ScheduleTempDelete(bak)
		} else {
			_ = syncDir(filepath.Dir(bak))
		}
	}
	b.NotifyShell()

	report(1.0, "Installation complete.")
	return nil
}

// Uninstall removes the files and shortcuts recorded in install-manifest.json
// (falling back to the app executable and Uninstall.exe), removes empty
// directories, and deletes the Windows Uninstall registry entry. Unrelated
// user files inside installDir are preserved.
func Uninstall(ctx context.Context, meta Metadata, installDir string, b Backend, onProgress func(Progress)) error {
	return uninstall(ctx, meta, installDir, b, nil, onProgress)
}

func uninstall(ctx context.Context, meta Metadata, installDir string, b Backend, ic *Context, onProgress func(Progress)) error {
	if b == nil {
		b = defaultBackend()
	}
	report := func(f float64, msg string) {
		if onProgress != nil {
			onProgress(Progress{Fraction: f, Message: msg})
		}
	}

	absDir, err := filepath.Abs(strings.TrimSpace(installDir))
	if err != nil {
		return fmt.Errorf("invalid install directory %q: %w", installDir, err)
	}

	if ic != nil {
		ic.beginTx(&installTx{
			absDir:  absDir,
			backend: b,
			report:  report,
		})
		defer ic.endTx()
	}

	report(0.1, "Reading install manifest…")
	mfPath := filepath.Join(absDir, manifestName)
	var mf InstallManifest
	hasManifest := false
	if err := checkNoSymlinkPath(absDir, mfPath); err == nil {
		if data, err := os.ReadFile(mfPath); err == nil {
			if err := json.Unmarshal(data, &mf); err != nil {
				// Discard any partially decoded manifest fields on corrupt JSON.
				mf = InstallManifest{}
			} else if mf.ID != "" && meta.ID != "" && mf.ID != meta.ID {
				// Never act on a manifest belonging to a different application.
				mf = InstallManifest{}
			} else {
				hasManifest = true
			}
		}
	}
	scope := meta.NormalizedScope()
	if len(mf.Files) == 0 {
		mf.Files = []string{meta.Executable, uninstallerExe}
	}
	if !hasManifest && validMetaName(meta.Name) {
		if d := b.StartMenuDir(scope); d != "" {
			mf.Shortcuts = append(mf.Shortcuts, filepath.Join(d, meta.Name+".lnk"))
		}
		if d := b.DesktopDir(scope); d != "" {
			mf.Shortcuts = append(mf.Shortcuts, filepath.Join(d, meta.Name+".lnk"))
		}
	}

	if ic != nil && ic.app != nil && ic.app.BeforeUninstall != nil {
		report(0.18, "Running pre-uninstall tasks…")
		if err := ic.app.BeforeUninstall(ic); err != nil {
			return err
		}
	}

	report(0.25, "Removing shortcuts…")
	for _, s := range mf.Shortcuts {
		if isAllowedShortcutPath(s, meta, b) {
			_ = b.RemoveShortcut(s)
		}
	}

	selfExe, _ := b.SelfExe()
	dirs := map[string]struct{}{}
	total := max(len(mf.Files), 1)
	for i, rel := range mf.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validRelPath(filepath.ToSlash(rel)) {
			continue
		}
		p := filepath.Join(absDir, filepath.FromSlash(rel))
		if !isSubpath(absDir, p) {
			continue
		}
		// Never follow directory symlinks inside installDir during uninstall.
		if err := checkNoSymlinkAncestors(absDir, p); err != nil {
			continue
		}
		report(0.25+0.55*float64(i)/float64(total), "Removing "+rel+"…")
		if selfExe != "" && samePath(selfExe, p) {
			continue
		}
		if err := removeWithRetry(ctx, p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("removing %s: %w (close %s if it is currently running and try again)", rel, err, meta.Name)
		}
		for parent := filepath.Dir(p); parent != absDir && isSubpath(absDir, parent); parent = filepath.Dir(parent) {
			dirs[parent] = struct{}{}
		}
	}
	if checkNoSymlinkAncestors(absDir, mfPath) == nil {
		_ = os.Remove(mfPath)
	}

	// Remove empty subdirectories deepest-first, then installDir itself if empty.
	dirList := make([]string, 0, len(dirs))
	for d := range dirs {
		dirList = append(dirList, d)
	}
	slices.SortFunc(dirList, func(a, b string) int { return len(b) - len(a) })
	for _, d := range dirList {
		if checkNoSymlinkPath(absDir, d) != nil {
			continue
		}
		if err := os.Remove(d); err != nil && !errors.Is(err, os.ErrNotExist) {
			_ = syncDir(d)
		}
	}
	if err := os.Remove(absDir); err == nil {
		_ = syncDir(filepath.Dir(absDir))
	} else if !errors.Is(err, os.ErrNotExist) {
		_ = syncDir(absDir)
	}

	report(0.86, "Removing environment and registry entries…")
	for i := len(mf.Path) - 1; i >= 0; i-- {
		if isAllowedManifestPath(mf.Path[i], scope) {
			_ = b.RemoveFromPath(mf.Path[i].Scope, mf.Path[i].Dir)
		}
	}
	for i := len(mf.Env) - 1; i >= 0; i-- {
		if isAllowedManifestEnv(mf.Env[i], scope) {
			_ = b.DeleteEnv(mf.Env[i].Scope, mf.Env[i].Name)
		}
	}
	for i := len(mf.Registry) - 1; i >= 0; i-- {
		re := mf.Registry[i]
		if !isAllowedManifestRegistry(re, scope) {
			continue
		}
		_ = b.DeleteRegistryValue(re.Root, re.Key, re.Name)
		if re.DeleteKey {
			_ = b.DeleteRegistryKey(re.Root, re.Key, true)
		}
	}

	report(0.90, "Removing registration…")
	if err := b.DeleteUninstallEntry(meta); err != nil {
		return err
	}
	b.NotifyShell()

	if ic != nil && ic.app != nil && ic.app.AfterUninstall != nil {
		report(0.95, "Finalizing uninstall…")
		if err := ic.app.AfterUninstall(ic); err != nil {
			return err
		}
	}

	report(1.0, "Uninstall complete.")
	return nil
}

func applyDeclarativeWindowsConfig(ic *Context, meta Metadata, absDir, exePath string) error {
	wc := ic.app.Windows
	if wc.AddToPath {
		if err := ic.AddToPath(absDir); err != nil {
			return err
		}
	}
	if len(wc.Env) > 0 {
		keys := make([]string, 0, len(wc.Env))
		for k := range wc.Env {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			val := expandInstallTokens(wc.Env[k], meta, absDir, exePath)
			if err := ic.SetEnv(k, val); err != nil {
				return err
			}
		}
	}
	for _, entry := range wc.Registry {
		root := entry.Root
		if root == "" {
			root = defaultRegistryRoot(meta.NormalizedScope())
		}
		val := expandRegistryValue(entry.Value, meta, absDir, exePath)
		if err := ic.SetRegistryValue(root, entry.Key, entry.Name, val); err != nil {
			return err
		}
	}
	return nil
}

func appendUnique(list []string, v string) []string {
	if slices.Contains(list, v) {
		return list
	}
	return append(list, v)
}

func isSubpath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// checkNoSymlinkPath verifies that target is strictly inside root and that no
// existing component beneath root along target (including target itself) is a
// symlink or junction, preventing symlink-based writes outside installDir.
func checkNoSymlinkPath(root, target string) error {
	return checkSymlinkContainment(root, target, true)
}

// checkNoSymlinkAncestors verifies that target is strictly inside root and that
// no existing parent directory beneath root is a symlink or junction.
func checkNoSymlinkAncestors(root, target string) error {
	return checkSymlinkContainment(root, target, false)
}

func checkSymlinkContainment(root, target string, rejectLeafSymlink bool) error {
	if !isSubpath(root, target) {
		return fmt.Errorf("installer: path %q escapes root %q", target, root)
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("installer: resolving root %q: %w", root, err)
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return err
	}
	parts := strings.Split(rel, string(filepath.Separator))
	cur := root
	deepestExisting := root
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		isLeaf := i == len(parts)-1
		fi, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			if !isLeaf || rejectLeafSymlink {
				return fmt.Errorf("installer: refusing to follow symlink %q", cur)
			}
			break
		}
		if !isLeaf && !fi.IsDir() {
			return fmt.Errorf("installer: parent path %q is not a directory", cur)
		}
		deepestExisting = cur
	}
	resolved, err := filepath.EvalSymlinks(deepestExisting)
	if err != nil {
		return err
	}
	if resolved != realRoot && !isSubpath(realRoot, resolved) {
		return fmt.Errorf("installer: resolved path %q escapes root %q", resolved, realRoot)
	}
	return nil
}

func siblingBackupPath(dst string) string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return dst + ".ggui-bak-" + hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("%s.ggui-bak-%d", dst, time.Now().UnixNano())
}

func fileExistsNoFollow(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func isAllowedShortcutPath(lnkPath string, meta Metadata, b Backend) bool {
	s := strings.TrimSpace(lnkPath)
	if s == "" || strings.ContainsAny(s, "\x00\r\n") {
		return false
	}
	if !strings.EqualFold(filepath.Ext(s), ".lnk") {
		return false
	}
	absLnk, err := filepath.Abs(s)
	if err != nil {
		return false
	}
	scope := meta.NormalizedScope()
	for _, base := range []string{b.StartMenuDir(scope), b.DesktopDir(scope)} {
		if strings.TrimSpace(base) == "" {
			continue
		}
		absBase, err := filepath.Abs(base)
		if err != nil {
			continue
		}
		if isSubpath(absBase, absLnk) {
			if _, statErr := os.Stat(absBase); statErr == nil {
				if checkNoSymlinkAncestors(absBase, absLnk) != nil {
					return false
				}
			}
			return true
		}
	}
	return false
}

func isAllowedManifestScope(entryScope, installerScope string) bool {
	norm := normalizeEnvScope(entryScope)
	if normalizeEnvScope(installerScope) == ScopeUser && norm == ScopeMachine {
		return false
	}
	return true
}

func isAllowedManifestPath(pe ManifestPathEntry, installerScope string) bool {
	return strings.TrimSpace(pe.Dir) != "" && isAllowedManifestScope(pe.Scope, installerScope)
}

func isAllowedManifestEnv(ee ManifestEnvEntry, installerScope string) bool {
	if !isAllowedManifestScope(ee.Scope, installerScope) {
		return false
	}
	name, err := validateEnvName(ee.Name)
	if err != nil {
		return false
	}
	switch strings.ToUpper(name) {
	case "PATH", "PATHEXT", "COMSPEC", "SYSTEMROOT", "WINDIR", "TEMP", "TMP",
		"USERPROFILE", "APPDATA", "LOCALAPPDATA", "PROGRAMFILES", "PROGRAMFILES(X86)", "PROGRAMDATA":
		return false
	}
	return true
}

func isAllowedManifestRegistry(re ManifestRegistryEntry, installerScope string) bool {
	root, err := normalizeRegistryRoot(re.Root)
	if err != nil {
		return false
	}
	if normalizeEnvScope(installerScope) == ScopeUser && root == RegistryHKLM {
		return false
	}
	kp, err := normalizeRegistryKey(re.Key)
	if err != nil {
		return false
	}
	for seg := range strings.SplitSeq(kp, `\`) {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	if root != RegistryHKCR && !strings.Contains(kp, `\`) {
		return false
	}
	low := strings.ToLower(kp)
	protected := low == "software" ||
		low == `software\microsoft` ||
		low == `software\microsoft\windows` ||
		low == `software\microsoft\windows\currentversion` ||
		low == `software\microsoft\windows\currentversion\run` ||
		low == `software\microsoft\windows\currentversion\uninstall` ||
		low == `software\classes` ||
		low == "system" ||
		low == `system\currentcontrolset` ||
		low == `system\currentcontrolset\control`
	if protected {
		// Never delete a shared Windows system key or its default value.
		if re.DeleteKey || strings.TrimSpace(re.Name) == "" {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return strings.EqualFold(aa, bb)
}

func mkdirAllSync(dir string, perm os.FileMode) error {
	var missing []string
	for cur := dir; !fileExists(cur); cur = filepath.Dir(cur) {
		missing = append(missing, cur)
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
	}
	if err := os.MkdirAll(dir, perm); err != nil {
		return err
	}
	// Sync from the oldest existing parent down to the deepest created parent
	// so newly created directory entries survive a power loss.
	for i := len(missing) - 1; i >= 0; i-- {
		if err := syncDir(filepath.Dir(missing[i])); err != nil {
			return err
		}
	}
	return nil
}

func writeFileToTemp(dst string, data []byte, mode os.FileMode) (string, error) {
	dir := filepath.Dir(dst)
	if err := mkdirAllSync(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".ggui-install-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	ok = true
	return tmpName, nil
}

func writeFileAtomic(ctx context.Context, dst string, data []byte, mode os.FileMode) error {
	tmpName, err := writeFileToTemp(dst, data, mode)
	if err != nil {
		return err
	}
	if err := renameAtomicReplace(ctx, tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return syncDir(filepath.Dir(dst))
}

func copyFileToTemp(src, dst string, mode os.FileMode) (string, int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	dir := filepath.Dir(dst)
	if err := mkdirAllSync(dir, 0o755); err != nil {
		return "", 0, err
	}
	tmp, err := os.CreateTemp(dir, ".ggui-copy-*")
	if err != nil {
		return "", 0, err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	n, err := io.Copy(tmp, in)
	if err != nil {
		_ = tmp.Close()
		return "", 0, err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return "", 0, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", 0, err
	}
	if err := tmp.Close(); err != nil {
		return "", 0, err
	}
	ok = true
	return tmpName, n, nil
}

// removeWithRetry retries os.Remove briefly to allow a parent Uninstall.exe
// process that just relaunched from %TEMP% to finish exiting and release its
// Windows file lock.
func removeWithRetry(ctx context.Context, path string) error {
	var err error
	for attempt := range 10 {
		err = os.Remove(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return err
		}
		if attempt == 9 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return err
}
