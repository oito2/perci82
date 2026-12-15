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

package pending

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

func TestParsers(t *testing.T) {
	apt := "Listing...\nfirefox/noble-updates 130.0 amd64 [upgradable from: 129.0]\nlibc6/noble-security 2.39-0ubuntu8.4 amd64 [upgradable from: 2.39-0ubuntu8.3]\n"
	if got := parseApt(apt); !slices.Equal(got, []Update{{"firefox", "130.0"}, {"libc6", "2.39-0ubuntu8.4"}}) {
		t.Errorf("parseApt = %v", got)
	}
	dnf := "Available upgrades\nkernel.x86_64          6.12.4-200.fc44   updates\nvim-enhanced.x86_64    2:9.1.1-1.fc44    updates\n\n"
	if got := parseDnf(dnf); !slices.Equal(got, []Update{{"kernel.x86_64", "6.12.4-200.fc44"}, {"vim-enhanced.x86_64", "2:9.1.1-1.fc44"}}) {
		t.Errorf("parseDnf = %v", got)
	}
	snap := "Name     Version  Rev   Size   Publisher  Notes\nfirefox  130.0    4793  280MB  mozilla✓   -\n"
	if got := parseSnap(snap); !slices.Equal(got, []Update{{"firefox", "130.0"}}) {
		t.Errorf("parseSnap = %v", got)
	}
	flatpak := "Application ID\tVersion\norg.gnome.Loupe\t48.1\norg.gnome.Platform\t\n"
	if got := parseFlatpak(flatpak); !slices.Equal(got, []Update{{"org.gnome.Loupe", "48.1"}, {"org.gnome.Platform", ""}}) {
		t.Errorf("parseFlatpak = %v", got)
	}
}

// stubBins writes one shell script per tool into a directory that becomes
// the whole PATH.
func stubBins(t *testing.T, scripts map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
}

// Check asks only the tools found, keeps the group order and marks a tool
// that failed.
func TestCheck(t *testing.T) {
	oldFamily, oldStamps := detectFamily, aptListsStamps
	t.Cleanup(func() { detectFamily, aptListsStamps = oldFamily, oldStamps })
	detectFamily = func() string { return distro.Debian }
	stamp := filepath.Join(t.TempDir(), "stamp")
	if err := os.WriteFile(stamp, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	aptListsStamps = []string{stamp}
	stubBins(t, map[string]string{
		"apt":     `echo "Listing..."; echo "firefox/noble 130.0 amd64 [upgradable from: 129.0]"`,
		"flatpak": `case "$*" in *--user*) exit 1;; *) printf 'org.gnome.Loupe\t48.1\n';; esac`,
	})
	exe := executor.New(nil, nil)
	exe.LookPath = func(name string) (string, error) {
		if name == "snap" {
			return "", os.ErrNotExist
		}
		return "/stub/" + name, nil
	}

	r := Check(t.Context(), exe)
	var kinds []string
	for _, g := range r.Groups {
		kinds = append(kinds, g.Kind)
	}
	if !slices.Equal(kinds, []string{KindPackages, KindFlatpakSystem, KindFlatpakUser}) {
		t.Fatalf("kinds = %v", kinds)
	}
	if r.Total() != 2 || !r.Groups[2].Failed || r.Groups[1].Failed {
		t.Errorf("groups = %+v", r.Groups)
	}
	if r.ListsTime.IsZero() {
		t.Error("ListsTime not read from the apt stamp")
	}
}
