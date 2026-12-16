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

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	managerai "github.com/oito2/perci82/internal/manager/ai"
)

// runAIC runs one bound action on a fresh test base and returns its
// output and action-done payload; a synchronous refusal fails the test.
func runAIC(t *testing.T, call func(d *DevToolsService) error) (string, map[string]interface{}) {
	t.Helper()
	b, rec := newTestBase(t)
	if err := call(&DevToolsService{*b}); err != nil {
		t.Fatalf("refused: %v", err)
	}
	return rec.wait(t)
}

// refusedAIC asserts call is refused synchronously, emitting nothing.
func refusedAIC(t *testing.T, what string, call func(d *DevToolsService) error) {
	t.Helper()
	b, rec := newTestBase(t)
	if err := call(&DevToolsService{*b}); err == nil {
		t.Errorf("%s: accepted", what)
		rec.wait(t)
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.events) != 0 {
		t.Errorf("%s: refused but emitted %d events", what, len(rec.events))
	}
}

// aicRows returns GetAIContexts or fails the test.
func aicRows(t *testing.T) []AIContextRow {
	t.Helper()
	rows, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).GetAIContexts()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// Aplicar registers the folder under its name, which must be set and
// unique, and the list shows it with its state.
func TestApplyAIContext_RegistersTheFolder(t *testing.T) {
	isolateActions(t)
	a, _ := approvePath(t.TempDir(), nil)
	b, _ := approvePath(t.TempDir(), nil)
	bash := []string{"Linux Bash"}
	codex := []string{managerai.AgentCodex}

	refusedAIC(t, "empty name", func(d *DevToolsService) error { return d.ApplyAIContext(a, " ", "", bash, codex, "", "", true) })
	if _, err := os.Stat(filepath.Join(a, "AGENTS.md")); err == nil {
		t.Error("refused Aplicar wrote AGENTS.md")
	}

	if _, done := runAIC(t, func(d *DevToolsService) error {
		return d.ApplyAIContext(a, " Projeto A ", "", bash, codex, "", "", true)
	}); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	rows := aicRows(t)
	if len(rows) != 1 || rows[0].Name != "Projeto A" || rows[0].Path != a || rows[0].State != managerai.StatusApplied ||
		rows[0].Divergent || !slices.Equal(rows[0].Models, bash) || !slices.Equal(rows[0].Agents, codex) {
		t.Fatalf("rows = %+v", rows)
	}

	refusedAIC(t, "name in use", func(d *DevToolsService) error { return d.ApplyAIContext(b, "projeto a", "", bash, codex, "", "", true) })

	// Applying again to the same folder updates its record.
	if _, done := runAIC(t, func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "Renomeado", "", nil, []string{managerai.AgentGemini}, "", "", true)
	}); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	rows = aicRows(t)
	if len(rows) != 1 || rows[0].Name != "Renomeado" || len(rows[0].Models) != 0 || rows[0].Agents[0] != managerai.AgentGemini {
		t.Errorf("rows after the second Aplicar = %+v", rows)
	}
}

