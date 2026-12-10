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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// TransferKind and TransferVersion identify the AI contexts export file
// and the version of its format this build writes and reads.
const (
	TransferKind    = "perci-ai-contexts"
	TransferVersion = 1
)

// TransferFile is the AI contexts export file: the registered folders
// with their standards, agents and category, and the custom contexts and
// notes groups they use.
type TransferFile struct {
	Kind     string            `yaml:"kind" json:"kind"`
	Version  int               `yaml:"version" json:"version"`
	Contexts []TransferContext `yaml:"contexts" json:"contexts"`
	Custom   []CustomContext   `yaml:"custom_contexts,omitempty" json:"custom"`
	Groups   []TransferGroup   `yaml:"notes_groups,omitempty" json:"groups"`
}

// TransferGroup is a notes group of a TransferFile; Path is relative to
// project_notes_path (written with "/").
type TransferGroup struct {
	Name         string `yaml:"name" json:"name"`
	Path         string `yaml:"path" json:"path"`
	Instructions string `yaml:"instructions,omitempty" json:"instructions"`
}

// TransferContext is one folder of a TransferFile. With Relative, Path is
// relative to the workspace folder (written with "/"); otherwise it is
// absolute. Notes, when set, is the project's notes folder relative to
// project_notes_path (written with "/"); it is left out when the project
// uses the default one, its folder's name. Group names the notes group of
// the file it belongs to.
type TransferContext struct {
	Name     string   `yaml:"name" json:"name"`
	Path     string   `yaml:"path" json:"path"`
	Relative bool     `yaml:"relative,omitempty" json:"relative"`
	Models   []string `yaml:"models,omitempty" json:"models"`
	Agents   []string `yaml:"agents" json:"agents"`
	Category string   `yaml:"category,omitempty" json:"category"`
	Notes    string   `yaml:"notes,omitempty" json:"notes"`
	Group    string   `yaml:"group,omitempty" json:"group"`
}

// ErrNothingToExport is returned when an export would hold no folder.
var ErrNothingToExport = i18n.NewError("aic.nothingToExport")

// Exportable converts contexts into an export file: a folder inside
// workspace gets its path relative to it, any other keeps its absolute
// path. A recorded notes folder other than the folder's name goes along,
// and so do the notes groups of this machine the folders belong to.
func Exportable(contexts []config.AIContext, workspace string) TransferFile {
	f := TransferFile{Kind: TransferKind, Version: TransferVersion, Contexts: []TransferContext{}}
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}
	for _, c := range contexts {
		t := TransferContext{Name: c.Name, Path: c.Path, Models: c.Models, Agents: c.Agents, Category: c.Category}
		if i := slices.IndexFunc(cfg.AIContextGroups, func(g config.AIContextGroup) bool { return g.Name == c.Group }); c.Group != "" && i >= 0 {
			t.Group = c.Group
			if !slices.ContainsFunc(f.Groups, func(g TransferGroup) bool { return g.Name == c.Group }) {
				g := cfg.AIContextGroups[i]
				f.Groups = append(f.Groups, TransferGroup{Name: g.Name, Path: g.Path, Instructions: g.Instructions})
			}
		}
		if c.Notes != "" && c.Notes != filepath.Base(c.Path) {
			t.Notes = filepath.ToSlash(c.Notes)
		}
		if workspace != "" {
			if rel, err := filepath.Rel(filepath.Clean(workspace), c.Path); err == nil && rel != "." && filepath.IsLocal(rel) {
				t.Path, t.Relative = filepath.ToSlash(rel), true
			}
		}
		f.Contexts = append(f.Contexts, t)
	}
	f.Custom = usedCustom(f.Contexts)
	return f
}

// usedCustom returns the custom contexts of this machine that contexts
// use, ordered by name.
func usedCustom(contexts []TransferContext) []CustomContext {
	list, _ := CustomContexts()
	var out []CustomContext
	for _, c := range list {
		if slices.ContainsFunc(contexts, func(t TransferContext) bool { return slices.Contains(t.Models, CustomModelName(c.ID)) }) {
			out = append(out, c)
		}
	}
	return out
}

