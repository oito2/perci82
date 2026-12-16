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

package gui

// Bound methods for "Dev Tools :: IA: Contextos" — a thin layer over
// internal/manager/ai, whose functions take a `dir` parameter: "" means
// the process's current folder, the GUI passes the folder the user picked.
// Models are identified by their display name (e.g. "Linux Bash"), agents
// by their ID (e.g. "claude"). GenerateSharedFiles/DetectActiveModels/
// DetectAgents do the actual work.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	managerai "github.com/oito2/perci82/internal/manager/ai"
	"github.com/oito2/perci82/internal/ui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// PickAIContextFolder opens the native folder picker for the working
// folder this screen operates on.
func (t *DevToolsService) PickAIContextFolder() (string, error) {
	return t.pickFolder(i18n.Tr("aic.dialog.folder", nil))
}

// PickAIContextNotesFolder opens the native folder picker on the folder
// of the notes group ("" for none) or else on the project notes folder
// (project_notes_path) to choose a project's notes folder. The path is
// returned as chosen: ApplyAIContext checks it (managerai.CheckNotesFolder).
func (t *DevToolsService) PickAIContextNotesFolder(group string) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	if cfg.ProjectNotesPath == "" {
		return "", i18n.NewError("notes.err.noBase")
	}
	dir := cfg.ProjectNotesPath
	if group != "" {
		groups, err := managerai.Groups()
		if err != nil {
			return "", err
		}
		if i := slices.IndexFunc(groups, func(g managerai.NotesGroup) bool { return g.Name == group }); i >= 0 {
			dir = groups[i].Dir
		}
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		dir = cfg.ProjectNotesPath
	}
	return t.pickNotesFolder(i18n.Tr("notes.pickProjectTitle", nil), dir)
}

// PickAIContextGroupFolder opens the native folder picker on the project
// notes folder (project_notes_path) to choose the folder of a notes
// group. The path is returned as chosen: SaveAIContextGroup checks it.
func (t *DevToolsService) PickAIContextGroupFolder() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	if cfg.ProjectNotesPath == "" {
		return "", i18n.NewError("notes.err.noBase")
	}
	return t.pickNotesFolder(i18n.Tr("notes.pickGroupTitle", nil), cfg.ProjectNotesPath)
}

// pickNotesFolder opens the native folder picker titled title on dir,
// allowing new folders.
func (t *DevToolsService) pickNotesFolder(title, dir string) (string, error) {
	return t.wailsApp.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                title,
		Directory:            dir,
		CanChooseDirectories: true,
		CanChooseFiles:       false,
		CanCreateDirectories: true,
	}).PromptForSingleSelection()
}

// contextNotes returns the notes folder an Aplicar of folder with notesDir
// in the notes group gives the project, and whether it changes the
// project's notes folder or group: notesDir, or the group's default
// folder when notesDir is "" and the group changes; ("", false) when
// notesDir is "" and the group stays. The folder is checked
// (managerai.CheckNotesFolder).
func contextNotes(folder, notesDir, group string) (string, bool, error) {
	if notesDir == "" && group == managerai.ContextGroup(folder) {
		return "", false, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return "", false, err
	}
	if notesDir == "" {
		notesDir = managerai.DefaultNotesDir(cfg, folder, group)
	}
	if _, err := managerai.CheckNotesFolder(cfg, folder, notesDir, group); err != nil {
		return "", false, err
	}
	return notesDir, true, nil
}

// AIContextItem is one standard of "Dev Tools :: IA: Contextos": Base is
// the standard it complements ("" for a base), Custom marks a context the
// user wrote, Status its state in the folder ("", "applied", "outdated" or
// "edited", see managerai.GuideStatus).
type AIContextItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Base        string `json:"base"`
	Custom      bool   `json:"custom"`
	Status      string `json:"status"`
}

// GetAIContextItems lists every standard of the catalog, then the custom
// contexts, with its state in folder.
func (t *DevToolsService) GetAIContextItems(folder string) []AIContextItem {
	known := requireKnownFolder(folder) == nil
	all := managerai.Catalog()
	items := make([]AIContextItem, len(all))
	for i, m := range all {
		items[i] = AIContextItem{ID: m.Name, Label: managerai.ModelLabel(m.Name), Description: m.DescriptionText(), Base: m.Requires, Custom: m.Custom}
		if known {
			items[i].Status = managerai.GuideStatus(folder, m)
		}
	}
	return items
}

