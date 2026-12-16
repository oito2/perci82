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

// Notes groups: a folder under project_notes_path shared by several
// projects. Each member keeps its own notes folder (with its PROJECT.md)
// inside the group folder, its agents may write the whole group folder,
// and its AGENTS.md describes the group, the group's INDEX.md and the
// group's instructions.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

const (
	// maxGroupNameLen is the longest group name, in characters.
	maxGroupNameLen = 80
	// maxGroupInstructionsLen is the longest group instructions text, in
	// characters.
	maxGroupInstructionsLen = 4000
	// groupIndexName is the file of a group folder where the agents record
	// what each subfolder holds.
	groupIndexName = "INDEX.md"
	// groupEndMarker closes the group block of AGENTS.md.
	groupEndMarker = "<!-- Perci: end of notes group -->"
	// groupStartMarker opens the group block of AGENTS.md.
	groupStartMarker = "<!-- Perci: notes group -->"
)

// NotesGroup is a notes group as the GUI shows it: Dir is its absolute
// folder and Members the number of registered projects in it.
type NotesGroup struct {
	Name         string `json:"name"`
	Dir          string `json:"dir"`
	Instructions string `json:"instructions"`
	Members      int    `json:"members"`
}

// notesGroup is the group of a project's notes: its name, absolute folder
// and instructions.
type notesGroup struct {
	name, dir, instructions string
}

// Groups returns the notes groups, in alphabetical order.
func Groups() ([]NotesGroup, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	out := make([]NotesGroup, 0, len(cfg.AIContextGroups))
	for _, g := range cfg.AIContextGroups {
		n := 0
		for _, c := range cfg.AIContexts {
			if c.Group == g.Name {
				n++
			}
		}
		out = append(out, NotesGroup{Name: g.Name, Dir: groupDirIn(cfg, g), Instructions: g.Instructions, Members: n})
	}
	return out, nil
}

// groupIndex returns the index of the group name in cfg, compared without
// regard to case, or -1.
func groupIndex(cfg *config.Config, name string) int {
	return slices.IndexFunc(cfg.AIContextGroups, func(g config.AIContextGroup) bool { return strings.EqualFold(g.Name, name) })
}

// groupDirIn returns the absolute folder of g under cfg's
// project_notes_path, or "" without one.
func groupDirIn(cfg *config.Config, g config.AIContextGroup) string {
	if cfg.ProjectNotesPath == "" {
		return ""
	}
	return filepath.Join(cfg.ProjectNotesPath, filepath.FromSlash(g.Path))
}

// groupNamed returns the group name of cfg, or nil when name is "" or no
// group has it.
func groupNamed(cfg *config.Config, name string) *notesGroup {
	if name == "" || cfg.ProjectNotesPath == "" {
		return nil
	}
	i := groupIndex(cfg, name)
	if i < 0 {
		return nil
	}
	g := cfg.AIContextGroups[i]
	return &notesGroup{name: g.Name, dir: groupDirIn(cfg, g), instructions: g.Instructions}
}

// groupRel returns the folder of the group name relative to
// project_notes_path, or "" when there is no such group.
func groupRel(cfg *config.Config, name string) string {
	if name == "" {
		return ""
	}
	if i := groupIndex(cfg, name); i >= 0 {
		return filepath.FromSlash(cfg.AIContextGroups[i].Path)
	}
	return ""
}

// notesOf returns the notes folder and the notes group of the project in
// dir (see NotesDir); both are empty when the config can't be read.
func notesOf(dir string) (string, *notesGroup) {
	cfg, err := config.Load()
	if err != nil {
		return "", nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", nil
	}
	for _, c := range cfg.AIContexts {
		if c.Path == abs {
			return notesDirIn(cfg, abs), groupNamed(cfg, c.Group)
		}
	}
	return notesDirIn(cfg, abs), nil
}

// ContextGroup returns the notes group of the registered project at path,
// or "" when it has none.
func ContextGroup(path string) string {
	cfg, err := config.Load()
	if err != nil {
		return ""
	}
	for _, c := range cfg.AIContexts {
		if c.Path == filepath.Clean(path) {
			if groupNamed(cfg, c.Group) != nil {
				return c.Group
			}
			return ""
		}
	}
	return ""
}

// normalizeGroup trims name and instructions and checks their lengths: a
// name of 1 to maxGroupNameLen characters without a line break, and
// instructions of up to maxGroupInstructionsLen characters.
func normalizeGroup(name, instructions string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", i18n.NewError("notes.group.empty")
	}
	if utf8.RuneCountInString(name) > maxGroupNameLen || strings.ContainsAny(name, "\r\n") {
		return "", "", errors.New(i18n.Tr("notes.group.tooLong", i18n.Args{"max": maxGroupNameLen}))
	}
	instructions = strings.TrimSpace(strings.ReplaceAll(instructions, "\r\n", "\n"))
	if utf8.RuneCountInString(instructions) > maxGroupInstructionsLen || strings.Contains(instructions, "<!--") {
		return "", "", errors.New(i18n.Tr("notes.group.instructionsTooLong", i18n.Args{"max": maxGroupInstructionsLen}))
	}
	return name, instructions, nil
}

