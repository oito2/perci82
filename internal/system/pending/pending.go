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

// Package pending lists the updates waiting for the system without
// changing anything and without asking for a password: distribution
// packages, Snaps and the system's and the user's Flatpaks.
package pending

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

// The kinds of Group.
const (
	KindPackages      = "packages"
	KindSnap          = "snap"
	KindFlatpakSystem = "flatpak-system"
	KindFlatpakUser   = "flatpak-user"
)

// Update is one pending update: a package, Snap or Flatpak and its new
// version ("" when the tool doesn't say).
type Update struct {
	Name    string
	Version string
}

// Group is the pending updates of one kind. Failed is set when the tool
// that lists them failed; Updates is then empty.
type Group struct {
	Kind    string
	Updates []Update
	Failed  bool
}

// Result is every pending update found. ListsTime is, on apt systems, when
// the package lists were last refreshed: the packages group is only as
// recent as them. It is zero elsewhere.
type Result struct {
	Groups    []Group
	ListsTime time.Time
}

// Total is the number of pending updates across every group.
func (r Result) Total() int {
	n := 0
	for _, g := range r.Groups {
		n += len(g.Updates)
	}
	return n
}

// Variables so tests can replace the system facts read here.
var (
	detectFamily = distro.Detect
	// aptListsStamps are the files whose modification time tells when the
	// apt package lists were last refreshed, in order of preference.
	aptListsStamps = []string{"/var/lib/apt/periodic/update-success-stamp", "/var/lib/apt/lists"}
	commandTimeout = 3 * time.Minute
)

// cEnv makes the listing tools print untranslated text.
var cEnv = []string{"LC_ALL=C", "LANG=C"}

// Check lists the pending updates. Only the tools present on the system
// are asked; they run at the same time.
func Check(ctx context.Context, exe *executor.Executor) Result {
	type job struct {
		kind string
		run  func(context.Context) ([]Update, error)
	}
	var jobs []job
	switch detectFamily() {
	case distro.Debian:
		if exe.CommandAvailable(ctx, "apt") {
			jobs = append(jobs, job{KindPackages, func(c context.Context) ([]Update, error) {
				out, err := exe.Output(c, executor.Options{Env: cEnv}, "apt", "list", "--upgradable")
				return parseApt(out), err
			}})
		}
	case distro.Fedora:
		if exe.CommandAvailable(ctx, "dnf") {
			jobs = append(jobs, job{KindPackages, func(c context.Context) ([]Update, error) {
				out, err := exe.Output(c, executor.Options{Env: cEnv}, "dnf", "list", "--upgrades", "-q")
				return parseDnf(out), err
			}})
		}
	}
	if exe.CommandAvailable(ctx, "snap") {
		jobs = append(jobs, job{KindSnap, func(c context.Context) ([]Update, error) {
			out, err := exe.Output(c, executor.Options{Env: cEnv}, "snap", "refresh", "--list")
			return parseSnap(out), err
		}})
	}
	if exe.CommandAvailable(ctx, "flatpak") {
		for kind, scope := range map[string]string{KindFlatpakSystem: "--system", KindFlatpakUser: "--user"} {
			jobs = append(jobs, job{kind, func(c context.Context) ([]Update, error) {
				return flatpakUpdates(c, exe, scope, false)
			}})
		}
	}

	groups := make([]Group, len(jobs))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Go(func() {
			c, cancel := context.WithTimeout(ctx, commandTimeout)
			defer cancel()
			updates, err := j.run(c)
			groups[i] = Group{Kind: j.kind, Updates: updates, Failed: err != nil}
			if err != nil {
				groups[i].Updates = nil
			}
		})
	}
	wg.Wait()
	sortGroups(groups)
	r := Result{Groups: groups}
	if detectFamily() == distro.Debian {
		r.ListsTime = aptListsTime()
	}
	return r
}

// kindOrder is the order of the groups in a Result.
var kindOrder = []string{KindPackages, KindSnap, KindFlatpakSystem, KindFlatpakUser}