// GetAIContextSuggestedPreset names the project type the files in folder
// point to ("" for none).
func (t *DevToolsService) GetAIContextSuggestedPreset(folder string) string {
	if requireKnownFolder(folder) != nil {
		return ""
	}
	return managerai.SuggestPreset(folder)
}

// AIContextChange is one file an Aplicar would create, update or remove
// ("create", "update", "remove"), relative to the folder.
type AIContextChange struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

// PreviewAIContext tells what ApplyAIContext(folder, …, selectedNames,
// agentIDs, notesDir, group, …) would change, without changing anything.
func (t *DevToolsService) PreviewAIContext(folder string, selectedNames, agentIDs []string, notesDir, group string) ([]AIContextChange, error) {
	if err := requireKnownFolder(folder); err != nil {
		return nil, err
	}
	notes, set, err := contextNotes(folder, notesDir, group)
	if err != nil {
		return nil, err
	}
	var changes []managerai.Change
	if set {
		changes, err = managerai.PreviewWithNotes(context.Background(), t.exe, folder, selectedModels(selectedNames), agentIDs, notes, group)
	} else {
		changes, err = managerai.Preview(context.Background(), t.exe, folder, selectedModels(selectedNames), agentIDs)
	}
	if err != nil {
		return nil, err
	}
	out := make([]AIContextChange, len(changes))
	for i, c := range changes {
		out[i] = AIContextChange{Path: c.Path, Action: c.Action}
	}
	return out, nil
}

// selectedModels returns the catalog models named by names, in catalog
// order.
func selectedModels(names []string) []managerai.Model {
	all := managerai.Catalog()
	active := make([]managerai.Model, 0, len(all))
	for _, m := range all {
		if slices.Contains(names, m.Name) {
			active = append(active, m)
		}
	}
	return active
}

// AIContextAgent is one coding agent of "Dev Tools :: IA: Contextos";
// Selected says the folder's context was generated for it (every agent
// for a folder without an AGENTS.md yet).
type AIContextAgent struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Selected bool   `json:"selected"`
}

// GetAIContextAgents lists the supported agents, marking the ones the
// context in folder was generated for.
func (t *DevToolsService) GetAIContextAgents(folder string) []AIContextAgent {
	var detected map[string]bool
	if requireKnownFolder(folder) == nil {
		detected = managerai.DetectAgents(folder)
	}
	all := managerai.Agents()
	out := make([]AIContextAgent, len(all))
	for i, a := range all {
		out[i] = AIContextAgent{ID: a.ID, Label: a.Label, Selected: len(detected) == 0 || detected[a.ID]}
	}
	return out
}

// AIContextPreset is a project type of "Dev Tools :: IA: Contextos": the
// models it checks at once and an optional hint about what to add by hand.
type AIContextPreset struct {
	Name   string   `json:"name"`
	Label  string   `json:"label"`
	Models []string `json:"models"`
	Hint   string   `json:"hint,omitempty"`
}

// GetAIContextPresets lists the project types the screen offers.
func (t *DevToolsService) GetAIContextPresets() []AIContextPreset {
	all := managerai.Presets()
	out := make([]AIContextPreset, len(all))
	for i, p := range all {
		out[i] = AIContextPreset{Name: p.Name, Label: p.LabelText(), Models: p.Models, Hint: p.HintText()}
	}
	return out
}

