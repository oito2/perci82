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

package apps

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/sets"
	"github.com/oito2/perci82/internal/ui"
)

// unprivilegedAppJob is one user-scope Flatpak app install/uninstall queued
// for parallel execution. System-scope apps are not queued here; they go
// through a single RunSudoSequence call.
type unprivilegedAppJob struct {
	app    App
	remove bool // false = install
	scope  string
}

// Apply installs apps listed in toInstall and uninstalls those in
// toUninstall, emitting one ui.Step per app processed. Catalogue members
// are processed in declared order, then any other Flatpak ID (an app found
// by Search), sorted; an ID that isn't a valid Flatpak ID is refused. An
// app to uninstall is removed from every scope it is installed in; one
// that isn't installed is reported as failed.
func Apply(ctx context.Context, exe *executor.Executor, stdout io.Writer, toInstall, toUninstall []string) error {
	total := len(toInstall) + len(toUninstall)
	if total == 0 {
		return nil
	}
	for _, id := range append(slices.Clone(toInstall), toUninstall...) {
		if !ValidID(id) {
			return fmt.Errorf("invalid Flatpak ID %q", id)
		}
	}

	scope := config.FlatpakFlag()
	// For the system scope, flatpak setup (install it, add Flathub) joins
	// the install batch below, so the whole click asks for the password
	// once. For the user scope it runs first, because the user-scope
	// installs depend on it.
	var setupSteps []executor.PrivilegedStep
	if len(toInstall) > 0 {
		privileged, userRemoteAdd, err := FlatpakSetupSteps(ctx, exe)
		if err != nil {
			return err
		}
		if scope == "--system" {
			setupSteps = privileged
		} else if err := runFlatpakSetup(ctx, exe, stdout, privileged, userRemoteAdd); err != nil {
			return err
		}
	}

	appByID := make(map[string]App, len(Catalogue))
	for _, a := range Catalogue {
		appByID[a.FlatID] = a
	}
	installed := installedScopes(ctx, exe)

	installSet := sets.Of(toInstall)
	uninstallSet := sets.Of(toUninstall)
	step := 0
	var failed []string
	var failedMu sync.Mutex

	// Every step that needs root (every install, at the configured global
	// scope, and the uninstall of an app from the system scope) is
	// collected here and run through ONE sudo/pkexec authentication via
	// RunSudoSequence below. Failures of these steps are warned inline
	// (Soft steps) but are not added to the failed list below, because
	// RunSudoSequence reports only the whole batch's exit status.
	privSteps := setupSteps
	// User-scope installs/uninstalls need no root; they are queued into
	// jobs and run concurrently below.
	var jobs []unprivilegedAppJob

	for _, app := range withExtraApps(appByID, toInstall, toUninstall) {
		switch {
		case installSet[app.FlatID]:
			step++
			ui.Step(stdout, step, total, i18n.Tr("apps.installing", i18n.Args{"name": app.Label()}))
			if scope == "--system" {
				privSteps = append(privSteps, installStep(app.FlatID, scope))
				if len(app.FlatpakOverride) > 0 {
					privSteps = append(privSteps, overrideStep(app.FlatID, scope, app.FlatpakOverride))
				}
				continue
			}
			jobs = append(jobs, unprivilegedAppJob{app: app, scope: scope})
		case uninstallSet[app.FlatID]:
			step++
			ui.Step(stdout, step, total, i18n.Tr("apps.uninstalling", i18n.Args{"name": app.Label()}))
			scopes := installed[app.FlatID]
			if len(scopes) == 0 {
				ui.Warning(stdout, i18n.Tr("apps.notInstalled", i18n.Args{"name": app.Label()}))
				failed = append(failed, app.Label())
				continue
			}
			priv, userJobs := uninstallPlan(app, scopes)
			privSteps = append(privSteps, priv...)
			jobs = append(jobs, userJobs...)
		}
	}

	if len(jobs) > 0 {
		syncOut := executor.NewSyncWriter(stdout)
		runErr := executor.RunConcurrent(ctx, jobs, 4, func(j unprivilegedAppJob) {
			var err error
			failure := "apps.installFailed"
			if j.remove {
				failure = "apps.uninstallFailed"
				err = uninstallOne(ctx, exe, syncOut, j.app.FlatID, j.scope)
			} else {
				err = installOne(ctx, exe, syncOut, appByID, j.scope, j.app.FlatID)
			}
			if err != nil {
				ui.Warning(syncOut, i18n.Tr(failure, i18n.Args{"name": j.app.Label(), "error": err}))
				failedMu.Lock()
				failed = append(failed, j.app.Label())
				failedMu.Unlock()
			}
		})
		if runErr != nil {
			ui.Warning(stdout, i18n.Tr("apps.interrupted", i18n.Args{"error": runErr}))
			failed = append(failed, i18n.Tr("apps.interruptedItem", nil))
		}
	}

	var batchErr error
	if len(privSteps) > 0 {
		batchErr = exe.RunSudoSequence(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, privSteps)
	}

	return applyResult(failed, batchErr)
}

