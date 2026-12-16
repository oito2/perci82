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
	"os"
	"path/filepath"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

// workspaceHome isolates HOME, runs as Perci82 Dev, so only its own keys
// can be written, and saves ws as the workspace, with the Docker stack
// registered when inUse.
func workspaceHome(t *testing.T, inUse bool) (ws string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	useApp(t, config.AppDev)
	ws = filepath.Join(t.TempDir(), "ws")
	if err := config.Update(func(cfg *config.Config) error {
		cfg.WorkspacePath = ws
		if inUse {
			cfg.Docker.Apps = []config.AppContainer{{Folder: "mdle", Type: config.AppTypeMoodle}}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return ws
}

// The workspace can't move while the Docker stack is registered; picking
// the same folder again is accepted.
func TestSetWorkspacePath_LockedWhileStackInUse(t *testing.T) {
	ws := workspaceHome(t, true)
	h := &DevHomeService{}
	other, _ := approvePathFor(purposeWorkspace, t.TempDir(), nil)
	if err := h.SetWorkspacePath(other); err == nil {
		t.Fatal("the workspace changed while an app is registered")
	}
	same, _ := approvePathFor(purposeWorkspace, ws, nil)
	if err := h.SetWorkspacePath(same); err != nil {
		t.Errorf("the current workspace picked again: %v", err)
	}
	cfg, _ := config.Load()
	if cfg.WorkspacePath != ws {
		t.Errorf("WorkspacePath = %q, want %q", cfg.WorkspacePath, ws)
	}
}

// Every kind of registration locks the workspace, and none means free.
func TestStackInUse(t *testing.T) {
	cases := map[string]func(*config.Config){
		"nginx":      func(c *config.Config) { c.Docker.NginxCreated = true },
		"selenium":   func(c *config.Config) { c.Docker.SeleniumCreated = true },
		"mariadb":    func(c *config.Config) { c.Docker.MariaDB.DBUser = "dev" },
		"app":        func(c *config.Config) { c.Docker.Apps = []config.AppContainer{{Folder: "a"}} },
		"dev folder": func(c *config.Config) { c.MoodlePlugins = []config.MoodlePluginMount{{App: "a"}} },
	}
	for name, set := range cases {
		c := &config.Config{}
		set(c)
		if !c.StackInUse() {
			t.Errorf("%s: StackInUse = false", name)
		}
	}
	removed := &config.Config{Docker: config.DockerConfig{MariaDB: config.MariaDBConfig{DataUser: "dev", DBRootPass: "x"}}}
	if removed.StackInUse() {
		t.Error("a removed MariaDB (only its data credentials kept) counts as in use")
	}
}

// Localhost can be turned off only without a registered stack, and then
// container creation is refused.
func TestSetLocalhostEnabled(t *testing.T) {
	workspaceHome(t, true)
	h := &DevHomeService{}
	if err := h.SetLocalhostEnabled(false); err == nil {
		t.Fatal("localhost turned off while an app is registered")
	}

	workspaceHome(t, false)
	if err := h.SetLocalhostEnabled(false); err != nil {
		t.Fatalf("turn off: %v", err)
	}
	if err := requireLocalhostEnabled(); err == nil {
		t.Error("containers allowed with localhost off")
	}
	st, err := h.GetWorkspaceState()
	if err != nil || st.LocalhostEnabled {
		t.Errorf("state = %+v (err %v), want localhost off", st, err)
	}
	if err := h.SetLocalhostEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := requireLocalhostEnabled(); err != nil {
		t.Errorf("containers refused with localhost on: %v", err)
	}
}

// The default notes and backups folders are created inside the
// workspace; a backups folder must be picked for that purpose.
func TestWorkspaceFolders(t *testing.T) {
	ws := workspaceHome(t, false)
	h := &DevHomeService{}
	if err := h.UseDefaultProjectNotesFolder(); err != nil {
		t.Fatal(err)
	}
	if err := h.UseDefaultBackupsFolder(); err != nil {
		t.Fatal(err)
	}
	st, err := h.GetWorkspaceState()
	if err != nil {
		t.Fatal(err)
	}
	if st.Notes.Path != filepath.Join(ws, "DevNotes") || !st.Notes.Exists {
		t.Errorf("notes = %+v", st.Notes)
	}
	if st.Backups.Path != filepath.Join(ws, "Backups") || !st.Backups.Exists {
		t.Errorf("backups = %+v", st.Backups)
	}

	asNotes, _ := approvePathFor(purposeNotes, t.TempDir(), nil)
	if err := h.SetBackupsPath(asNotes); err == nil {
		t.Error("a folder picked for the notes was accepted as the backups folder")
	}
	picked, _ := approvePathFor(purposeBackups, t.TempDir(), nil)
	if err := h.SetBackupsPath(picked); err != nil {
		t.Errorf("backups folder picked for it: %v", err)
	}
	if err := h.SetBackupsPath(""); err != nil {
		t.Fatal(err)
	}
	if st, _ := h.GetWorkspaceState(); st.Backups.Path != "" || st.Backups.Suggested != filepath.Join(ws, "Backups") {
		t.Errorf("backups after turning off = %+v", st.Backups)
	}
}

// Criar estrutura creates the workspace, the localhost subfolders and the
// folders that are on; with localhost off it creates no localhost.
func TestCreateWorkspaceStructure(t *testing.T) {
	ws := workspaceHome(t, false)
	h := &DevHomeService{}
	if err := h.CreateWorkspaceStructure(); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"html", "data", "logs"} {
		if info, err := os.Stat(filepath.Join(ws, "localhost", sub)); err != nil || !info.IsDir() {
			t.Errorf("localhost/%s not created: %v", sub, err)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, "localhost", "databases")); err == nil {
		t.Error("databases created; MariaDB creates it")
	}

	ws = workspaceHome(t, false)
	if err := h.SetLocalhostEnabled(false); err != nil {
		t.Fatal(err)
	}
	if err := h.CreateWorkspaceStructure(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ws); err != nil {
		t.Errorf("workspace not created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws, "localhost")); err == nil {
		t.Error("localhost created while off")
	}
}

// The dialogs open in <backups>/<sub>, created private; without a backups
// folder (or with one that is gone) they get no folder.
func TestBackupsDir(t *testing.T) {
	ws := workspaceHome(t, false)
	if got := backupsDir(backupsSubMariaDB); got != "" {
		t.Errorf("without a backups folder = %q", got)
	}
	h := &DevHomeService{}
	if err := h.UseDefaultBackupsFolder(); err != nil {
		t.Fatal(err)
	}
	got := backupsDir(backupsSubExports)
	if got != filepath.Join(ws, "Backups", "exports") {
		t.Fatalf("backupsDir = %q", got)
	}
	if info, err := os.Stat(got); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("exports folder = %v, %v; want 0700", info, err)
	}
	if err := os.RemoveAll(filepath.Join(ws, "Backups")); err != nil {
		t.Fatal(err)
	}
	if got := backupsDir(backupsSubMariaDB); got != "" {
		t.Errorf("with the backups folder gone = %q", got)
	}
}