// ApplyAIContext (re)generates, in folder, AGENTS.md, each checked model's
// .instructions/*.md and the files of each checked agent, and removes what
// Perci wrote for unchecked models and agents (see GenerateSharedFiles'
// own doc comment), then registers folder as name with that selection
// (managerai.RecordContext), filed under category ("" for none). With
// notesDir, the project's notes folder becomes notesDir in the notes
// group ("" for none) (managerai.RegenerateWithNotes, which moves the
// current one there); a new project in a group gets the group's default
// one; a registered project may join, leave or change groups, its notes
// folder following the group. The name, the category, the group and the
// notes folder are checked before anything is written. "Aplicar" always
// replaces the existing files, saving each one that differs as
// <file>.perci-bak only with backup; the confirmation the frontend shows
// before calling it is where the user chooses.
func (t *DevToolsService) ApplyAIContext(folder, name, category string, selectedNames, agentIDs []string, notesDir, group string, backup bool) error {
	if err := requireKnownFolder(folder); err != nil {
		return err
	}
	if len(agentIDs) == 0 {
		return i18n.NewError("aic.noAgent")
	}
	if _, err := managerai.ValidateContextName(name, folder); err != nil {
		return err
	}
	if err := managerai.CheckCategory(category); err != nil {
		return err
	}
	notes, setNotes, err := contextNotes(folder, notesDir, group)
	if err != nil {
		return err
	}
	return t.runAction(func(stdout io.Writer) error {
		var err error
		if setNotes {
			err = managerai.RegenerateWithNotes(context.Background(), t.exe, folder, selectedModels(selectedNames), agentIDs, backup, notes, group, stdout)
		} else {
			err = managerai.RegenerateSharedFiles(context.Background(), t.exe, folder, selectedModels(selectedNames), agentIDs, backup, stdout)
		}
		if err != nil {
			return err
		}
		if err := managerai.RecordContext(name, folder, selectedNames, agentIDs); err != nil {
			return fmt.Errorf("%s: %w", i18n.Tr("aic.registerFailed", nil), err)
		}
		if setNotes {
			if err := managerai.SetContextNotes(folder, notes, group); err != nil {
				return fmt.Errorf("%s: %w", i18n.Tr("aic.registerFailed", nil), err)
			}
		}
		if err := managerai.SetContextCategory(folder, category); err != nil {
			return fmt.Errorf("%s: %w", i18n.Tr("aic.registerFailed", nil), err)
		}
		ui.Success(stdout, i18n.Tr("aic.run.registered", i18n.Args{"name": strings.TrimSpace(name)}))
		return nil
	})
}

// AIContextRow is one registered folder of the "Contextos" tab: State is
// "applied", "outdated", "edited" or "pending" (managerai.ContextState),
// Divergent says its files hold other standards or agents than the
// recorded ones; Models and Agents are the recorded standards and agent
// IDs; Notes is the project's notes folder ("" without project notes) and
// Group its notes group ("" for none).
type AIContextRow struct {
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Category  string   `json:"category"`
	Notes     string   `json:"notes"`
	Group     string   `json:"group"`
	State     string   `json:"state"`
	Divergent bool     `json:"divergent"`
	Models    []string `json:"models"`
	Agents    []string `json:"agents"`
}

// GetAIContexts lists the registered folders, in registration order, each
// with its state read from its files.
func (t *DevToolsService) GetAIContexts() ([]AIContextRow, error) {
	all, err := managerai.Contexts()
	if err != nil {
		return nil, err
	}
	rows := make([]AIContextRow, len(all))
	for i, c := range all {
		st, err := managerai.ContextState(c)
		if err != nil {
			return nil, err
		}
		rows[i] = AIContextRow{Name: c.Name, Path: c.Path, Category: c.Category, Notes: managerai.NotesDir(c.Path), Group: managerai.ContextGroup(c.Path), State: st.State, Divergent: st.Divergent,
			Models: nonNil(c.Models), Agents: nonNil(c.Agents)}
	}
	return rows, nil
}

// nonNil returns s, or an empty slice for nil (sent as [] rather than
// null).
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// AIContextRecord is what "Definir Contexto" loads for a folder:
// Registered says it is in the list (Name, Models and Agents are then the
// record); otherwise HasContext says its files hold a context Perci
// generated (Models and Agents are then what they hold) that can be
// registered with RegisterAIContext. NotesBase is the project notes
// folder (project_notes_path, "" when off) and Notes the project's notes
// folder under it: the recorded one, or the default one it would get.
// Group is the project's notes group ("" for none), Groups the notes
// groups and NotesDefaults the default notes folder the project gets in
// each of them, keyed by group name ("" for none).
type AIContextRecord struct {
	Registered    bool                   `json:"registered"`
	HasContext    bool                   `json:"hasContext"`
	Name          string                 `json:"name"`
	Category      string                 `json:"category"`
	Models        []string               `json:"models"`
	Agents        []string               `json:"agents"`
	NotesBase     string                 `json:"notesBase"`
	Notes         string                 `json:"notes"`
	Group         string                 `json:"group"`
	Groups        []managerai.NotesGroup `json:"groups"`
	NotesDefaults map[string]string      `json:"notesDefaults"`
}

