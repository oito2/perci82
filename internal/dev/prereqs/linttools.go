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

// Development tools pinned to a version: Zizmor is installed with pipx
// into ~/.local/bin, the Go tools with go install into Go's binary folder
// and the Rust tools with cargo install into the cargo bin folder. None
// needs a password, except for the pipx package when it is missing.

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
	// cargoJobs bounds the parallel compile jobs of a cargo install.
	cargoJobs = "2"
)

// pinnedTool is a command installed from source at a fixed version: pkg is
// the Go package path (go install) or the crate name (cargo install), bin
// the command it installs.
type pinnedTool struct {
	pkg, version, bin string
}

// goTools are the catalogue items installed with go install, by ID.
var goTools = map[string]pinnedTool{
	"golangci-lint": {"github.com/golangci/golangci-lint/v2/cmd/golangci-lint", "v2.14.0", "golangci-lint"},
	"govulncheck":   {"golang.org/x/vuln/cmd/govulncheck", "v1.10.0", "govulncheck"},
	"actionlint":    {"github.com/rhysd/actionlint/cmd/actionlint", "v1.7.12", "actionlint"},
	"shfmt":         {"mvdan.cc/sh/v3/cmd/shfmt", "v3.14.1", "shfmt"},
	"nfpm":          {"github.com/goreleaser/nfpm/v2/cmd/nfpm", "v2.48.0", "nfpm"},
	"cosign":        {"github.com/sigstore/cosign/v3/cmd/cosign", "v3.1.6", "cosign"},
}

// cargoTools are the catalogue items installed with cargo install, by ID.
var cargoTools = map[string]pinnedTool{
	"lychee":       {"lychee", lycheeVersion, "lychee"},
	"cargo-deny":   {"cargo-deny", "0.22.3", "cargo-deny"},
	"tauri-driver": {"tauri-driver", "2.2.0", "tauri-driver"},
}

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

// installGoTool installs t with go install into Go's binary folder; it
// needs Go installed (Languages & SDKs). Running it again moves an
// existing install to the pinned version.
func installGoTool(ctx context.Context, exe *executor.Executor, stdout io.Writer, t pinnedTool) error {
	if !exe.CommandAvailable(ctx, "go") {
		return i18n.NewError("prereq.wails3NoGo")
	}
	ui.Info(stdout, i18n.Tr("prereq.run.goInstall", i18n.Args{"name": t.bin, "version": t.version}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "go", "install", t.pkg+"@"+t.version); err != nil {
		return fmt.Errorf("install %s: %w", t.bin, err)
	}
	if !exe.CommandAvailable(ctx, t.bin) {
		ui.Warning(stdout, i18n.Tr("prereq.run.goToolNotInPath", i18n.Args{"name": t.bin}))
	}
	return nil
}

// uninstallGoTool removes t's command from Go's binary folder.
func uninstallGoTool(ctx context.Context, exe *executor.Executor, t pinnedTool) error {
	gobin := goBinDir(ctx, exe)
	if gobin == "" {
		return i18n.NewError("prereq.goBinNotFound")
	}
	if err := os.Remove(filepath.Join(gobin, t.bin)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", t.bin, err)
	}
	return nil
}

// goToolInstalled reports whether t's command is on PATH or in Go's
// binary folder.
func goToolInstalled(ctx context.Context, exe *executor.Executor, t pinnedTool) bool {
	if exe.CommandAvailable(ctx, t.bin) {
		return true
	}
	gobin := goBinDir(ctx, exe)
	if gobin == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(gobin, t.bin))
	return err == nil
}

// installCargoTool builds t with cargo install --locked, on cargoJobs
// parallel jobs. It needs Rust installed (Languages & SDKs); running it
// again moves an existing install to the pinned version.
func installCargoTool(ctx context.Context, exe *executor.Executor, stdout io.Writer, t pinnedTool) error {
	cargo := cargoCommand(ctx, exe)
	if cargo == "" {
		return i18n.NewError("prereq.lycheeNoCargo")
	}
	ui.Info(stdout, i18n.Tr("prereq.run.cargoInstall", i18n.Args{"name": t.bin, "version": t.version}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	opts := executor.Options{Stdout: stdout, Stderr: stdout}
	if err := exe.Run(ctx, opts, cargo, "install", "--locked", "-j", cargoJobs, t.pkg+"@"+t.version); err != nil {
		return fmt.Errorf("install %s: %w", t.bin, err)
	}
	return nil
}

// uninstallCargoTool removes t with cargo uninstall.
func uninstallCargoTool(ctx context.Context, exe *executor.Executor, stdout io.Writer, t pinnedTool) error {
	cargo := cargoCommand(ctx, exe)
	if cargo == "" {
		return i18n.NewError("prereq.lycheeNoCargo")
	}
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, cargo, "uninstall", t.pkg); err != nil {
		return fmt.Errorf("uninstall %s: %w", t.bin, err)
	}
	return nil
}
