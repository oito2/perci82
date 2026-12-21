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

package agentcli

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// uv is installed from its release tarball for Linux x86-64, pinned to a
// version and checked against uvSHA256.
const (
	uvVersion = "0.13.13"
	uvArchive = "uv-x86_64-unknown-linux-gnu"
)

// uvSHA256 is the SHA-256 of the uvVersion tarball; a variable so tests
// can serve another archive.
var uvSHA256 = "f5721ccf97321af0b405ca7d615a830a332848e3dfb293bcd93e95c829ab37a9"

// uvDownloadBase is the release download folder; uvArch the architecture
// uv is installed for. Variables so tests can change them.
var (
	uvDownloadBase = "https://github.com/astral-sh/uv/releases/download"
	uvArch         = runtime.GOARCH
)

// uvCommands are the commands the uv tarball holds.
var uvCommands = []string{"uv", "uvx"}

func uvBinDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

// UVInstalled reports whether uvx, which runs the MCP servers, is
// available.
func UVInstalled(ctx context.Context, exe *executor.Executor) bool {
	if dir, err := uvBinDir(); err == nil {
		if info, err := os.Stat(filepath.Join(dir, "uvx")); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return localbin.Which(ctx, exe, "uvx")
}

// InstallUV downloads the pinned uv release, checks its SHA-256 and puts
// uv and uvx into ~/.local/bin, replacing older ones there.
func InstallUV(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	if uvArch != "amd64" {
		return errors.New(i18n.Tr("agentcli.uvArch", i18n.Args{"arch": uvArch}))
	}
	bin, err := uvBinDir()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "perci-uv-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	url := uvDownloadBase + "/" + uvVersion + "/" + uvArchive + ".tar.gz"
	archive := filepath.Join(tmp, uvArchive+".tar.gz")
	ui.Info(stdout, i18n.Tr("agentcli.run.uv", i18n.Args{"version": uvVersion}))
	dlCtx, cancel := nettimeout.Context(ctx)
	defer cancel()
	opts := executor.Options{Stdout: stdout, Stderr: stdout}
	if err := exe.Run(dlCtx, opts, "curl", nettimeout.CurlArgs("-fSL", "--progress-bar", "-o", archive, url)...); err != nil {
		return fmt.Errorf("download uv: %w", err)
	}
	if err := fsutil.VerifyFile(archive, sha256.New(), uvSHA256); err != nil {
		return fmt.Errorf("integrity check of uv failed: %w", err)
	}
	if err := exe.Run(ctx, opts, "tar", "-xzf", archive, "-C", tmp, "--no-same-owner"); err != nil {
		return fmt.Errorf("extract uv: %w", err)
	}
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	for _, name := range uvCommands {
		if err := installExecutable(filepath.Join(tmp, uvArchive, name), filepath.Join(bin, name)); err != nil {
			return fmt.Errorf("install %s: %w", name, err)
		}
	}
	localbin.EnsureInPath(stdout)
	ui.Success(stdout, i18n.Tr("agentcli.run.uvInstalled", i18n.Args{"version": uvVersion}))
	return nil
}

// installExecutable copies the regular file src to dest with mode 0755,
// through a temporary file renamed over dest.
func installExecutable(src, dest string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", filepath.Base(src))
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(dest, data, 0o755)
}

// UninstallUV removes uv and uvx from ~/.local/bin. The tools and the
// cache uv keeps in ~/.local/share/uv and ~/.cache/uv stay.
func UninstallUV(stdout io.Writer) error {
	bin, err := uvBinDir()
	if err != nil {
		return err
	}
	for _, name := range uvCommands {
		if err := os.Remove(filepath.Join(bin, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	ui.Success(stdout, i18n.Tr("agentcli.run.uvRemoved", nil))
	return nil
}