// GetAIContextRecord returns the record of folder, or what its files hold
// when it is not registered.
func (t *DevToolsService) GetAIContextRecord(folder string) (AIContextRecord, error) {
	cfg, err := config.Load()
	if err != nil {
		return AIContextRecord{}, err
	}
	if err := requireKnownFolderIn(cfg, folder); err != nil {
		return AIContextRecord{}, err
	}
	notes := managerai.NotesDir(folder)
	groups, err := managerai.Groups()
	if err != nil {
		return AIContextRecord{}, err
	}
	defaults := map[string]string{"": managerai.DefaultNotesDir(cfg, folder, "")}
	for _, g := range groups {
		defaults[g.Name] = managerai.DefaultNotesDir(cfg, folder, g.Name)
	}
	rec, err := managerai.FindContext(folder)
	switch {
	case err == nil:
		return AIContextRecord{Registered: true, HasContext: managerai.HasContext(folder), Name: rec.Name, Category: rec.Category,
			Models: nonNil(rec.Models), Agents: nonNil(rec.Agents), NotesBase: cfg.ProjectNotesPath, Notes: notes,
			Group: managerai.ContextGroup(folder), Groups: groups, NotesDefaults: defaults}, nil
	case !errors.Is(err, managerai.ErrContextNotFound):
		return AIContextRecord{}, err
	}
	out := AIContextRecord{HasContext: managerai.HasContext(folder), Models: []string{}, Agents: []string{},
		NotesBase: cfg.ProjectNotesPath, Notes: notes, Groups: groups, NotesDefaults: defaults}
	if out.HasContext {
		ms, ids := managerai.Detected(folder)
		out.Models, out.Agents = nonNil(ms), nonNil(ids)
	}
	return out, nil
}

// RegisterAIContext adds folder, whose files hold a context Perci
// generated, to the list as name with the standards and agents they hold,
// filed under category ("" for none); no file is written.
func (t *DevToolsService) RegisterAIContext(folder, name, category string) error {
	if err := requireKnownFolder(folder); err != nil {
		return err
	}
	if err := managerai.CheckCategory(category); err != nil {
		return err
	}
	return runExclusive(func() error {
		if err := managerai.RegisterDetected(name, folder); err != nil {
			return err
		}
		return managerai.SetContextCategory(folder, category)
	})
}

// AICategory is one category of "Contextos de IA :: Categorias": its name
// and how many registered folders are filed under it.
type AICategory struct {
	Name string `json:"name"`
	Uses int    `json:"uses"`
}

// GetAICategories lists the categories, in alphabetical order, with their
// use counts.
func (t *DevToolsService) GetAICategories() ([]AICategory, error) {
	names, err := managerai.Categories()
	if err != nil {
		return nil, err
	}
	out := make([]AICategory, len(names))
	for i, n := range names {
		uses, err := managerai.CategoryUses(n)
		if err != nil {
			return nil, err
		}
		out[i] = AICategory{Name: n, Uses: uses}
	}
	return out, nil
}

// AddAICategory adds the category name and returns it as saved.
func (t *DevToolsService) AddAICategory(name string) (string, error) {
	var saved string
	err := runExclusive(func() error {
		var err error
		saved, err = managerai.AddCategory(name)
		return err
	})
	return saved, err
}

// RenameAICategory renames the category from to name, also in the folders
// filed under it.
func (t *DevToolsService) RenameAICategory(from, name string) error {
	return runExclusive(func() error { return managerai.RenameCategory(from, name) })
}

// DeleteAICategory removes the category name; the folders filed under it
// are left without a category.
func (t *DevToolsService) DeleteAICategory(name string) error {
	return runExclusive(func() error { return managerai.DeleteCategory(name) })
}

// GetAIContextGroups lists the notes groups, in alphabetical order, with
// their folders and member counts.
func (t *DevToolsService) GetAIContextGroups() ([]managerai.NotesGroup, error) {
	return managerai.Groups()
}

// SaveAIContextGroup creates the notes group name (from "") or changes the
// group from, with the folder dir and instructions, and returns the name
// as saved (managerai.SaveGroup checks them).
func (t *DevToolsService) SaveAIContextGroup(from, name, dir, instructions string) (string, error) {
	var saved string
	err := runExclusive(func() error {
		var err error
		saved, err = managerai.SaveGroup(from, name, dir, instructions)
		return err
	})
	return saved, err
}