// A folder with a context from before the list existed is offered for
// registration with what its files hold; a registered folder is accepted
// without being picked again.
func TestAIContextRecordAndRegister(t *testing.T) {
	isolateActions(t)
	d := &DevToolsService{serviceBase{exe: executor.New(nil, nil)}}
	folder, _ := approvePath(t.TempDir(), nil)

	got, err := d.GetAIContextRecord(folder)
	if err != nil || got.Registered || got.HasContext || got.Models == nil {
		t.Fatalf("empty folder: %+v, %v", got, err)
	}
	if err := d.RegisterAIContext(folder, "X", ""); err == nil {
		t.Error("registered a folder without context")
	}

	if err := managerai.GenerateSharedFiles(context.Background(), executor.New(nil, nil), folder, managerai.ModelsNamed([]string{"Linux Bash"}), []string{managerai.AgentClaude}, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	got, err = d.GetAIContextRecord(folder)
	if err != nil || got.Registered || !got.HasContext || !slices.Equal(got.Models, []string{"Linux Bash"}) || !slices.Equal(got.Agents, []string{managerai.AgentClaude}) {
		t.Fatalf("unregistered context: %+v, %v", got, err)
	}
	if err := d.RegisterAIContext(folder, "Antigo", ""); err != nil {
		t.Fatal(err)
	}
	if got, err = d.GetAIContextRecord(folder); err != nil || !got.Registered || got.Name != "Antigo" {
		t.Errorf("after Registrar: %+v, %v", got, err)
	}

	// Registered in an earlier session: never picked in this one.
	earlier := t.TempDir()
	if err := managerai.RecordContext("Earlier", earlier, nil, []string{managerai.AgentCodex}); err != nil {
		t.Fatal(err)
	}
	if got, err := d.GetAIContextRecord(earlier); err != nil || got.Name != "Earlier" {
		t.Errorf("registered folder: %+v, %v", got, err)
	}
	if _, err := d.GetAIContextRecord(t.TempDir()); err == nil {
		t.Error("a folder neither picked nor registered was accepted")
	}
}

// Atualizar regenerates each folder from its record; a missing folder is
// pending in the preview and skipped with a warning.
func TestUpdateAIContexts(t *testing.T) {
	isolateActions(t)
	a, missing := t.TempDir(), filepath.Join(t.TempDir(), "gone")
	codex := []string{managerai.AgentCodex}
	if err := managerai.GenerateSharedFiles(context.Background(), executor.New(nil, nil), a, managerai.ModelsNamed([]string{"Linux Bash"}), codex, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	// Registered in a fixed order: the list keeps the registration order.
	for _, c := range []struct{ name, path string }{{"A", a}, {"Gone", missing}} {
		if err := managerai.RecordContext(c.name, c.path, []string{"Linux Bash"}, codex); err != nil {
			t.Fatal(err)
		}
	}
	std := filepath.Join(a, ".instructions", "BASH.md")
	want, err := os.ReadFile(std)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(std, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rows := aicRows(t); rows[0].State != managerai.StatusEdited || rows[1].State != managerai.StatusPending {
		t.Fatalf("rows = %+v", rows)
	}

	preview, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).PreviewAIContextUpdate([]string{a, missing})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview) != 2 || preview[0].Pending || len(preview[0].Changes) != 1 || preview[0].Changes[0].Path != filepath.Join(".instructions", "BASH.md") ||
		!preview[1].Pending || preview[1].Changes == nil {
		t.Fatalf("preview = %+v", preview)
	}
	if got, _ := os.ReadFile(std); string(got) != "edited\n" {
		t.Error("the preview changed the folder")
	}

	logs, done := runAIC(t, func(d *DevToolsService) error { return d.UpdateAIContexts([]string{a, missing}, true) })
	if done["ok"] != false || !strings.Contains(logs, "Pasta não encontrada") {
		t.Errorf("action-done = %v, logs %q", done, logs)
	}
	if got, _ := os.ReadFile(std); string(got) != string(want) {
		t.Error("the existing folder was not regenerated")
	}

	if _, done := runAIC(t, func(d *DevToolsService) error { return d.UpdateAIContexts([]string{a}, true) }); done["ok"] != true {
		t.Errorf("update of an existing folder: %v", done)
	}
}

// Remover takes the generated files out of the folder and the folder out
// of the list; a missing folder only leaves the list.
func TestRemoveAIContext(t *testing.T) {
	isolateActions(t)
	a, missing := t.TempDir(), filepath.Join(t.TempDir(), "gone")
	agents := []string{managerai.AgentClaude, managerai.AgentGemini}
	if err := managerai.GenerateSharedFiles(context.Background(), executor.New(nil, nil), a, managerai.ModelsNamed([]string{"Linux Bash"}), agents, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]string{"A": a, "Gone": missing} {
		if err := managerai.RecordContext(name, p, []string{"Linux Bash"}, agents); err != nil {
			t.Fatal(err)
		}
	}

	d := &DevToolsService{serviceBase{exe: executor.New(nil, nil)}}
	changes, err := d.PreviewAIContextRemove(a)
	if err != nil || !slices.ContainsFunc(changes, func(c AIContextChange) bool { return c.Path == "AGENTS.md" && c.Action == "remove" }) {
		t.Fatalf("preview = %+v, %v", changes, err)
	}
	if changes, err := d.PreviewAIContextRemove(missing); err != nil || changes == nil || len(changes) != 0 {
		t.Errorf("preview of a missing folder = %+v, %v", changes, err)
	}

	if _, done := runAIC(t, func(d *DevToolsService) error { return d.RemoveAIContext(a) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	if _, err := os.Stat(filepath.Join(a, "AGENTS.md")); err == nil {
		t.Error("AGENTS.md kept")
	}
	if _, err := os.Stat(filepath.Join(a, ".instructions", "PROJECT.md")); err != nil {
		t.Error("PROJECT.md removed")
	}
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.RemoveAIContext(missing) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	if rows := aicRows(t); len(rows) != 0 {
		t.Errorf("rows left: %+v", rows)
	}
}

// The list actions accept only registered folders, at least one, none
// repeated.
func TestAIContextListActions_RefuseUnregistered(t *testing.T) {
	isolateActions(t)
	a := t.TempDir()
	if err := managerai.RecordContext("A", a, nil, []string{managerai.AgentCodex}); err != nil {
		t.Fatal(err)
	}
	picked, _ := approvePath(t.TempDir(), nil)
	for _, paths := range [][]string{nil, {picked}, {"relative"}, {a, a}} {
		refusedAIC(t, "UpdateAIContexts "+strings.Join(paths, ","), func(d *DevToolsService) error { return d.UpdateAIContexts(paths, true) })
		if _, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).PreviewAIContextUpdate(paths); err == nil {
			t.Errorf("PreviewAIContextUpdate %v accepted", paths)
		}
	}
	refusedAIC(t, "RemoveAIContext", func(d *DevToolsService) error { return d.RemoveAIContext(picked) })
	if _, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).PreviewAIContextRemove(picked); err == nil {
		t.Error("PreviewAIContextRemove of an unregistered folder accepted")
	}
}

// Exportar writes the picked registered folders (relative inside the
// workspace) to a picked file; Importar reads it back, checks it, previews
// the changes and registers the folders.
func TestAIContextExportImport(t *testing.T) {
	isolateActions(t)
	ws := t.TempDir()
	if err := config.Update(func(cfg *config.Config) error { cfg.WorkspacePath = ws; return nil }); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(ws, "org", "app")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(home, "gone") // absolute, outside the workspace
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]string{"App": inside, "Gone": outside} {
		if err := managerai.RecordContext(name, p, []string{"Linux Bash"}, []string{managerai.AgentCodex}); err != nil {
			t.Fatal(err)
		}
	}
	d := &DevToolsService{serviceBase{exe: executor.New(nil, nil)}}
	file := filepath.Join(t.TempDir(), "ctx.yaml")
	if err := d.ExportAIContexts(file, []string{inside, outside}); err == nil {
		t.Error("export to a file not picked accepted")
	}
	file, _ = approveSavePath(file, nil)
	if err := d.ExportAIContexts(file, []string{t.TempDir()}); err == nil {
		t.Error("export of an unregistered folder accepted")
	}
	if err := d.ExportAIContexts(file, []string{inside, outside}); err != nil {
		t.Fatal(err)
	}
	f, err := managerai.LoadTransfer(file)
	if err != nil || len(f.Contexts) != 2 || f.Contexts[0].Path != "org/app" || !f.Contexts[0].Relative || f.Contexts[1].Path != outside {
		t.Fatalf("exported %+v, %v", f, err)
	}

	// On the "other machine" nothing is registered yet.
	if err := config.Update(func(cfg *config.Config) error { cfg.AIContexts = nil; return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := d.PreviewAIContextImport(filepath.Join(t.TempDir(), "x.yaml"), nil); err == nil {
		t.Error("preview of a file not picked accepted")
	}
	if _, err := d.PreviewAIContextImport(file, map[string]string{"Gone": t.TempDir()}); err == nil {
		t.Error("replacement folder not picked accepted")
	}
	prev, err := d.PreviewAIContextImport(file, nil)
	if err != nil || len(prev.Items) != 2 || prev.Items[0].State != managerai.ImportApply || prev.Items[0].Path != inside ||
		prev.Items[1].State != managerai.ImportPending || prev.Taken == nil {
		t.Fatalf("preview = %+v, %v", prev, err)
	}

	picks := []managerai.ImportPick{{Source: "App", Name: "App"}, {Source: "Gone", Name: "Gone"}}
	changes, err := d.PreviewAIContextImportChanges(file, picks)
	if err != nil || len(changes) != 2 || len(changes[0].Changes) == 0 || !changes[1].Pending {
		t.Fatalf("changes = %+v, %v", changes, err)
	}
	refusedAIC(t, "repeated name", func(d *DevToolsService) error {
		return d.ImportAIContexts(file, []managerai.ImportPick{{Source: "App", Name: "X"}, {Source: "Gone", Name: "x"}}, true)
	})
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ImportAIContexts(file, picks, true) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	rows := aicRows(t)
	if len(rows) != 2 || rows[0].State != managerai.StatusApplied || rows[1].State != managerai.StatusPending {
		t.Errorf("rows after import = %+v", rows)
	}
	prev, err = d.PreviewAIContextImport(file, nil)
	if err != nil || prev.Items[0].State != managerai.ImportRegistered || !slices.Equal(prev.Taken, []string{"App", "Gone"}) {
		t.Errorf("preview after import = %+v, %v", prev, err)
	}
}

// Categories are added, renamed and deleted through the service; Aplicar
// files the folder under a known category and refuses an unknown one
// before writing anything.
func TestAICategories_Service(t *testing.T) {
	isolateActions(t)
	a, _ := approvePath(t.TempDir(), nil)
	d := &DevToolsService{serviceBase{exe: executor.New(nil, nil)}}
	if saved, err := d.AddAICategory("  Clientes "); err != nil || saved != "Clientes" {
		t.Fatalf("AddAICategory = %q, %v", saved, err)
	}
	refusedAIC(t, "unknown category", func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "A", "Nope", []string{"Linux Bash"}, []string{managerai.AgentCodex}, "", "", true)
	})
	if _, err := os.Stat(filepath.Join(a, "AGENTS.md")); err == nil {
		t.Error("a refused Aplicar wrote AGENTS.md")
	}
	if _, done := runAIC(t, func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "A", "Clientes", []string{"Linux Bash"}, []string{managerai.AgentCodex}, "", "", true)
	}); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	if rows := aicRows(t); len(rows) != 1 || rows[0].Category != "Clientes" {
		t.Fatalf("rows = %+v", rows)
	}
	if cats, err := d.GetAICategories(); err != nil || len(cats) != 1 || cats[0] != (AICategory{Name: "Clientes", Uses: 1}) {
		t.Errorf("GetAICategories = %+v, %v", cats, err)
	}
	if rec, err := d.GetAIContextRecord(a); err != nil || rec.Category != "Clientes" {
		t.Errorf("GetAIContextRecord = %+v, %v", rec, err)
	}
	if err := d.RenameAICategory("Clientes", "Parceiros"); err != nil {
		t.Fatal(err)
	}
	if rows := aicRows(t); rows[0].Category != "Parceiros" {
		t.Errorf("category after rename = %q", rows[0].Category)
	}
	if err := d.DeleteAICategory("Parceiros"); err != nil {
		t.Fatal(err)
	}
	if rows := aicRows(t); rows[0].Category != "" {
		t.Errorf("category after delete = %q", rows[0].Category)
	}
}

