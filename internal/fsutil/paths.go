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

package fsutil

import (
	"os"
	"path/filepath"
)

// Within reports whether path lies strictly below dir, comparing the
// paths as written (links are not resolved). dir itself is not within.
func Within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

// WithinOrSame reports whether path is dir or lies below it, comparing
// the paths as written (links are not resolved).
func WithinOrSame(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

// ResolveExisting resolves the links of the deepest existing part of path
// and joins the rest of path to it. A path with no resolvable part is
// returned as it is.
func ResolveExisting(path string) string {
	for p := path; ; p = filepath.Dir(p) {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			rest, err := filepath.Rel(p, path)
			if err != nil {
				return path
			}
			return filepath.Join(real, rest)
		}
		if filepath.Dir(p) == p {
			return path
		}
	}
}

// InsideResolved resolves the deepest existing part of path, following
// links, and returns where it leads and whether that is root (links
// resolved) or below it. An existing part that cannot be resolved, such
// as a dangling link, counts as outside.
func InsideResolved(root, path string) (string, bool) {
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	for p := path; ; p = filepath.Dir(p) {
		if _, err := os.Lstat(p); err == nil {
			real, err := filepath.EvalSymlinks(p)
			if err != nil {
				return p, false
			}
			rest, err := filepath.Rel(p, path)
			if err != nil {
				return p, false
			}
			target := filepath.Join(real, rest)
			return target, WithinOrSame(target, root)
		}
		if filepath.Dir(p) == p {
			return path, false
		}
	}
}
