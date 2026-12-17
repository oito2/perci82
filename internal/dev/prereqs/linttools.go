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

package prereqs

// Zizmor (GitHub Actions security audit) is installed with pipx into
// ~/.local/bin; Lychee (link checker) is built with cargo into the cargo
// bin folder. Both are pinned to a version and need no password, except
// for the pipx package when it is missing.

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

const (
	// zizmorVersion is the zizmor release installed with pipx.
	zizmorVersion = "1.33.1"
	// lycheeVersion is the lychee release built with cargo install.
	lycheeVersion = "0.24.2"
	// lycheeJobs bounds the parallel compile jobs of the lychee build.
	lycheeJobs = "2"
)

// cargoBinDir returns the folder rustup puts cargo and the crates it
// installs in: $CARGO_HOME/bin, or ~/.cargo/bin ("" when HOME is unknown).
func cargoBinDir() string {
	if dir := os.Getenv("CARGO_HOME"); dir != "" {
		return filepath.Join(dir, "bin")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cargo", "bin")
}

// cargoCommand returns the cargo command to run: the one in the cargo bin
// folder, else the one on PATH, else "".
func cargoCommand(ctx context.Context, exe *executor.Executor) string {
	if dir := cargoBinDir(); dir != "" {
		path := filepath.Join(dir, "cargo")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	if exe.CommandAvailable(ctx, "cargo") {
		return "cargo"
	}
	return ""
}

// inCargoBin reports whether name is a file in the cargo bin folder.
func inCargoBin(name string) bool {
	dir := cargoBinDir()
	if dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// inLocalBin reports whether name is a file in ~/.local/bin, where pipx
// links the commands it installs.
func inLocalBin(name string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(home, ".local", "bin", name))
	return err == nil
}

// installZizmor installs zizmorVersion with pipx, installing the pipx
// package first when pipx is missing. Running it again moves an existing
// install to the pinned version.
func installZizmor(ctx context.Context, exe *executor.Executor, stdout io.Writer, family string) error {
	if !exe.CommandAvailable(ctx, "pipx") {
		if err := distro.InstallPkgs(ctx, exe, stdout, family, "pipx"); err != nil {
			return err
		}
	}
	ui.Info(stdout, i18n.Tr("prereq.run.installZizmor", i18n.Args{"version": zizmorVersion}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	opts := executor.Options{Stdout: stdout, Stderr: stdout}
	if err := exe.Run(ctx, opts, "pipx", "install", "--force", "zizmor=="+zizmorVersion); err != nil {
		return fmt.Errorf("install zizmor: %w", err)
	}
	localbin.EnsureInPath(stdout)
	return nil
}

// uninstallZizmor removes zizmor from pipx; the pipx package stays.
func uninstallZizmor(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	if !exe.CommandAvailable(ctx, "pipx") {
		return i18n.NewError("prereq.zizmorNoPipx")
	}
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "pipx", "uninstall", "zizmor"); err != nil {
		return fmt.Errorf("uninstall zizmor: %w", err)
	}
	return nil
}

// installLychee builds lycheeVersion with cargo install --locked, on
// lycheeJobs parallel jobs. It needs Rust installed (Languages & SDKs);
// running it again moves an existing install to the pinned version.
func installLychee(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	cargo := cargoCommand(ctx, exe)
	if cargo == "" {
		return i18n.NewError("prereq.lycheeNoCargo")
	}
	ui.Info(stdout, i18n.Tr("prereq.run.installLychee", i18n.Args{"version": lycheeVersion}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	opts := executor.Options{Stdout: stdout, Stderr: stdout}
	if err := exe.Run(ctx, opts, cargo, "install", "--locked", "-j", lycheeJobs, "lychee@"+lycheeVersion); err != nil {
		return fmt.Errorf("install lychee: %w", err)
	}
	return nil
}

// uninstallLychee removes lychee with cargo uninstall.
func uninstallLychee(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	cargo := cargoCommand(ctx, exe)
	if cargo == "" {
		return i18n.NewError("prereq.lycheeNoCargo")
	}
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, cargo, "uninstall", "lychee"); err != nil {
		return fmt.Errorf("uninstall lychee: %w", err)
	}
	return nil
}
