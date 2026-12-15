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

package health

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

func TestParseMeminfo(t *testing.T) {
	m := parseMeminfo("MemTotal:       16000 kB\nMemFree:  10 kB\nMemAvailable:    8000 kB\nSwapTotal:  4000 kB\nSwapFree: 1000 kB\nbad line\n")
	want := Memory{Total: 16000 << 10, Available: 8000 << 10, SwapTotal: 4000 << 10, SwapFree: 1000 << 10}
	if m != want {
		t.Errorf("parseMeminfo = %+v, want %+v", m, want)
	}
}

func TestDiskLow(t *testing.T) {
	tests := []struct {
		name string
		disk Disk
		want bool
	}{
		{"plenty", Disk{Total: 500 << 30, Free: 200 << 30}, false},
		{"under 5 GiB", Disk{Total: 20 << 30, Free: 4 << 30}, true},
		{"under 10 percent", Disk{Total: 1000 << 30, Free: 90 << 30}, true},
		{"unknown", Disk{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.disk.Low(); got != tt.want {
				t.Errorf("Low() = %v, want %v", got, tt.want)
			}
		})
	}
	if p := (Disk{Total: 200, Free: 50}).FreePercent(); p != 25 {
		t.Errorf("FreePercent = %d, want 25", p)
	}
}

// Disks lists /home only when it is a file system of its own.
func TestDisks(t *testing.T) {
	devs := map[string]uint64{"/": 1, "/home": 1}
	oldPaths, oldDev, oldStat := diskPaths, deviceOf, statfs
	t.Cleanup(func() { diskPaths, deviceOf, statfs = oldPaths, oldDev, oldStat })
	diskPaths = []string{"/", "/home"}
	deviceOf = func(p string) (uint64, bool) { d, ok := devs[p]; return d, ok }
	statfs = func(_ string, st *syscall.Statfs_t) error {
		st.Bsize, st.Blocks, st.Bavail = 4096, 1000, 250
		return nil
	}
	if got := Disks(); len(got) != 1 || got[0].Path != "/" || got[0].Total != 4096*1000 || got[0].Free != 4096*250 {
		t.Errorf("same device: Disks() = %+v", got)
	}
	devs["/home"] = 2
	if got := Disks(); len(got) != 2 || got[1].Path != "/home" {
		t.Errorf("separate /home: Disks() = %+v", got)
	}
}

func TestRebootRequiredDebian(t *testing.T) {
	dir := t.TempDir()
	oldFile, oldPkgs, oldFamily := rebootRequiredFile, rebootRequiredPkgs, detectFamily
	t.Cleanup(func() { rebootRequiredFile, rebootRequiredPkgs, detectFamily = oldFile, oldPkgs, oldFamily })
	rebootRequiredFile = filepath.Join(dir, "reboot-required")
	rebootRequiredPkgs = filepath.Join(dir, "reboot-required.pkgs")
	detectFamily = func() string { return distro.Debian }
	exe := executor.New(nil, nil)

	if got, _ := RebootRequired(t.Context(), exe); got {
		t.Error("no file: want no restart")
	}
	if err := os.WriteFile(rebootRequiredFile, []byte("*** System restart required ***\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rebootRequiredPkgs, []byte("linux-base\nlibc6\nlinux-base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, pkgs := RebootRequired(t.Context(), exe)
	if !got || !slices.Equal(pkgs, []string{"linux-base", "libc6"}) {
		t.Errorf("RebootRequired = %v %v, want true [linux-base libc6]", got, pkgs)
	}
}

// On dnf systems, only exit code 1 of `dnf needs-restarting -r` means a
// restart.
func TestRebootRequiredFedora(t *testing.T) {
	oldFamily := detectFamily
	t.Cleanup(func() { detectFamily = oldFamily })
	detectFamily = func() string { return distro.Fedora }
	for code, want := range map[int]bool{0: false, 1: true, 2: false} {
		bin := t.TempDir()
		script := "#!/bin/sh\nexit " + string(rune('0'+code)) + "\n"
		if err := os.WriteFile(filepath.Join(bin, "dnf"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		got, _ := RebootRequired(context.Background(), executor.New(nil, nil))
		if got != want {
			t.Errorf("exit %d: RebootRequired = %v, want %v", code, got, want)
		}
	}
}

func TestReadUptime(t *testing.T) {
	dir := t.TempDir()
	old := procUptime
	t.Cleanup(func() { procUptime = old })
	procUptime = filepath.Join(dir, "uptime")
	if err := os.WriteFile(procUptime, []byte("3725.42 100.00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := readUptime(); got != 3725*time.Second {
		t.Errorf("readUptime = %v, want 1h2m5s", got)
	}
}