// checkGroupFolder checks dir as the folder of the group self ("" for a
// new group) and returns it relative to project_notes_path. The folder
// must be absolute and strictly inside project_notes_path (links
// resolved), a folder when it exists, apart from the folder of every
// other group and of every registered project, and not inside a
// project's notes folder (a project's notes folder may be the group
// folder or lie inside it).
func checkGroupFolder(cfg *config.Config, self, dir string) (string, error) {
	if cfg.ProjectNotesPath == "" {
		return "", i18n.NewError("notes.err.noBase")
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New(i18n.Tr("notes.err.notAbs", i18n.Args{"path": dir}))
	}
	base := filepath.Clean(cfg.ProjectNotesPath)
	dir = filepath.Clean(dir)
	outside := errors.New(i18n.Tr("notes.err.outside", i18n.Args{"path": dir, "base": base}))
	rel, err := filepath.Rel(base, dir)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return "", outside
	}
	if !fsutil.Within(fsutil.ResolveExisting(dir), fsutil.ResolveExisting(base)) {
		return "", outside
	}
	info, err := os.Lstat(dir)
	switch {
	case err == nil && !info.IsDir():
		return "", errors.New(i18n.Tr("notes.err.notFolder", i18n.Args{"path": dir}))
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return "", err
	}
	for _, g := range cfg.AIContextGroups {
		if g.Name != self && notesOverlap(rel, filepath.FromSlash(g.Path)) {
			return "", errors.New(i18n.Tr("notes.group.overlap", i18n.Args{"path": dir, "name": g.Name}))
		}
	}
	names := notesNames(cfg, "")
	for _, c := range cfg.AIContexts {
		if fsutil.Within(rel, names[c.Path]) {
			return "", errors.New(i18n.Tr("notes.err.inUse", i18n.Args{"path": dir, "name": c.Name}))
		}
	}
	real := fsutil.ResolveExisting(dir)
	for _, c := range cfg.AIContexts {
		p := fsutil.ResolveExisting(c.Path)
		if real == p || fsutil.Within(real, p) || fsutil.Within(p, real) {
			return "", errors.New(i18n.Tr("notes.err.project", i18n.Args{"path": dir, "project": c.Path}))
		}
	}
	return rel, nil
}

// SaveGroup creates the notes group name (from "") or changes the group
// from: its name, folder dir and instructions. The folder of a group with
// members can't change; renaming moves its members along. No file
// changes; members show as outdated until updated.
func SaveGroup(from, name, dir, instructions string) (string, error) {
	name, instructions, err := normalizeGroup(name, instructions)
	if err != nil {
		return "", err
	}
	return name, config.Update(func(cfg *config.Config) error {
		i := -1
		if from != "" {
			if i = slices.IndexFunc(cfg.AIContextGroups, func(g config.AIContextGroup) bool { return g.Name == from }); i < 0 {
				return errors.New(i18n.Tr("notes.group.notFound", i18n.Args{"name": from}))
			}
		}
		if j := groupIndex(cfg, name); j >= 0 && j != i {
			return errors.New(i18n.Tr("notes.group.exists", i18n.Args{"name": name}))
		}
		rel, err := checkGroupFolder(cfg, from, dir)
		if err != nil {
			return err
		}
		g := config.AIContextGroup{Name: name, Path: filepath.ToSlash(rel), Instructions: instructions}
		if i < 0 {
			cfg.AIContextGroups = append(cfg.AIContextGroups, g)
		} else {
			if cfg.AIContextGroups[i].Path != g.Path && slices.ContainsFunc(cfg.AIContexts, func(c config.AIContext) bool { return c.Group == from }) {
				return errors.New(i18n.Tr("notes.group.inUse", i18n.Args{"name": from}))
			}
			cfg.AIContextGroups[i] = g
			for k := range cfg.AIContexts {
				if cfg.AIContexts[k].Group == from {
					cfg.AIContexts[k].Group = name
				}
			}
		}
		slices.SortFunc(cfg.AIContextGroups, func(a, b config.AIContextGroup) int {
			if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
				return c
			}
			return strings.Compare(a.Name, b.Name)
		})
		return nil
	})
}

