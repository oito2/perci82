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
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

// applyInGroup generates and registers the context of project as name in
// the notes group, with its notes folder at notesDir ("" for the
// default), as "Aplicar" does.
func applyInGroup(t *testing.T, project, name, notesDir, group string) {
	t.Helper()
	if err := RegenerateWithNotes(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude, AgentCodex}, false, notesDir, group, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := RecordContext(name, project, []string{"Go"}, []string{AgentClaude, AgentCodex}); err != nil {
		t.Fatal(err)
	}
	if notesDir == "" {
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		notesDir = DefaultNotesDir(cfg, project, group)
	}
	if err := SetContextNotes(project, notesDir, group); err != nil {
		t.Fatal(err)
	}
}

// mkdir creates dir and its parents or fails the test.
func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGroups_SaveAndDelete(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	applyWithNotes(t, project, "Loja", filepath.Join(base, "clientes", "loja"))
	group := filepath.Join(base, "edu", "mdle")

	if _, err := SaveGroup("", "Moodle", group, "Plugins em plgn-<componente>."); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, dir string }{
		{"Moodle", filepath.Join(base, "outro")},                // name taken
		{"moodle", filepath.Join(base, "outro")},                // name taken, case ignored
		{"Dentro", filepath.Join(group, "x")},                   // inside another group
		{"Acima", filepath.Join(base, "edu")},                   // holds another group
		{"Base", base},                                          // the base itself
		{"Fora", filepath.Join(filepath.Dir(base), "fora")},     // outside the base
		{"Notas", filepath.Join(base, "clientes", "loja", "x")}, // inside a project's notes
		{"Projeto", project},                                    // a project folder
		{"", filepath.Join(base, "vazio")},                      // empty name
	} {
		if _, err := SaveGroup("", tc.name, tc.dir, ""); err == nil {
			t.Errorf("group %q at %s was accepted", tc.name, tc.dir)
		}
	}
	// A group may hold a project's notes folder.
	if _, err := SaveGroup("", "Clientes", filepath.Join(base, "clientes"), ""); err != nil {
		t.Errorf("group holding a project's notes folder: %v", err)
	}
	if err := DeleteGroup("Clientes"); err != nil {
		t.Fatal(err)
	}

	other := mkdir(t, filepath.Join(filepath.Dir(project), "mdle-401"))
	applyInGroup(t, other, "mdle-401", "", "Moodle")
	if got := ContextGroup(other); got != "Moodle" {
		t.Errorf("ContextGroup = %q", got)
	}
	if _, err := SaveGroup("Moodle", "Moodle", filepath.Join(base, "novo"), ""); err == nil {
		t.Error("the folder of a group with members changed")
	}
	if err := DeleteGroup("Moodle"); err == nil {
		t.Error("a group with members was removed")
	}
	if _, err := SaveGroup("Moodle", "Moodle LMS", group, "Outras instruções."); err != nil {
		t.Fatal(err)
	}
	if got := ContextGroup(other); got != "Moodle LMS" {
		t.Errorf("member's group after the rename = %q", got)
	}
	groups, err := Groups()
	if err != nil || len(groups) != 1 || groups[0].Dir != group || groups[0].Members != 1 || groups[0].Instructions != "Outras instruções." {
		t.Errorf("Groups() = %+v, %v", groups, err)
	}
}