// sortGroups puts groups in kindOrder.
func sortGroups(groups []Group) {
	slices.SortStableFunc(groups, func(a, b Group) int {
		return slices.Index(kindOrder, a.Kind) - slices.Index(kindOrder, b.Kind)
	})
}

// FlatpakApps returns the IDs of the installed Flatpak applications, in
// either scope, that have an update waiting.
func FlatpakApps(ctx context.Context, exe *executor.Executor) map[string]bool {
	out := map[string]bool{}
	if !exe.CommandAvailable(ctx, "flatpak") {
		return out
	}
	for _, scope := range []string{"--system", "--user"} {
		c, cancel := context.WithTimeout(ctx, commandTimeout)
		updates, _ := flatpakUpdates(c, exe, scope, true)
		cancel()
		for _, u := range updates {
			out[u.Name] = true
		}
	}
	return out
}

// flatpakUpdates lists the pending updates of one Flatpak scope; appsOnly
// leaves the runtimes out.
func flatpakUpdates(ctx context.Context, exe *executor.Executor, scope string, appsOnly bool) ([]Update, error) {
	args := []string{"remote-ls", "--updates", scope, "--columns=application,version"}
	if appsOnly {
		args = append(args, "--app")
	}
	out, err := exe.Output(ctx, executor.Options{Env: cEnv}, "flatpak", args...)
	return parseFlatpak(out), err
}

// aptListsTime returns the modification time of the first apt stamp that
// exists, or the zero time.
func aptListsTime() time.Time {
	for _, p := range aptListsStamps {
		if info, err := os.Stat(p); err == nil {
			return info.ModTime()
		}
	}
	return time.Time{}
}

// parseApt reads `apt list --upgradable`: "name/suite version arch
// [upgradable from: old]" lines; the "Listing..." line is skipped.
func parseApt(out string) []Update {
	var updates []Update
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "[upgradable from") {
			continue
		}
		fields := strings.Fields(line)
		name, _, _ := strings.Cut(fields[0], "/")
		u := Update{Name: name}
		if len(fields) > 1 {
			u.Version = fields[1]
		}
		updates = append(updates, u)
	}
	return updates
}

// parseDnf reads `dnf list --upgrades -q`: a heading line, then
// "name.arch version repo" lines; a name too long for the terminal width
// is alone on its line and its version and repo follow, indented.
func parseDnf(out string) []Update {
	var updates []Update
	var pending string // a package name alone on its line, wrapped by dnf
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if pending != "" && len(fields) == 2 && strings.HasPrefix(line, " ") {
			fields = append([]string{pending}, fields...)
		}
		pending = ""
		if len(fields) == 1 && strings.Contains(fields[0], ".") {
			pending = fields[0]
			continue
		}
		if len(fields) != 3 || !strings.Contains(fields[0], ".") || !strings.ContainsAny(fields[1], "0123456789") {
			continue
		}
		updates = append(updates, Update{Name: fields[0], Version: fields[1]})
	}
	return updates
}

// parseSnap reads `snap refresh --list`: a "Name Version Rev ..." heading,
// then one line per Snap.
func parseSnap(out string) []Update {
	var updates []Update
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] == "Name" {
			continue
		}
		updates = append(updates, Update{Name: fields[0], Version: fields[1]})
	}
	return updates
}

// parseFlatpak reads `flatpak remote-ls --columns=application,version`:
// tab-separated lines, with a heading line on some versions.
func parseFlatpak(out string) []Update {
	var updates []Update
	for _, line := range strings.Split(out, "\n") {
		id, version, _ := strings.Cut(strings.TrimSpace(line), "\t")
		id = strings.TrimSpace(id)
		if id == "" || id == "Application ID" || id == "Application" || !strings.Contains(id, ".") {
			continue
		}
		updates = append(updates, Update{Name: id, Version: strings.TrimSpace(version)})
	}
	return updates
}
