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

// Package cleanup measures and frees the space taken by caches and leftovers
// that are safe to remove: the package manager's downloaded packages, old
// journal logs, unused Flatpak runtimes, the thumbnail cache and the trash.
package cleanup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// The IDs of the items, in the order they are listed.
const (
	PackageCache  = "package-cache"
	Journal       = "journal"
	FlatpakUnused = "flatpak-unused"
	Thumbnails    = "thumbnails"
	Trash         = "trash"
)

// Order lists every item ID in display order.
var Order = []string{PackageCache, Journal, FlatpakUnused, Thumbnails, Trash}

// Item is one thing that can be cleaned. Size is in bytes, -1 when it
// can't be measured; an item that isn't Available can't be cleaned on this
// system (its tool is missing).
type Item struct {
	ID        string
	Size      int64
	Available bool
}

// Variables so tests can replace the system facts read here.
var (
	detectFamily = distro.Detect
	aptArchives  = "/var/cache/apt/archives"
	dnfCaches    = []string{"/var/cache/libdnf5", "/var/cache/dnf"}
	homeDir      = os.UserHomeDir
)

// Scan measures every item without changing anything.
func Scan(ctx context.Context, exe *executor.Executor) []Item {
	home, homeErr := homeDir()
	items := make([]Item, 0, len(Order))
	for _, id := range Order {
		it := Item{ID: id, Size: -1}
		switch id {
		case PackageCache:
			switch detectFamily() {
			case distro.Debian:
				it.Available, it.Size = true, dirSize(aptArchives)
			case distro.Fedora:
				it.Available, it.Size = true, 0
				for _, d := range dnfCaches {
					it.Size += dirSize(d)
				}
			}
		case Journal:
			if exe.CommandAvailable(ctx, "journalctl") {
				it.Available = true
				if out, err := exe.Output(ctx, executor.Options{Env: []string{"LC_ALL=C"}}, "journalctl", "--disk-usage"); err == nil {
					it.Size = parseJournalUsage(out)
				}
			}
		case FlatpakUnused:
			it.Available = exe.CommandAvailable(ctx, "flatpak")
		case Thumbnails:
			if homeErr == nil {
				it.Available, it.Size = true, dirSize(filepath.Join(home, ".cache", "thumbnails"))
			}
		case Trash:
			if homeErr == nil && exe.CommandAvailable(ctx, "gio") {
				it.Available, it.Size = true, dirSize(filepath.Join(home, ".local", "share", "Trash", "files"))
			}
		}
		items = append(items, it)
	}
	return items
}

// dirSize sums the sizes of the regular files under dir, without following
// symbolic links; what can't be read is left out. A missing dir is 0.
func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // unreadable entries are left out of the total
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

// parseJournalUsage reads `journalctl --disk-usage` ("... take up 1.2G in
// the file system.") and returns the size in bytes, or -1.
func parseJournalUsage(out string) int64 {
	_, rest, ok := strings.Cut(out, "take up ")
	if !ok {
		return -1
	}
	size, _, _ := strings.Cut(rest, " ")
	return parseSize(size)
}

// parseSize reads a systemd size such as "1.2G", "512.0M" or "800B".
func parseSize(s string) int64 {
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "T"):
		mult, s = 1<<40, strings.TrimSuffix(s, "T")
	case strings.HasSuffix(s, "G"):
		mult, s = 1<<30, strings.TrimSuffix(s, "G")
	case strings.HasSuffix(s, "M"):
		mult, s = 1<<20, strings.TrimSuffix(s, "M")
	case strings.HasSuffix(s, "K"):
		mult, s = 1<<10, strings.TrimSuffix(s, "K")
	case strings.HasSuffix(s, "B"):
		s = strings.TrimSuffix(s, "B")
	}
	var v float64
	if _, err := fmt.Sscanf(s, "%g", &v); err != nil || v < 0 {
		return -1
	}
	return int64(v * float64(mult))
}