func TestGroups_SharedNotes(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	group := filepath.Join(base, "edu", "mdle")
	if _, err := SaveGroup("", "Moodle", group, "Plugins em plgn-<componente>."); err != nil {
		t.Fatal(err)
	}
	ws := filepath.Dir(project)
	a := mkdir(t, filepath.Join(ws, "mdle-401"))
	b := mkdir(t, filepath.Join(ws, "mdle-503"))
	applyInGroup(t, a, "mdle-401", "", "Moodle")
	applyInGroup(t, b, "mdle-503", filepath.Join(group, "instancias", "503"), "Moodle")

	own := filepath.Join(group, "mdle-401")
	if NotesDir(a) != own || NotesDir(b) != filepath.Join(group, "instancias", "503") {
		t.Fatalf("notes folders = %s, %s", NotesDir(a), NotesDir(b))
	}
	if !isNotesFolder(own) {
		t.Errorf("own notes folder not set up at %s", own)
	}
	index := readFile(t, filepath.Join(group, "INDEX.md"))
	if !strings.HasPrefix(index, "# Notes group index\n") {
		t.Errorf("INDEX.md = %q", index)
	}
	write(t, filepath.Join(group, "INDEX.md"), index+"- `plgn-local_x/` — plugin x\n")

	agents := readFile(t, filepath.Join(a, "AGENTS.md"))
	for _, want := range []string{"`" + filepath.Join(own, "PROJECT.md") + "`", "**Moodle**", "`" + group + "`", "`" + group + "/INDEX.md`", "Plugins em plgn-<componente>."} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md lacks %q", want)
		}
	}
	if claude := readFile(t, filepath.Join(a, "CLAUDE.md")); !strings.Contains(claude, "@"+filepath.Join(own, "PROJECT.md")) {
		t.Errorf("CLAUDE.md doesn't load the own PROJECT.md:\n%s", claude)
	}
	settings := jsonOf(t, filepath.Join(a, ".claude", "settings.json"))
	perms := settings["permissions"].(map[string]any)
	if dirs := perms["additionalDirectories"].([]any); len(dirs) != 1 || dirs[0] != group {
		t.Errorf("additionalDirectories = %v", dirs)
	}
	if codex := readFile(t, filepath.Join(a, ".codex", "config.toml")); !strings.Contains(codex, `"`+group+`"`) {
		t.Errorf("codex writable_roots = %s", codex)
	}

	rec, _ := FindContext(a)
	if st, err := ContextState(rec); err != nil || st.State != StatusApplied {
		t.Errorf("state of a member = %+v, %v", st, err)
	}
	if own, err := projectContent(agents, NotesDir(a)); err != nil || own != "" {
		t.Errorf("the group block was taken as hand-written: %q, %v", own, err)
	}
	if _, err := SaveGroup("Moodle", "Moodle", group, "Novas instruções."); err != nil {
		t.Fatal(err)
	}
	if st, _ := ContextState(rec); st.State != StatusOutdated {
		t.Errorf("state after the group instructions changed = %s", st.State)
	}

	// Leaving the group: the own folder moves out of it, and the group
	// grant is replaced by the notes folder.
	out := filepath.Join(base, "mdle-401")
	if err := RegenerateWithNotes(context.Background(), testExe, a, ModelsNamed([]string{"Go"}), []string{AgentClaude, AgentCodex}, false, out, "", io.Discard); err != nil {
		t.Fatal(err)
	}
	if NotesDir(a) != out || ContextGroup(a) != "" || !isNotesFolder(out) {
		t.Errorf("after leaving: notes %s, group %q", NotesDir(a), ContextGroup(a))
	}
	settings = jsonOf(t, filepath.Join(a, ".claude", "settings.json"))
	if dirs := settings["permissions"].(map[string]any)["additionalDirectories"].([]any); len(dirs) != 1 || dirs[0] != out {
		t.Errorf("additionalDirectories after leaving = %v", dirs)
	}
	if strings.Contains(readFile(t, filepath.Join(a, "AGENTS.md")), "Notes group") {
		t.Error("AGENTS.md still describes the group")
	}
	if !strings.Contains(readFile(t, filepath.Join(group, "INDEX.md")), "plgn-local_x") {
		t.Error("INDEX.md was rewritten")
	}
}

