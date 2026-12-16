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
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/dev/rcpath"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

var StarshipPresets = []string{
	"gruvbox-rainbow",
	"tokyo-night",
	"pastel-powerline",
	"pure-preset",
}

// InstallStarship downloads Starship to ~/.local/bin, optionally applies a preset.
func InstallStarship(ctx context.Context, exe *executor.Executor, stdout io.Writer, preset string) error {
	if preset == "" {
		preset = StarshipPresets[0]
	}
	// Validated before anything is downloaded.
	if !slices.Contains(StarshipPresets, preset) {
		return fmt.Errorf("unknown starship preset: %q", preset)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	netCtx, cancel := nettimeout.Context(ctx)
	defer cancel()
	if err := nettimeout.RunInstallScript(netCtx, exe, executor.Options{Stdout: stdout, Stderr: stdout},
		"sh", "https://starship.rs/install.sh", "--yes", "--bin-dir", binDir); err != nil {
		return err
	}
	localbin.EnsureInPath(stdout)

	if _, statErr := os.Stat(filepath.Join(home, ".config", "starship.toml")); os.IsNotExist(statErr) {
		starshipBin := filepath.Join(home, ".local", "bin", "starship")
		cfgPath := filepath.Join(home, ".config", "starship.toml")
		if pErr := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
			starshipBin, "preset", preset, "-o", cfgPath); pErr != nil {
			ui.Warning(stdout, i18n.Tr("terminal.run.presetFailed", i18n.Args{"error": pErr.Error()}))
		}
	}

	ConfigureStarshipShells(stdout)
	return nil
}

// starshipBackupPath is cfg + ".perci-bak", or, when that already exists,
// the same name with now's date and time appended so an earlier backup is
// never overwritten.
func starshipBackupPath(cfg string, now time.Time) string {
	backup := cfg + ".perci-bak"
	if _, err := os.Lstat(backup); err == nil {
		return backup + "-" + now.Format("20060102-150405")
	}
	return backup
}

// UninstallStarship removes the Starship binary and shell init hooks. The
// config file is renamed to starship.toml.perci-bak, not deleted.
func UninstallStarship(stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	_ = os.Remove(filepath.Join(home, ".local", "bin", "starship"))
	cfg := filepath.Join(home, ".config", "starship.toml")
	if _, statErr := os.Stat(cfg); statErr == nil {
		backup := starshipBackupPath(cfg, time.Now())
		if err := os.Rename(cfg, backup); err != nil {
			ui.Warning(stdout, i18n.Tr("terminal.run.renameFailed", i18n.Args{"path": cfg, "error": err.Error()}))
		} else {
			ui.Info(stdout, i18n.Tr("terminal.run.starshipKept", i18n.Args{"path": backup}))
		}
	}

	for _, h := range starshipHooks(home) {
		rcpath.Remove(stdout, []string{h.rc}, "", []string{h.line}, "")
	}

	ui.Info(stdout, i18n.Tr("terminal.run.starshipRemoved", nil))
	return nil
}

// ConfigureStarshipShells appends the init hook to each shell config that exists.
func ConfigureStarshipShells(stdout io.Writer) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}

	for _, h := range starshipHooks(home) {
		if _, statErr := os.Stat(h.rc); statErr == nil {
			rcpath.Add(stdout, h.rc, "", h.line, "terminal.run.starshipAdded")
		}
	}
}

// starshipHook is the line that loads Starship in one shell's rc file.
type starshipHook struct {
	rc   string
	line string
}

// starshipHooks returns the Starship init line of bash, zsh and fish under
// home.
func starshipHooks(home string) []starshipHook {
	return []starshipHook{
		{filepath.Join(home, ".bashrc"), `eval "$(starship init bash)"`},
		{filepath.Join(home, ".zshrc"), `eval "$(starship init zsh)"`},
		{filepath.Join(home, ".config", "fish", "config.fish"), `starship init fish | source`},
	}
}