// Aplicar with a notes folder checks it before running, and the record,
// the list and the form then show it.
func TestApplyAIContext_NotesFolder(t *testing.T) {
	isolateActions(t)
	a, _ := approvePath(t.TempDir(), nil)
	base := t.TempDir()
	bash := []string{"Linux Bash"}
	codex := []string{managerai.AgentCodex}

	refusedAIC(t, "notes without a notes base", func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "A", "", bash, codex, filepath.Join(base, "a"), "", true)
	})
	if err := config.Update(func(c *config.Config) error { c.ProjectNotesPath = base; return nil }); err != nil {
		t.Fatal(err)
	}
	rec, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).GetAIContextRecord(a)
	if err != nil || rec.NotesBase != base || rec.Notes != filepath.Join(base, filepath.Base(a)) {
		t.Fatalf("record of a new folder = %+v, %v", rec, err)
	}
	refusedAIC(t, "notes outside the base", func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "A", "", bash, codex, filepath.Join(t.TempDir(), "a"), "", true)
	})
	if _, err := os.Stat(filepath.Join(a, "AGENTS.md")); err == nil {
		t.Error("refused Aplicar wrote AGENTS.md")
	}

	notes := filepath.Join(base, "clientes", "a")
	if _, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).PreviewAIContext(a, bash, codex, notes, ""); err != nil {
		t.Fatal(err)
	}
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ApplyAIContext(a, "A", "", bash, codex, notes, "", false) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	if rows := aicRows(t); len(rows) != 1 || rows[0].Notes != notes || rows[0].State != managerai.StatusApplied {
		t.Errorf("rows = %+v", rows)
	}
	if rec, err := (&DevToolsService{serviceBase{exe: executor.New(nil, nil)}}).GetAIContextRecord(a); err != nil || rec.Notes != notes {
		t.Errorf("record = %+v, %v", rec, err)
	}
	if !strings.Contains(readTestFile(t, filepath.Join(a, "AGENTS.md")), filepath.Join(notes, "PROJECT.md")) {
		t.Error("AGENTS.md doesn't name the chosen notes folder")
	}
}

