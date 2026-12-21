// Package atomicfile writes files that hold secrets (tokens, OAuth sessions).
package atomicfile

import (
	"os"
	"path/filepath"
)

// Write replaces path with data in one step, so readers never see a partial
// file, and leaves it with mode perm even if it already existed with another.
// Missing parent directories are created (owner-only).
func Write(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
