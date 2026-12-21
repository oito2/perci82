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

package modeling

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// crealityLatestAPI is the GitHub API address of CrealityPrint's latest
// release, which never is a pre-release or a draft; a variable so tests
// can point it at a local server.
var crealityLatestAPI = "https://api.github.com/repos/CrealityOfficial/CrealityPrint/releases/latest"

// detectFamily is distro.Detect; a variable so tests can choose the family.
var detectFamily = distro.Detect

const (
	crealityDesktopFile = "perci82-crealityprint.desktop"
	crealityIcon        = "CrealityPrint.png"
	// CrealityPrintLauncher is the command ~/.local/bin gets for the
	// AppImage, which also takes CrealityPrint's command-line options.
	CrealityPrintLauncher = "crealityprint"
)

// crealityAppImageRe matches the release AppImage for x86-64 and captures
// its full version (release plus build number). Other builds (Beta, or
// made for one distribution) don't match.
var crealityAppImageRe = regexp.MustCompile(`^CrealityPrint-V(\d+\.\d+\.\d+\.\d+)-x86_64-Release\.AppImage$`)

// CrealityPrintDir is where the CrealityPrint AppImage is installed.
func CrealityPrintDir(home string) string {
	return filepath.Join(dataDir(home), "crealityprint")
}

// installedAppImage returns the newest CrealityPrint AppImage in the
// install folder and its version; "" when there is none.
func installedAppImage(home string) (path, version string) {
	entries, err := os.ReadDir(CrealityPrintDir(home))
	if err != nil {
		return "", ""
	}
	for _, e := range entries {
		m := crealityAppImageRe.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		if version == "" || distro.VersionLess(version, m[1]) {
			path, version = filepath.Join(CrealityPrintDir(home), e.Name()), m[1]
		}
	}
	return path, version
}

// CrealityPrintVersion returns the installed CrealityPrint's version
// (release plus build, e.g. "7.3.3.6465"); ok is false when it is not
// installed.
func CrealityPrintVersion(home string) (version string, ok bool) {
	path, version := installedAppImage(home)
	if path == "" || !isExecutable(path) {
		return "", false
	}
	return version, true
}

type ghAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

