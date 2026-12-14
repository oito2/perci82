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
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/i18n"
)

// Default folder names of the workspace structure: the notes and backups
// folders suggested inside the workspace, and the localhost subfolders
// created for the Docker stack (databases/mariadb is created by MariaDB).
const (
	defaultNotesFolder   = "DevNotes"
	defaultBackupsFolder = "Backups"
)

var localhostSubfolders = []string{"html", "data", "logs"}

// WorkspaceFolder is one folder of the workspace structure: its path
// (the suggested one when Path is ""), and whether it exists on disk.
type WorkspaceFolder struct {
	Path      string `json:"path"`
	Suggested string `json:"suggested"`
	Exists    bool   `json:"exists"`
}

// WorkspaceState is what Configurações → Ambiente de Trabalho shows: the
// workspace, whether it can be changed, and the localhost, notes and
// backups folders.
type WorkspaceState struct {
	Workspace WorkspaceFolder `json:"workspace"`
	// Locked is true while the Docker stack is registered: the workspace
	// and the localhost switch can't change.
	Locked           bool            `json:"locked"`
	LocalhostEnabled bool            `json:"localhostEnabled"`
	Localhost        WorkspaceFolder `json:"localhost"`
	Notes            WorkspaceFolder `json:"notes"`
	Backups          WorkspaceFolder `json:"backups"`
}

// requireWorkspaceChangeable refuses a workspace other than the current
// one while the Docker stack is registered: its containers, mount units
// and app commands hold absolute paths under the current workspace.
func requireWorkspaceChangeable(cfg *config.Config, path string) error {
	if !cfg.StackInUse() {
		return nil
	}
	current, err := cfg.Workspace()
	if err != nil {
		return err
	}
	if filepath.Clean(path) == filepath.Clean(current) {
		return nil
	}
	return errors.New(i18n.Tr("workspace.locked", nil))
}

// folderState returns path and whether it is an existing folder.
func folderState(path, suggested string) WorkspaceFolder {
	f := WorkspaceFolder{Path: path, Suggested: suggested}
	if path != "" {
		info, err := os.Stat(path)
		f.Exists = err == nil && info.IsDir()
	}
	return f
}

// GetWorkspaceState returns the workspace structure as saved in the
// config, with each folder's state on disk.
func (h *DevHomeService) GetWorkspaceState() (WorkspaceState, error) {
	cfg, err := config.Load()
	if err != nil {
		return WorkspaceState{}, fmt.Errorf("load config: %w", err)
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return WorkspaceState{}, err
	}
	return WorkspaceState{
		Workspace:        folderState(cfg.WorkspacePath, ws),
		Locked:           cfg.StackInUse(),
		LocalhostEnabled: !cfg.LocalhostDisabled,
		Localhost:        folderState(filepath.Join(ws, "localhost"), ""),
		Notes:            folderState(cfg.ProjectNotesPath, filepath.Join(ws, defaultNotesFolder)),
		Backups:          folderState(cfg.BackupsPath, filepath.Join(ws, defaultBackupsFolder)),
	}, nil
}

// SetLocalhostEnabled turns <workspace>/localhost on or off. Turning it
// off is refused while the Docker stack is registered.
func (h *DevHomeService) SetLocalhostEnabled(enabled bool) error {
	return config.Update(func(cfg *config.Config) error {
		if !enabled && cfg.StackInUse() {
			return errors.New(i18n.Tr("workspace.localhostInUse", nil))
		}
		cfg.LocalhostDisabled = !enabled
		return nil
	})
}

// UseDefaultProjectNotesFolder turns the project notes on with
// <workspace>/DevNotes, creating that folder.
func (h *DevHomeService) UseDefaultProjectNotesFolder() error {
	path, err := defaultWorkspaceFolder(defaultNotesFolder)
	if err != nil {
		return err
	}
	return saveProjectNotesPath(path)
}

// PickBackupsFolder opens the native folder picker for the backups
// folder.
func (h *DevHomeService) PickBackupsFolder() (string, error) {
	return h.pickFolderFor(purposeBackups, i18n.Tr("workspace.backups.pickTitle", nil))
}

// SetBackupsPath persists the backups folder chosen via
// PickBackupsFolder, or turns it off with "". Only a path picked in that
// dialog this session is accepted.
func (h *DevHomeService) SetBackupsPath(path string) error {
	if path != "" {
		if err := requireApprovedPathFor(purposeBackups, path); err != nil {
			return err
		}
		if err := requireFolder(path); err != nil {
			return err
		}
	}
	return saveBackupsPath(path)
}

// UseDefaultBackupsFolder turns the backups folder on with
// <workspace>/Backups, creating that folder.
func (h *DevHomeService) UseDefaultBackupsFolder() error {
	path, err := defaultWorkspaceFolder(defaultBackupsFolder)
	if err != nil {
		return err
	}
	return saveBackupsPath(path)
}

// saveBackupsPath persists path as the backups folder.
func saveBackupsPath(path string) error {
	return config.Update(func(cfg *config.Config) error {
		cfg.BackupsPath = path
		return nil
	})
}

// Subfolders of the backups folder the dialogs open in: database dumps,
// and the exports (YAML files and logs).
const (
	backupsSubMariaDB = "mariadb"
	backupsSubExports = "exports"
)

// backupsDir returns <backups>/<sub>, created with mode 0o700 (dumps and
// exports can hold credentials), for a dialog to open in. It returns ""
// when no backups folder is set, the folder doesn't exist or sub can't be
// created; the dialog then opens where the system decides.
func backupsDir(sub string) string {
	cfg, err := config.Load()
	if err != nil || cfg.BackupsPath == "" {
		return ""
	}
	if info, err := os.Stat(cfg.BackupsPath); err != nil || !info.IsDir() {
		return ""
	}
	dir := filepath.Join(cfg.BackupsPath, sub)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	return dir
}

// defaultWorkspaceFolder creates <workspace>/<name> and returns its path.
func defaultWorkspaceFolder(name string) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("load config: %w", err)
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return "", err
	}
	path := filepath.Join(ws, name)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", path, err)
	}
	return path, nil
}

// CreateWorkspaceStructure creates the workspace folder and, inside the
// structure that is on, the localhost subfolders and the notes and
// backups folders that don't exist yet. Existing folders are left as
// they are.
func (h *DevHomeService) CreateWorkspaceStructure() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ws, err := cfg.Workspace()
	if err != nil {
		return err
	}
	dirs := []string{ws}
	if !cfg.LocalhostDisabled {
		for _, sub := range localhostSubfolders {
			dirs = append(dirs, filepath.Join(ws, "localhost", sub))
		}
	}
	for _, p := range []string{cfg.ProjectNotesPath, cfg.BackupsPath} {
		if p != "" {
			dirs = append(dirs, p)
		}
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", d, err)
		}
	}
	return nil
}