// DeleteGroup removes the notes group name; a group with members is
// refused. Nothing on disk changes.
func DeleteGroup(name string) error {
	return config.Update(func(cfg *config.Config) error {
		i := slices.IndexFunc(cfg.AIContextGroups, func(g config.AIContextGroup) bool { return g.Name == name })
		if i < 0 {
			return errors.New(i18n.Tr("notes.group.notFound", i18n.Args{"name": name}))
		}
		if slices.ContainsFunc(cfg.AIContexts, func(c config.AIContext) bool { return c.Group == name }) {
			return errors.New(i18n.Tr("notes.group.inUse", i18n.Args{"name": name}))
		}
		cfg.AIContextGroups = slices.Delete(cfg.AIContextGroups, i, i+1)
		return nil
	})
}

// DefaultNotesDir returns the notes folder the project at path gets by
// default in the group ("" for none): <group folder or
// project_notes_path>/<project folder name>, with a -2, -3... suffix while
// that overlaps the notes folder of another registered project or (out
// of a group) a group folder. "" without project_notes_path or when the
// group doesn't exist.
func DefaultNotesDir(cfg *config.Config, path, group string) string {
	if cfg.ProjectNotesPath == "" {
		return ""
	}
	prefix := ""
	if group != "" {
		if prefix = groupRel(cfg, group); prefix == "" {
			return ""
		}
	}
	path = filepath.Clean(path)
	names := notesNames(cfg, "")
	taken := map[string]bool{}
	for _, c := range cfg.AIContexts {
		if c.Path != path && names[c.Path] != prefix {
			taken[names[c.Path]] = true
		}
	}
	if group == "" {
		for _, g := range cfg.AIContextGroups {
			taken[filepath.FromSlash(g.Path)] = true
		}
	}
	base := filepath.Base(path)
	name := filepath.Join(prefix, base)
	for n := 2; notesTaken(taken, name); n++ {
		name = filepath.Join(prefix, fmt.Sprintf("%s-%d", base, n))
	}
	return filepath.Join(cfg.ProjectNotesPath, name)
}

// isGroupFolder reports whether path is the folder of a notes group: one
// of the groups' folders, or a folder holding the INDEX.md Perci writes.
func isGroupFolder(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	if cfg, err := config.Load(); err == nil {
		for _, g := range cfg.AIContextGroups {
			if groupDirIn(cfg, g) == filepath.Clean(path) {
				return true
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(path, groupIndexName))
	if err != nil {
		return false
	}
	tpl, err := readTpl("templates/INDEX.md")
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(tpl, "\n")
	return strings.HasPrefix(string(data), first+"\n")
}

// isGrantedFolder reports whether path is a folder Perci grants the
// agents: a notes folder or a group folder.
func isGrantedFolder(path string) bool {
	return isNotesFolder(path) || isGroupFolder(path)
}

// groupSection is the block of AGENTS.md describing g, its INDEX.md and
// its instructions, between groupStartMarker and groupEndMarker.
func groupSection(g *notesGroup) (string, error) {
	tpl, err := readTpl("templates/NOTES-GROUP.md")
	if err != nil {
		return "", err
	}
	text := strings.TrimRight(tpl, "\n")
	text = strings.ReplaceAll(text, "{{GROUP_NAME}}", g.name)
	text = strings.ReplaceAll(text, "{{GROUP_DIR}}", g.dir)
	if g.instructions != "" {
		text = strings.Replace(text, groupEndMarker, "Instructions of this group:\n\n"+g.instructions+"\n"+groupEndMarker, 1)
	}
	return text, nil
}

// withoutGroupSection returns text without its group block (the lines
// from groupStartMarker to groupEndMarker).
func withoutGroupSection(text string) string {
	start := strings.Index(text, groupStartMarker)
	if start < 0 {
		return text
	}
	end := strings.Index(text[start:], groupEndMarker)
	if end < 0 {
		return text[:start]
	}
	return text[:start] + text[start+end+len(groupEndMarker):]
}

// ensureGroupIndex creates the folder of g and its INDEX.md when they are
// missing; an existing INDEX.md is never changed.
func ensureGroupIndex(g *notesGroup, stdout io.Writer) error {
	if g == nil {
		return nil
	}
	path := filepath.Join(g.dir, groupIndexName)
	if _, err := os.Lstat(path); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(g.dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", g.dir, err)
	}
	tpl, err := readTpl("templates/INDEX.md")
	if err != nil {
		return err
	}
	if err := fsutil.WriteGenerated(path, []byte(tpl), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	ui.Info(stdout, i18n.Tr("aic.run.created", i18n.Args{"path": path}))
	return nil
}

// groupChanges is the part of notesChanges about g: its INDEX.md when it
// is missing.
func groupChanges(g *notesGroup) []Change {
	if g == nil {
		return nil
	}
	path := filepath.Join(g.dir, groupIndexName)
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return []Change{{Path: path, Action: "create"}}
	}
	return nil
}
