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

// Package rcpath adds and removes the lines Perci82 Dev writes to the
// user's shell rc files (a PATH export, an init hook), and reports each
// change on the action's output.
package rcpath

import (
	"io"
	"path/filepath"

	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/shellrc"
	"github.com/oito2/perci82/internal/ui"
)

// Files returns every rc file shellrc.File can name under home: ~/.bashrc,
// ~/.zshrc and fish's config.fish. A line added to the current shell's rc
// file is removed from all of them, so a shell changed between the install
// and the removal leaves nothing behind.
func Files(home string) []string {
	return []string{
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".config", "fish", "config.fish"),
	}
}

// Add appends line (preceded by comment, when non-empty) to rc unless it is
// already there. A failure is reported as a warning; an appended line is
// reported with the addedKey message ({path} is rc), or not at all when
// addedKey is empty.
func Add(stdout io.Writer, rc, comment, line, addedKey string) {
	appended, err := shellrc.AppendIfMissing(rc, comment, line)
	switch {
	case err != nil:
		ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": rc, "error": err.Error()}))
	case appended && addedKey != "":
		ui.Info(stdout, i18n.Tr(addedKey, i18n.Args{"path": rc}))
	}
}

// EnsurePath adds a PATH line (with its comment) to the current shell's rc
// file under home.
func EnsurePath(stdout io.Writer, home, comment, line string) {
	Add(stdout, shellrc.File(home), comment, line, "dev.pathUpdated")
}

// Remove strips each of lines (with comment right above it, when non-empty)
// from every file in candidates. Each failure is reported as a warning;
// each file changed is reported with the removedKey message ({path} is the
// file), or not at all when removedKey is empty.
func Remove(stdout io.Writer, candidates []string, comment string, lines []string, removedKey string) {
	candidates = shellrc.Dedup(candidates)
	for _, line := range lines {
		for _, res := range shellrc.RemoveEntry(candidates, comment, line) {
			switch {
			case res.Err != nil:
				ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": res.Path, "error": res.Err.Error()}))
			case removedKey != "":
				ui.Info(stdout, i18n.Tr(removedKey, i18n.Args{"path": res.Path}))
			}
		}
	}
}

// RemovePath removes PATH lines (with their comment) from every rc file
// EnsurePath may have written under home (Files).
func RemovePath(stdout io.Writer, home, comment string, lines ...string) {
	Remove(stdout, Files(home), comment, lines, "dev.pathRemoved")
}
