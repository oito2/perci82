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

package rcpath

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const line = `export PATH="$HOME/tool/bin:$PATH"`

func read(t *testing.T, path string) string {
	t.Helper()
	data, _ := os.ReadFile(path)
	return string(data)
}

// EnsurePath writes the line once, to the current shell's rc file, and
// reports it the first time only.
func TestEnsurePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SHELL", "/usr/bin/zsh")
	var buf bytes.Buffer
	EnsurePath(&buf, home, "# Tool", line)
	EnsurePath(&buf, home, "# Tool", line)
	zshrc := filepath.Join(home, ".zshrc")
	if got := read(t, zshrc); strings.Count(got, line) != 1 || strings.Count(got, "# Tool") != 1 {
		t.Errorf(".zshrc:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(home, ".bashrc")); !os.IsNotExist(err) {
		t.Errorf(".bashrc was written: %v", err)
	}
	if n := strings.Count(buf.String(), zshrc); n != 1 {
		t.Errorf("reported %d times:\n%s", n, buf.String())
	}
}

// RemovePath cleans every rc file EnsurePath may have written, so a shell
// changed since the install leaves nothing behind; other lines stay.
func TestRemovePath_EveryShell(t *testing.T) {
	home := t.TempDir()
	for _, shell := range []string{"/bin/bash", "/usr/bin/zsh", "/usr/bin/fish"} {
		t.Setenv("SHELL", shell)
		if err := os.MkdirAll(filepath.Join(home, ".config", "fish"), 0o755); err != nil {
			t.Fatal(err)
		}
		EnsurePath(&bytes.Buffer{}, home, "# Tool", line)
	}
	bashrc := filepath.Join(home, ".bashrc")
	if err := os.WriteFile(bashrc, []byte("alias ll='ls -l'\n"+read(t, bashrc)), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SHELL", "/bin/bash")
	var buf bytes.Buffer
	RemovePath(&buf, home, "# Tool", line, "legacy line")
	for _, rc := range Files(home) {
		got := read(t, rc)
		if strings.Contains(got, line) || strings.Contains(got, "# Tool") {
			t.Errorf("%s still has the line:\n%s", rc, got)
		}
		if !strings.Contains(buf.String(), rc) {
			t.Errorf("removal from %s not reported:\n%s", rc, buf.String())
		}
	}
	if got := read(t, bashrc); !strings.Contains(got, "alias ll='ls -l'") {
		t.Errorf("an unrelated line was removed:\n%s", got)
	}
}

// Add reports nothing on success with an empty message key, and warns when
// the rc file cannot be written.
func TestAdd_MessagesAndFailure(t *testing.T) {
	home := t.TempDir()
	rc := filepath.Join(home, ".bashrc")
	var buf bytes.Buffer
	Add(&buf, rc, "", "hook", "")
	if buf.Len() != 0 || !strings.Contains(read(t, rc), "hook") {
		t.Errorf("silent add: output %q, file %q", buf.String(), read(t, rc))
	}

	blocked := filepath.Join(home, "file")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	Add(&buf, filepath.Join(blocked, ".bashrc"), "", "hook", "")
	if !strings.Contains(buf.String(), filepath.Join(blocked, ".bashrc")) {
		t.Errorf("no warning for an unwritable rc file: %q", buf.String())
	}
}

// Remove strips every line from each candidate once, skips missing files
// and, with an empty message key, reports nothing.
func TestRemove_CustomCandidates(t *testing.T) {
	home := t.TempDir()
	profile := filepath.Join(home, ".profile")
	if err := os.WriteFile(profile, []byte("keep\none\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	Remove(&buf, []string{profile, profile, filepath.Join(home, "missing")}, "", []string{"one", "two"}, "")
	if got := read(t, profile); got != "keep\n" {
		t.Errorf(".profile = %q", got)
	}
	if buf.Len() != 0 {
		t.Errorf("unexpected output: %q", buf.String())
	}
}
