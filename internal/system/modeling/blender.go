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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// blenderReleaseBase is the official release folder; a variable so tests
// can point it at a local server.
var blenderReleaseBase = "https://download.blender.org/release"

// BlenderExtensions are the extensions.blender.org extensions installed
// and enabled with Blender: the 3D Print Toolbox and 3MF import/export.
var BlenderExtensions = []string{"print3d_toolbox", "ThreeMF_io"}

const blenderDesktopFile = "perci82-blender.desktop"

var (
	blenderSeriesRe = regexp.MustCompile(`href="Blender(\d+)\.(\d+)/"`)
	blenderTarRe    = regexp.MustCompile(`href="(blender-(\d+\.\d+\.\d+)-linux-x64\.tar\.xz)"`)
	blenderVerRe    = regexp.MustCompile(`(?m)^Blender (\d+\.\d+\.\d+)\b`)
)

// BlenderDir is where Blender is installed.
func BlenderDir(home string) string {
	return filepath.Join(dataDir(home), "blender")
}

// BlenderBinary is the installed Blender executable.
func BlenderBinary(home string) string {
	return filepath.Join(BlenderDir(home), "blender")
}

// blenderConfigDir is Blender's per-user folder, which holds one subfolder
// per version series (e.g. 5.3) with the preferences and extensions.
func blenderConfigDir(home string) string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "blender")
	}
	return filepath.Join(home, ".config", "blender")
}

// series returns the major.minor part of a version ("5.3.1" -> "5.3").
func series(version string) string {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return version
	}
	return parts[0] + "." + parts[1]
}

// BlenderVersion returns the installed Blender's version, as reported by
// `blender --version`; ok is false when it is not installed.
func BlenderVersion(ctx context.Context, exe *executor.Executor, home string) (version string, ok bool) {
	bin := BlenderBinary(home)
	if !isExecutable(bin) {
		return "", false
	}
	out, err := exe.Output(ctx, executor.Options{}, bin, "--version")
	if err != nil {
		return "", false
	}
	m := blenderVerRe.FindStringSubmatch(out)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// MissingBlenderExtensions lists the BlenderExtensions not installed for
// the version series of version.
func MissingBlenderExtensions(home, version string) []string {
	dir := filepath.Join(blenderConfigDir(home), series(version), "extensions", "blender_org")
	var missing []string
	for _, id := range BlenderExtensions {
		if info, err := os.Stat(filepath.Join(dir, id)); err != nil || !info.IsDir() {
			missing = append(missing, id)
		}
	}
	return missing
}

// LatestBlender finds the latest stable Blender for Linux x86-64 in the
// official release folder, with the SHA-256 the folder publishes. The
// newest series folder may not hold a Linux tarball yet; the one before it
// is tried then.
func LatestBlender(ctx context.Context) (Release, error) {
	index, err := httpGet(ctx, blenderReleaseBase+"/", 1<<20)
	if err != nil {
		return Release{}, err
	}
	var all [][2]int
	for _, m := range blenderSeriesRe.FindAllStringSubmatch(string(index), -1) {
		major, _ := strconv.Atoi(m[1])
		minor, _ := strconv.Atoi(m[2])
		all = append(all, [2]int{major, minor})
	}
	slices.SortFunc(all, func(a, b [2]int) int {
		if a[0] != b[0] {
			return b[0] - a[0]
		}
		return b[1] - a[1]
	})
	all = slices.Compact(all)
	for i, s := range all {
		if i == 2 {
			break
		}
		rel, err := latestInSeries(ctx, fmt.Sprintf("%d.%d", s[0], s[1]))
		if err == nil {
			return rel, nil
		}
		if !errors.Is(err, errNoLinuxBuild) {
			return Release{}, err
		}
	}
	return Release{}, errors.New("no Blender release for Linux x86-64 found")
}

var errNoLinuxBuild = errors.New("no Linux build in this series")

// latestInSeries returns the highest Linux x86-64 release in the BlenderX.Y
// folder and its checksum from that release's .sha256 file.
func latestInSeries(ctx context.Context, ser string) (Release, error) {
	folder := blenderReleaseBase + "/Blender" + ser + "/"
	listing, err := httpGet(ctx, folder, 1<<20)
	if err != nil {
		return Release{}, err
	}
	var best Release
	for _, m := range blenderTarRe.FindAllStringSubmatch(string(listing), -1) {
		if best.Version == "" || distro.VersionLess(best.Version, m[2]) {
			best = Release{Version: m[2], FileName: m[1], URL: folder + m[1]}
		}
	}
	if best.Version == "" {
		return Release{}, errNoLinuxBuild
	}
	sums, err := httpGet(ctx, folder+"blender-"+best.Version+".sha256", 64<<10)
	if err != nil {
		return Release{}, err
	}
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == best.FileName && sha256Hex.MatchString(strings.ToLower(f[0])) {
			best.SHA256 = strings.ToLower(f[0])
			return best, nil
		}
	}
	return Release{}, fmt.Errorf("no SHA-256 for %s", best.FileName)
}

