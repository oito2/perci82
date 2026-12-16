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

package gui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequireApprovedPath(t *testing.T) {
	dir := t.TempDir()
	picked := filepath.Join(dir, "export.yaml")

	if err := requireApprovedPath(picked); err == nil {
		t.Fatal("a path never returned by a dialog must be rejected")
	}
	if err := requireApprovedPath(""); err == nil {
		t.Fatal("an empty path must be rejected")
	}

	if _, err := approvePath(picked, nil); err != nil {
		t.Fatal(err)
	}
	if err := requireApprovedPath(filepath.Join(dir, ".", "export.yaml")); err != nil {
		t.Errorf("an equivalent (cleaned) path should be accepted: %v", err)
	}

	// Cancelled or failed dialogs approve nothing.
	cancelled := filepath.Join(dir, "cancelled")
	_, _ = approvePath("", nil)
	_, _ = approvePath(cancelled, errors.New("dialog error"))
	if err := requireApprovedPath(cancelled); err == nil {
		t.Error("a path from a failed dialog must not be approved")
	}
}

func TestSaveTextFile_OnlyApprovedPathsAndMode0600(t *testing.T) {
	s := &DockerService{}
	target := filepath.Join(t.TempDir(), "logs.txt")

	if err := s.SaveTextFile(target, "log"); err == nil {
		t.Fatal("SaveTextFile must refuse a path not picked in a dialog")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("nothing should be written for a refused path")
	}

	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A path picked in an "open" dialog, such as a key or an export to
	// read, is never written to.
	_, _ = approvePath(target, nil)
	if err := s.SaveTextFile(target, "log"); err == nil {
		t.Fatal("SaveTextFile must refuse a path picked to be read")
	}
	if got, _ := os.ReadFile(target); string(got) != "old" {
		t.Fatalf("a path picked to be read was overwritten: %q", got)
	}
	_, _ = approveSavePath(target, nil)
	if err := s.SaveTextFile(target, "log"); err != nil {
		t.Fatalf("SaveTextFile: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("mode = %o, want 600 even over an existing 0644 file", got)
	}
}

func TestWithYAMLExt(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name string
		path string
		err  error
		want string
	}{
		{"no extension", "/tmp/export", nil, "/tmp/export.yaml"},
		{"yaml kept", "/tmp/export.yaml", nil, "/tmp/export.yaml"},
		{"yml kept", "/tmp/export.yml", nil, "/tmp/export.yml"},
		{"upper case kept", "/tmp/export.YAML", nil, "/tmp/export.YAML"},
		{"other extension", "/tmp/export.txt", nil, "/tmp/export.txt.yaml"},
		{"dotted name", "/tmp/my.backup", nil, "/tmp/my.backup.yaml"},
		{"cancelled", "", nil, ""},
		{"dialog error", "/tmp/export", boom, "/tmp/export"},
	}
	dir := t.TempDir()
	for i := range tests {
		tests[i].path = strings.Replace(tests[i].path, "/tmp", dir, 1)
		tests[i].want = strings.Replace(tests[i].want, "/tmp", dir, 1)
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := withYAMLExt(tc.path, tc.err)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A name typed without the extension is refused when the name with
// ".yaml" already exists, and that file is left untouched.
func TestWithYAMLExt_RefusesAnExistingFileWithTheExtension(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "backup.yaml")
	if err := os.WriteFile(existing, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := withYAMLExt(filepath.Join(dir, "backup"), nil)
	if err == nil {
		t.Fatalf("withYAMLExt = %q, want an error", got)
	}
	if got != "" {
		t.Errorf("path = %q, want empty", got)
	}
	if !strings.Contains(err.Error(), existing) {
		t.Errorf("error %q does not name %s", err, existing)
	}
}
