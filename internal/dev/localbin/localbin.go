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

package localbin

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/shellrc"
	"github.com/oito2/perci82/internal/ui"
)

const (
	exportLine     = `export PATH="$HOME/.local/bin:$PATH"`
	fishExportLine = `fish_add_path $HOME/.local/bin`
)

// shellPrelude puts ~/.local/bin on PATH, appends the binary folders the
// SDK and tool installers use when they exist (Go in /usr/local/go/bin and
// ~/go/bin, Rust in ~/.cargo/bin, OpenCode in ~/.opencode/bin: their
// installers only add them to shell rc files, which a session started
// from the desktop menu doesn't read) and loads nvm (which activates the
// default Node version) — what a new terminal would see, so tools
// installed during this session are found without restarting Perci.
const shellPrelude = `export NVM_DIR="$HOME/.nvm"; ` +
	`case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) PATH="$HOME/.local/bin:$PATH" ;; esac; ` +
	`for d in /usr/local/go/bin "$HOME/go/bin" "$HOME/.cargo/bin" "$HOME/.opencode/bin"; do ` +
	`case ":$PATH:" in *":$d:"*) ;; *) [ -d "$d" ] && PATH="$PATH:$d" ;; esac; done; export PATH; ` +
	`[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh" >/dev/null 2>&1; `

// inheritedPath is the PATH Perci was started with — what the user's
// shells already provide. EnsureInPath checks it, not the current PATH,
// which RefreshPath always extends with ~/.local/bin.
var inheritedPath = os.Getenv("PATH")

// refreshTimeout bounds the shell RefreshPath runs.
const refreshTimeout = 5 * time.Second

// RefreshPath replaces this process's PATH with the one shellPrelude
// builds, so tools installed into ~/.local/bin or through nvm are found
// without restarting. On failure, or when the shell prints anything but a
// list of absolute folders, the current PATH is kept.
func RefreshPath(ctx context.Context, exe *executor.Executor) {
	// A slow or stuck nvm.sh must never hold up the window or an action.
	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()
	out, err := exe.Output(ctx, executor.Options{}, "bash", "-c", shellPrelude+`printf '%s' "$PATH"`)
	path := strings.TrimSpace(out)
	if err != nil || !absoluteList(path) {
		return
	}
	_ = os.Setenv("PATH", path)
}

// absoluteList reports whether path is a non-empty PATH value whose every
// non-empty entry is an absolute folder.
func absoluteList(path string) bool {
	if path == "" {
		return false
	}
	for _, p := range filepath.SplitList(path) {
		if p != "" && !filepath.IsAbs(p) {
			return false
		}
	}
	return true
}

// EnsureInPath adds $HOME/.local/bin to the user's shell rc file
// (shellrc.File: ~/.bashrc, ~/.zshrc or fish's config.fish) when it is not
// already present in the PATH Perci was started with.
func EnsureInPath(stdout io.Writer) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	localBin := filepath.Join(home, ".local", "bin")

	for _, p := range filepath.SplitList(inheritedPath) {
		if p == localBin {
			return
		}
	}

	rc := shellrc.File(home)
	line := exportLine
	if filepath.Base(rc) == "config.fish" {
		line = fishExportLine
	}
	if _, err := shellrc.AppendIfMissing(rc, "", line); err != nil {
		ui.Warning(stdout, i18n.Tr("dev.addLineByHand", i18n.Args{"path": rc, "line": line}))
	}
}

// Which reports whether cmd is resolvable with shellPrelude's PATH.
// It checks in-process first and only spawns a shell, which also finds
// binaries under ~/.nvm/versions/node/<version>/bin/, when that fails.
func Which(ctx context.Context, exe *executor.Executor, cmd string) bool {
	if exe.CommandAvailable(ctx, cmd) {
		return true
	}
	script := shellPrelude + `command -v "$1"`
	_, err := exe.Output(ctx, executor.Options{}, "bash", "-c", script, "--", cmd)
	return err == nil
}

// RunNPMGlobal runs `npm <action> -g <pkg>`, sourcing nvm when available.
// action must be "install" or "uninstall". Never requires sudo.
func RunNPMGlobal(ctx context.Context, exe *executor.Executor, stdout io.Writer, action, pkg string) error {
	script := `
set -e
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"
if ! command -v npm &>/dev/null; then
    printf '%s\n' "$3" >&2
    exit 1
fi
npm "$1" -g "$2"
`
	return exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "bash", "-c", script, "--", action, pkg, i18n.Tr("dev.npmMissing", nil))
}

// ShellArgs returns the arguments that run cmd with args through bash
// after shellPrelude, so a command that lives under nvm or ~/.local/bin,
// or a Node.js script that needs node on PATH, runs even when Perci's own
// PATH lacks those folders.
func ShellArgs(cmd string, args ...string) []string {
	return append([]string{"-c", shellPrelude + `exec "$0" "$@"`, cmd}, args...)
}