// DeleteAIContextGroup removes the notes group name, which must have no
// members.
func (t *DevToolsService) DeleteAIContextGroup(name string) error {
	return runExclusive(func() error { return managerai.DeleteGroup(name) })
}

// requireRegisteredContext accepts only the path of a registered folder,
// returning its record. The folder itself may be missing (a pending
// record).
func requireRegisteredContext(path string) (config.AIContext, error) {
	rec, err := managerai.FindContext(path)
	if err != nil {
		return config.AIContext{}, fmt.Errorf("%w: %s", err, path)
	}
	return rec, nil
}

// requireRegisteredContexts is requireRegisteredContext for each of
// paths, which must be at least one and not repeat.
func requireRegisteredContexts(paths []string) ([]config.AIContext, error) {
	if len(paths) == 0 {
		return nil, i18n.NewError("aic.noneSelected")
	}
	recs := make([]config.AIContext, 0, len(paths))
	for _, p := range paths {
		rec, err := requireRegisteredContext(p)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(recs, func(r config.AIContext) bool { return r.Path == rec.Path }) {
			return nil, fmt.Errorf("folder repeated: %s", p)
		}
		recs = append(recs, rec)
	}
	return recs, nil
}

// folderExists reports whether path is an existing directory.
func folderExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// AIContextFolderChanges is the preview of one registered folder: the
// files an Atualizar would change in it, or Pending when the folder does
// not exist (it is skipped).
type AIContextFolderChanges struct {
	Name    string            `json:"name"`
	Path    string            `json:"path"`
	Pending bool              `json:"pending"`
	Changes []AIContextChange `json:"changes"`
}

// toChanges converts the domain changes for the frontend.
func toChanges(changes []managerai.Change) []AIContextChange {
	out := make([]AIContextChange, len(changes))
	for i, c := range changes {
		out[i] = AIContextChange{Path: c.Path, Action: c.Action}
	}
	return out
}

// PreviewAIContextUpdate tells, for each registered folder of paths, what
// UpdateAIContexts would change in it, without changing anything.
func (t *DevToolsService) PreviewAIContextUpdate(paths []string) ([]AIContextFolderChanges, error) {
	recs, err := requireRegisteredContexts(paths)
	if err != nil {
		return nil, err
	}
	out := make([]AIContextFolderChanges, len(recs))
	for i, rec := range recs {
		out[i] = AIContextFolderChanges{Name: rec.Name, Path: rec.Path, Changes: []AIContextChange{}}
		if !folderExists(rec.Path) {
			out[i].Pending = true
			continue
		}
		changes, err := managerai.Preview(context.Background(), t.exe, rec.Path, managerai.ModelsNamed(rec.Models), rec.Agents)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rec.Name, err)
		}
		out[i].Changes = toChanges(changes)
	}
	return out, nil
}

// UpdateAIContexts regenerates, in each registered folder of paths, the
// context of its record (standards and agents), one folder after the
// other. A missing folder or a failing generation is reported and the
// next folder still runs; the action then ends with
// executor.ErrCompletedWithWarnings. A replaced file that differs is saved
// as <file>.perci-bak only with backup.
func (t *DevToolsService) UpdateAIContexts(paths []string, backup bool) error {
	recs, err := requireRegisteredContexts(paths)
	if err != nil {
		return err
	}
	return t.runAction(func(stdout io.Writer) error {
		failed := false
		for i, rec := range recs {
			ui.Step(stdout, i+1, len(recs), rec.Name)
			if !folderExists(rec.Path) {
				ui.Warning(stdout, i18n.Tr("aic.run.missingSkipped", i18n.Args{"path": rec.Path}))
				failed = true
				continue
			}
			if err := managerai.RegenerateSharedFiles(context.Background(), t.exe, rec.Path, managerai.ModelsNamed(rec.Models), rec.Agents, backup, stdout); err != nil {
				ui.Err(stdout, rec.Path+": "+err.Error())
				failed = true
			}
		}
		if failed {
			return executor.ErrCompletedWithWarnings
		}
		return nil
	})
}

// PreviewAIContextRemove tells what RemoveAIContext(path) would remove
// from the registered folder at path, without changing anything: nothing
// for a missing folder, which is only dropped from the list.
func (t *DevToolsService) PreviewAIContextRemove(path string) ([]AIContextChange, error) {
	rec, err := requireRegisteredContext(path)
	if err != nil {
		return nil, err
	}
	if !folderExists(rec.Path) {
		return []AIContextChange{}, nil
	}
	changes, err := managerai.PreviewRemove(context.Background(), t.exe, rec.Path)
	if err != nil {
		return nil, err
	}
	return toChanges(changes), nil
}

