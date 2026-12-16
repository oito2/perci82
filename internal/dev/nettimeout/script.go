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

package nettimeout

import (
	"context"

	"github.com/oito2/perci82/internal/executor"
)

// installScript downloads the script at $1 to a temporary file with the
// bounded curl timeouts and, only once the download has finished, runs it
// with the shell $2 and the remaining arguments. A download cut short
// never runs: piping curl into the shell would run what had arrived.
const installScript = `set -Eeuo pipefail
script=$(mktemp)
trap 'rm -f -- "$script"' EXIT
curl -fsSL ` + CurlShellFlags + ` -o "$script" "$1"
shell=$2
shift 2
"$shell" "$script" "$@"`

// RunInstallScript downloads a vendor's install script from url and runs
// it with shell ("sh" or "bash") and args, as the current user, once the
// whole script has been downloaded.
func RunInstallScript(ctx context.Context, exe *executor.Executor, opts executor.Options, shell, url string, args ...string) error {
	return exe.Run(ctx, opts, "bash", append([]string{"-c", installScript, "bash", url, shell}, args...)...)
}