// WriteTransfer writes f to path as YAML, atomically, readable only by the
// user.
func WriteTransfer(path string, f TransferFile) error {
	if len(f.Contexts) == 0 {
		return ErrNothingToExport
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return fmt.Errorf("generate yaml: %w", err)
	}
	if err := fsutil.WriteFileAtomic(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// LoadTransfer reads and validates the export file at path. Unknown keys
// are refused, so a file of another kind is not mistaken for one.
func LoadTransfer(path string) (TransferFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TransferFile{}, fmt.Errorf("read %s: %w", path, err)
	}
	var f TransferFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil || f.Kind != TransferKind {
		return TransferFile{}, errors.New(i18n.Tr("aic.notTransferFile", i18n.Args{"path": path}))
	}
	if err := f.Validate(); err != nil {
		return TransferFile{}, fmt.Errorf("%s: %w", i18n.Tr("aic.invalidFile", nil), err)
	}
	return f, nil
}

// Validate checks the format version and every folder: a valid name
// (normalizeName), unique in the file; a clean path, relative and inside
// the workspace when Relative, absolute otherwise, unique in the file.
// Standards and agents this version does not know are not an error here
// (PlanImport reports them).
func (f TransferFile) Validate() error {
	switch {
	case f.Version == 0:
		return i18n.NewError("git.noVersion")
	case f.Version > TransferVersion:
		return errors.New(i18n.Tr("git.newerVersion", i18n.Args{"version": f.Version, "supported": TransferVersion}))
	}
	var seen []config.AIContext
	for _, t := range f.Contexts {
		name, err := normalizeName(seen, t.Name, "")
		if err != nil {
			return fmt.Errorf("folder %q: %w", t.Path, err)
		}
		if name != t.Name {
			return fmt.Errorf("name with spaces at its ends: %q", t.Name)
		}
		if err := checkTransferPath(t); err != nil {
			return fmt.Errorf("context %q: %w", t.Name, err)
		}
		// A relative path never starts with "/", so it never equals an
		// absolute one.
		if slices.ContainsFunc(seen, func(c config.AIContext) bool { return c.Path == t.Path }) {
			return fmt.Errorf("context %q: the folder %s appears more than once", t.Name, t.Path)
		}
		seen = append(seen, config.AIContext{Name: name, Path: t.Path})
	}
	for i, g := range f.Groups {
		name, instructions, err := normalizeGroup(g.Name, g.Instructions)
		if err != nil || name != g.Name || instructions != g.Instructions {
			return fmt.Errorf("notes group %q: invalid name or instructions", g.Name)
		}
		if slices.ContainsFunc(f.Groups[:i], func(o TransferGroup) bool { return strings.EqualFold(o.Name, g.Name) }) {
			return fmt.Errorf("notes group %q appears more than once", g.Name)
		}
		if !filepath.IsLocal(filepath.FromSlash(g.Path)) || filepath.ToSlash(filepath.Clean(g.Path)) != g.Path {
			return fmt.Errorf("notes group %q: invalid path %q", g.Name, g.Path)
		}
	}
	for _, t := range f.Contexts {
		if t.Group != "" && !slices.ContainsFunc(f.Groups, func(g TransferGroup) bool { return g.Name == t.Group }) {
			return fmt.Errorf("context %q: unknown notes group %q", t.Name, t.Group)
		}
	}
	var ids []string
	for _, c := range f.Custom {
		if !validCustomID(c.ID) || slices.Contains(ids, c.ID) {
			return fmt.Errorf("custom context %q: invalid or repeated id %q", c.Name, c.ID)
		}
		if n := c.normalize(); n != c {
			return fmt.Errorf("custom context %q: not in normal form", c.Name)
		}
		if err := c.check(); err != nil {
			return fmt.Errorf("custom context %q: %w", c.Name, err)
		}
		ids = append(ids, c.ID)
	}
	return nil
}

// fileModels is the catalog plus the custom contexts of f this machine
// does not have yet: the standards an import of f can use.
func (f TransferFile) fileModels() []Model {
	all := catalog()
	for _, c := range f.Custom {
		if !slices.ContainsFunc(all, func(m Model) bool { return m.Name == CustomModelName(c.ID) }) {
			all = append(all, c.model())
		}
	}
	return all
}

// modelsIn returns the standards of all named by names, in all's order.
func modelsIn(all []Model, names []string) []Model {
	var out []Model
	for _, m := range all {
		if slices.Contains(names, m.Name) {
			out = append(out, m)
		}
	}
	return out
}

// checkTransferPath requires a clean path: relative, below the workspace
// and written with "/" when t.Relative; absolute otherwise. A notes folder
// must be relative, clean and written with "/".
func checkTransferPath(t TransferContext) error {
	if t.Notes != "" && (!filepath.IsLocal(filepath.FromSlash(t.Notes)) || filepath.ToSlash(filepath.Clean(t.Notes)) != t.Notes) {
		return fmt.Errorf("invalid notes folder: %q", t.Notes)
	}
	if t.Relative {
		if t.Path == "" || t.Path == "." || !filepath.IsLocal(filepath.FromSlash(t.Path)) || filepath.ToSlash(filepath.Clean(t.Path)) != t.Path {
			return fmt.Errorf("invalid relative path: %q", t.Path)
		}
		return nil
	}
	if !filepath.IsAbs(t.Path) || filepath.Clean(t.Path) != t.Path {
		return fmt.Errorf("invalid path: %q", t.Path)
	}
	return nil
}

// resolvePath is t's folder on this machine: its absolute path, or its
// relative path joined to workspace.
func (t TransferContext) resolvePath(workspace string) string {
	if t.Relative {
		return filepath.Join(workspace, filepath.FromSlash(t.Path))
	}
	return t.Path
}

// Import states of a folder (ImportContext.State).
const (
	ImportApply      = "apply"      // the folder exists: its context is generated and it is registered
	ImportPending    = "pending"    // the folder does not exist: registered as pending
	ImportRegistered = "registered" // the folder is already registered here: kept as it is, skipped
	ImportInvalid    = "invalid"    // cannot be imported (Reason)
)

// ImportContext is one folder of an export file checked against this
// machine: Path is its folder here, Models and Agents the ones this
// version knows, Unknown the standards and agents it does not (left out),
// Reason why it cannot be imported (State ImportInvalid). Notes is the
// notes folder the folder gets here ("" without project_notes_path), and
// NotesDefault says the file's notes folder or notes group can't be used
// here (taken or invalid), so the default one is. Group is the notes group
// the folder joins here ("" for none).
type ImportContext struct {
	Name         string   `json:"name"`
	Path         string   `json:"path"`
	Models       []string `json:"models"`
	Agents       []string `json:"agents"`
	Category     string   `json:"category"`
	Unknown      []string `json:"unknown"`
	State        string   `json:"state"`
	Reason       string   `json:"reason"`
	Notes        string   `json:"notes"`
	NotesDefault bool     `json:"notesDefault"`
	Group        string   `json:"group"`
}

// ImportPick names one folder of an export file (by its name in the file)
// to import as Name; Path, when set, replaces the folder the file gives.
type ImportPick struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	Path   string `json:"path"`
}