// InstallBlender installs the latest Blender, replacing any version
// installed before.
func InstallBlender(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := requireAMD64(); err != nil {
		return err
	}
	rel, err := LatestBlender(ctx)
	if err != nil {
		return fmt.Errorf("find the latest Blender: %w", err)
	}
	return installBlender(ctx, exe, stdout, home, rel)
}

// UpdateBlender installs the latest Blender when it is newer than the one
// installed; when it is not, it only installs the extensions that are
// missing.
func UpdateBlender(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := requireAMD64(); err != nil {
		return err
	}
	rel, err := LatestBlender(ctx)
	if err != nil {
		return fmt.Errorf("find the latest Blender: %w", err)
	}
	if current, ok := BlenderVersion(ctx, exe, home); ok && !distro.VersionLess(current, rel.Version) {
		ui.Info(stdout, i18n.Tr("modeling.run.upToDate", i18n.Args{"name": "Blender", "version": current}))
		installBlenderExtensions(ctx, exe, stdout, home, current)
		return nil
	}
	return installBlender(ctx, exe, stdout, home, rel)
}

// installBlender downloads rel, extracts it beside the install folder and
// swaps it in, so a failure keeps the previous install. Then it carries the
// previous series' preferences over to the new series, writes the menu
// entry and the launcher and installs the extensions.
func installBlender(ctx context.Context, exe *executor.Executor, stdout io.Writer, home string, rel Release) error {
	dir := BlenderDir(home)
	previous, hadPrevious := BlenderVersion(ctx, exe, home)

	if err := os.MkdirAll(dataDir(home), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(dataDir(home), ".blender-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	archive := filepath.Join(tmp, rel.FileName)
	if err := download(ctx, exe, stdout, rel, archive); err != nil {
		return err
	}
	staged := filepath.Join(tmp, "blender")
	if err := os.Mkdir(staged, 0o755); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("modeling.run.extracting", i18n.Args{"dir": dir}))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
		"tar", "-xJf", archive, "-C", staged, "--strip-components=1", "--no-same-owner",
	); err != nil {
		return fmt.Errorf("extract %s: %w", rel.FileName, err)
	}
	_ = os.Remove(archive)
	if !isExecutable(filepath.Join(staged, "blender")) {
		return errors.New(i18n.Tr("modeling.blenderBadArchive", i18n.Args{"file": rel.FileName}))
	}
	if err := swapDir(staged, dir); err != nil {
		return fmt.Errorf("move Blender into %s: %w", dir, err)
	}

	if hadPrevious {
		carryPreferences(ctx, exe, stdout, home, previous, rel.Version)
	}
	if err := writeDesktopEntry(home, blenderDesktopFile, blenderDesktopEntry(dir)); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.desktopFailed", i18n.Args{"error": err.Error()}))
	}
	refreshDesktopDB(ctx, exe, home)
	linkLauncher(stdout, home, "blender", BlenderBinary(home), dir)
	installBlenderExtensions(ctx, exe, stdout, home, rel.Version)

	ui.Success(stdout, i18n.Tr("modeling.run.installed", i18n.Args{"name": "Blender", "version": rel.Version}))
	return nil
}

