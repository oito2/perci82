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

package terminal

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func findTerminal(t *testing.T, name string) Terminal {
	t.Helper()
	for _, term := range Catalogue {
		if term.Name == name {
			return term
		}
	}
	t.Fatalf("terminal %q not in Catalogue", name)
	return Terminal{}
}

// TestSyncContextMenuEntries checks that the entries follow the installed
// state: created for installed terminals (with the expected modes), removed
// for the others, and a second sync is a no-op.
func TestSyncContextMenuEntries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	kitty := findTerminal(t, "Kitty")
	alacritty := findTerminal(t, "Alacritty")

	// Alacritty starts with stale entries that must go away.
	AddContextMenuEntries(alacritty, io.Discard)

	installed := map[string]bool{"Kitty": true}
	SyncContextMenuEntries(installed, io.Discard)
	SyncContextMenuEntries(installed, io.Discard)

	for _, c := range []struct {
		path string
		perm os.FileMode
	}{
		{nautilusScriptPath(kitty, home), 0o755},
		{nemoScriptPath(kitty, home), 0o755},
		{dolphinMenuPath(kitty, home), 0o755},
	} {
		info, err := os.Stat(c.path)
		if err != nil {
			t.Fatalf("expected %s: %v", c.path, err)
		}
		if info.Mode().Perm() != c.perm {
			t.Errorf("%s: mode %v, want %v", c.path, info.Mode().Perm(), c.perm)
		}
	}
	for _, p := range []string{
		nautilusScriptPath(alacritty, home),
		nemoScriptPath(alacritty, home),
		dolphinMenuPath(alacritty, home),
	} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s should have been removed (err=%v)", p, err)
		}
	}

	SyncContextMenuEntries(map[string]bool{}, io.Discard)
	if _, err := os.Stat(dolphinMenuPath(kitty, home)); !os.IsNotExist(err) {
		t.Errorf("Kitty entries should be removed once it is no longer installed")
	}
}

// TestContextMenuContent checks the generated command lines, including the
// Flatpak MenuExec override and per-word quoting.
func TestContextMenuContent(t *testing.T) {
	blackbox := findTerminal(t, "Black Box")
	wantCmd := `'flatpak' 'run' 'com.raggesilver.BlackBox' '--working-directory'`

	if s := nautilusScript(blackbox); !strings.Contains(s, wantCmd+` "$DIR"`) {
		t.Errorf("nautilus script missing %q:\n%s", wantCmd, s)
	}
	if s := nemoScript(blackbox); !strings.Contains(s, wantCmd+` "$DIR"`) {
		t.Errorf("nemo script missing %q:\n%s", wantCmd, s)
	}
	d := dolphinMenu(blackbox)
	for _, want := range []string{
		`Exec="flatpak" "run" "com.raggesilver.BlackBox" "--working-directory" %f` + "\n",
		"Name=Abrir no Black Box\n",
		"Actions=perci-open-black-box;\n",
		"[Desktop Action perci-open-black-box]\n",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("dolphin menu missing %q:\n%s", want, d)
		}
	}
}

// TestContextMenuScriptsAreValidBash parses every generated script with
// bash -n.
func TestContextMenuScriptsAreValidBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	for _, term := range Catalogue {
		for _, s := range []string{nautilusScript(term), nemoScript(term)} {
			cmd := exec.CommandContext(t.Context(), "bash", "-n")
			cmd.Stdin = strings.NewReader(s)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s: bash -n failed: %v\n%s", term.Name, err, out)
			}
		}
	}
}

// An older 0644 Dolphin entry is rewritten executable, and an edited entry
// is kept as .perci-bak, which removing the entry leaves in place.
func TestAddContextMenuEntries_RewritesModeAndKeepsEdits(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	kitty := findTerminal(t, "Kitty")
	path := dolphinMenuPath(kitty, home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Desktop Entry]\n# edited by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	AddContextMenuEntries(kitty, io.Discard)

	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v (err=%v), want 0755", info.Mode().Perm(), err)
	}
	bak, err := os.ReadFile(path + ".perci-bak")
	if err != nil || !strings.Contains(string(bak), "edited by hand") {
		t.Errorf("backup = %q, %v", bak, err)
	}

	RemoveContextMenuEntries(kitty, io.Discard)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("%s should be removed (err=%v)", path, err)
	}
	if _, err := os.Stat(path + ".perci-bak"); err != nil {
		t.Errorf("the edited copy must be kept: %v", err)
	}
}

// A Nautilus script of the same name that Perci82 did not write is neither
// replaced nor removed, and a user's script an earlier version saved as
// .perci-bak is put back when the entry is removed.
func TestContextMenuScripts_KeepUserScripts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	kitty := findTerminal(t, "Kitty")
	path := nautilusScriptPath(kitty, home)
	writeFile(t, path, "#!/bin/sh\nmine\n")

	AddContextMenuEntries(kitty, io.Discard)
	if got := readFile(t, path); got != "#!/bin/sh\nmine\n" {
		t.Errorf("the user's script was replaced: %q", got)
	}
	RemoveContextMenuEntries(kitty, io.Discard)
	if got := readFile(t, path); got != "#!/bin/sh\nmine\n" {
		t.Errorf("the user's script was removed: %q", got)
	}

	// The state an earlier version left: its script in place, the user's
	// as .perci-bak.
	legacy := strings.Replace(nautilusScript(kitty), menuScriptMarker+"\n", "", 1)
	writeFile(t, path+".perci-bak", "#!/bin/sh\nmine\n")
	writeFile(t, path, legacy)
	RemoveContextMenuEntries(kitty, io.Discard)
	if got := readFile(t, path); got != "#!/bin/sh\nmine\n" {
		t.Errorf("the user's script was not put back: %q", got)
	}
	if _, err := os.Stat(path + ".perci-bak"); !os.IsNotExist(err) {
		t.Errorf("the backup should be gone after moving back (err=%v)", err)
	}

	// Perci82's own script is updated and removed.
	nemo := nemoScriptPath(kitty, home)
	AddContextMenuEntries(kitty, io.Discard)
	if !strings.Contains(readFile(t, nemo), menuScriptMarker) {
		t.Error("the Nemo script has no marker")
	}
	RemoveContextMenuEntries(kitty, io.Discard)
	if _, err := os.Stat(nemo); !os.IsNotExist(err) {
		t.Errorf("Perci82's Nemo script should be removed (err=%v)", err)
	}
}

// The Dolphin entry's Exec quotes words with double quotes, as the Desktop
// Entry Specification requires (a single quote is a reserved character).
func TestDesktopExecWords(t *testing.T) {
	cases := map[string]string{
		"flatpak run net.kovidgoyal.kitty": `"flatpak" "run" "net.kovidgoyal.kitty"`,
		"--directory":                      `"--directory"`,
		`a"b`:                              `"a\\"b"`,
		"$HOME":                            `"\\$HOME"`,
		"100%":                             `"100%%"`,
		`c:\x`:                             `"c:\\\\x"`,
	}
	for in, want := range cases {
		if got := desktopExecWords(in); got != want {
			t.Errorf("desktopExecWords(%q) = %s, want %s", in, got, want)
		}
	}
	if menu := dolphinMenu(Terminal{Name: "Kitty", Cmd: "kitty", DirFlag: "--directory"}); strings.Contains(menu, "'") {
		t.Errorf("the Dolphin entry has a single quote:\n%s", menu)
	}
}