// knownSelection splits t's standards and agents into the ones this
// version knows (all) and the ones it does not.
func knownSelection(t TransferContext, all []Model) (ms, ids, unknown []string) {
	ms, unknown = []string{}, []string{}
	for _, name := range t.Models {
		if slices.ContainsFunc(all, func(m Model) bool { return m.Name == name }) {
			ms = append(ms, name)
		} else {
			unknown = append(unknown, name)
		}
	}
	ids = []string{}
	for _, id := range t.Agents {
		if slices.ContainsFunc(agents, func(a Agent) bool { return a.ID == id }) {
			ids = append(ids, id)
		} else {
			unknown = append(unknown, id)
		}
	}
	return ms, ids, unknown
}

// planOne checks t, to be placed at path, against the registered
// contexts; all holds the standards the import can use.
func planOne(t TransferContext, path string, contexts []config.AIContext, all []Model) ImportContext {
	ms, ids, unknown := knownSelection(t, all)
	ic := ImportContext{Name: t.Name, Path: path, Models: ms, Agents: ids, Category: strings.TrimSpace(t.Category), Unknown: unknown}
	switch {
	case len(ids) == 0:
		ic.State, ic.Reason = ImportInvalid, i18n.Tr("aic.noKnownAgent", nil)
	case slices.ContainsFunc(contexts, func(c config.AIContext) bool { return c.Path == path }):
		ic.State, ic.Reason = ImportRegistered, i18n.Tr("aic.alreadyRegistered", nil)
	default:
		info, err := os.Stat(path)
		switch {
		case err == nil && !info.IsDir():
			ic.State, ic.Reason = ImportInvalid, i18n.Tr("aic.notAFolder", nil)
		case err == nil:
			ic.State = ImportApply
		default:
			ic.State = ImportPending
		}
	}
	return ic
}