// Clean cleans the items in ids. The steps that need root run first, as one
// authentication; then the user's own. A step that fails doesn't stop the
// others; Clean then returns executor.ErrCompletedWithWarnings.
func Clean(ctx context.Context, exe *executor.Executor, stdout io.Writer, ids []string) error {
	for _, id := range ids {
		if !slices.Contains(Order, id) {
			return fmt.Errorf("unknown cleanup item %q", id)
		}
	}
	selected := func(id string) bool { return slices.Contains(ids, id) }
	var steps []executor.PrivilegedStep
	if selected(PackageCache) {
		switch detectFamily() {
		case distro.Debian:
			steps = append(steps, executor.PrivilegedStep{
				Announce: i18n.Tr("cleanup.run.packageCache", nil), Soft: true, SoftReport: true,
				WarnMessage: i18n.Tr("cleanup.run.packageCacheFailed", nil),
				Env:         distro.AptEnv, Name: "apt-get", Args: []string{"clean"},
			})
		case distro.Fedora:
			steps = append(steps, executor.PrivilegedStep{
				Announce: i18n.Tr("cleanup.run.packageCache", nil), Soft: true, SoftReport: true,
				WarnMessage: i18n.Tr("cleanup.run.packageCacheFailed", nil),
				Name:        "dnf", Args: []string{"clean", "all"},
			})
		}
	}
	if selected(Journal) && exe.CommandAvailable(ctx, "journalctl") {
		steps = append(steps, JournalVacuumStep(i18n.Tr("cleanup.run.journal", nil), i18n.Tr("cleanup.run.journalFailed", nil)))
	}
	hasFlatpak := selected(FlatpakUnused) && exe.CommandAvailable(ctx, "flatpak")
	if hasFlatpak {
		steps = append(steps, FlatpakUnusedStep("--system", i18n.Tr("cleanup.run.flatpakSystem", nil), i18n.Tr("cleanup.run.flatpakFailed", nil)))
	}

	warned := false
	if len(steps) > 0 {
		ui.Info(stdout, i18n.Tr("update.auth", nil))
		if err := exe.RunSudoSequence(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, steps); err != nil {
			if !errors.Is(err, executor.ErrCompletedWithWarnings) {
				return err
			}
			warned = true
		}
	}
	warn := func(key string, err error) {
		ui.Warning(stdout, i18n.Tr(key, i18n.Args{"error": err}))
		warned = true
	}
	if hasFlatpak {
		ui.Info(stdout, i18n.Tr("cleanup.run.flatpakUser", nil))
		user := FlatpakUnusedStep("--user", "", "")
		if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout, Env: user.Env}, user.Name, user.Args...); err != nil {
			warn("cleanup.run.userFailed", err)
		}
	}
	if selected(Thumbnails) {
		ui.Info(stdout, i18n.Tr("cleanup.run.thumbnails", nil))
		if err := clearThumbnails(); err != nil {
			warn("cleanup.run.userFailed", err)
		}
	}
	if selected(Trash) && exe.CommandAvailable(ctx, "gio") {
		ui.Info(stdout, i18n.Tr("cleanup.run.trash", nil))
		if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "gio", "trash", "--empty"); err != nil {
			warn("cleanup.run.userFailed", err)
		}
	}
	if warned {
		ui.Warning(stdout, i18n.Tr("cleanup.run.warnings", nil))
		return executor.ErrCompletedWithWarnings
	}
	ui.Success(stdout, i18n.Tr("cleanup.run.done", nil))
	return nil
}

// JournalVacuumStep is the privileged step removing the journal entries
// older than 7 days, announced with announce and warning with warn when it
// fails, without stopping the batch.
func JournalVacuumStep(announce, warn string) executor.PrivilegedStep {
	return executor.PrivilegedStep{
		Announce: announce, Soft: true, SoftReport: true, WarnMessage: warn,
		Name: "journalctl", Args: []string{"--vacuum-time=7d"},
	}
}

// FlatpakUnusedStep is the step removing the unused Flatpak runtimes of
// scope ("--system" or "--user"), announced with announce and warning with
// warn when it fails, without stopping the batch. The user scope's step
// is run by the caller as the current user.
func FlatpakUnusedStep(scope, announce, warn string) executor.PrivilegedStep {
	return executor.PrivilegedStep{
		Announce: announce, Soft: true, SoftReport: true, WarnMessage: warn,
		Env: []string{"TERM=dumb"}, Name: "flatpak", Args: []string{"uninstall", scope, "--unused", "--noninteractive", "-y"},
	}
}

// clearThumbnails removes what ~/.cache/thumbnails holds, keeping the
// folder itself; the file manager creates the thumbnails again when needed.
// A thumbnails path that is a symbolic link or not a folder is refused,
// never followed.
func clearThumbnails() error {
	home, err := homeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".cache", "thumbnails")
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
	}
	return errors.Join(errs...)
}
