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

package appstack

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
)

// orphanAreas are the localhost subfolders that hold one folder per app.
var orphanAreas = []string{"html", "data", "logs"}

// OrphanFolder is a folder of localhost/html, localhost/data or
// localhost/logs that no registered app owns.
type OrphanFolder struct {
	Area string // "html", "data" or "logs"
	Name string
	Path string
	Size int64 // bytes of the regular files inside, links not followed
}

// OrphanFolders lists the folders of localhost/html, localhost/data and
// localhost/logs whose name is no registered app's folder, sorted by area
// and name. The Nginx logs, the stack containers' names and hidden folders
// are never listed. A missing area is skipped.
func OrphanFolders(cfg *config.Config) ([]OrphanFolder, error) {
	return orphanFolders(cfg, true)
}

// orphanFolders is OrphanFolders; Size is computed only when withSize is
// set, since it walks each folder's whole tree.
func orphanFolders(cfg *config.Config, withSize bool) ([]OrphanFolder, error) {
	workspace, err := resolveWorkspace(cfg)
	if err != nil {
		return nil, err
	}
	owned := map[string]bool{}
	for _, app := range cfg.Docker.Apps {
		owned[app.Folder] = true
	}
	var out []OrphanFolder
	for _, area := range orphanAreas {
		dir := filepath.Join(workspace, "localhost", area)
		entries, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if !e.IsDir() || owned[name] || reservedFolders[name] || strings.HasPrefix(name, ".") {
				continue
			}
			path := filepath.Join(dir, name)
			o := OrphanFolder{Area: area, Name: name, Path: path}
			if withSize {
				o.Size = folderSize(path)
			}
			out = append(out, o)
		}
	}
	return out, nil
}

// folderSize sums the sizes of the regular files under dir, without
// following links; unreadable entries are skipped.
func folderSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// TrashOrphanFolder moves the orphan folder name of area to the trash with
// `gio trash`. It refuses a folder that is not listed by OrphanFolders,
// one that holds a recorded development folder mount, and, when gio is
// not installed or the trash can't take it, leaves the folder in place:
// nothing is ever deleted for good.
func TrashOrphanFolder(ctx context.Context, exe *executor.Executor, area, name string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	orphans, err := orphanFolders(cfg, false)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(orphans, func(o OrphanFolder) bool { return o.Area == area && o.Name == name })
	if i < 0 {
		return errors.New(i18n.Tr("docker.orphan.notOrphan", i18n.Args{"name": filepath.Join(area, name)}))
	}
	path := orphans[i].Path
	mounts, err := DevFolderMountPaths(cfg)
	if err != nil {
		return err
	}
	for _, m := range mounts {
		if m == path || strings.HasPrefix(m, path+string(filepath.Separator)) {
			return errors.New(i18n.Tr("docker.orphan.hasMount", i18n.Args{"path": m}))
		}
	}
	if !exe.CommandAvailable(ctx, "gio") {
		return i18n.NewError("docker.orphan.noTrash")
	}
	var buf strings.Builder
	if err := exe.Run(ctx, executor.Options{Stdout: &buf, Stderr: &buf}, "gio", "trash", "--", path); err != nil {
		return errors.New(i18n.Tr("docker.orphan.trashFailed", i18n.Args{"path": path, "error": strings.TrimSpace(buf.String() + " " + err.Error())}))
	}
	return nil
}