// checkFileFolder marks plan invalid when its folder, as the import file
// gives it, is one Perci must not write agent files into without the user
// choosing it in the file picker: the home folder, a folder above it, a
// hidden folder of it (~/.claude, ~/.config...), or a relative folder that
// a link leads out of the workspace.
func checkFileFolder(plan *ImportContext, t TransferContext, workspace string) {
	if plan.State != ImportApply && plan.State != ImportPending {
		return
	}
	if reason := fileFolderProblem(plan.Path, t.Relative, workspace); reason != "" {
		plan.State, plan.Reason = ImportInvalid, reason
	}
}

// fileFolderProblem is checkFileFolder's reason for path, or "".
func fileFolderProblem(path string, relative bool, workspace string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return i18n.Tr("aic.folderTooWide", i18n.Args{"path": path})
	}
	home = resolveExisting(filepath.Clean(home))
	real := resolveExisting(path)
	if rel, err := filepath.Rel(real, home); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return i18n.Tr("aic.folderTooWide", i18n.Args{"path": path})
	}
	if rel, err := filepath.Rel(home, real); err == nil && filepath.IsLocal(rel) {
		if first, _, _ := strings.Cut(filepath.ToSlash(rel), "/"); strings.HasPrefix(first, ".") {
			return i18n.Tr("aic.folderTooWide", i18n.Args{"path": path})
		}
	}
	if relative {
		ws := resolveExisting(filepath.Clean(workspace))
		if rel, err := filepath.Rel(ws, real); err != nil || !filepath.IsLocal(rel) {
			return i18n.Tr("aic.folderOutsideWorkspace", i18n.Args{"path": path})
		}
	}
	return ""
}

// resolveExisting resolves the links of the deepest existing part of
// path and joins the rest to it.
func resolveExisting(path string) string {
	for p := path; ; p = filepath.Dir(p) {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			rest, err := filepath.Rel(p, path)
			if err != nil {
				return path
			}
			return filepath.Join(real, rest)
		}
		if filepath.Dir(p) == p {
			return path
		}
	}
}

// notesConfig is the configuration of this machine with contexts as the
// registered ones; an empty one when it can't be read.
func notesConfig(contexts []config.AIContext) *config.Config {
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}
	c := *cfg
	c.AIContexts = contexts
	return &c
}

// importGroup is the notes group t joins on this machine, with cfg (the
// settings of this machine) as it will be: a group of this machine with
// the file group's name and folder, or the file's group, added to the
// returned copy of cfg, when this machine has no group of that name and
// its folder can be one (checkGroupFolder). group is "" when t has no
// group or its group can't be used here (fallback is then true).
func importGroup(f TransferFile, t TransferContext, cfg *config.Config) (out *config.Config, group string, fallback bool) {
	if t.Group == "" || cfg.ProjectNotesPath == "" {
		return cfg, "", t.Group != ""
	}
	i := slices.IndexFunc(f.Groups, func(g TransferGroup) bool { return g.Name == t.Group })
	if i < 0 {
		return cfg, "", true
	}
	fg := f.Groups[i]
	if j := groupIndex(cfg, fg.Name); j >= 0 {
		if cfg.AIContextGroups[j].Path == fg.Path {
			return cfg, cfg.AIContextGroups[j].Name, false
		}
		return cfg, "", true
	}
	if _, err := checkGroupFolder(cfg, "", filepath.Join(cfg.ProjectNotesPath, filepath.FromSlash(fg.Path))); err != nil {
		return cfg, "", true
	}
	c := *cfg
	c.AIContextGroups = append(slices.Clone(cfg.AIContextGroups), config.AIContextGroup{Name: fg.Name, Path: fg.Path, Instructions: fg.Instructions})
	return &c, fg.Name, false
}

