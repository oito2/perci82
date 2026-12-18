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
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// starshipHome points HOME at a temporary folder and PATH at an empty one,
// so no Starship of the machine is found.
func starshipHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", t.TempDir())
	return home
}

func TestOito2Config(t *testing.T) {
	if n := bytes.Count(oito2Template, []byte(oito2PaletteLine)); n != 1 {
		t.Fatalf("template selects the palette %d times, want 1", n)
	}
	for _, want := range []string{
		"https://github.com/dionatansimioni/oh-my-bash-custom-diolinux",
		"https://github.com/catppuccin/starship",
		"Copyright (c) 2021 Catppuccin",
	} {
		if !bytes.Contains(oito2Template, []byte(want)) {
			t.Errorf("template lacks the credit %q", want)
		}
	}
	for _, flavor := range CatppuccinFlavors {
		cfg := Oito2Config(flavor)
		if !bytes.Contains(cfg, []byte(`palette = "catppuccin_`+flavor+`"`)) {
			t.Errorf("%s: palette line missing", flavor)
		}
		if !bytes.Contains(cfg, []byte("[palettes.catppuccin_"+flavor+"]")) {
			t.Errorf("%s: palette table missing", flavor)
		}
		if got := matchOito2(cfg); got != flavor {
			t.Errorf("matchOito2(%s) = %q", flavor, got)
		}
	}
	if Oito2Config("espresso") != nil {
		t.Error("an unknown flavor must yield nil")
	}
}

func TestParseStarship(t *testing.T) {
	if got := parseStarshipVersion("starship 1.26.0\nbranch:main\n"); got != "1.26.0" {
		t.Errorf("version = %q", got)
	}
	if got := parsePresetList("a\n\n b \n"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("presets = %v", got)
	}
}

func TestGetStarshipState(t *testing.T) {
	ctx := context.Background()
	exe := &executor.Executor{}
	home := starshipHome(t)
	cfg := starshipConfigPath(home)

	// Not installed: the oito2 theme is still recognized.
	writeFile(t, cfg, string(Oito2Config("latte")))
	st := GetStarshipState(ctx, exe)
	if st.Installed || st.Version != "" || st.Presets != nil {
		t.Errorf("not installed: %+v", st)
	}
	if st.AppliedTheme != Oito2Theme || st.AppliedFlavor != "latte" {
		t.Errorf("applied = %q/%q", st.AppliedTheme, st.AppliedFlavor)
	}

	installFakeStarship(t, home)
	writeFile(t, cfg, "preset beta\n")
	st = GetStarshipState(ctx, exe)
	if !st.Installed || st.Version != "9.9.9" || !slices.Equal(st.Presets, []string{"alpha", "beta"}) {
		t.Errorf("installed: %+v", st)
	}
	if st.AppliedTheme != "beta" || st.AppliedFlavor != "" {
		t.Errorf("applied = %q/%q, want beta", st.AppliedTheme, st.AppliedFlavor)
	}

	// A hand-edited config matches no theme.
	writeFile(t, cfg, "preset beta\nformat = \"$all\"\n")
	if st = GetStarshipState(ctx, exe); st.AppliedTheme != "" {
		t.Errorf("hand-edited config reported as %q", st.AppliedTheme)
	}
}

func TestApplyStarshipTheme(t *testing.T) {
	ctx := context.Background()
	exe := &executor.Executor{}

	t.Run("requires starship", func(t *testing.T) {
		home := starshipHome(t)
		err := ApplyStarshipTheme(ctx, exe, io.Discard, Oito2Theme, "mocha")
		if !errors.Is(err, errNoStarship) {
			t.Errorf("err = %v", err)
		}
		if _, statErr := os.Stat(starshipConfigPath(home)); !os.IsNotExist(statErr) {
			t.Error("no config may be written")
		}
	})

	t.Run("hand-edited config is backed up", func(t *testing.T) {
		home := starshipHome(t)
		installFakeStarship(t, home)
		cfg := starshipConfigPath(home)
		writeFile(t, cfg, "mine\n")

		if err := ApplyStarshipTheme(ctx, exe, io.Discard, Oito2Theme, "frappe"); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, cfg); got != string(Oito2Config("frappe")) {
			t.Errorf("config is not oito2 Frappé")
		}
		if got := readFile(t, cfg+".perci-bak"); got != "mine\n" {
			t.Errorf("backup = %q", got)
		}

		// A second hand edit gets a dated backup; the first one stays.
		writeFile(t, cfg, "mine again\n")
		if err := ApplyStarshipTheme(ctx, exe, io.Discard, "alpha", ""); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, cfg); got != "preset alpha\n" {
			t.Errorf("config = %q", got)
		}
		dated, _ := filepath.Glob(cfg + ".perci-bak-*")
		if len(dated) != 1 || readFile(t, dated[0]) != "mine again\n" || readFile(t, cfg+".perci-bak") != "mine\n" {
			t.Errorf("dated backups = %v", dated)
		}
	})

	t.Run("switching between themes makes no backup", func(t *testing.T) {
		home := starshipHome(t)
		installFakeStarship(t, home)
		cfg := starshipConfigPath(home)
		for _, step := range []struct{ theme, flavor, want string }{
			{"alpha", "", "preset alpha\n"},
			{Oito2Theme, "mocha", string(Oito2Config("mocha"))},
			{Oito2Theme, "latte", string(Oito2Config("latte"))},
			{"beta", "", "preset beta\n"},
			{"beta", "", "preset beta\n"},
		} {
			if err := ApplyStarshipTheme(ctx, exe, io.Discard, step.theme, step.flavor); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, cfg); got != step.want {
				t.Errorf("%s/%s: config = %q", step.theme, step.flavor, got)
			}
		}
		if backups, _ := filepath.Glob(cfg + ".perci-bak*"); len(backups) != 0 {
			t.Errorf("backups = %v", backups)
		}
	})

	t.Run("unknown theme or flavor changes nothing", func(t *testing.T) {
		home := starshipHome(t)
		installFakeStarship(t, home)
		cfg := starshipConfigPath(home)
		writeFile(t, cfg, "mine\n")
		for _, tc := range [][2]string{{"gamma", ""}, {Oito2Theme, "espresso"}, {"../x", ""}} {
			if err := ApplyStarshipTheme(ctx, exe, io.Discard, tc[0], tc[1]); err == nil {
				t.Errorf("%v: expected an error", tc)
			}
		}
		if got := readFile(t, cfg); got != "mine\n" {
			t.Errorf("config = %q", got)
		}
		if backups, _ := filepath.Glob(cfg + ".perci-bak*"); len(backups) != 0 {
			t.Errorf("backups = %v", backups)
		}
	})

	t.Run("symlinked config keeps its link", func(t *testing.T) {
		home := starshipHome(t)
		installFakeStarship(t, home)
		cfg := starshipConfigPath(home)
		target := filepath.Join(home, "dotfiles", "starship.toml")
		writeFile(t, target, "preset alpha\n")
		if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, cfg); err != nil {
			t.Fatal(err)
		}
		if err := ApplyStarshipTheme(ctx, exe, io.Discard, "beta", ""); err != nil {
			t.Fatal(err)
		}
		if fi, err := os.Lstat(cfg); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Errorf("the link was replaced (err=%v)", err)
		}
		if got := readFile(t, target); !strings.HasPrefix(got, "preset beta") {
			t.Errorf("target = %q", got)
		}
	})
}
