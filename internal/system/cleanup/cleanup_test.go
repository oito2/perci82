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

package cleanup

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

func TestParseJournalUsage(t *testing.T) {
	tests := map[string]int64{
		"Archived and active journals take up 1.5G in the file system.": 1.5 * (1 << 30),
		"Archived and active journals take up 800B in the file system.": 800,
		"Journals take up 512.0M in the file system.":                   512 << 20,
		"something else": -1,
	}
	for out, want := range tests {
		if got := parseJournalUsage(out); got != want {
			t.Errorf("parseJournalUsage(%q) = %d, want %d", out, got, want)
		}
	}
}

// fakeHome points homeDir at a temporary folder with a thumbnail cache.
func fakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	old := homeDir
	t.Cleanup(func() { homeDir = old })
	homeDir = func() (string, error) { return home, nil }
	thumbs := filepath.Join(home, ".cache", "thumbnails", "large")
	if err := os.MkdirAll(thumbs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(thumbs, "a.png"), make([]byte, 1000), 0o644); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestScan(t *testing.T) {
	fakeHome(t)
	oldFamily, oldArchives := detectFamily, aptArchives
	t.Cleanup(func() { detectFamily, aptArchives = oldFamily, oldArchives })
	detectFamily = func() string { return distro.Debian }
	aptArchives = t.TempDir()
	if err := os.WriteFile(filepath.Join(aptArchives, "x.deb"), make([]byte, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := &executor.Executor{DryRun: true, LookPath: func(name string) (string, error) {
		if name == "gio" {
			return "", os.ErrNotExist
		}
		return "/usr/bin/" + name, nil
	}}
	got := map[string]Item{}
	for _, it := range Scan(context.Background(), exe) {
		got[it.ID] = it
	}
	if got[PackageCache].Size != 2048 || got[Thumbnails].Size != 1000 {
		t.Errorf("sizes: %+v", got)
	}
	if got[Trash].Available || !got[FlatpakUnused].Available {
		t.Errorf("availability: %+v", got)
	}
}

// The privileged items run as one batch; the thumbnails are emptied
// without removing their folder.
func TestClean(t *testing.T) {
	home := fakeHome(t)
	oldFamily := detectFamily
	t.Cleanup(func() { detectFamily = oldFamily })
	detectFamily = func() string { return distro.Debian }
	var buf bytes.Buffer
	exe := &executor.Executor{DryRun: true, Stdout: &buf, Stderr: &buf,
		LookPath: func(name string) (string, error) { return "/usr/bin/" + name, nil }}

	if err := Clean(context.Background(), exe, &buf, []string{PackageCache, Journal, Thumbnails}); err != nil {
		t.Fatalf("Clean: %v", err)
	}
	out := buf.String()
	if strings.Count(out, "/usr/bin/sudo") != 1 || !strings.Contains(out, "apt-get") || !strings.Contains(out, "--vacuum-time=7d") {
		t.Errorf("batch:\n%s", out)
	}
	if strings.Contains(out, "flatpak") || strings.Contains(out, "gio") {
		t.Errorf("unselected items ran:\n%s", out)
	}
	entries, err := os.ReadDir(filepath.Join(home, ".cache", "thumbnails"))
	if err != nil || len(entries) != 0 {
		t.Errorf("thumbnails left: %v %v", entries, err)
	}
	if err := Clean(context.Background(), exe, &buf, []string{"home"}); err == nil {
		t.Error("an unknown item was accepted")
	}
}

// A thumbnails path that is a symbolic link is refused, and the folder it
// points to keeps its files.
func TestClearThumbnails_RefusesSymlink(t *testing.T) {
	home := t.TempDir()
	old := homeDir
	t.Cleanup(func() { homeDir = old })
	homeDir = func() (string, error) { return home, nil }
	target := t.TempDir()
	keep := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(keep, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(home, ".cache", "thumbnails")); err != nil {
		t.Fatal(err)
	}

	if err := clearThumbnails(); err == nil {
		t.Error("a symbolic link was accepted")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("the link's target lost its files: %v", err)
	}
}

// A missing thumbnails folder is nothing to clean.
func TestClearThumbnails_Missing(t *testing.T) {
	home := t.TempDir()
	old := homeDir
	t.Cleanup(func() { homeDir = old })
	homeDir = func() (string, error) { return home, nil }
	if err := clearThumbnails(); err != nil {
		t.Errorf("clearThumbnails: %v", err)
	}
}
