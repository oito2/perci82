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

package diagnose

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/system/health"
)

// fakeSystem replaces the system facts: a Debian system, the given
// processes, disks and restart state, and stub dpkg and flatpak binaries.
func fakeSystem(t *testing.T, procs []string, disks []health.Disk, reboot bool, dpkg, flatpak string) *executor.Executor {
	t.Helper()
	oldFamily, oldProc, oldDisks, oldReboot := detectFamily, procDir, readDisks, rebootRequired
	t.Cleanup(func() { detectFamily, procDir, readDisks, rebootRequired = oldFamily, oldProc, oldDisks, oldReboot })
	detectFamily = func() string { return distro.Debian }
	readDisks = func() []health.Disk { return disks }
	rebootRequired = func(context.Context, *executor.Executor) (bool, []string) { return reboot, nil }
	procDir = t.TempDir()
	for i, name := range procs {
		dir := filepath.Join(procDir, string(rune('1'+i)))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin := t.TempDir()
	for name, body := range map[string]string{"dpkg": dpkg, "flatpak": flatpak} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return executor.New(nil, nil)
}

func levels(checks []Check) map[string]string {
	out := map[string]string{}
	for _, c := range checks {
		out[c.ID] = c.Level + "/" + c.Action
	}
	return out
}

func TestRunHealthy(t *testing.T) {
	exe := fakeSystem(t, []string{"bash", "gnome-shell"}, []health.Disk{{Path: "/", Total: 100 << 30, Free: 50 << 30}}, false,
		"exit 0", `echo flathub`)
	got := levels(Run(context.Background(), exe, "Ubuntu 24.04"))
	for id, want := range map[string]string{
		"package-manager": "ok/", "broken-packages": "ok/", "disk": "ok/", "reboot": "ok/",
		"polkit": "ok/", "flathub": "ok/", "postinstall": "ok/",
	} {
		if got[id] != want {
			t.Errorf("%s = %q, want %q", id, got[id], want)
		}
	}
}

func TestRunProblems(t *testing.T) {
	exe := fakeSystem(t, []string{"bash"}, []health.Disk{{Path: "/", Total: 100 << 30, Free: 1 << 30}}, true,
		`echo "The following packages are only half configured"; exit 1`, `echo fedora`)
	got := levels(Run(context.Background(), exe, ""))
	for id, want := range map[string]string{
		"broken-packages": appstack.DiagError + "/",
		"disk":            appstack.DiagWarning + "/" + ActionCleanup,
		"reboot":          appstack.DiagWarning + "/",
		"polkit":          appstack.DiagWarning + "/",
		"flathub":         appstack.DiagWarning + "/" + ActionFlatpaks,
		"postinstall":     appstack.DiagWarning + "/",
	} {
		if got[id] != want {
			t.Errorf("%s = %q, want %q", id, got[id], want)
		}
	}
}
