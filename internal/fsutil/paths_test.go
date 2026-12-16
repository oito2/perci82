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
	"testing"
)

func TestWithin(t *testing.T) {
	cases := []struct {
		path, dir    string
		within, same bool
	}{
		{"/a/b", "/a", true, true},
		{"/a/b/c", "/a", true, true},
		{"/a", "/a", false, true},
		{"/ab", "/a", false, false},
		{"/a/../b", "/a", false, false},
		{"/", "/a", false, false},
		{"/a/..b", "/a", true, true},
	}
	for _, c := range cases {
		if got := Within(c.path, c.dir); got != c.within {
			t.Errorf("Within(%q, %q) = %v, want %v", c.path, c.dir, got, c.within)
		}
		if got := WithinOrSame(c.path, c.dir); got != c.same {
			t.Errorf("WithinOrSame(%q, %q) = %v, want %v", c.path, c.dir, got, c.same)
		}
	}
}

// symlink creates a link at link pointing to target.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestResolveExisting(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	symlink(t, real, filepath.Join(base, "link"))
	resolvedReal, _ := filepath.EvalSymlinks(real)
	if got := ResolveExisting(filepath.Join(base, "link", "missing", "file")); got != filepath.Join(resolvedReal, "missing", "file") {
		t.Errorf("ResolveExisting = %q", got)
	}
}

func TestInsideResolved(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	symlink(t, outside, filepath.Join(root, "out"))
	symlink(t, filepath.Join(root, "docs"), filepath.Join(root, "in"))
	symlink(t, filepath.Join(root, "gone"), filepath.Join(root, "dangling"))

	cases := []struct {
		rel  string
		want bool
	}{
		{".", true},
		{"docs/new.md", true},
		{"missing/deeper/file", true},
		{"in/file", true},
		{"out", false},
		{"out/file", false},
		{"dangling", false},
	}
	for _, c := range cases {
		if _, got := InsideResolved(root, filepath.Join(root, c.rel)); got != c.want {
			t.Errorf("InsideResolved(%s) = %v, want %v", c.rel, got, c.want)
		}
	}
}