// RemoveAIContext removes, from the registered folder at path, the context
// files Perci generated that were not edited (managerai.RemoveContext),
// then drops the folder from the list. A missing folder is only dropped
// from the list.
func (t *DevToolsService) RemoveAIContext(path string) error {
	rec, err := requireRegisteredContext(path)
	if err != nil {
		return err
	}
	return t.runAction(func(stdout io.Writer) error {
		if folderExists(rec.Path) {
			if err := managerai.RemoveContext(context.Background(), t.exe, rec.Path, stdout); err != nil {
				return err
			}
		} else {
			ui.Info(stdout, i18n.Tr("aic.run.recordOnly", nil))
		}
		if err := managerai.ForgetContext(rec.Path); err != nil {
			return err
		}
		ui.Success(stdout, i18n.Tr("aic.run.unregistered", i18n.Args{"name": rec.Name}))
		return nil
	})
}

// PickAIContextExportPath opens the native "Salvar Como" dialog for the
// AI contexts export file.
func (t *DevToolsService) PickAIContextExportPath() (string, error) {
	return approveSavePath(withYAMLExt(t.wailsApp.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     i18n.Tr("aic.dialog.exportFile", nil),
		Filename:  i18n.Tr("aic.dialog.exportName", nil),
		Directory: backupsDir(backupsSubExports),
		Filters:   []application.FileFilter{{DisplayName: "YAML (*.yaml)", Pattern: "*.yaml;*.yml"}},
	}).PromptForSingleSelection()))
}

// aicWorkspace is the workspace folder relative paths of the export file
// are based on.
func aicWorkspace() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	return cfg.Workspace()
}

// ExportAIContexts writes the registered folders of paths to path (only a
// path chosen in PickAIContextExportPath); folders inside the workspace
// get a path relative to it.
func (t *DevToolsService) ExportAIContexts(path string, paths []string) error {
	if err := requireSavePath(path); err != nil {
		return err
	}
	recs, err := requireRegisteredContexts(paths)
	if err != nil {
		return err
	}
	ws, err := aicWorkspace()
	if err != nil {
		return err
	}
	return managerai.WriteTransfer(path, managerai.Exportable(recs, ws))
}

// PickAIContextImportPath opens the native "Selecionar arquivo" dialog
// for an AI contexts export file.
func (t *DevToolsService) PickAIContextImportPath() (string, error) {
	return approvePath(t.wailsApp.Dialog.OpenFile().
		SetTitle(i18n.Tr("aic.dialog.importFile", nil)).
		SetDirectory(backupsDir(backupsSubExports)).
		AddFilter("YAML (*.yaml)", "*.yaml;*.yml").
		PromptForSingleSelection())
}

// previewedAIImports holds the SHA-256 of each AI contexts export file as
// PreviewAIContextImport read it.
var previewedAIImports = importSums{sums: map[string][32]byte{}}

