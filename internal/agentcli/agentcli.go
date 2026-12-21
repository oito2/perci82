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

// Package agentcli installs and removes, for both Perci82 apps, the AI
// agent command-line tools (Claude Code, Gemini CLI) and the runtimes
// their tools need: Node.js through nvm, and uv. Everything goes into the
// user's home, with no password.
package agentcli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// Commands of the agent CLIs.
const (
	ClaudeCmd = "claude"
	GeminiCmd = "gemini"
)

// geminiPackage is the npm package installed for the Gemini CLI, pinned to
// a release; geminiNodeMajor is the oldest Node.js major it runs on.
const (
	geminiPackage   = "@google/gemini-cli@0.72.0"
	geminiNodeMajor = "20"
)

// claudeInstaller is Claude Code's official install script.
var claudeInstaller = "https://claude.ai/install.sh"

// Installed reports whether cmd is found on the PATH a new terminal has,
// nvm's Node.js versions included.
func Installed(ctx context.Context, exe *executor.Executor, cmd string) bool {
	return localbin.Which(ctx, exe, cmd)
}

// InstallClaude runs Claude Code's official installer, once fully
// downloaded, and puts ~/.local/bin on PATH.
func InstallClaude(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	if err := nettimeout.RunInstallScript(ctx, exe, executor.Options{Stdout: stdout, Stderr: stdout}, "bash", claudeInstaller); err != nil {
		return err
	}
	localbin.EnsureInPath(stdout)
	return nil
}

// UninstallClaude removes the claude command and, for the native install,
// every downloaded version in ~/.local/share/claude. The settings in
// ~/.claude and ~/.claude.json stay.
func UninstallClaude(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	dataDir := claudeDataDir(exe)
	if err := RemoveBinary(ctx, exe, stdout, ClaudeCmd); err != nil {
		return err
	}
	if dataDir == "" {
		return nil
	}
	ui.Info(stdout, i18n.Tr("llm.run.removingVersions", i18n.Args{"dir": dataDir}))
	return exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "rm", "-rf", "--", dataDir)
}

// claudeDataDir returns ~/.local/share/claude when the claude found on PATH
// is the native installer's symlink into it, since every downloaded version
// lives there. Returns "" otherwise (e.g. installed through npm), in which
// case only the binary is removed.
func claudeDataDir(exe *executor.Executor) string {
	p, ok := exe.Which(ClaudeCmd)
	if !ok {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	target, err := filepath.EvalSymlinks(p)
	if err != nil {
		return ""
	}
	dataDir := filepath.Join(home, ".local", "share", "claude")
	if rel, err := filepath.Rel(dataDir, target); err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}
	return dataDir
}

// RemoveBinary deletes cmd's resolved path; a cmd not on PATH is reported,
// not silently skipped.
func RemoveBinary(ctx context.Context, exe *executor.Executor, stdout io.Writer, cmd string) error {
	p, ok := exe.Which(cmd)
	if !ok {
		ui.Warning(stdout, i18n.Tr("llm.run.notInPath", i18n.Args{"name": cmd}))
		return nil
	}
	return exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "rm", "-f", "--", p)
}

// geminiInstallScript installs $1 with nvm's npm after checking that the
// Node.js in use is at least major $2; $3 is the message for a missing
// npm and $4 the one for an older Node.js ({version} is replaced).
const geminiInstallScript = `set -e
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && . "$NVM_DIR/nvm.sh"
if ! command -v npm >/dev/null 2>&1; then
    printf '%s\n' "$3" >&2
    exit 1
fi
version=$(node -p 'process.versions.node')
if [ "${version%%.*}" -lt "$2" ]; then
    printf '%s\n' "${4//\{version\}/$version}" >&2
    exit 1
fi
npm install -g "$1"
`

// InstallGemini installs Node.js through nvm when it is missing, then the
// pinned Gemini CLI with npm.
func InstallGemini(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	if err := InstallNode(ctx, exe, stdout); err != nil {
		return err
	}
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	return exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "bash", "-c", geminiInstallScript, "--",
		geminiPackage, geminiNodeMajor, i18n.Tr("dev.npmMissing", nil),
		i18n.Tr("agentcli.geminiOldNode", i18n.Args{"min": geminiNodeMajor}))
}

// UninstallGemini removes the Gemini CLI with npm; ~/.gemini stays.
func UninstallGemini(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	return localbin.RunNPMGlobal(ctx, exe, stdout, "uninstall", "@google/gemini-cli")
}
