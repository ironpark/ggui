//go:build !windows

package installer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// portableBackend is a non-Windows fallback that lets the installer UI and
// engine run and be tested on macOS and Linux.
type portableBackend struct{}

func defaultBackend() Backend { return portableBackend{} }

func (portableBackend) DefaultInstallDir(meta Metadata) string {
	if meta.InstallDir != "" {
		return filepath.Clean(expandWindowsEnv(meta.InstallDir, os.Getenv))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), meta.Name)
	}
	return filepath.Join(home, "Applications", meta.Name)
}

func (portableBackend) ExistingInstall(Metadata) (string, string, bool) { return "", "", false }

func (portableBackend) StartMenuDir(string) string { return "" }
func (portableBackend) DesktopDir(string) string   { return "" }

func (portableBackend) CreateShortcut(lnkPath, targetPath, _, _, _ string) error {
	if lnkPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(lnkPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(lnkPath, []byte(targetPath+"\n"), 0o644)
}

func (portableBackend) RemoveShortcut(lnkPath string) error {
	err := os.Remove(lnkPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (portableBackend) NotifyShell()                                         {}
func (portableBackend) WriteUninstallEntry(UninstallEntry) error             { return nil }
func (portableBackend) DeleteUninstallEntry(Metadata) error                  { return nil }
func (portableBackend) GetEnv(string, string) (string, bool, error)          { return "", false, nil }
func (portableBackend) SetEnv(string, string, string) error                  { return nil }
func (portableBackend) DeleteEnv(string, string) error                       { return nil }
func (portableBackend) AddToPath(string, string) error                       { return nil }
func (portableBackend) RemoveFromPath(string, string) error                  { return nil }
func (portableBackend) RegistryKeyExists(RegistryRoot, string) (bool, error) { return false, nil }
func (portableBackend) GetRegistryValue(RegistryRoot, string, string) (RegistryValue, bool, error) {
	return RegistryValue{}, false, nil
}
func (portableBackend) SetRegistryValue(RegistryRoot, string, string, RegistryValue) error {
	return nil
}
func (portableBackend) DeleteRegistryValue(RegistryRoot, string, string) error { return nil }
func (portableBackend) DeleteRegistryKey(RegistryRoot, string, bool) error     { return nil }

func (portableBackend) Launch(exePath string) error {
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	return cmd.Start()
}

func (portableBackend) SelfExe() (string, error)                        { return defaultSelfExe() }
func (portableBackend) RelaunchForUninstall(string, bool) (bool, error) { return false, nil }
func (portableBackend) ScheduleTempDelete(string)                       {}

// syncDir flushes directory metadata (create, rename, remove entries) to
// durable storage on POSIX filesystems.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	syncErr := d.Sync()
	closeErr := d.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

// renameAtomicReplace atomically replaces dst with src without unlinking dst
// first, ensuring the previous dst survives if rename fails.
func renameAtomicReplace(ctx context.Context, src, dst string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return os.Rename(src, dst)
}