// importNotes is the notes folder t gets when imported to path in the
// notes group ("" for none) with the settings of cfg: the file's one when
// CheckNotesFolder accepts it, otherwise the default one (fallback is
// then true when the file gave one); "" without project_notes_path.
func importNotes(t TransferContext, path, group string, cfg *config.Config) (dir string, fallback bool) {
	if cfg.ProjectNotesPath == "" {
		return "", false
	}
	if t.Notes != "" {
		want := filepath.Join(cfg.ProjectNotesPath, filepath.FromSlash(t.Notes))
		if _, err := CheckNotesFolder(cfg, path, want, group); err == nil {
			return filepath.Clean(want), false
		}
	}
	if group != "" {
		return DefaultNotesDir(cfg, path, group), t.Notes != ""
	}
	return notesDirIn(cfg, path), t.Notes != ""
}

// planNotes fills plan's notes group and notes folder (importGroup,
// importNotes) when it can be imported.
func planNotes(plan *ImportContext, f TransferFile, t TransferContext, cfg *config.Config) {
	if plan.State != ImportApply && plan.State != ImportPending {
		return
	}
	cfg, group, fallback := importGroup(f, t, cfg)
	plan.Group = group
	plan.Notes, plan.NotesDefault = importNotes(t, plan.Path, group, cfg)
	plan.NotesDefault = plan.NotesDefault || fallback
}

// PlanImport checks every folder of f against this machine, with paths
// (keyed by the folder's name in f) replacing the folders the file gives
// and relative paths placed under workspace — without applying anything.
func PlanImport(f TransferFile, contexts []config.AIContext, workspace string, paths map[string]string) []ImportContext {
	out := make([]ImportContext, len(f.Contexts))
	all := f.fileModels()
	cfg := notesConfig(contexts)
	for i, t := range f.Contexts {
		path := t.resolvePath(workspace)
		picked := false
		if p := paths[t.Name]; p != "" {
			path, picked = filepath.Clean(p), true
		}
		out[i] = planOne(t, path, contexts, all)
		if !picked {
			checkFileFolder(&out[i], t, workspace)
		}
		planNotes(&out[i], f, t, cfg)
	}
	return out
}

// importStep is one folder an Import handles; notes and group are the
// notes folder and notes group the file gives it ("" for the default one,
// none).
type importStep struct {
	plan  ImportContext
	name  string
	notes string
	group string
}

// planPicks checks picks against f and the registered contexts: each pick
// names a folder of f once, gets a valid name not used here nor by another
// pick, and a folder that can be imported (ImportApply or ImportPending)
// not picked twice. A replacement Path must be absolute.
func planPicks(f TransferFile, picks []ImportPick, contexts []config.AIContext, workspace string) ([]importStep, error) {
	if len(picks) == 0 {
		return nil, i18n.NewError("aic.noneSelected")
	}
	taken := slices.Clone(contexts)
	all := f.fileModels()
	cfg := notesConfig(contexts)
	var steps []importStep
	for _, p := range picks {
		i := slices.IndexFunc(f.Contexts, func(t TransferContext) bool { return t.Name == p.Source })
		if i < 0 {
			return nil, errors.New(i18n.Tr("aic.notInFile", i18n.Args{"name": p.Source}))
		}
		if slices.ContainsFunc(steps, func(s importStep) bool { return s.plan.Name == p.Source }) {
			return nil, fmt.Errorf("%q selected more than once", p.Source)
		}
		t := f.Contexts[i]
		path := t.resolvePath(workspace)
		if p.Path != "" {
			if !filepath.IsAbs(p.Path) {
				return nil, fmt.Errorf("%q: path is not absolute: %q", p.Source, p.Path)
			}
			path = filepath.Clean(p.Path)
		}
		plan := planOne(t, path, contexts, all)
		if p.Path == "" {
			checkFileFolder(&plan, t, workspace)
		}
		if plan.State != ImportApply && plan.State != ImportPending {
			return nil, fmt.Errorf("%q: %s", p.Source, plan.Reason)
		}
		if slices.ContainsFunc(steps, func(s importStep) bool { return s.plan.Path == path }) {
			return nil, errors.New(i18n.Tr("aic.folderTwice", i18n.Args{"name": p.Source, "path": path}))
		}
		name, err := normalizeName(taken, p.Name, path)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", p.Source, err)
		}
		taken = append(taken, config.AIContext{Name: name, Path: path})
		planNotes(&plan, f, t, cfg)
		steps = append(steps, importStep{plan: plan, name: name, notes: t.Notes, group: t.Group})
	}
	return steps, nil
}

