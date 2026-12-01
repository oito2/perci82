// Copyright (C) 2026  oito2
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

package permissions

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// mk creates path (a folder when mode is a directory mode) with mode,
// bypassing the umask.
func mk(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if mode.IsDir() {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(path, mode.Perm()); err != nil {
		t.Fatal(err)
	}
}

// tempRoot returns a fresh folder with mode 0755, whatever the umask.
func tempRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func TestMegaSyncRoots(t *testing.T) {
	ws := t.TempDir()
	for _, f := range []string{
		"localhost/html/.megaignore",
		"localhost/html/app/.megaignore", // inside a root: not a root of its own
		"localhost/data/.megaignore",
		"localhost/databases/mariadb/.megaignore", // skipped folder
		"MyProjects/.megaignore",
		"MyRepositories/x/.git/.megaignore",
		"a/b/c/d/.megaignore", // deeper than maxRootDepth
	} {
		mk(t, filepath.Join(ws, f), 0o644)
	}
	if err := os.Symlink(filepath.Join(ws, "MyProjects"), filepath.Join(ws, "link")); err != nil {
		t.Fatal(err)
	}
	got, err := MegaSyncRoots(t.Context(), ws, []string{filepath.Join(ws, "localhost", "databases")})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(ws, "MyProjects"), filepath.Join(ws, "localhost", "data"), filepath.Join(ws, "localhost", "html")}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("MegaSyncRoots = %v, want %v", got, want)
	}
}

func TestScanAndFix(t *testing.T) {
	root := tempRoot(t)
	mk(t, filepath.Join(root, "dir"), os.ModeDir|0o777)
	mk(t, filepath.Join(root, "dir", "file"), 0o666)
	mk(t, filepath.Join(root, "dir", "script"), 0o775)
	mk(t, filepath.Join(root, "dir", "secret"), 0o600)
	mk(t, filepath.Join(root, "dir", "ok"), 0o644)
	mk(t, filepath.Join(root, "mount"), os.ModeDir|0o777)
	mk(t, filepath.Join(root, "mount", "inside"), 0o666)
	outside := filepath.Join(t.TempDir(), "target")
	mk(t, outside, 0o666)
	if err := os.Symlink(outside, filepath.Join(root, "dir", "link")); err != nil {
		t.Fatal(err)
	}
	skip := []string{filepath.Join(root, "mount")}

	before, err := Scan(t.Context(), root, skip)
	if err != nil {
		t.Fatal(err)
	}
	if before != (Result{Changed: 3}) {
		t.Errorf("Scan = %+v, want 3 to change", before)
	}
	if perm(t, filepath.Join(root, "dir", "file")) != 0o666 {
		t.Fatal("Scan changed a file")
	}

	got, err := Fix(t.Context(), root, skip)
	if err != nil || got != (Result{Changed: 3}) {
		t.Fatalf("Fix = %+v, %v", got, err)
	}
	for path, want := range map[string]os.FileMode{
		"dir": 0o755, "dir/file": 0o644, "dir/script": 0o755, "dir/secret": 0o600, "dir/ok": 0o644,
		"mount": 0o777, "mount/inside": 0o666,
	} {
		if p := perm(t, filepath.Join(root, path)); p != want {
			t.Errorf("%s = %o, want %o", path, p, want)
		}
	}
	if perm(t, outside) != 0o666 {
		t.Error("Fix followed a symbolic link")
	}
	if after, _ := Scan(t.Context(), root, skip); after != (Result{}) {
		t.Errorf("Scan after Fix = %+v", after)
	}
}

// Items of another user are counted and left alone.
func TestFix_OtherUser(t *testing.T) {
	root := tempRoot(t)
	mk(t, filepath.Join(root, "file"), 0o666)
	orig := currentUID
	currentUID = func() int { return orig() + 1 }
	t.Cleanup(func() { currentUID = orig })

	got, err := Fix(t.Context(), root, nil)
	if err != nil || got.Changed != 0 || got.Foreign != 1 {
		t.Fatalf("Fix = %+v, %v; want 1 foreign", got, err)
	}
	if perm(t, filepath.Join(root, "file")) != 0o666 {
		t.Error("another user's file was changed")
	}
}

func TestFix_Cancelled(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "file"), 0o666)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Fix(ctx, root, nil); err == nil {
		t.Fatal("a cancelled Fix returned no error")
	}
	if perm(t, filepath.Join(root, "file")) != 0o666 {
		t.Error("a cancelled Fix changed a file")
	}
}
