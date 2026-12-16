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

package ai

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// RemoveContext removes from dir the context files Perci generated that
// are still what some Perci version wrote: AGENTS.md (unless it holds
// rules written by hand), each standard under .instructions/ that is
// applied or outdated (GuideStatus), and every agent's files (stubs,
// Claude Code rules and read rules, Gemini ignore files, the OpenCode
// project rules entry). Edited files and .instructions/PROJECT.md stay,
// with a warning for each edited file. Progress goes to stdout.
func RemoveContext(ctx context.Context, exe *executor.Executor, dir string, stdout io.Writer) error {
	return removeContext(ctx, exe, dir, dir, stdout)
}

// PreviewRemove tells what RemoveContext(dir, …) would change in dir,
// without touching it.
func PreviewRemove(ctx context.Context, exe *executor.Executor, dir string) ([]Change, error) {
	return previewRun(dir, func(tmp string) error {
		return removeContext(ctx, exe, tmp, dir, io.Discard)
	})
}

// removeContext is RemoveContext working in dir while taking the list of
// files git tracks from gitDir (the project itself when dir is a preview
// copy of it).
func removeContext(ctx context.Context, exe *executor.Executor, dir, gitDir string, stdout io.Writer) error {
	agentsPath := filepath.Join(dir, "AGENTS.md")
	if info, err := os.Lstat(agentsPath); err == nil {
		data, err := os.ReadFile(agentsPath)
		if err != nil {
			return err
		}
		own, err := projectContent(string(data), NotesDir(gitDir))
		if err != nil {
			return err
		}
		if own != "" || !info.Mode().IsRegular() {
			ui.Warning(stdout, i18n.Tr("aic.run.agentsKept", i18n.Args{"path": agentsPath}))
		} else if err := os.Remove(agentsPath); err != nil {
			ui.Warning(stdout, i18n.Tr("aic.run.removeFailed", i18n.Args{"path": agentsPath, "error": err.Error()}))
		} else {
			ui.Info(stdout, i18n.Tr("aic.run.removed", i18n.Args{"path": agentsPath}))
		}
	}

	for _, m := range catalog() {
		switch GuideStatus(dir, m) {
		case StatusApplied, StatusOutdated:
			RemoveInstruction(dir, m, stdout)
		case StatusEdited:
			ui.Warning(stdout, i18n.Tr("aic.run.editedKept", i18n.Args{"path": ".instructions/" + filepath.Base(m.Instruction)}))
		}
	}

	if err := writeAgentFiles(dir, gitDir, trackedFiles(ctx, exe, gitDir, stdout), map[string]bool{}, nil, nil, grants{}, writeOpts{overwrite: true, backup: true}, stdout); err != nil {
		return err
	}
	// Only an empty folder goes; PROJECT.md keeps it.
	_ = os.Remove(filepath.Join(dir, ".instructions"))
	return nil
}
