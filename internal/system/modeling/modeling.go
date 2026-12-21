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

// Package modeling installs, updates and removes the 3D modeling programs
// of Perci82 System: Blender, from the official tarball, and CrealityPrint,
// from its AppImage. Both always get the latest stable release and live in
// the user's home, in ~/.local/share/perci82, with a menu entry and a
// launcher in ~/.local/bin. Only the FUSE 2 library CrealityPrint's
// AppImage needs is installed with the system's package manager.
package modeling

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// goarch is the architecture the programs are installed for; a variable so
// tests can check the refusal on other architectures.
var goarch = runtime.GOARCH

// Release is a program version available for download.
type Release struct {
	Version  string // "5.3.1" for Blender, "7.3.3.6465" for CrealityPrint
	FileName string
	URL      string
	SHA256   string // hex
}

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// requireAMD64 refuses other architectures: both programs publish Linux
// builds for x86-64 only.
func requireAMD64() error {
	if goarch != "amd64" {
		return errors.New(i18n.Tr("modeling.unsupportedArch", i18n.Args{"arch": goarch}))
	}
	return nil
}

// dataDir is the folder that holds both installations.
func dataDir(home string) string {
	return filepath.Join(home, ".local", "share", "perci82")
}

func applicationsDir(home string) string {
	return filepath.Join(home, ".local", "share", "applications")
}

func localBin(home string) string {
	return filepath.Join(home, ".local", "bin")
}

// httpGet returns the body of a GET request to url, at most limit bytes.
func httpGet(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json, text/html, text/plain")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get %s: status %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", url, err)
	}
	return body, nil
}

// download fetches rel into dest with curl, bounded by nettimeout, and
// checks its SHA-256. A file that fails the check is removed.
func download(ctx context.Context, exe *executor.Executor, stdout io.Writer, rel Release, dest string) error {
	if !sha256Hex.MatchString(rel.SHA256) {
		return fmt.Errorf("no valid SHA-256 for %s", rel.FileName)
	}
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	ui.Info(stdout, i18n.Tr("modeling.run.downloading", i18n.Args{"url": rel.URL}))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
		"curl", nettimeout.CurlArgs("-fSL", "--progress-bar", "-o", dest, rel.URL)...,
	); err != nil {
		_ = os.Remove(dest)
		return fmt.Errorf("download %s: %w", rel.FileName, err)
	}
	ui.Info(stdout, i18n.Tr("modeling.run.verifying", nil))
	if err := fsutil.VerifyFile(dest, sha256.New(), rel.SHA256); err != nil {
		_ = os.Remove(dest)
		return fmt.Errorf("integrity check of %s failed: %w", rel.FileName, err)
	}
	return nil
}

// desktopExec quotes path for a desktop entry's Exec key when it holds a
// character the key reserves.
func desktopExec(path string) string {
	if !strings.ContainsAny(path, " \t\"'\\><~|&;$*?#()`") {
		return path
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`)
	return `"` + r.Replace(path) + `"`
}

// writeDesktopEntry writes a menu entry named file into the user's
// applications folder.
func writeDesktopEntry(home, file, content string) error {
	dir := applicationsDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(dir, file), []byte(content), 0o644)
}

// refreshDesktopDB refreshes the user's menu cache; a missing
// update-desktop-database is not an error.
func refreshDesktopDB(ctx context.Context, exe *executor.Executor, home string) {
	_ = exe.Run(ctx, executor.Options{Stdout: io.Discard, Stderr: io.Discard},
		"update-desktop-database", applicationsDir(home))
}

// ownedBy reports whether path is a symlink whose target lies inside dir.
func ownedBy(path, dir string) bool {
	target, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return fsutil.Within(filepath.Clean(target), dir)
}

// linkLauncher points ~/.local/bin/name at target. A file there that is
// not a link into ownDir belongs to something else and is kept; a warning
// says so.
func linkLauncher(stdout io.Writer, home, name, target, ownDir string) {
	bin := localBin(home)
	path := filepath.Join(bin, name)
	if _, err := os.Lstat(path); err == nil && !ownedBy(path, ownDir) {
		ui.Warning(stdout, i18n.Tr("modeling.run.launcherKept", i18n.Args{"path": path}))
		return
	}
	if err := os.MkdirAll(bin, 0o755); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.launcherFailed", i18n.Args{"path": path, "error": err.Error()}))
		return
	}
	tmp := path + ".perci-new"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.launcherFailed", i18n.Args{"path": path, "error": err.Error()}))
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		ui.Warning(stdout, i18n.Tr("modeling.run.launcherFailed", i18n.Args{"path": path, "error": err.Error()}))
	}
}

// removeLauncher removes ~/.local/bin/name when it links into ownDir.
func removeLauncher(home, name, ownDir string) {
	path := filepath.Join(localBin(home), name)
	if ownedBy(path, ownDir) {
		_ = os.Remove(path)
	}
}

// isExecutable reports whether path is a regular file with an execute bit.
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
