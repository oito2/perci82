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
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

// applyWithNotes generates and registers the context of project as name
// with its notes folder at notesDir, as "Aplicar" does.
func applyWithNotes(t *testing.T, project, name, notesDir string) {
	t.Helper()
	if err := RegenerateWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, false, notesDir, "", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := RecordContext(name, project, []string{"Go"}, []string{AgentClaude}); err != nil {
		t.Fatal(err)
	}
	if err := SetContextNotes(project, notesDir, ""); err != nil {
		t.Fatal(err)
	}
}

func TestCheckNotesFolder(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	other := filepath.Join(filepath.Dir(project), "outro")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	applyWithNotes(t, other, "Outro", filepath.Join(base, "clientes", "outro"))
	write(t, filepath.Join(base, "arquivo"), "x")
	if err := os.Symlink(t.TempDir(), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dir, want string
		ok              bool
	}{
		{"nested", filepath.Join(base, "projetos-teste", "loja"), filepath.Join("projetos-teste", "loja"), true},
		{"default", notes, "loja", true},
		{"relative", "projetos/loja", "", false},
		{"the base", base, "", false},
		{"outside", filepath.Join(filepath.Dir(base), "fora"), "", false},
		{"dot-dot", base + "/x/../../fora", "", false},
		{"through a link", filepath.Join(base, "link", "loja"), "", false},
		{"a file", filepath.Join(base, "arquivo"), "", false},
		{"another project's", filepath.Join(base, "clientes", "outro"), "", false},
		{"holds another project's", filepath.Join(base, "clientes"), "", false},
		{"inside another project's", filepath.Join(base, "clientes", "outro", "x"), "", false},
	} {
		got, err := CheckNotesFolder(cfg, project, tc.dir, "")
		if tc.ok != (err == nil) || got != tc.want {
			t.Errorf("%s: CheckNotesFolder(%s) = %q, %v", tc.name, tc.dir, got, err)
		}
	}

	// A project folder inside the base can't be (or hold) a notes folder.
	inside := filepath.Join(base, "repo")
	if _, err := CheckNotesFolder(cfg, inside, filepath.Join(inside, "notas"), ""); err == nil {
		t.Error("a notes folder inside the project was accepted")
	}
	if _, err := CheckNotesFolder(cfg, inside, base+"/repo", ""); err == nil {
		t.Error("the project folder itself was accepted as its notes folder")
	}

	cfg.ProjectNotesPath = ""
	if _, err := CheckNotesFolder(cfg, project, notes, ""); err == nil {
		t.Error("a notes folder was accepted without project_notes_path")
	}
}

func TestNotes_DefaultNameSkipsOverlap(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	ws := filepath.Dir(project)
	nested := filepath.Join(ws, "loja2")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	applyWithNotes(t, nested, "Loja 2", filepath.Join(base, "loja", "dois"))
	if got := NotesDir(project); got != filepath.Join(base, "loja-2") {
		t.Errorf("default notes of a folder whose name holds another project's notes = %s", got)
	}
}

func TestNotes_CustomFolderAndMove(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	first := filepath.Join(base, "projetos-teste", "loja")
	applyWithNotes(t, project, "Loja", first)

	rec, err := FindContext(project)
	if err != nil || rec.Notes != filepath.Join("projetos-teste", "loja") || NotesDir(project) != first {
		t.Fatalf("record = %+v, %v; NotesDir = %s", rec, err, NotesDir(project))
	}
	if !isNotesFolder(first) {
		t.Fatalf("notes folder not set up at %s", first)
	}
	if _, err := os.Stat(notes); !os.IsNotExist(err) {
		t.Error("the default notes folder was created too")
	}
	rules := filepath.Join(first, "PROJECT.md")
	if !strings.Contains(readFile(t, filepath.Join(project, "AGENTS.md")), "`"+rules+"`") {
		t.Error("AGENTS.md doesn't name the chosen notes folder")
	}
	if st, err := ContextState(rec); err != nil || st.State != StatusApplied {
		t.Errorf("state = %+v, %v", st, err)
	}
	write(t, filepath.Join(first, "notes", "ideia.md"), "nota")

	// Moving to a new folder previews the move, then carries the notes.
	second := filepath.Join(base, "arquivo", "loja")
	changes, err := PreviewWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, second, "")
	if err != nil || !slices.ContainsFunc(changes, func(c Change) bool { return c.Action == "move" && c.Path == first+" → "+second }) {
		t.Errorf("preview of a move = %+v, %v", changes, err)
	}
	if !isNotesFolder(first) {
		t.Error("the preview moved the notes")
	}
	var out bytes.Buffer
	if err := RegenerateWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, false, second, "", &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) || readFile(t, filepath.Join(second, "notes", "ideia.md")) != "nota" {
		t.Errorf("notes not moved: %s", out.String())
	}
	if NotesDir(project) != second || !strings.Contains(readFile(t, filepath.Join(project, "AGENTS.md")), "`"+filepath.Join(second, "PROJECT.md")+"`") {
		t.Error("record or AGENTS.md not switched to the new folder")
	}

	// A destination that holds files keeps the old folder where it is.
	third := filepath.Join(base, "cheia")
	write(t, filepath.Join(third, "x.md"), "x")
	changes, err = PreviewWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, third, "")
	if err != nil || !slices.ContainsFunc(changes, func(c Change) bool { return c.Action == "keep" && c.Path == second }) {
		t.Errorf("preview with a full destination = %+v, %v", changes, err)
	}
	out.Reset()
	if err := RegenerateWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, false, third, "", &out); err != nil {
		t.Fatal(err)
	}
	if !isNotesFolder(second) || !isNotesFolder(third) || NotesDir(project) != third {
		t.Errorf("full destination: old kept = %v, new set up = %v, NotesDir = %s", isNotesFolder(second), isNotesFolder(third), NotesDir(project))
	}
	if !strings.Contains(out.String(), second) {
		t.Errorf("no warning about the folder left behind: %s", out.String())
	}
}