// swapDir replaces dir with staged. The previous dir is renamed aside
// first and put back when the move fails.
func swapDir(staged, dir string) error {
	old := dir + ".old"
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	hadDir := false
	if _, err := os.Lstat(dir); err == nil {
		if err := os.Rename(dir, old); err != nil {
			return err
		}
		hadDir = true
	}
	if err := os.Rename(staged, dir); err != nil {
		if hadDir {
			_ = os.Rename(old, dir)
		}
		return err
	}
	_ = os.RemoveAll(old)
	return nil
}

// carryPreferences copies the previous series' Blender folder (preferences,
// extensions, scripts) to the new series when the new one has none yet,
// as Blender itself offers on the first start of a new series.
func carryPreferences(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, previous, current string) {
	from, to := series(previous), series(current)
	if from == to {
		return
	}
	cfg := blenderConfigDir(home)
	src, dst := filepath.Join(cfg, from), filepath.Join(cfg, to)
	if _, err := os.Stat(src); err != nil {
		return
	}
	if _, err := os.Lstat(dst); err == nil {
		return
	}
	ui.Info(stdout, i18n.Tr("modeling.run.blenderPrefs", i18n.Args{"from": from, "to": to}))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "cp", "-a", "--", src, dst); err != nil {
		ui.Warning(stdout, i18n.Tr("modeling.run.blenderPrefsFailed", i18n.Args{"error": err.Error()}))
	}
}

// installBlenderExtensions installs and enables the missing
// BlenderExtensions with Blender's own command line, which downloads them
// from extensions.blender.org and checks them against the repository's
// checksums. Blender's exit status does not tell every failure apart, so
// the result is checked on disk; a failure is a warning, since Blender
// itself is installed.
func installBlenderExtensions(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, version string) {
	missing := MissingBlenderExtensions(home, version)
	if len(missing) == 0 {
		return
	}
	ui.Info(stdout, i18n.Tr("modeling.run.blenderExtensions", i18n.Args{"extensions": strings.Join(missing, ", ")}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, BlenderBinary(home),
		"--online-mode", "--command", "extension", "install", "--sync", "--enable", strings.Join(missing, ","))
	if left := MissingBlenderExtensions(home, version); len(left) > 0 {
		detail := strings.Join(left, ", ")
		if err != nil {
			detail += ": " + err.Error()
		}
		ui.Warning(stdout, i18n.Tr("modeling.run.blenderExtensionsFailed", i18n.Args{"extensions": detail}))
	}
}

// blenderDesktopEntry is the menu entry for the Blender in dir, built from
// the blender.desktop the tarball ships, with Exec, TryExec and Icon
// pointing into dir. A minimal entry is used when the file is missing.
func blenderDesktopEntry(dir string) string {
	bin := filepath.Join(dir, "blender")
	exec := "Exec=" + desktopExec(bin) + " %f"
	icon := "Icon=" + filepath.Join(dir, "blender.svg")
	data, err := os.ReadFile(filepath.Join(dir, "blender.desktop"))
	if err != nil {
		return strings.Join([]string{"[Desktop Entry]", "Name=Blender", "GenericName=3D modeler",
			exec, "TryExec=" + bin, icon, "Terminal=false", "Type=Application",
			"Categories=Graphics;3DGraphics;", "MimeType=application/x-blender;", "StartupWMClass=Blender", ""}, "\n")
	}
	var out []string
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "Exec="):
			out = append(out, exec, "TryExec="+bin)
		case strings.HasPrefix(line, "TryExec="):
		case strings.HasPrefix(line, "Icon="):
			out = append(out, icon)
		default:
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n") + "\n"
}

// UninstallBlender removes the Blender install, its menu entry and its
// launcher. The preferences and extensions in ~/.config/blender stay.
func UninstallBlender(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := BlenderDir(home)
	ui.Info(stdout, i18n.Tr("modeling.run.removing", i18n.Args{"dir": dir}))
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	_ = os.RemoveAll(dir + ".old")
	_ = os.Remove(filepath.Join(applicationsDir(home), blenderDesktopFile))
	removeLauncher(home, "blender", dir)
	refreshDesktopDB(ctx, exe, home)
	ui.Success(stdout, i18n.Tr("modeling.run.uninstalled", i18n.Args{"name": "Blender", "kept": blenderConfigDir(home)}))
	return nil
}
