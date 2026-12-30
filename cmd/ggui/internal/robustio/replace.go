package robustio

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// ReplaceFile writes data to path through a temporary file beside it, synced
// and renamed over path once complete, so that a reader never sees half of it
// and a crash after ReplaceFile returns keeps the new contents, and gives it
// mode. It makes the parent directory if it is missing.
func ReplaceFile(path string, data []byte, mode fs.FileMode) error {
	return replaceFile(path, mode, Rename, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

// ReplaceFileFrom streams r into path atomically with mode, as ReplaceFile does.
func ReplaceFileFrom(path string, r io.Reader, mode fs.FileMode) error {
	return replaceFile(path, mode, Rename, func(f *os.File) error {
		_, err := io.Copy(f, r)
		return err
	})
}

// ReplaceFileFunc writes to path atomically with mode by passing the open
// temporary file as an io.Writer to write. If write returns a non-nil error,
// the temporary file is removed and path is left unchanged.
func ReplaceFileFunc(path string, mode fs.FileMode, write func(io.Writer) error) error {
	return replaceFile(path, mode, Rename, func(f *os.File) error {
		return write(f)
	})
}

// ReplaceFileMoveAside streams r into path atomically with mode and a fresh
// inode. On Windows, if path is held open by a running process (such as a
// detached companion binary), path is moved aside first so the replacement
// still succeeds, and stale moved-aside files from earlier runs are cleaned up.
func ReplaceFileMoveAside(path string, r io.Reader, mode fs.FileMode) error {
	return replaceFile(path, mode, renameMoveAside, func(f *os.File) error {
		_, err := io.Copy(f, r)
		return err
	})
}

// ReplaceFileWith creates a temporary file beside path (making missing parent
// directories), closes it, and calls produce with its path so an external tool
// (such as go build or wasm-opt) can write the output there. If produce
// returns nil, the temporary file is renamed over path and parent directories
// are synced; otherwise the temporary file is removed and path is left
// unchanged.
func ReplaceFileWith(path string, produce func(tmpPath string) error) error {
	dir := filepath.Dir(path)
	syncDirs := collectSyncDirs(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := f.Close(); err != nil {
		if rerr := os.Remove(tmp); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			err = errors.Join(err, rerr)
		}
		return err
	}
	err = produce(tmp)
	renamed := false
	if err == nil {
		if err = Rename(tmp, path); err == nil {
			renamed = true
		}
	}
	if err == nil {
		for _, d := range syncDirs {
			if err = syncDir(d); err != nil {
				break
			}
		}
	}
	if err != nil && !renamed {
		if rerr := os.Remove(tmp); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			err = errors.Join(err, rerr)
		}
	}
	return err
}

func replaceFile(path string, mode fs.FileMode, renameFn func(oldpath, newpath string) error, write func(*os.File) error) error {
	dir := filepath.Dir(path)
	syncDirs := collectSyncDirs(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	err = write(f)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	renamed := false
	if err == nil {
		if err = renameFn(f.Name(), path); err == nil {
			renamed = true
		}
	}
	if err == nil {
		for _, d := range syncDirs {
			if err = syncDir(d); err != nil {
				break
			}
		}
	}
	if err != nil && !renamed {
		if rerr := os.Remove(f.Name()); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			err = errors.Join(err, rerr)
		}
	}
	return err
}

func collectSyncDirs(dir string) []string {
	var syncDirs []string
	for p := dir; ; {
		_, statErr := os.Stat(p)
		if statErr == nil || !errors.Is(statErr, fs.ErrNotExist) {
			if statErr == nil {
				syncDirs = append(syncDirs, p)
			}
			break
		}
		syncDirs = append(syncDirs, p)
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return syncDirs
}
