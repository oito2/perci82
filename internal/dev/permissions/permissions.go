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

// Package permissions finds the MEGA sync folders of the workspace and
// removes the group and other write bits from the folders and files the
// user owns inside them.
package permissions

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// megaIgnoreName is the file MEGAsync keeps at the root of each sync.
const megaIgnoreName = ".megaignore"

// maxRootDepth is how many folder levels below the workspace
// MegaSyncRoots looks for a sync root.
const maxRootDepth = 3

// writeBits are the group and other write permission bits.
const writeBits fs.FileMode = 0o022

// currentUID returns the user ID whose items are adjusted.
var currentUID = os.Getuid

// skipNames are folder names MegaSyncRoots never descends into.
var skipNames = map[string]bool{".git": true, "node_modules": true}

// MegaSyncRoots returns the folders under workspace, up to maxRootDepth
// levels deep, that hold a .megaignore file, in walk order. It does not
// descend into a root it found, into a folder of skip (absolute paths),
// into .git or node_modules folders, nor through symbolic links. A folder
// that cannot be read is left out.
func MegaSyncRoots(ctx context.Context, workspace string, skip []string) ([]string, error) {
	workspace = filepath.Clean(workspace)
	skipped := pathSet(skip)
	var roots []string
	err := filepath.WalkDir(workspace, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == workspace {
				return err
			}
			return fs.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		if path != workspace && (skipped[path] || skipNames[d.Name()]) {
			return fs.SkipDir
		}
		if info, err := os.Lstat(filepath.Join(path, megaIgnoreName)); err == nil && info.Mode().IsRegular() {
			roots = append(roots, path)
			return fs.SkipDir
		}
		if depth(workspace, path) >= maxRootDepth {
			return fs.SkipDir
		}
		return nil
	})
	return roots, err
}

// Result counts what Scan or Fix found under one folder: Changed items
// had (or, after Fix, no longer have) group or other write permission,
// Foreign items have it but belong to another user and are left alone,
// and Failed items could not be read or changed.
type Result struct {
	Changed int `json:"changed"`
	Foreign int `json:"foreign"`
	Failed  int `json:"failed"`
}

// Scan counts the folders and regular files under root (root included)
// that Fix would change, without changing anything.
func Scan(ctx context.Context, root string, skip []string) (Result, error) {
	return walk(ctx, root, skip, false)
}

// Fix removes the group and other write bits from every folder and
// regular file under root (root included) that the current user owns.
// Symbolic links are never followed nor changed, and the folders of skip
// (absolute paths) are left out. Items of another user are only counted.
// An item that cannot be read or changed is counted as failed and the
// walk goes on.
func Fix(ctx context.Context, root string, skip []string) (Result, error) {
	return walk(ctx, root, skip, true)
}

// walk is Scan (apply false) and Fix (apply true).
func walk(ctx context.Context, root string, skip []string, apply bool) (Result, error) {
	root = filepath.Clean(root)
	skipped := pathSet(skip)
	uid := currentUID()
	var res Result
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == root {
				return err
			}
			res.Failed++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() && path != root && skipped[path] {
			return fs.SkipDir
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			res.Failed++
			return nil //nolint:nilerr // counted as failed, the walk goes on
		}
		if info.Mode().Perm()&writeBits == 0 {
			return nil
		}
		if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != uid {
			res.Foreign++
			return nil
		}
		if apply {
			if err := dropWriteBits(path, uid); err != nil {
				res.Failed++
				return nil //nolint:nilerr // counted as failed, the walk goes on
			}
		}
		res.Changed++
		return nil
	})
	if errors.Is(err, fs.SkipDir) {
		err = nil
	}
	return res, err
}

// pathSet returns the cleaned paths as a set.
func pathSet(paths []string) map[string]bool {
	set := make(map[string]bool, len(paths))
	for _, p := range paths {
		set[filepath.Clean(p)] = true
	}
	return set
}

// depth returns how many folder levels path is below base.
func depth(base, path string) int {
	rel, err := filepath.Rel(base, path)
	if err != nil || rel == "." {
		return 0
	}
	n := 1
	for _, c := range rel {
		if c == filepath.Separator {
			n++
		}
	}
	return n
}

// dropWriteBits removes the group and other write bits of path. The item
// is opened without following a final symbolic link and changed through
// that descriptor, from the mode it has then, so an item swapped for a
// link (or for another user's item) after the walk saw it is never
// changed.
func dropWriteBits(path string, uid int) error {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer func() { _ = syscall.Close(fd) }() // read-only descriptor: nothing to lose on close
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	kind := st.Mode & syscall.S_IFMT
	if int(st.Uid) != uid || (kind != syscall.S_IFREG && kind != syscall.S_IFDIR) {
		return errNotOwnedItem
	}
	return syscall.Fchmod(fd, st.Mode&0o7777&^uint32(writeBits))
}

// errNotOwnedItem reports an item that changed into one Fix must not
// touch between the walk and the change.
var errNotOwnedItem = errors.New("item is no longer a folder or file of the user")