func TestGroups_CheckNotesFolder(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	group := filepath.Join(base, "edu", "mdle")
	// A project whose notes folder was the group folder before the group
	// existed (set by hand).
	legacy := mkdir(t, filepath.Join(filepath.Dir(project), "mdle-401"))
	applyWithNotes(t, legacy, "mdle-401", group)
	write(t, filepath.Join(group, "mdle-401", "PROJECT.md"), "# Regras\n")
	if _, err := SaveGroup("", "Moodle", group, ""); err != nil {
		t.Fatalf("group at a project's notes folder: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dir, group string
		ok               bool
	}{
		{"inside the group", filepath.Join(group, "loja"), "Moodle", true},
		{"the group itself", group, "Moodle", false},
		{"outside the group", filepath.Join(base, "loja"), "Moodle", false},
		{"its INDEX.md", filepath.Join(group, "INDEX.md"), "Moodle", false},
		{"unknown group", filepath.Join(group, "loja"), "Outro", false},
		{"in a group without joining it", filepath.Join(group, "loja"), "", false},
		{"holds a group without joining it", filepath.Join(base, "edu"), "", false},
	} {
		_, err := CheckNotesFolder(cfg, project, tc.dir, tc.group)
		if (err == nil) != tc.ok {
			t.Errorf("%s: CheckNotesFolder(%s, %q) = %v", tc.name, tc.dir, tc.group, err)
		}
	}

	// The project whose notes folder is the group folder joins it: its own
	// folder inside is used, and nothing moves.
	own := filepath.Join(group, "mdle-401")
	if err := RegenerateWithNotes(context.Background(), testExe, legacy, ModelsNamed([]string{"Go"}), []string{AgentClaude}, false, own, "Moodle", io.Discard); err != nil {
		t.Fatal(err)
	}
	if NotesDir(legacy) != own || ContextGroup(legacy) != "Moodle" {
		t.Errorf("after joining: notes %s, group %q", NotesDir(legacy), ContextGroup(legacy))
	}
	if got := readFile(t, filepath.Join(own, "PROJECT.md")); !strings.HasPrefix(got, "# Regras\n") {
		t.Errorf("own PROJECT.md = %q", got)
	}
	if _, err := os.Stat(filepath.Join(group, "PROJECT.md")); err != nil {
		t.Errorf("the PROJECT.md left at the group folder was touched: %v", err)
	}
}

func TestGroups_DefaultNotesDir(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	group := filepath.Join(base, "edu")
	if _, err := SaveGroup("", "Edu", group, ""); err != nil {
		t.Fatal(err)
	}
	other := mkdir(t, filepath.Join(t.TempDir(), "loja"))
	applyInGroup(t, other, "Outra loja", "", "Edu")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := DefaultNotesDir(cfg, project, "Edu"); got != filepath.Join(group, "loja-2") {
		t.Errorf("default in the group = %s", got)
	}
	if got := DefaultNotesDir(cfg, project, ""); got != filepath.Join(base, "loja") {
		t.Errorf("default out of the group = %s", got)
	}
	if _, err := SaveGroup("", "Loja", filepath.Join(base, "loja"), ""); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load()
	if got := DefaultNotesDir(cfg, project, ""); got != filepath.Join(base, "loja-2") {
		t.Errorf("default next to a group of the same name = %s", got)
	}
	if got := DefaultNotesDir(cfg, project, "Nenhum"); got != "" {
		t.Errorf("default in an unknown group = %s", got)
	}
}

func TestGroups_Transfer(t *testing.T) {
	project, notes := notesSetup(t, true)
	base := filepath.Dir(notes)
	ws := filepath.Dir(project)
	group := filepath.Join(base, "edu", "mdle")
	if _, err := SaveGroup("", "Moodle", group, "Plugins em plgn-<componente>."); err != nil {
		t.Fatal(err)
	}
	applyInGroup(t, project, "Loja", "", "Moodle")
	contexts, err := Contexts()
	if err != nil {
		t.Fatal(err)
	}
	f := Exportable(contexts, ws)
	if len(f.Groups) != 1 || f.Groups[0] != (TransferGroup{Name: "Moodle", Path: "edu/mdle", Instructions: "Plugins em plgn-<componente>."}) {
		t.Errorf("exported groups = %+v", f.Groups)
	}
	if f.Contexts[0].Group != "Moodle" || f.Contexts[0].Notes != "edu/mdle/loja" {
		t.Errorf("exported context = %+v", f.Contexts[0])
	}
	bad := f
	bad.Contexts = []TransferContext{f.Contexts[0]}
	bad.Contexts[0].Group = "Outro"
	if err := bad.Validate(); err == nil {
		t.Error("a context naming a group the file lacks was accepted")
	}

	// Another machine without the group: it is created on import.
	if err := ForgetContext(project); err != nil {
		t.Fatal(err)
	}
	if err := DeleteGroup("Moodle"); err != nil {
		t.Fatal(err)
	}
	plan := PlanImport(f, nil, ws, nil)
	if plan[0].Group != "Moodle" || plan[0].Notes != filepath.Join(group, "loja") || plan[0].NotesDefault {
		t.Errorf("plan = %+v", plan[0])
	}
	var out bytes.Buffer
	if err := Import(context.Background(), testExe, &out, f, []ImportPick{{Source: "Loja", Name: "Loja"}}, ws, false); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if ContextGroup(project) != "Moodle" || NotesDir(project) != filepath.Join(group, "loja") {
		t.Errorf("imported: group %q, notes %s", ContextGroup(project), NotesDir(project))
	}
	if groups, _ := Groups(); len(groups) != 1 || groups[0].Instructions != "Plugins em plgn-<componente>." {
		t.Errorf("groups after the import = %+v", groups)
	}

	// A machine whose group of that name has another folder: no group, the
	// file's notes folder when it is free.
	if err := ForgetContext(project); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveGroup("Moodle", "Moodle", filepath.Join(base, "outro"), ""); err != nil {
		t.Fatal(err)
	}
	plan = PlanImport(f, nil, ws, nil)
	if plan[0].Group != "" || !plan[0].NotesDefault || plan[0].Notes != filepath.Join(group, "loja") {
		t.Errorf("plan with a different group = %+v", plan[0])
	}
}