// CheckImport tells whether Import would accept picks, without changing
// anything (planPicks).
func CheckImport(f TransferFile, picks []ImportPick, contexts []config.AIContext, workspace string) error {
	_, err := planPicks(f, picks, contexts, workspace)
	return err
}

// PreviewImport tells, for each pick, the files Import would change in its
// folder; a pending folder has no change.
func PreviewImport(f TransferFile, picks []ImportPick, contexts []config.AIContext, workspace string) ([]ImportContext, [][]Change, error) {
	steps, err := planPicks(f, picks, contexts, workspace)
	if err != nil {
		return nil, nil, err
	}
	cfg := notesConfig(contexts)
	plans := make([]ImportContext, len(steps))
	changes := make([][]Change, len(steps))
	for i, s := range steps {
		plans[i] = s.plan
		plans[i].Name = s.name
		changes[i] = []Change{}
		if s.plan.State == ImportApply {
			ms := modelsIn(f.fileModels(), s.plan.Models)
			switch {
			case s.plan.Group != "" && groupNamed(cfg, s.plan.Group) != nil:
				changes[i], err = PreviewWithNotes(s.plan.Path, ms, s.plan.Agents, s.plan.Notes, s.plan.Group)
			case s.plan.Group == "" && s.notes != "" && s.plan.Notes != "" && !s.plan.NotesDefault:
				changes[i], err = PreviewWithNotes(s.plan.Path, ms, s.plan.Agents, s.plan.Notes, "")
			default:
				changes[i], err = Preview(s.plan.Path, ms, s.plan.Agents)
			}
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", s.name, err)
			}
		}
	}
	return plans, changes, nil
}

// Import registers each picked folder of f under its new name: an existing
// folder first gets its context generated (RegenerateSharedFiles, saving
// replaced files that differ as .perci-bak only with backup), a missing
// one is registered as pending. Folders already registered here are never
// picked (planPicks refuses them). Picks are checked before anything is
// written; a folder that then fails is reported and the next one still
// runs, the import ending with executor.ErrCompletedWithWarnings.
func Import(stdout io.Writer, f TransferFile, picks []ImportPick, workspace string, backup bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	steps, err := planPicks(f, picks, cfg.AIContexts, workspace)
	if err != nil {
		return err
	}
	if err := importCustom(stdout, f, steps); err != nil {
		return err
	}
	failed := false
	for i, s := range steps {
		ui.Step(stdout, i+1, len(steps), s.name)
		if len(s.plan.Unknown) > 0 {
			ui.Warning(stdout, i18n.Tr("aic.run.unknownLeftOut", i18n.Args{"names": strings.Join(s.plan.Unknown, ", ")}))
		}
		group := importStepGroup(stdout, f, s)
		notesDir := importStepNotes(stdout, s, group)
		if group != "" && notesDir == "" {
			if cfg, err := config.Load(); err == nil {
				notesDir = DefaultNotesDir(cfg, s.plan.Path, group)
			}
		}
		if s.plan.State == ImportApply {
			var err error
			if notesDir != "" {
				err = RegenerateWithNotes(s.plan.Path, ModelsNamed(s.plan.Models), s.plan.Agents, backup, notesDir, group, stdout)
			} else {
				err = RegenerateSharedFiles(s.plan.Path, ModelsNamed(s.plan.Models), s.plan.Agents, backup, stdout)
			}
			if err != nil {
				ui.Err(stdout, s.plan.Path+": "+err.Error())
				failed = true
				continue
			}
		} else {
			ui.Info(stdout, i18n.Tr("aic.run.pending", i18n.Args{"path": s.plan.Path}))
		}
		if err := RecordContext(s.name, s.plan.Path, s.plan.Models, s.plan.Agents); err != nil {
			ui.Err(stdout, s.plan.Path+": "+err.Error())
			failed = true
			continue
		}
		if notesDir != "" {
			if err := SetContextNotes(s.plan.Path, notesDir, group); err != nil {
				ui.Warning(stdout, i18n.Tr("notes.run.importDefault", i18n.Args{"path": notesDir, "error": err.Error()}))
			}
		}
		if err := importCategory(s.plan.Path, s.plan.Category); err != nil {
			ui.Warning(stdout, i18n.Tr("aic.run.categoryFailed", i18n.Args{"path": s.plan.Path, "error": err.Error()}))
		}
	}
	if failed {
		return executor.ErrCompletedWithWarnings
	}
	return nil
}

