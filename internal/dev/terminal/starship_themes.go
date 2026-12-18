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
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// Oito2Theme is the theme ID of the oito2 Catppuccin prompt; Oito2ThemeName
// is its display name.
const (
	Oito2Theme     = "oito2-catppuccin"
	Oito2ThemeName = "oito2 Catppuccin"
)

// CatppuccinFlavors lists the Catppuccin flavors the oito2 theme can use;
// DefaultFlavor is the one applied on install.
var CatppuccinFlavors = []string{"latte", "frappe", "macchiato", "mocha"}

// DefaultFlavor is the flavor InstallStarship applies.
const DefaultFlavor = "mocha"

//go:embed oito2-catppuccin.toml
var oito2Template []byte

// oito2PaletteLine is the line of oito2Template that selects the palette.
const oito2PaletteLine = `palette = "catppuccin_mocha"`

// errNoStarship is returned when a theme is applied without a Starship
// binary.
var errNoStarship = errors.New("starship is not installed")

// FlavorLabel returns the display name of a Catppuccin flavor.
func FlavorLabel(flavor string) string {
	switch flavor {
	case "latte":
		return "Latte"
	case "frappe":
		return "Frappé"
	case "macchiato":
		return "Macchiato"
	case "mocha":
		return "Mocha"
	}
	return flavor
}

// Oito2Config returns the oito2 Catppuccin config selecting flavor's
// palette. An unknown flavor yields nil.
func Oito2Config(flavor string) []byte {
	if !slices.Contains(CatppuccinFlavors, flavor) {
		return nil
	}
	line := `palette = "catppuccin_` + flavor + `"`
	return bytes.Replace(oito2Template, []byte(oito2PaletteLine), []byte(line), 1)
}

// StarshipState is what the Starship tab shows: whether Starship is
// installed, its version, the presets of the installed binary and the
// theme ~/.config/starship.toml currently holds. AppliedTheme is
// Oito2Theme (with AppliedFlavor), a preset name, or "" when the config is
// missing or matches no theme.
type StarshipState struct {
	Installed     bool
	Version       string
	Presets       []string
	AppliedTheme  string
	AppliedFlavor string
}

// starshipConfigPath returns ~/.config/starship.toml under home.
func starshipConfigPath(home string) string {
	return filepath.Join(home, ".config", "starship.toml")
}

// starshipBinary returns the Starship binary: ~/.local/bin/starship when
// it exists, else starship on $PATH; false when neither exists.
func starshipBinary(exe *executor.Executor, home string) (string, bool) {
	local := filepath.Join(home, ".local", "bin", "starship")
	if fi, err := os.Stat(local); err == nil && !fi.IsDir() {
		return local, true
	}
	return exe.Which("starship")
}

// StarshipInstalled reports whether a Starship binary exists.
func StarshipInstalled(exe *executor.Executor) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, ok := starshipBinary(exe, home)
	return ok
}

// parseStarshipVersion returns the version from `starship --version`'s
// first line ("starship 1.26.0").
func parseStarshipVersion(out string) string {
	line, _, _ := strings.Cut(out, "\n")
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "starship"))
}

// parsePresetList returns the names printed by `starship preset --list`,
// one per line.
func parsePresetList(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// sameConfig reports whether two configs are equal, ignoring surrounding
// whitespace.
func sameConfig(a, b []byte) bool {
	return bytes.Equal(bytes.TrimSpace(a), bytes.TrimSpace(b))
}

// matchOito2 returns the flavor whose oito2 config equals cfg, or "".
func matchOito2(cfg []byte) string {
	for _, f := range CatppuccinFlavors {
		if sameConfig(cfg, Oito2Config(f)) {
			return f
		}
	}
	return ""
}

// presetConfig returns the config of a Starship preset, as printed by
// `starship preset <name>`.
func presetConfig(ctx context.Context, exe *executor.Executor, bin, name string) ([]byte, error) {
	out, err := exe.Output(ctx, executor.Options{}, bin, "preset", name)
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// matchPreset returns the preset among presets whose config equals cfg,
// or "".
func matchPreset(ctx context.Context, exe *executor.Executor, bin string, presets []string, cfg []byte) string {
	for _, name := range presets {
		if out, err := presetConfig(ctx, exe, bin, name); err == nil && sameConfig(cfg, out) {
			return name
		}
	}
	return ""
}

// GetStarshipState reads the Starship state shown by the Starship tab.
// Nothing is changed.
func GetStarshipState(ctx context.Context, exe *executor.Executor) StarshipState {
	var st StarshipState
	home, err := os.UserHomeDir()
	if err != nil {
		return st
	}
	cfg, cfgErr := os.ReadFile(starshipConfigPath(home))
	if cfgErr == nil {
		if f := matchOito2(cfg); f != "" {
			st.AppliedTheme, st.AppliedFlavor = Oito2Theme, f
		}
	}

	bin, ok := starshipBinary(exe, home)
	if !ok {
		return st
	}
	st.Installed = true
	if out, err := exe.Output(ctx, executor.Options{}, bin, "--version"); err == nil {
		st.Version = parseStarshipVersion(out)
	}
	if out, err := exe.Output(ctx, executor.Options{}, bin, "preset", "--list"); err == nil {
		st.Presets = parsePresetList(out)
	}
	if cfgErr == nil && st.AppliedTheme == "" {
		st.AppliedTheme = matchPreset(ctx, exe, bin, st.Presets, cfg)
	}
	return st
}

// writeStarshipConfig writes content to cfg atomically, creating its
// folder; a symlinked cfg keeps its link and gets its target replaced.
func writeStarshipConfig(cfg string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		return err
	}
	return fsutil.WriteThroughLink(cfg, content, 0o644)
}

// ApplyStarshipTheme replaces ~/.config/starship.toml with a theme: the
// oito2 Catppuccin theme in flavor when theme is Oito2Theme, else the
// Starship preset named theme. The previous config is first copied to a
// .perci-bak backup (dated when one exists), unless it is missing or
// equal to the oito2 theme or a preset. Applying requires Starship.
func ApplyStarshipTheme(ctx context.Context, exe *executor.Executor, stdout io.Writer, theme, flavor string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	bin, ok := starshipBinary(exe, home)
	if !ok {
		return errNoStarship
	}
	out, err := exe.Output(ctx, executor.Options{}, bin, "preset", "--list")
	if err != nil {
		return err
	}
	presets := parsePresetList(out)

	var content []byte
	label := theme
	switch {
	case theme == Oito2Theme:
		if content = Oito2Config(flavor); content == nil {
			return fmt.Errorf("unknown catppuccin flavor: %q", flavor)
		}
		label = Oito2ThemeName + " " + FlavorLabel(flavor)
	case slices.Contains(presets, theme):
		if content, err = presetConfig(ctx, exe, bin, theme); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown starship preset: %q", theme)
	}

	cfg := starshipConfigPath(home)
	if current, readErr := os.ReadFile(cfg); readErr == nil {
		if sameConfig(current, content) {
			ui.Info(stdout, i18n.Tr("terminal.run.themeAlready", i18n.Args{"theme": label}))
			return nil
		}
		if matchOito2(current) == "" && matchPreset(ctx, exe, bin, presets, current) == "" {
			backup := starshipBackupPath(cfg, time.Now())
			if err := os.WriteFile(backup, current, 0o644); err != nil {
				return err
			}
			ui.Info(stdout, i18n.Tr("terminal.run.starshipKept", i18n.Args{"path": backup}))
		}
	}

	if err := writeStarshipConfig(cfg, content); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("terminal.run.themeApplied", i18n.Args{"theme": label, "path": cfg}))
	return nil
}
