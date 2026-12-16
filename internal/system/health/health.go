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

// Package health reads the state of the machine without changing it: free
// disk space, memory, swap, uptime and whether a restart is pending.
package health

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

// Disk is the space of the file system holding Path.
type Disk struct {
	Path  string
	Total uint64
	Free  uint64
}

// Low reports whether the disk has less than 10% or less than 5 GiB free.
func (d Disk) Low() bool {
	if d.Total == 0 {
		return false
	}
	return d.Free < 5<<30 || d.Free*10 < d.Total
}

// FreePercent is the free space as a whole percentage of the total.
func (d Disk) FreePercent() int {
	if d.Total == 0 {
		return 0
	}
	return int(d.Free * 100 / d.Total) //nolint:gosec // Free <= Total, so the result is 0 to 100
}

// Memory holds the totals of /proc/meminfo, in bytes.
type Memory struct {
	Total     uint64
	Available uint64
	SwapTotal uint64
	SwapFree  uint64
}

// Report is the state of the machine.
type Report struct {
	Disks  []Disk
	Memory Memory
	Uptime time.Duration
	// Reboot is whether the system asks for a restart; RebootPackages
	// lists the packages that asked for it, when the system names them.
	Reboot         bool
	RebootPackages []string
}

// Paths read by this package; variables so tests can point them at a
// temporary tree.
var (
	procMeminfo            = "/proc/meminfo"
	procUptime             = "/proc/uptime"
	rebootRequiredFile     = "/var/run/reboot-required"
	rebootRequiredPkgs     = "/var/run/reboot-required.pkgs"
	diskPaths              = []string{"/", "/home"}
	detectFamily           = distro.Detect
	statfs                 = syscall.Statfs
	deviceOf               = deviceID
	needsRestartingTimeout = 30 * time.Second
)

// Read returns the state of the machine. A value that can't be read is
// left at zero.
func Read(ctx context.Context, exe *executor.Executor) Report {
	r := Report{Disks: Disks(), Memory: readMemory(), Uptime: readUptime()}
	r.Reboot, r.RebootPackages = RebootRequired(ctx, exe)
	return r
}

// Disks returns the space of / and of /home, the latter only when it is a
// file system of its own.
func Disks() []Disk {
	var out []Disk
	var seen []uint64
	for _, p := range diskPaths {
		dev, ok := deviceOf(p)
		if !ok || slices.Contains(seen, dev) {
			continue
		}
		var st syscall.Statfs_t
		if err := statfs(p, &st); err != nil {
			continue
		}
		seen = append(seen, dev)
		bsize := uint64(st.Bsize) //nolint:gosec // block sizes are positive
		out = append(out, Disk{Path: p, Total: st.Blocks * bsize, Free: st.Bavail * bsize})
	}
	return out
}

// deviceID returns the device number of the file system holding path.
func deviceID(path string) (uint64, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return st.Dev, true
}

// readMemory parses /proc/meminfo; its values are in KiB.
func readMemory() Memory {
	data, err := os.ReadFile(procMeminfo)
	if err != nil {
		return Memory{}
	}
	return parseMeminfo(string(data))
}

// parseMeminfo returns the MemTotal, MemAvailable, SwapTotal and SwapFree
// lines of a /proc/meminfo text, in bytes.
func parseMeminfo(text string) Memory {
	var m Memory
	for _, line := range strings.Split(text, "\n") {
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		kib, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		switch key {
		case "MemTotal":
			m.Total = kib << 10
		case "MemAvailable":
			m.Available = kib << 10
		case "SwapTotal":
			m.SwapTotal = kib << 10
		case "SwapFree":
			m.SwapFree = kib << 10
		}
	}
	return m
}

// readUptime parses the first field of /proc/uptime (seconds).
func readUptime() time.Duration {
	data, err := os.ReadFile(procUptime)
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return time.Duration(secs) * time.Second
}

// RebootRequired reports whether the system asks for a restart: the
// reboot-required file on apt systems (with the packages its .pkgs file
// names) or `dnf needs-restarting -r` exiting with 1 on dnf systems. Any
// other outcome, an unknown family included, reads as no restart.
func RebootRequired(ctx context.Context, exe *executor.Executor) (bool, []string) {
	switch detectFamily() {
	case distro.Debian:
		if _, err := os.Stat(rebootRequiredFile); err != nil {
			return false, nil
		}
		return true, readPackages(rebootRequiredPkgs)
	case distro.Fedora:
		if !exe.CommandAvailable(ctx, "dnf") {
			return false, nil
		}
		cctx, cancel := context.WithTimeout(ctx, needsRestartingTimeout)
		defer cancel()
		_, err := exe.Output(cctx, executor.Options{}, "dnf", "needs-restarting", "-r")
		var exitErr *exec.ExitError
		return errors.As(err, &exitErr) && exitErr.ExitCode() == 1, nil
	}
	return false, nil
}

// readPackages returns the distinct non-empty lines of path, in order.
func readPackages(path string) []string {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !slices.Contains(out, line) {
			out = append(out, line)
		}
	}
	return out
}