// importStepGroup is the notes group step s joins: the group of this
// machine with the name and folder of the file's group, or the file's
// group, created now (SaveGroup) when this machine has no group of that
// name. Otherwise "" (no group), with a warning when the file gave one.
func importStepGroup(stdout io.Writer, f TransferFile, s importStep) string {
	if s.group == "" {
		return ""
	}
	cfg, err := config.Load()
	if err != nil {
		return ""
	}
	t := TransferContext{Group: s.group}
	if _, group, fallback := importGroup(f, t, cfg); !fallback {
		if groupIndex(cfg, group) >= 0 {
			return group
		}
		i := slices.IndexFunc(f.Groups, func(g TransferGroup) bool { return g.Name == s.group })
		fg := f.Groups[i]
		if _, err := SaveGroup("", fg.Name, filepath.Join(cfg.ProjectNotesPath, filepath.FromSlash(fg.Path)), fg.Instructions); err == nil {
			ui.Info(stdout, i18n.Tr("notes.run.groupCreated", i18n.Args{"name": fg.Name}))
			return fg.Name
		}
	}
	ui.Warning(stdout, i18n.Tr("notes.run.importNoGroup", i18n.Args{"name": s.group}))
	return ""
}

// importStepNotes is the notes folder the file gives step s in the notes
// group ("" for none), when it can be used now (CheckNotesFolder against
// the current settings, which hold the folders imported before it);
// otherwise "" (the default one), with a warning when the file gave one.
func importStepNotes(stdout io.Writer, s importStep, group string) string {
	if s.notes == "" {
		return ""
	}
	cfg, err := config.Load()
	if err != nil || cfg.ProjectNotesPath == "" {
		return ""
	}
	want := filepath.Join(cfg.ProjectNotesPath, filepath.FromSlash(s.notes))
	if _, err := CheckNotesFolder(cfg, s.plan.Path, want, group); err != nil {
		ui.Warning(stdout, i18n.Tr("notes.run.importDefault", i18n.Args{"path": want, "error": err.Error()}))
		return ""
	}
	return filepath.Clean(want)
}

// importCategory files the imported folder at path under category,
// creating the category when this machine does not have it; "" leaves the
// folder's category as it is.
func importCategory(path, category string) error {
	if category == "" {
		return nil
	}
	saved, err := ensureCategory(category)
	if err != nil {
		return err
	}
	return SetContextCategory(path, saved)
}

// importCustom creates the custom contexts of f that the picked folders
// use and this machine does not have; one it already has (same ID) is
// kept as it is, with a warning when its text differs from the file's.
func importCustom(stdout io.Writer, f TransferFile, steps []importStep) error {
	local, err := CustomContexts()
	if err != nil {
		return err
	}
	for _, c := range f.Custom {
		if !slices.ContainsFunc(steps, func(s importStep) bool { return slices.Contains(s.plan.Models, CustomModelName(c.ID)) }) {
			continue
		}
		i := slices.IndexFunc(local, func(o CustomContext) bool { return o.ID == c.ID })
		if i >= 0 {
			if local[i] != c {
				ui.Warning(stdout, i18n.Tr("aic.run.customKept", i18n.Args{"name": local[i].Name}))
			}
			continue
		}
		if slices.ContainsFunc(local, func(o CustomContext) bool { return strings.EqualFold(o.Name, c.Name) }) {
			c.Name += " (" + c.ID + ")"
		}
		if err := writeCustom(c); err != nil {
			return err
		}
		local = append(local, c)
		ui.Info(stdout, i18n.Tr("aic.run.customCreated", i18n.Args{"name": c.Name}))
	}
	return nil
}