// loadAIContextImport reads the export file at path (only a path chosen in
// PickAIContextImportPath) and checks that every replacement folder in
// paths came from the folder picker. A preview records the file's
// content; otherwise the file must still be the one previewed.
func loadAIContextImport(path string, paths []string, preview bool) (managerai.TransferFile, error) {
	if err := requireApprovedPath(path); err != nil {
		return managerai.TransferFile{}, err
	}
	for _, p := range paths {
		if p != "" && requireApprovedPath(p) != nil {
			return managerai.TransferFile{}, errors.New(i18n.Tr("aic.pickFolder", i18n.Args{"path": p}))
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return managerai.TransferFile{}, fmt.Errorf("read %s: %w", path, err)
	}
	// The folders the user confirmed are the previewed ones: a file
	// changed since then is refused.
	if !preview && !previewedAIImports.matches(path, data) {
		return managerai.TransferFile{}, i18n.NewError("transfer.fileChanged")
	}
	file, err := managerai.ParseTransfer(path, data)
	if err != nil {
		return managerai.TransferFile{}, err
	}
	if preview {
		previewedAIImports.remember(path, data)
	}
	return file, nil
}

// pickPaths returns the replacement folders of picks.
func pickPaths(picks []managerai.ImportPick) []string {
	out := make([]string, len(picks))
	for i, p := range picks {
		out[i] = p.Path
	}
	return out
}

// AIContextImportPreview is the Importar checklist: each folder of the
// file checked against this machine, the names registered here (a picked
// name must not be one of them) and the label of each custom context the
// file carries, by its standard name.
type AIContextImportPreview struct {
	Items  []managerai.ImportContext `json:"items"`
	Taken  []string                  `json:"taken"`
	Labels map[string]string         `json:"labels"`
}

// PreviewAIContextImport reads the export file at path and checks each of
// its folders against this machine, with paths (keyed by the folder's
// name in the file, each chosen in the folder picker) replacing the
// folders the file gives — without applying anything.
func (t *DevToolsService) PreviewAIContextImport(path string, paths map[string]string) (AIContextImportPreview, error) {
	replacements := make([]string, 0, len(paths))
	for _, p := range paths {
		replacements = append(replacements, p)
	}
	file, err := loadAIContextImport(path, replacements, true)
	if err != nil {
		return AIContextImportPreview{}, err
	}
	cfg, err := config.Load()
	if err != nil {
		return AIContextImportPreview{}, err
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return AIContextImportPreview{}, err
	}
	taken := make([]string, len(cfg.AIContexts))
	for i, c := range cfg.AIContexts {
		taken[i] = c.Name
	}
	labels := map[string]string{}
	for _, c := range file.Custom {
		labels[managerai.CustomModelName(c.ID)] = c.Name
	}
	return AIContextImportPreview{Items: managerai.PlanImport(file, cfg.AIContexts, ws, paths), Taken: taken, Labels: labels}, nil
}

// PreviewAIContextImportChanges tells, for each pick of the export file
// at path, the files ImportAIContexts would change in its folder (none
// for a pending folder), without changing anything.
func (t *DevToolsService) PreviewAIContextImportChanges(path string, picks []managerai.ImportPick) ([]AIContextFolderChanges, error) {
	file, err := loadAIContextImport(path, pickPaths(picks), false)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return nil, err
	}
	plans, changes, err := managerai.PreviewImport(context.Background(), t.exe, file, picks, cfg.AIContexts, ws)
	if err != nil {
		return nil, err
	}
	out := make([]AIContextFolderChanges, len(plans))
	for i, p := range plans {
		out[i] = AIContextFolderChanges{Name: p.Name, Path: p.Path, Pending: p.State == managerai.ImportPending, Changes: toChanges(changes[i])}
	}
	return out, nil
}

// ImportAIContexts imports the picks of the export file at path
// (managerai.Import), on the Execução tab: existing folders get their
// context and are registered, missing ones are registered as pending. The
// picks are checked before the action starts. A replaced file that differs
// is saved as <file>.perci-bak only with backup.
func (t *DevToolsService) ImportAIContexts(path string, picks []managerai.ImportPick, backup bool) error {
	file, err := loadAIContextImport(path, pickPaths(picks), false)
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return err
	}
	if err := managerai.CheckImport(file, picks, cfg.AIContexts, ws); err != nil {
		return err
	}
	return t.runAction(func(stdout io.Writer) error {
		return managerai.Import(context.Background(), t.exe, stdout, file, picks, ws, backup)
	})
}

// GetAIContextStandardText returns the text of the Perci82 standard name,
// as its template holds it, for the read-only view of "Gerenciar
// Contextos".
func (t *DevToolsService) GetAIContextStandardText(name string) (string, error) {
	return managerai.StandardText(name)
}

// GetCustomContexts lists the user's custom contexts, ordered by name.
func (t *DevToolsService) GetCustomContexts() ([]managerai.CustomContext, error) {
	return managerai.CustomContexts()
}

// SaveCustomContext creates (empty ID) or replaces a custom context and
// returns it as saved.
func (t *DevToolsService) SaveCustomContext(c managerai.CustomContext) (managerai.CustomContext, error) {
	var saved managerai.CustomContext
	err := runExclusive(func() error {
		var err error
		saved, err = managerai.SaveCustomContext(c)
		return err
	})
	return saved, err
}

// DeleteCustomContext removes a custom context no registered context
// uses.
func (t *DevToolsService) DeleteCustomContext(id string) error {
	return runExclusive(func() error { return managerai.DeleteCustomContext(id) })
}
