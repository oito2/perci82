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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
)

// States of a standard in a project (GuideStatus).
const (
	StatusApplied  = "applied"  // identical to what this version writes
	StatusOutdated = "outdated" // what an earlier Perci version wrote
	StatusEdited   = "edited"   // changed by hand (Aplicar replaces it, keeping a .perci-bak)
)

// GuideStatus tells the state of model's standard in dir: "" when it is
// not there, else StatusApplied, StatusOutdated or StatusEdited. A copy
// under a previous file name (Model.Legacy) counts as outdated.
func GuideStatus(dir string, model Model) string {
	data, err := os.ReadFile(filepath.Join(dir, ".instructions", filepath.Base(model.Instruction)))
	if err != nil {
		for _, name := range model.Legacy {
			if _, err := os.Stat(filepath.Join(dir, ".instructions", name)); err == nil {
				return StatusOutdated
			}
		}
		return ""
	}
	if current, err := renderInstruction(dir, model); err == nil && string(data) == current {
		return StatusApplied
	}
	if model.Name == phpPerciName && signedUnedited(string(data)) {
		return StatusOutdated
	}
	if model.Custom {
		if customSignedUnedited(string(data)) {
			return StatusOutdated
		}
		return StatusEdited
	}
	sum := sha256.Sum256(data)
	if slices.Contains(templateHistory[filepath.Base(model.Instruction)], hex.EncodeToString(sum[:])) {
		return StatusOutdated
	}
	return StatusEdited
}

// flutterPubspec matches a pubspec.yaml that depends on the Flutter SDK or
// has a top-level flutter section.
var flutterPubspec = regexp.MustCompile(`(?m)^\s*sdk:\s*flutter\b|^flutter:`)

// SuggestPreset names the project type (Presets) the files in dir point
// to, or "" when none does.
func SuggestPreset(dir string) string {
	read := func(name string) string {
		data, _ := readCapped(filepath.Join(dir, name))
		return string(data)
	}
	isDir := func(name string) bool {
		info, err := os.Stat(filepath.Join(dir, name))
		return err == nil && info.IsDir()
	}
	goMod := read("go.mod")
	switch {
	case strings.Contains(read("version.php"), "$plugin->component"):
		return "Plugin Moodle"
	case isDir("src-tauri"):
		return "Aplicativo Rust + Tauri v2"
	case read("project.godot") != "":
		return "Jogo Godot (Android)"
	case strings.Contains(goMod, "github.com/wailsapp/wails/v3"):
		return "Aplicativo Go + Wails"
	case strings.Contains(goMod, "github.com/modelcontextprotocol/go-sdk"):
		return "Servidor MCP em Go"
	case read("Cargo.toml") != "":
		return "Ferramenta Rust"
	case read("pubspec.yaml") != "" && !flutterPubspec.MatchString(read("pubspec.yaml")):
		return "Ferramenta Dart"
	case strings.Contains(read("composer.json"), `"slim/slim"`):
		return "Sistema PHP + Slim"
	}
	return ""
}

// Change is one file an Aplicar would create, update or remove, with its
// path relative to the project folder.
type Change struct {
	Path   string
	Action string // "create", "update" or "remove"
}

// previewFiles are the files a generation reads or writes outside the
// previewDirs folders.
var previewFiles = []string{
	"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".aiexclude", ".geminiignore", ".claudeignore",
	openCodeConfig, "opencode.jsonc", claudeSettingsPath,
	geminiSettingsPath, codexConfigPath, codexRulesPath,
	"version.php", filepath.Join("public", "version.php"),
}

// previewDirs are the folders whose files a generation writes.
var previewDirs = []string{".instructions", claudeRulesDir}

// snapshot reads the files of root a generation reads or writes, keyed by
// their path relative to root; links are followed.
func snapshot(root string) map[string][]byte {
	files := map[string][]byte{}
	for _, rel := range previewFiles {
		if data, err := os.ReadFile(filepath.Join(root, rel)); err == nil {
			files[rel] = data
		}
	}
	for _, d := range previewDirs {
		_ = filepath.WalkDir(filepath.Join(root, d), func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil //nolint:nilerr // an unreadable entry is skipped, the walk goes on
			}
			if rel, err := filepath.Rel(root, path); err == nil {
				if data, err := os.ReadFile(path); err == nil { //nolint:gosec // read only, to compare with what a generation writes; links are followed on purpose
					files[rel] = data
				}
			}
			return nil
		})
	}
	return files
}

