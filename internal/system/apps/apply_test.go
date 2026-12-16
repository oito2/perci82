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

package apps_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/system/apps"
	"github.com/oito2/perci82/internal/ui"
)

// userScopeWithFakeFlatpak points HOME at a temporary folder whose config
// selects the user Flatpak scope, and PATH at a folder holding only a fake
// flatpak that prints userList for "list --user" and logs every call to the
// returned file.
func userScopeWithFakeFlatpak(t *testing.T, userList string) (logFile string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if err := config.Update(func(c *config.Config) error { c.FlatpakScope = "user"; return nil }); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	logFile = filepath.Join(bin, "calls")
	script := "#!/bin/sh\necho \"$*\" >> " + executor.ShellQuote(logFile) + "\n" +
		"if [ \"$1 $2\" = 'list --user' ]; then printf '%s' " + executor.ShellQuote(userList) + "; fi\n"
	if err := os.WriteFile(filepath.Join(bin, "flatpak"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return logFile
}

func TestApply_ReportsOneStepPerApp(t *testing.T) {
	logFile := userScopeWithFakeFlatpak(t, "org.gnome.Loupe\tLoupe\n")
	var buf bytes.Buffer
	exe := executor.New(&buf, &buf)

	// One to install (Calculator, no FlatpakOverride) and one to uninstall
	// (Loupe) — both exist in Catalogue.
	var labels []string
	ui.SetStepHook(func(index, total int, label string) {
		if total != 2 {
			t.Errorf("Step total = %d, want 2", total)
		}
		if index != len(labels)+1 {
			t.Errorf("Step index = %d, want %d (sequential, 1-based)", index, len(labels)+1)
		}
		labels = append(labels, label)
	})
	t.Cleanup(func() { ui.SetStepHook(nil) })

	err := apps.Apply(context.Background(), exe, &buf,
		[]string{"org.gnome.Calculator"}, []string{"org.gnome.Loupe"})
	if err != nil {
		t.Fatalf("Apply: %v\n%s", err, buf.String())
	}

	// Apply processes in Catalogue's declared order — Loupe comes before
	// Calculator there.
	want := []string{"Desinstalando Loupe - Visualizador de Fotos...", "Instalando Calculator - Calculadora..."}
	if len(labels) != len(want) {
		t.Fatalf("got %d Step calls %v, want %d %v", len(labels), labels, len(want), want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Errorf("step[%d] = %q, want %q", i, labels[i], want[i])
		}
	}
	calls, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"uninstall --noninteractive --user -y org.gnome.Loupe", "install --noninteractive --user -y flathub org.gnome.Calculator"} {
		if !strings.Contains(string(calls), w) {
			t.Errorf("flatpak calls missing %q:\n%s", w, calls)
		}
	}
}

// Removing an app that isn't installed in any scope is reported as a
// failure, not as success.
func TestApply_UninstallNotInstalledFails(t *testing.T) {
	userScopeWithFakeFlatpak(t, "")
	var buf bytes.Buffer
	exe := executor.New(&buf, &buf)

	err := apps.Apply(context.Background(), exe, &buf, nil, []string{"org.gnome.Loupe"})
	if err == nil || !strings.Contains(err.Error(), "Loupe") {
		t.Errorf("err = %v, want a failure naming Loupe\n%s", err, buf.String())
	}
}

func TestApply_NoSelectionIsNoOp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	exe := &executor.Executor{DryRun: true, Stdout: &buf, Stderr: &buf}

	called := false
	ui.SetStepHook(func(int, int, string) { called = true })
	t.Cleanup(func() { ui.SetStepHook(nil) })

	if err := apps.Apply(context.Background(), exe, &buf, nil, nil); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if called {
		t.Error("expected no Step calls when nothing is selected")
	}
}

// List reads one scope's applications, leaving out invalid IDs.
func TestList(t *testing.T) {
	logFile := userScopeWithFakeFlatpak(t, "org.gnome.Loupe\tLoupe\nnot-an-id\tBad\norg.example.NoName\t\n")
	got, err := apps.List(context.Background(), executor.New(nil, nil), "--user")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (apps.Installed{ID: "org.gnome.Loupe", Name: "Loupe"}) || got[1] != (apps.Installed{ID: "org.example.NoName", Name: "org.example.NoName"}) {
		t.Errorf("List = %+v", got)
	}
	if calls, _ := os.ReadFile(logFile); !strings.Contains(string(calls), "list --user --app") {
		t.Errorf("flatpak calls = %q", calls)
	}
}