// uninstallPlan removes app from every scope in scopes: the system scope
// through a privileged step, the user scope through an unprivileged job.
func uninstallPlan(app App, scopes []string) (privileged []executor.PrivilegedStep, jobs []unprivilegedAppJob) {
	for _, scope := range scopes {
		if scope == "--system" {
			privileged = append(privileged, uninstallStep(app.FlatID, scope))
			continue
		}
		jobs = append(jobs, unprivilegedAppJob{app: app, remove: true, scope: scope})
	}
	return privileged, jobs
}

// applyResult combines the user-scope failures and the privileged batch's
// outcome into Apply's error. A batch that only completed with warnings was
// already reported inline by each failing step, so it is returned as is;
// any other batch error is wrapped. Both errors survive when both occurred.
func applyResult(failed []string, batchErr error) error {
	var failedErr error
	if len(failed) > 0 {
		failedErr = errors.New(i18n.Tr("apps.failed", i18n.Args{"count": len(failed), "names": strings.Join(failed, ", ")}))
	}
	if batchErr != nil && !errors.Is(batchErr, executor.ErrCompletedWithWarnings) {
		batchErr = fmt.Errorf("privileged batch failed: %w", batchErr)
	}
	return errors.Join(failedErr, batchErr)
}

// installStep/overrideStep/uninstallStep build the RunSudoSequence steps for
// Apply's batched (system-scope) path. They run the same flatpak
// invocations as installOne/uninstallOne, without executing them
// immediately.
func installStep(id, scope string) executor.PrivilegedStep {
	return executor.PrivilegedStep{
		Announce: i18n.Tr("apps.installingID", i18n.Args{"id": id}),
		Soft:     true, SoftReport: true, WarnMessage: i18n.Tr("apps.installIDFailed", i18n.Args{"id": id}),
		Name: "flatpak", Args: []string{"install", "--noninteractive", scope, "-y", "flathub", id},
		Env: []string{"TERM=dumb"},
	}
}

func overrideStep(id, scope string, overrideArgs []string) executor.PrivilegedStep {
	args := append([]string{"override", scope, id}, overrideArgs...)
	return executor.PrivilegedStep{
		Announce: i18n.Tr("apps.override", i18n.Args{"id": id}),
		Soft:     true, SoftReport: true, WarnMessage: i18n.Tr("apps.overrideFailed", i18n.Args{"id": id}),
		Name: "flatpak", Args: args,
	}
}

func uninstallStep(id, scope string) executor.PrivilegedStep {
	return executor.PrivilegedStep{
		Announce: i18n.Tr("apps.uninstallingID", i18n.Args{"id": id}),
		Soft:     true, SoftReport: true, WarnMessage: i18n.Tr("apps.uninstallIDFailed", i18n.Args{"id": id}),
		Name: "flatpak", Args: []string{"uninstall", "--noninteractive", scope, "-y", id},
		Env: []string{"TERM=dumb"},
	}
}

// withExtraApps returns Catalogue followed, sorted, by an App for every ID
// of toInstall and toUninstall that isn't in it, named by its ID.
func withExtraApps(appByID map[string]App, toInstall, toUninstall []string) []App {
	out := slices.Clone(Catalogue)
	var extra []string
	for _, id := range append(slices.Clone(toInstall), toUninstall...) {
		if _, ok := appByID[id]; !ok && !slices.Contains(extra, id) {
			extra = append(extra, id)
		}
	}
	slices.Sort(extra)
	for _, id := range extra {
		out = append(out, App{Name: id, FlatID: id})
	}
	return out
}
