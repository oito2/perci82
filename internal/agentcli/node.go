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
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/dev/rcpath"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// nvmVersion is the nvm release tag whose installer is downloaded, and
// nvmInstallSHA256 the SHA-256 of that installer (install.sh).
const (
	nvmVersion       = "v0.40.8"
	nvmInstallSHA256 = "48a0eee9a60e07422dce0eb5774754c83889570ca1ee2566c516acbe8af03a9e"
)

// nvmRCLines are the lines nvm's installer appends to a shell rc file.
var nvmRCLines = []string{
	`export NVM_DIR="$HOME/.nvm"`,
	`[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"  # This loads nvm`,
	`[ -s "$NVM_DIR/bash_completion" ] && \. "$NVM_DIR/bash_completion"  # This loads nvm bash_completion`,
}

// nodeInstallScript installs nvm (when missing) at the pinned release,
// running its installer only once its SHA-256 matches, and the latest
// Node.js LTS through it. -u (nounset) is not set, because nvm.sh
// references variables that may be unset.
const nodeInstallScript = `set -Eeo pipefail
export NVM_DIR="$HOME/.nvm"
if [ ! -s "$NVM_DIR/nvm.sh" ]; then
    installer=$(mktemp)
    trap 'rm -f -- "$installer"' EXIT
    curl -fsSL ` + nettimeout.CurlShellFlags + ` -o "$installer" https://raw.githubusercontent.com/nvm-sh/nvm/` + nvmVersion + `/install.sh
    printf '%s  %s\n' ` + nvmInstallSHA256 + ` "$installer" | sha256sum -c --status - || { echo "nvm installer checksum mismatch" >&2; exit 1; }
    bash "$installer"
    export NVM_DIR="$HOME/.nvm"
fi
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"
nvm install --lts
nvm use --lts
`

// InstallNode installs nvm, when missing, and the latest Node.js LTS
// through it; an existing Node.js with npm is kept as it is.
func InstallNode(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	checkScript := `export NVM_DIR="$HOME/.nvm"; [ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"; command -v node && command -v npm`
	if _, e := exe.Output(ctx, executor.Options{}, "bash", "-c", checkScript); e == nil {
		ui.Info(stdout, i18n.Tr("prereq.run.nodeReady", nil))
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("get home folder: %w", err)
	}
	_, statErr := os.Stat(filepath.Join(home, ".nvm", "nvm.sh"))
	freshNVM := statErr != nil

	ui.Info(stdout, i18n.Tr("prereq.run.installNode", nil))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "bash", "-c", nodeInstallScript); err != nil {
		return fmt.Errorf("install Node.js: %w", err)
	}

	localbin.EnsureInPath(stdout)

	if freshNVM {
		ui.Warning(stdout, i18n.Tr("prereq.run.nodeRestartTerminal", nil))
	}
	return nil
}

// UninstallNode removes ~/.nvm, with every Node.js version and global
// package in it, and the lines nvm's installer added to the shell rc files.
func UninstallNode(stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("get home folder: %w", err)
	}
	if err := os.RemoveAll(filepath.Join(home, ".nvm")); err != nil {
		return fmt.Errorf("remove ~/.nvm: %w", err)
	}
	rcpath.Remove(stdout, append([]string{
		filepath.Join(home, ".bash_profile"), filepath.Join(home, ".profile"),
	}, rcpath.Files(home)...), "", nvmRCLines, "prereq.run.nvmLineRemoved")
	ui.Success(stdout, i18n.Tr("prereq.run.nodeRemoved", nil))
	return nil
}