type ghRelease struct {
	TagName    string    `json:"tag_name"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	Assets     []ghAsset `json:"assets"`
}

// LatestCrealityPrint returns the AppImage of CrealityPrint's latest
// stable release with the SHA-256 GitHub records for it. A release may
// carry more than one build of the AppImage; the highest build wins.
func LatestCrealityPrint(ctx context.Context) (Release, error) {
	body, err := httpGet(ctx, crealityLatestAPI, 4<<20)
	if err != nil {
		return Release{}, err
	}
	var rel ghRelease
	if err := json.Unmarshal(body, &rel); err != nil {
		return Release{}, fmt.Errorf("decode the CrealityPrint release: %w", err)
	}
	if rel.Draft || rel.Prerelease {
		return Release{}, fmt.Errorf("CrealityPrint %s is not a stable release", rel.TagName)
	}
	var best Release
	for _, a := range rel.Assets {
		m := crealityAppImageRe.FindStringSubmatch(a.Name)
		if m == nil {
			continue
		}
		sum, found := strings.CutPrefix(a.Digest, "sha256:")
		if !found || !sha256Hex.MatchString(sum) || !strings.HasPrefix(a.URL, "https://") {
			continue
		}
		if best.Version == "" || distro.VersionLess(best.Version, m[1]) {
			best = Release{Version: m[1], FileName: a.Name, URL: a.URL, SHA256: sum}
		}
	}
	if best.Version == "" {
		return Release{}, fmt.Errorf("CrealityPrint %s has no verifiable AppImage for x86-64", rel.TagName)
	}
	return best, nil
}

// InstallCrealityPrint installs the latest CrealityPrint, replacing any
// version installed before.
func InstallCrealityPrint(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := requireAMD64(); err != nil {
		return err
	}
	rel, err := LatestCrealityPrint(ctx)
	if err != nil {
		return fmt.Errorf("find the latest CrealityPrint: %w", err)
	}
	return installCrealityPrint(ctx, exe, stdout, home, rel)
}

// UpdateCrealityPrint installs the latest CrealityPrint when it is newer
// than the one installed.
func UpdateCrealityPrint(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := requireAMD64(); err != nil {
		return err
	}
	rel, err := LatestCrealityPrint(ctx)
	if err != nil {
		return fmt.Errorf("find the latest CrealityPrint: %w", err)
	}
	if current, ok := CrealityPrintVersion(home); ok && !distro.VersionLess(current, rel.Version) {
		ui.Info(stdout, i18n.Tr("modeling.run.upToDate", i18n.Args{"name": "CrealityPrint", "version": current}))
		return nil
	}
	return installCrealityPrint(ctx, exe, stdout, home, rel)
}

// installCrealityPrint installs FUSE 2 when missing, downloads rel's
// AppImage into the install folder, takes its icon out of it, writes the
// menu entry and the launcher and removes the AppImages of older versions.
func installCrealityPrint(ctx context.Context, exe *executor.Executor, stdout io.Writer, home string, rel Release) error {
	if err := ensureFUSE2(ctx, exe, stdout); err != nil {
		return err
	}
	dir := CrealityPrintDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	appImage := filepath.Join(dir, rel.FileName)
	part := appImage + ".part"
	if err := download(ctx, exe, stdout, rel, part); err != nil {
		return err
	}
	if err := os.Chmod(part, 0o755); err != nil { //nolint:gosec // the AppImage is a program the user runs
		_ = os.Remove(part)
		return err
	}
	if err := os.Rename(part, appImage); err != nil {
		_ = os.Remove(part)
		return err
	}

	icon := extractCrealityIcon(ctx, exe, stdout, appImage, dir)
	if err := writeDesktopEntry(home, crealityDesktopFile, crealityDesktopEntry(appImage, icon)); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.desktopFailed", i18n.Args{"error": err.Error()}))
	}
	refreshDesktopDB(ctx, exe, home)
	linkLauncher(stdout, home, CrealityPrintLauncher, appImage, dir)
	removeOtherAppImages(dir, rel.FileName)

	ui.Success(stdout, i18n.Tr("modeling.run.installed", i18n.Args{"name": "CrealityPrint", "version": rel.Version}))
	return nil
}

// fuse2Package returns the FUSE 2 library package of the distribution
// family and the command that tells whether it is installed.
func fuse2Package(family string) (pkg string, check []string) {
	switch family {
	case distro.Debian:
		return "libfuse2t64", []string{"dpkg-query", "-W", "-f=${Status}", "libfuse2t64"}
	case distro.Fedora:
		return "fuse-libs", []string{"rpm", "-q", "fuse-libs"}
	}
	return "", nil
}

// ensureFUSE2 installs the FUSE 2 library AppImages run with, asking for
// the password, when it is missing. On a distribution family Perci does
// not manage, it only warns.
func ensureFUSE2(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	family := detectFamily()
	pkg, check := fuse2Package(family)
	if pkg == "" {
		ui.Warning(stdout, i18n.Tr("modeling.run.fuseUnknown", nil))
		return nil
	}
	out, err := exe.Output(ctx, executor.Options{}, check[0], check[1:]...)
	if err == nil && (family != distro.Debian || strings.Contains(out, "install ok installed")) {
		return nil
	}
	ui.Info(stdout, i18n.Tr("modeling.run.fuse", i18n.Args{"package": pkg}))
	if err := distro.InstallPkgs(ctx, exe, stdout, family, pkg); err != nil {
		return fmt.Errorf("install %s: %w", pkg, err)
	}
	return nil
}

// extractCrealityIcon copies the icon out of the AppImage (its own
// --appimage-extract option, run in a temporary folder) into dir and
// returns its path, or "" with a warning when that fails.
func extractCrealityIcon(ctx context.Context, exe *executor.Executor, stdout io.Writer, appImage, dir string) string {
	tmp, err := os.MkdirTemp("", "perci-crealityprint-")
	if err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.iconFailed", i18n.Args{"error": err.Error()}))
		return ""
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := exe.Run(ctx, executor.Options{Dir: tmp, Stdout: io.Discard, Stderr: io.Discard},
		appImage, "--appimage-extract", crealityIcon); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.iconFailed", i18n.Args{"error": err.Error()}))
		return ""
	}
	src := filepath.Join(tmp, "squashfs-root", crealityIcon)
	info, err := os.Lstat(src)
	if err != nil || !info.Mode().IsRegular() {
		ui.Warning(stdout, i18n.Tr("modeling.run.iconFailed", i18n.Args{"error": "no " + crealityIcon + " in the AppImage"}))
		return ""
	}
	data, err := os.ReadFile(src)
	if err == nil {
		err = fsutil.WriteFileAtomic(filepath.Join(dir, crealityIcon), data, 0o644)
	}
	if err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.iconFailed", i18n.Args{"error": err.Error()}))
		return ""
	}
	return filepath.Join(dir, crealityIcon)
}

// crealityDesktopEntry is CrealityPrint's menu entry, opening the model
// files the AppImage declares.
func crealityDesktopEntry(appImage, icon string) string {
	if icon == "" {
		icon = "applications-graphics"
	}
	return strings.Join([]string{
		"[Desktop Entry]",
		"Name=CrealityPrint",
		"GenericName=3D printing slicer",
		"GenericName[pt_BR]=Fatiador para impressão 3D",
		"Exec=" + desktopExec(appImage) + " %F",
		"TryExec=" + appImage,
		"Icon=" + icon,
		"Terminal=false",
		"Type=Application",
		"Categories=Graphics;3DGraphics;",
		"MimeType=model/stl;application/vnd.ms-3mfdocument;application/prs.wavefront-obj;application/x-amf;",
		"",
	}, "\n")
}

// removeOtherAppImages deletes the CrealityPrint AppImages in dir other
// than keep, and partial downloads.
func removeOtherAppImages(dir, keep string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if name == keep {
			continue
		}
		if crealityAppImageRe.MatchString(name) || crealityAppImageRe.MatchString(strings.TrimSuffix(name, ".part")) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

// UninstallCrealityPrint removes the CrealityPrint install, its menu entry
// and its launcher. Its settings and the FUSE 2 library stay.
func UninstallCrealityPrint(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := CrealityPrintDir(home)
	ui.Info(stdout, i18n.Tr("modeling.run.removing", i18n.Args{"dir": dir}))
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	_ = os.Remove(filepath.Join(applicationsDir(home), crealityDesktopFile))
	removeLauncher(home, CrealityPrintLauncher, dir)
	refreshDesktopDB(ctx, exe, home)
	ui.Success(stdout, i18n.Tr("modeling.run.uninstalledCreality", nil))
	return nil
}