// Preview tells what GenerateSharedFiles(dir, active, agentIDs, true, …)
// would change in dir and in its notes folder (notesChanges), without
// touching them: the generation runs on a
// temporary copy of the files it reads or writes, with git's file list
// taken from dir. Links are copied as their content, so nothing they point
// to is written; a CLAUDE.md or GEMINI.md linked to AGENTS.md is left out
// of the result (it changes with AGENTS.md).
func Preview(ctx context.Context, exe *executor.Executor, dir string, active []Model, agentIDs []string) ([]Change, error) {
	return preview(ctx, exe, dir, active, agentIDs, writeOpts{overwrite: true, backup: true})
}

// PreviewWithNotes tells what RegenerateWithNotes(dir, active, agentIDs,
// …, notesDir, group) would change, like Preview: for a registered
// project whose notes folder moves, a "move" change ("<from> → <to>") and
// the notes changes as they will be after the move, or a "keep" change
// naming its current notes folder when notesDir already holds something.
func PreviewWithNotes(ctx context.Context, exe *executor.Executor, dir string, active []Model, agentIDs []string, notesDir, group string) ([]Change, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if notesDir == "" {
		notesDir = DefaultNotesDir(cfg, dir, group)
	}
	if _, err := CheckNotesFolder(cfg, dir, notesDir, group); err != nil {
		return nil, err
	}
	return preview(ctx, exe, dir, active, agentIDs, writeOpts{overwrite: true, backup: true, notesDir: filepath.Clean(notesDir), group: groupNamed(cfg, group), setNotes: true})
}

// preview is Preview and PreviewWithNotes: o.setNotes says whether
// o.notesDir replaces the recorded notes folder.
func preview(ctx context.Context, exe *executor.Executor, dir string, active []Model, agentIDs []string, o writeOpts) ([]Change, error) {
	if _, err := agentSet(agentIDs); err != nil {
		return nil, err
	}
	changes, err := previewRun(dir, func(tmp string) error {
		return generate(ctx, exe, tmp, dir, active, agentIDs, o, io.Discard)
	})
	if err != nil {
		return nil, err
	}
	notes, err := previewNotes(dir, o)
	if err != nil {
		return nil, err
	}
	changes = append(changes, notes...)
	resolved, _ := withRequired(active)
	if _, dropped := applicable(dir, resolved); dropped {
		changes = append(changes, Change{Path: ".instructions/PHP-PERCI82.md", Action: "skip"})
	}
	return changes, nil
}

// previewNotes is the part of a preview about the notes folder (see
// PreviewWithNotes).
func previewNotes(dir string, o writeOpts) ([]Change, error) {
	current, group := notesOf(dir)
	if !o.setNotes {
		return notesChanges(dir, current, group)
	}
	from := ""
	if _, err := FindContext(dir); err == nil {
		from = current
	} else if !errors.Is(err, ErrContextNotFound) {
		return nil, err
	}
	move, keep := notesMove(from, o.notesDir)
	if !move {
		changes, err := notesChanges(dir, o.notesDir, o.group)
		if keep {
			changes = append([]Change{{Path: from, Action: "keep"}}, changes...)
		}
		return changes, err
	}
	changes, err := notesChanges(dir, from, o.group)
	if err != nil {
		return nil, err
	}
	for i, c := range changes {
		if rel, err := filepath.Rel(from, c.Path); err == nil && filepath.IsLocal(rel) {
			changes[i].Path = filepath.Join(o.notesDir, rel)
		}
	}
	return append([]Change{{Path: from + " → " + o.notesDir, Action: "move"}}, changes...), nil
}

// previewRun tells what run changes when it works on a temporary copy of
// the files of dir a generation reads or writes (see Preview).
func previewRun(dir string, run func(tmp string) error) ([]Change, error) {
	tmp, err := os.MkdirTemp("", "perci-preview-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	before := snapshot(dir)
	for rel, data := range before {
		dest := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return nil, err
		}
	}
	if err := run(tmp); err != nil {
		return nil, err
	}
	after := snapshot(tmp)
	// Backups of replaced files are not changes of their own (the
	// confirmation says replaced files keep one).
	for rel := range after {
		if strings.HasSuffix(rel, ".perci-bak") {
			delete(after, rel)
			delete(before, rel)
		}
	}
	// A stub linked to AGENTS.md changes with it, not on its own.
	for _, stub := range []string{"CLAUDE.md", "GEMINI.md"} {
		if sameFile(filepath.Join(dir, stub), filepath.Join(dir, "AGENTS.md")) {
			delete(before, stub)
			delete(after, stub)
		}
	}

	var changes []Change
	for rel, data := range after {
		old, ok := before[rel]
		switch {
		case !ok:
			changes = append(changes, Change{Path: rel, Action: "create"})
		case !bytes.Equal(old, data):
			changes = append(changes, Change{Path: rel, Action: "update"})
		}
	}
	for rel := range before {
		if _, ok := after[rel]; !ok {
			changes = append(changes, Change{Path: rel, Action: "remove"})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, nil
}
