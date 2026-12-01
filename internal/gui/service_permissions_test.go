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

package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

// permWorkspace makes a workspace with two MEGA sync folders (one under
// localhost/) and a writable-by-all file in each, plus a development
// folder mount and the MariaDB data, which are left out.
func permWorkspace(t *testing.T) string {
	t.Helper()
	ws := t.TempDir()
	if err := os.Chmod(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{
		"localhost/html/.megaignore", "localhost/html/app/index.php", "localhost/html/app/local/x/version.php",
		"localhost/databases/mariadb/ibdata1", "MyProjects/.megaignore", "MyProjects/p/notes.md", "MyRepositories/r/README.md",
	} {
		path := filepath.Join(ws, f)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"localhost/html/app/index.php", "localhost/html/app/local/x/version.php", "localhost/databases/mariadb/ibdata1", "MyProjects/p/notes.md", "MyRepositories/r/README.md"} {
		if err := os.Chmod(filepath.Join(ws, f), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	if err := config.Update(func(c *config.Config) error {
		c.WorkspacePath = ws
		c.MoodlePlugins = []config.MoodlePluginMount{{App: "app", Component: "local_x", DevPath: "/dev/x", RelPath: "local/x"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return ws
}

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func TestNormalizePermissions(t *testing.T) {
	isolateActions(t)
	ws := permWorkspace(t)
	b, rec := newTestBase(t)
	h := &DevHomeService{homeCore: homeCore{*b}}

	folders, err := h.GetPermissionFolders()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]PermissionFolder{}
	for _, f := range folders {
		got[f.Label] = f
	}
	if len(got) != 2 || !got["localhost/html"].Checked || got["MyProjects"].Checked ||
		got["localhost/html"].ToFix != 1 || got["MyProjects"].ToFix != 1 {
		t.Fatalf("GetPermissionFolders = %+v", folders)
	}

	for _, bad := range [][]string{nil, {filepath.Join(ws, "MyRepositories")}, {"/etc"}} {
		if err := h.NormalizePermissions(bad); err == nil {
			t.Errorf("NormalizePermissions(%v) started", bad)
		}
	}

	if err := h.NormalizePermissions([]string{got["localhost/html"].Path}); err != nil {
		t.Fatal(err)
	}
	if logs, done := rec.wait(t); done["ok"] != true {
		t.Fatalf("action-done = %v (logs %q)", done, logs)
	}
	for f, want := range map[string]os.FileMode{
		"localhost/html/app/index.php":           0o644,
		"localhost/html/app/local/x/version.php": 0o666, // development folder mount
		"localhost/databases/mariadb/ibdata1":    0o666,
		"MyProjects/p/notes.md":                  0o666, // not chosen
		"MyRepositories/r/README.md":             0o666,
	} {
		if m := modeOf(t, filepath.Join(ws, f)); m != want {
			t.Errorf("%s = %o, want %o", f, m, want)
		}
	}
}
