// Copyright (C) 2026  OITO2
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// Package fsutil holds small filesystem helpers shared across packages.
package fsutil

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFileAtomic writes data to path through a temp file in the same
// directory that is chmod'ed to mode, synced and renamed over path — so
// readers never see a partial file, a power loss can't leave it truncated,
// the parent directory is synced after the rename so the new name reaches
// the disk too, and the final mode is always mode (os.WriteFile only applies it when it
// creates the file: overwriting an existing 0644 file would keep it 0644).
func WriteFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }() // no-op after a successful rename

	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	syncDir(filepath.Dir(path))
	return nil
}

// syncDir flushes dir's entries to disk; a directory that cannot be opened
// or synced is left as is, since the file itself is already written. A
// variable so tests can observe it.
var syncDir = func(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}

// WriteGenerated writes a generated file: through a symlink at path (the
// link's target is written, the link kept), atomically, and when a
// different version already exists it is first saved as path +
// ".perci-bak", with the permissions of that version.
func WriteGenerated(path string, data []byte, mode os.FileMode) error {
	path = resolveLink(path)
	if old, err := os.ReadFile(path); err == nil && !bytes.Equal(old, data) {
		bakMode := mode
		if info, err := os.Stat(path); err == nil {
			bakMode = info.Mode().Perm()
		}
		if err := WriteFileAtomic(path+".perci-bak", old, bakMode); err != nil {
			return err
		}
	}
	return WriteFileAtomic(path, data, mode)
}

// WriteThroughLink writes data atomically to path, or to the target of a
// symlink at path (the link is kept), without keeping a backup — for files
// that may hold secrets.
func WriteThroughLink(path string, data []byte, mode os.FileMode) error {
	return WriteFileAtomic(resolveLink(path), data, mode)
}

// resolveLink returns path with its symlinks resolved, or path itself when
// it does not resolve (e.g. it does not exist yet).
func resolveLink(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