func TestNotes_ChangedFolderMakesContextOutdated(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	applyWithNotes(t, project, "Loja", notes)
	if err := SetContextNotes(project, filepath.Join(base, "novo"), ""); err != nil {
		t.Fatal(err)
	}
	rec, _ := FindContext(project)
	if st, err := ContextState(rec); err != nil || st.State != StatusOutdated {
		t.Errorf("state after the notes folder changed = %+v, %v", st, err)
	}
	if err := RegenerateSharedFiles(context.Background(), testExe, project, ModelsNamed(rec.Models), rec.Agents, false, io.Discard); err != nil {
		t.Fatal(err)
	}
	if st, _ := ContextState(rec); st.State != StatusApplied {
		t.Errorf("state after Atualizar = %q", st.State)
	}
}

func TestTransfer_NotesFolder(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	ws := filepath.Dir(project)
	other := filepath.Join(ws, "outro")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	applyWithNotes(t, project, "Loja", filepath.Join(base, "clientes", "loja"))
	applyWithNotes(t, other, "Outro", filepath.Join(base, "outro"))

	contexts, err := Contexts()
	if err != nil {
		t.Fatal(err)
	}
	f := Exportable(contexts, ws)
	if f.Contexts[0].Notes != "clientes/loja" || f.Contexts[1].Notes != "" {
		t.Errorf("exported notes = %q, %q", f.Contexts[0].Notes, f.Contexts[1].Notes)
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := f
	bad.Contexts = slices.Clone(f.Contexts)
	bad.Contexts[0].Notes = "../fora"
	if err := bad.Validate(); err == nil {
		t.Error("a notes folder leaving the base was accepted")
	}

	// On a machine where the file's folder is taken, the default is used.
	path := filepath.Join(t.TempDir(), "ai.yaml")
	if err := WriteTransfer(path, f); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadTransfer(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := ForgetContext(project); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(ws, "loja-nova")
	if err := os.MkdirAll(moved, 0o755); err != nil {
		t.Fatal(err)
	}
	third := filepath.Join(ws, "terceiro")
	if err := os.MkdirAll(third, 0o755); err != nil {
		t.Fatal(err)
	}
	applyWithNotes(t, third, "Terceiro", filepath.Join(base, "clientes", "loja"))
	contexts, _ = Contexts()
	plan := PlanImport(loaded, contexts, ws, map[string]string{"Loja": moved})
	if plan[0].Notes != filepath.Join(base, "loja-nova") || !plan[0].NotesDefault {
		t.Errorf("plan with a taken notes folder = %+v", plan[0])
	}
	if err := ForgetContext(third); err != nil {
		t.Fatal(err)
	}
	contexts, _ = Contexts()
	plan = PlanImport(loaded, contexts, ws, map[string]string{"Loja": moved})
	if plan[0].Notes != filepath.Join(base, "clientes", "loja") || plan[0].NotesDefault {
		t.Errorf("plan with a free notes folder = %+v", plan[0])
	}
	var out bytes.Buffer
	if err := Import(context.Background(), testExe, &out, loaded, []ImportPick{{Source: "Loja", Name: "Loja", Path: moved}}, ws, false); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if got := NotesDir(moved); got != filepath.Join(base, "clientes", "loja") {
		t.Errorf("imported notes folder = %s", got)
	}
	if !strings.Contains(readFile(t, filepath.Join(moved, "AGENTS.md")), filepath.Join(base, "clientes", "loja", "PROJECT.md")) {
		t.Error("the imported AGENTS.md doesn't name the file's notes folder")
	}
}
