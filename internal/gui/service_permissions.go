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
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/dev/permissions"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// permissionScanTimeout bounds the count GetPermissionFolders makes.
const permissionScanTimeout = 2 * time.Minute

// PermissionFolder is one MEGA sync folder of the "Normalizar permissões"
// window: Path is absolute and Label relative to the workspace, ToFix
// counts the items Aplicar ajustes would change, and Checked is the
// default choice (the folders under localhost/).
type PermissionFolder struct {
	Path    string `json:"path"`
	Label   string `json:"label"`
	ToFix   int    `json:"toFix"`
	Foreign int    `json:"foreign"`
	Checked bool   `json:"checked"`
}

// permissionScope returns the workspace, its MEGA sync folders and the
// folders the adjustment leaves out (the MariaDB data and the development
// folder mounts).
func permissionScope(ctx context.Context) (string, []string, []string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", nil, nil, err
	}
	workspace, err := cfg.Workspace()
	if err != nil {
		return "", nil, nil, err
	}
	workspace = filepath.Clean(workspace)
	skip, err := appstack.DevFolderMountPaths(cfg)
	if err != nil {
		return "", nil, nil, err
	}
	skip = append(skip, appstack.MariaDBDataParent(workspace))
	roots, err := permissions.MegaSyncRoots(ctx, workspace, skip)
	if err != nil {
		return "", nil, nil, err
	}
	return workspace, roots, skip, nil
}

// GetPermissionFolders lists the workspace's MEGA sync folders with how
// many of their items have group or other write permission.
func (h *DevHomeService) GetPermissionFolders() ([]PermissionFolder, error) {
	ctx, cancel := context.WithTimeout(context.Background(), permissionScanTimeout)
	defer cancel()
	workspace, roots, skip, err := permissionScope(ctx)
	if err != nil {
		return nil, err
	}
	local := filepath.Join(workspace, "localhost") + string(filepath.Separator)
	out := make([]PermissionFolder, 0, len(roots))
	for _, root := range roots {
		res, err := permissions.Scan(ctx, root, skip)
		if err != nil {
			return nil, err
		}
		label, _ := filepath.Rel(workspace, root)
		out = append(out, PermissionFolder{
			Path: root, Label: label, ToFix: res.Changed, Foreign: res.Foreign,
			Checked: strings.HasPrefix(root+string(filepath.Separator), local),
		})
	}
	return out, nil
}

// NormalizePermissions removes the group and other write bits from the
// user's folders and files under each of folders, which must be MEGA sync
// folders of the workspace, reporting each folder's counts in the run log.
func (h *DevHomeService) NormalizePermissions(folders []string) error {
	if len(folders) == 0 {
		return errors.New(i18n.Tr("perm.noneChosen", nil))
	}
	ctx, cancel := context.WithTimeout(context.Background(), permissionScanTimeout)
	defer cancel()
	_, roots, skip, err := permissionScope(ctx)
	if err != nil {
		return err
	}
	for _, f := range folders {
		if !slices.Contains(roots, filepath.Clean(f)) {
			return errors.New(i18n.Tr("perm.notSyncFolder", i18n.Args{"path": f}))
		}
	}
	return h.runAction(func(stdout io.Writer) error {
		return normalizePermissions(context.Background(), stdout, folders, skip)
	})
}

// normalizePermissions runs permissions.Fix on each folder and reports
// its counts; it fails when an item could not be changed.
func normalizePermissions(ctx context.Context, stdout io.Writer, folders, skip []string) error {
	failed := 0
	for _, f := range folders {
		ui.Info(stdout, i18n.Tr("perm.run.folder", i18n.Args{"path": f}))
		res, err := permissions.Fix(ctx, f, skip)
		if err != nil {
			return err
		}
		ui.Success(stdout, i18n.Tr("perm.run.changed", i18n.Args{"count": res.Changed}))
		if res.Foreign > 0 {
			ui.Warning(stdout, i18n.Tr("perm.run.foreign", i18n.Args{"count": res.Foreign}))
		}
		if res.Failed > 0 {
			ui.Warning(stdout, i18n.Tr("perm.run.failed", i18n.Args{"count": res.Failed}))
			failed += res.Failed
		}
	}
	if failed > 0 {
		return errors.New(i18n.Tr("perm.failed", i18n.Args{"count": failed}))
	}
	return nil
}
