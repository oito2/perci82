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

// Package diagnose checks the system for the problems Perci82 System can
// help with, without changing anything.
package diagnose

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/health"
)

// Actions a check can offer: each names the screen that fixes the problem.
const (
	ActionUpdate   = "update"
	ActionCleanup  = "cleanup"
	ActionFlatpaks = "flatpaks"
)

// Check is the result of one check: its level (appstack.DiagOK,
// DiagWarning or DiagError), a translated title and detail, and the action
// that fixes it, if any.
type Check = appstack.DiagnosticCheck

// Variables so tests can replace the system facts read here.
var (
	detectFamily   = distro.Detect
	procDir        = "/proc"
	readDisks      = health.Disks
	rebootRequired = health.RebootRequired
	commandTimeout = 30 * time.Second
)

// Run makes every check, in display order. profile is the label of the
// detected post-install profile, "" when the system has none.
func Run(ctx context.Context, exe *executor.Executor, profile string) []Check {
	checks := []Check{checkPackageManager()}
	if c, ok := checkBroken(ctx, exe); ok {
		checks = append(checks, c)
	}
	checks = append(checks, checkDisks(), checkReboot(ctx, exe), checkPolkit(), checkFlatpak(ctx, exe), checkProfile(profile))
	return checks
}

func checkPackageManager() Check {
	c := Check{ID: "package-manager", Title: i18n.Tr("sysdiag.packageManager", nil)}
	switch detectFamily() {
	case distro.Debian:
		c.Level, c.Detail = appstack.DiagOK, "apt"
	case distro.Fedora:
		c.Level, c.Detail = appstack.DiagOK, "dnf"
	default:
		c.Level, c.Detail = appstack.DiagError, i18n.Tr("sysdiag.packageManagerMissing", nil)
	}
	return c
}

// checkBroken runs `dpkg --audit`, which lists half-installed or
// half-configured packages; ok is false on systems without dpkg.
func checkBroken(ctx context.Context, exe *executor.Executor) (Check, bool) {
	if detectFamily() != distro.Debian || !exe.CommandAvailable(ctx, "dpkg") {
		return Check{}, false
	}
	c := Check{ID: "broken-packages", Title: i18n.Tr("sysdiag.broken", nil)}
	cctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	out, err := exe.Output(cctx, executor.Options{Env: []string{"LC_ALL=C"}}, "dpkg", "--audit")
	var exitErr *exec.ExitError
	switch {
	case err == nil && strings.TrimSpace(out) == "":
		c.Level, c.Detail = appstack.DiagOK, i18n.Tr("sysdiag.brokenNone", nil)
	case err == nil || errors.As(err, &exitErr):
		c.Level, c.Detail = appstack.DiagError, i18n.Tr("sysdiag.brokenFound", nil)
	default:
		c.Level, c.Detail = appstack.DiagWarning, i18n.Tr("sysdiag.notChecked", i18n.Args{"error": err})
	}
	return c, true
}

func checkDisks() Check {
	c := Check{ID: "disk", Title: i18n.Tr("sysdiag.disk", nil), Level: appstack.DiagOK}
	var low, parts []string
	for _, d := range readDisks() {
		text := d.Path + ": " + appstack.HumanSize(int64(d.Free)) //nolint:gosec // sizes of real disks fit in an int64
		parts = append(parts, text)
		if d.Low() {
			low = append(low, text)
		}
	}
	c.Detail = i18n.Tr("sysdiag.diskFree", i18n.Args{"disks": strings.Join(parts, ", ")})
	if len(low) > 0 {
		c.Level, c.Action = appstack.DiagWarning, ActionCleanup
		c.Detail = i18n.Tr("sysdiag.diskLow", i18n.Args{"disks": strings.Join(low, ", ")})
	}
	return c
}

func checkReboot(ctx context.Context, exe *executor.Executor) Check {
	c := Check{ID: "reboot", Title: i18n.Tr("sysdiag.reboot", nil), Level: appstack.DiagOK, Detail: i18n.Tr("sysdiag.rebootNone", nil)}
	if reboot, pkgs := rebootRequired(ctx, exe); reboot {
		c.Level, c.Detail = appstack.DiagWarning, i18n.Tr("sysdiag.rebootNeeded", nil)
		if len(pkgs) > 0 {
			c.Detail += " " + i18n.Tr("health.rebootPackages", i18n.Args{"packages": strings.Join(pkgs, ", ")})
		}
	}
	return c
}

// polkitAgents are process names (as /proc/<pid>/comm gives them, cut at 15
// characters) of desktop shells with a built-in PolicyKit agent; any
// process whose name contains "polkit" or "policykit" counts too.
var polkitAgents = []string{"gnome-shell", "cinnamon", "cosmic-osd", "budgie-polkit-d", "hyprpolkitagent"}

// checkPolkit looks for a running PolicyKit authentication agent, which
// shows the password dialog of the actions that need root.
func checkPolkit() Check {
	c := Check{ID: "polkit", Title: i18n.Tr("sysdiag.polkit", nil)}
	if polkitAgentRunning() {
		c.Level, c.Detail = appstack.DiagOK, i18n.Tr("sysdiag.polkitFound", nil)
	} else {
		c.Level, c.Detail = appstack.DiagWarning, i18n.Tr("sysdiag.polkitMissing", nil)
	}
	return c
}

func polkitAgentRunning() bool {
	comms, _ := filepath.Glob(filepath.Join(procDir, "[0-9]*", "comm"))
	for _, p := range comms {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(string(data)))
		if strings.Contains(name, "polkit") || strings.Contains(name, "policykit") || slices.Contains(polkitAgents, name) {
			return true
		}
	}
	return false
}

// checkFlatpak checks that Flatpak is installed and has the Flathub remote,
// in either scope.
func checkFlatpak(ctx context.Context, exe *executor.Executor) Check {
	c := Check{ID: "flathub", Title: i18n.Tr("sysdiag.flathub", nil)}
	if !exe.CommandAvailable(ctx, "flatpak") {
		c.Level, c.Detail, c.Action = appstack.DiagWarning, i18n.Tr("sysdiag.flatpakMissing", nil), ActionFlatpaks
		return c
	}
	cctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	out, err := exe.Output(cctx, executor.Options{}, "flatpak", "remotes", "--columns=name")
	if err == nil && slices.Contains(strings.Fields(out), "flathub") {
		c.Level, c.Detail = appstack.DiagOK, i18n.Tr("sysdiag.flathubFound", nil)
		return c
	}
	c.Level, c.Detail, c.Action = appstack.DiagWarning, i18n.Tr("sysdiag.flathubMissing", nil), ActionFlatpaks
	return c
}

func checkProfile(profile string) Check {
	c := Check{ID: "postinstall", Title: i18n.Tr("sysdiag.profile", nil)}
	if profile != "" {
		c.Level, c.Detail = appstack.DiagOK, profile
	} else {
		c.Level, c.Detail = appstack.DiagWarning, i18n.Tr("sysdiag.profileMissing", nil)
	}
	return c
}