// readTestFile returns the content of path or fails the test.
func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Notes groups: saved from the Grupos tab, then chosen in Aplicar; the
// list, the record and the form show them.
func TestAIContextGroups(t *testing.T) {
	isolateActions(t)
	a, _ := approvePath(t.TempDir(), nil)
	base := t.TempDir()
	if err := config.Update(func(c *config.Config) error { c.ProjectNotesPath = base; return nil }); err != nil {
		t.Fatal(err)
	}
	d := &DevToolsService{serviceBase{exe: executor.New(nil, nil)}}
	dir := filepath.Join(base, "edu", "mdle")
	if _, err := d.SaveAIContextGroup("", "Moodle", filepath.Join(t.TempDir(), "fora"), ""); err == nil {
		t.Error("a group outside the notes folder was saved")
	}
	if name, err := d.SaveAIContextGroup("", " Moodle ", dir, "Plugins em plgn-<componente>."); err != nil || name != "Moodle" {
		t.Fatalf("SaveAIContextGroup = %q, %v", name, err)
	}
	rec, err := d.GetAIContextRecord(a)
	if err != nil || len(rec.Groups) != 1 || rec.NotesDefaults["Moodle"] != filepath.Join(dir, filepath.Base(a)) || rec.NotesDefaults[""] != filepath.Join(base, filepath.Base(a)) {
		t.Fatalf("record = %+v, %v", rec, err)
	}

	bash := []string{"Linux Bash"}
	codex := []string{managerai.AgentCodex}
	refusedAIC(t, "notes outside the group", func(d *DevToolsService) error {
		return d.ApplyAIContext(a, "A", "", bash, codex, filepath.Join(base, "a"), "Moodle", true)
	})
	if _, err := d.PreviewAIContext(a, bash, codex, "", "Moodle"); err != nil {
		t.Fatal(err)
	}
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ApplyAIContext(a, "A", "", bash, codex, "", "Moodle", false) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	own := filepath.Join(dir, filepath.Base(a))
	if rows := aicRows(t); len(rows) != 1 || rows[0].Group != "Moodle" || rows[0].Notes != own || rows[0].State != managerai.StatusApplied {
		t.Errorf("rows = %+v", rows)
	}
	if rec, err := d.GetAIContextRecord(a); err != nil || rec.Group != "Moodle" || rec.Notes != own {
		t.Errorf("record = %+v, %v", rec, err)
	}
	if !strings.Contains(readTestFile(t, filepath.Join(a, "AGENTS.md")), "Plugins em plgn-<componente>.") {
		t.Error("AGENTS.md lacks the group instructions")
	}
	if err := d.DeleteAIContextGroup("Moodle"); err == nil {
		t.Error("a group with members was removed")
	}
	groups, err := d.GetAIContextGroups()
	if err != nil || len(groups) != 1 || groups[0].Members != 1 {
		t.Errorf("groups = %+v, %v", groups, err)
	}
	// A registered project changes groups, leaves its group and joins one,
	// its notes folder moving to the group's default one.
	if err := os.WriteFile(filepath.Join(own, "nota.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	outro := filepath.Join(base, "outro")
	if _, err := d.SaveAIContextGroup("", "Outro", outro, ""); err != nil {
		t.Fatal(err)
	}
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ApplyAIContext(a, "A", "", bash, codex, "", "Outro", false) }); done["ok"] != true {
		t.Fatalf("changing groups: action-done = %v", done)
	}
	moved := filepath.Join(outro, filepath.Base(a))
	if rec, err := d.GetAIContextRecord(a); err != nil || rec.Group != "Outro" || rec.Notes != moved {
		t.Errorf("record after changing groups = %+v, %v", rec, err)
	}
	if readTestFile(t, filepath.Join(moved, "nota.md")) != "x" {
		t.Error("the notes folder did not move to the new group")
	}
	if agents := readTestFile(t, filepath.Join(a, "AGENTS.md")); !strings.Contains(agents, outro) || strings.Contains(agents, "Plugins em plgn-<componente>.") {
		t.Error("AGENTS.md does not name the new group only")
	}
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ApplyAIContext(a, "A", "", bash, codex, "", "", false) }); done["ok"] != true {
		t.Fatalf("leaving the group: action-done = %v", done)
	}
	if rec, err := d.GetAIContextRecord(a); err != nil || rec.Group != "" || rec.Notes != filepath.Join(base, filepath.Base(a)) {
		t.Errorf("record after leaving the group = %+v, %v", rec, err)
	}
	if strings.Contains(readTestFile(t, filepath.Join(a, "AGENTS.md")), "Perci: notes group") {
		t.Error("AGENTS.md keeps the group block after leaving the group")
	}
	solo, _ := approvePath(t.TempDir(), nil)
	if _, done := runAIC(t, func(d *DevToolsService) error { return d.ApplyAIContext(solo, "S", "", bash, codex, "", "", false) }); done["ok"] != true {
		t.Fatalf("action-done = %v", done)
	}
	if _, done := runAIC(t, func(d *DevToolsService) error {
		return d.ApplyAIContext(solo, "S", "", bash, codex, "", "Moodle", false)
	}); done["ok"] != true {
		t.Fatalf("joining a group: action-done = %v", done)
	}
	if rec, err := d.GetAIContextRecord(solo); err != nil || rec.Group != "Moodle" || rec.Notes != filepath.Join(dir, filepath.Base(solo)) {
		t.Errorf("record after joining = %+v, %v", rec, err)
	}
}

// An AI contexts import reads the file the preview read: a file never
// previewed, or changed after the preview, is refused.
func TestLoadAIContextImport_RequiresPreviewedContent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "contexts.yaml")
	f := managerai.TransferFile{Kind: managerai.TransferKind, Version: managerai.TransferVersion, Contexts: []managerai.TransferContext{
		{Name: "perci", Path: "/home/u/perci", Agents: []string{managerai.AgentClaude}},
	}}
	if err := managerai.WriteTransfer(path, f); err != nil {
		t.Fatal(err)
	}
	approved, _ := approvePath(path, nil)
	changed := i18n.Tr("transfer.fileChanged", nil)

	if _, err := loadAIContextImport(approved, nil, false); err == nil || err.Error() != changed {
		t.Errorf("import without a preview = %v", err)
	}
	if _, err := loadAIContextImport(approved, nil, true); err != nil {
		t.Fatalf("preview: %v", err)
	}
	if _, err := loadAIContextImport(approved, nil, false); err != nil {
		t.Errorf("import of the previewed file: %v", err)
	}
	appendLine(t, path, "# changed")
	if _, err := loadAIContextImport(approved, nil, false); err == nil || err.Error() != changed {
		t.Errorf("import of a changed file = %v", err)
	}
}
