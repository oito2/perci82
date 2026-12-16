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

package flutter

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // Google publishes only SHA-1 checksums for the Android cmdline-tools
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/shellrc"
	"github.com/oito2/perci82/internal/ui"
)

// AndroidTermsURL is where Google publishes the Android SDK terms and
// conditions, whose licenses the installation accepts.
const AndroidTermsURL = "https://developer.android.com/studio/terms"

const (
	flutterRepo     = "https://github.com/flutter/flutter.git"
	pathEntry       = `export PATH="$PATH:$HOME/development/flutter/bin"`
	chromeFlatpakID = "com.google.Chrome"
)

// Variables only so tests can point them at a local server.
var (
	// androidCmdlineToolsURL is pinned to a specific cmdline-tools build.
	androidCmdlineToolsURL = "https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip"

	// androidRepoManifestURL is Google's package index, used only to fetch
	// the SHA-1 that the androidCmdlineToolsURL download is verified
	// against (see androidCmdlineToolsChecksum).
	androidRepoManifestURL = "https://dl.google.com/android/repository/repository2-3.xml"
)

// IsInstalled returns true if flutter is installed at the expected path.
func IsInstalled(flutterBin string) bool {
	info, err := os.Stat(flutterBin)
	return err == nil && !info.IsDir()
}

// Uninstall removes the Flutter checkout and its PATH entry in ~/.bashrc.
// Leaves the Android SDK and the Chrome wrapper in place. The checkout is
// removed through exe, so DryRun leaves it untouched.
func Uninstall(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, flutterDir string) error {
	ui.Info(stdout, i18n.Tr("sdk.run.flutterRemoving", nil))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "rm", "-rf", "--", flutterDir); err != nil {
		ui.Err(stdout, i18n.Tr("sdk.run.flutterRemoveFailed", i18n.Args{"error": err.Error()}))
		return err
	}
	RemovePathFromBashrc(stdout, home, pathEntry, "# Flutter")
	ui.Success(stdout, i18n.Tr("sdk.run.flutterRemoved", nil))
	return nil
}

// RemovePathFromBashrc removes the comment and export lines added for
// entry by an append to the shell rc file. Checks both
// ~/.bashrc and the current shell's RC file.
func RemovePathFromBashrc(stdout io.Writer, home, entry, comment string) {
	candidates := shellrc.Dedup([]string{filepath.Join(home, ".bashrc"), shellrc.File(home)})
	for _, res := range shellrc.RemoveEntry(candidates, comment, entry) {
		if res.Err != nil {
			ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": res.Path, "error": res.Err.Error()}))
			continue
		}
		ui.Info(stdout, i18n.Tr("dev.pathRemoved", i18n.Args{"path": res.Path}))
	}
}

// InstallPrereqs installs the native libraries Flutter needs to run on Linux
// in one privileged batch (distro.InstallPkgs), so the password is asked once.
func InstallPrereqs(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	return installPrereqsFor(ctx, exe, stdout, distro.Detect())
}

func installPrereqsFor(ctx context.Context, exe *executor.Executor, stdout io.Writer, family string) error {
	if err := requireRelease(); err != nil {
		return err
	}
	return installPrereqsWith(ctx, exe, stdout, family, !javaUsable(ctx, exe))
}

// installPrereqsWith installs the Flutter prerequisites, plus the JDK in
// the same privileged batch when needJDK is set.
func installPrereqsWith(ctx context.Context, exe *executor.Executor, stdout io.Writer, family string, needJDK bool) error {
	switch family {
	case distro.Debian:
		pkgs := []string{"curl", "git", "unzip", "xz-utils", "zip", "libglu1-mesa",
			"clang", "cmake", "ninja-build", "pkg-config", "libgtk-3-dev"}
		if needJDK {
			ui.Info(stdout, i18n.Tr("sdk.run.flutterPrereqsJava", nil))
			pkgs = append(pkgs, "openjdk-21-jdk")
		} else {
			ui.Info(stdout, i18n.Tr("sdk.run.flutterPrereqs", nil))
		}
		return distro.InstallPkgs(ctx, exe, stdout, family, pkgs...)
	case distro.Fedora:
		// Fedora package names: xz (Debian's xz-utils) and mesa-libGLU
		// (Debian's libglu1-mesa).
		pkgs := []string{"curl", "git", "unzip", "xz", "zip", "mesa-libGLU",
			"clang", "cmake", "ninja-build", "pkgconf-pkg-config", "gtk3-devel"}
		if needJDK {
			ui.Info(stdout, i18n.Tr("sdk.run.flutterPrereqsJava", nil))
			return installFedoraWithJDK(ctx, exe, stdout, pkgs)
		}
		ui.Info(stdout, i18n.Tr("sdk.run.flutterPrereqs", nil))
		return distro.InstallPkgs(ctx, exe, stdout, family, pkgs...)
	default:
		ui.Warning(stdout, i18n.Tr("sdk.run.flutterPrereqsUnsupported", nil))
		return nil
	}
}

// installFedoraWithJDK adds Adoptium's signed repository (when missing) and
// installs pkgs together with the Temurin JDK in one privileged command.
func installFedoraWithJDK(ctx context.Context, exe *executor.Executor, stdout io.Writer, pkgs []string) error {
	words := make([]string, 0, len(pkgs)+1)
	for _, p := range append(slices.Clone(pkgs), temurinRepo.PkgName) {
		words = append(words, executor.ShellQuote(p))
	}
	script := fmt.Sprintf(`set -Eeuo pipefail
rpm --import %s
[ -s %s ] || printf '%%s' %s | tee %s > /dev/null
dnf install -y -- %s
`,
		executor.ShellQuote(temurinRepo.KeyURL),
		executor.ShellQuote(temurinRepo.DnfRepoPath),
		executor.ShellQuote(temurinRepo.DnfRepoBody),
		executor.ShellQuote(temurinRepo.DnfRepoPath),
		strings.Join(words, " "))
	return exe.Run(ctx, executor.Options{RequiresSudo: true, Stdout: stdout, Stderr: stdout}, "bash", "-c", script)
}

// EnsureAndroidCmdlineTools installs the Android SDK command-line tools.
func EnsureAndroidCmdlineTools(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, flutterBin string) error {
	androidHome := filepath.Join(home, "Android", "Sdk")
	cmdlineToolsDir := filepath.Join(androidHome, "cmdline-tools")
	latestDir := filepath.Join(cmdlineToolsDir, "latest")
	sdkmanagerBin := filepath.Join(latestDir, "bin", "sdkmanager")

	if IsInstalled(sdkmanagerBin) {
		ui.Info(stdout, i18n.Tr("sdk.run.cmdlineToolsPresent", i18n.Args{"path": androidHome}))
		return exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, flutterBin, "config", "--android-sdk", androidHome)
	}

	if err := ensureJava(ctx, exe, stdout, distro.Detect()); err != nil {
		return fmt.Errorf("install Java: %w", err)
	}

	// tmp is created inside cmdlineToolsDir so it shares a filesystem with
	// latestDir, which keeps the os.Rename below valid.
	if err := os.MkdirAll(cmdlineToolsDir, 0o755); err != nil {
		return fmt.Errorf("create the Android SDK folder: %w", err)
	}
	tmp, err := os.MkdirTemp(cmdlineToolsDir, "staging-*")
	if err != nil {
		return fmt.Errorf("create temporary folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	zipPath := filepath.Join(tmp, "cmdline-tools.zip")
	ui.Info(stdout, i18n.Tr("sdk.run.cmdlineToolsDownload", nil))
	if err := exe.Run(ctx,
		executor.Options{Stdout: stdout, Stderr: stdout},
		"curl", nettimeout.CurlArgs("-fSL", "--progress-bar", "-o", zipPath, androidCmdlineToolsURL)...,
	); err != nil {
		return fmt.Errorf("download cmdline-tools: %w", err)
	}

	ui.Info(stdout, i18n.Tr("sdk.run.cmdlineToolsVerify", nil))
	checksum, err := androidCmdlineToolsChecksum(ctx)
	if err != nil {
		return fmt.Errorf("get the Android SDK checksum: %w", err)
	}
	if err := fsutil.VerifyFile(zipPath, sha1.New(), checksum); err != nil { //nolint:gosec // Google publishes only SHA-1 checksums for the Android cmdline-tools
		return fmt.Errorf("cmdline-tools integrity check failed: %w", err)
	}

	ui.Info(stdout, i18n.Tr("sdk.run.cmdlineToolsExtract", nil))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "unzip", "-q", "-o", zipPath, "-d", tmp); err != nil {
		return fmt.Errorf("extract cmdline-tools: %w", err)
	}

	_ = os.RemoveAll(latestDir)
	if err := os.Rename(filepath.Join(tmp, "cmdline-tools"), latestDir); err != nil {
		return fmt.Errorf("move cmdline-tools: %w", err)
	}

	EnsureAndroidEnvInBashrc(stdout, home)

	netCtx, cancel := nettimeout.Context(ctx)
	defer cancel()

	ui.Info(stdout, i18n.Tr("sdk.run.androidLicenses", i18n.Args{"url": AndroidTermsURL}))
	licenseScript := "yes | " + executor.ShellQuote(sdkmanagerBin) + " --licenses >/dev/null"
	if err := exe.Run(netCtx, executor.Options{Stdout: stdout, Stderr: stdout}, "bash", "-c", licenseScript); err != nil {
		return fmt.Errorf("accept licenses: %w", err)
	}

	ui.Info(stdout, i18n.Tr("sdk.run.platformTools", nil))
	if err := exe.Run(netCtx, executor.Options{Stdout: stdout, Stderr: stdout}, sdkmanagerBin, "platform-tools"); err != nil {
		return fmt.Errorf("install platform-tools: %w", err)
	}

	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, flutterBin, "config", "--android-sdk", androidHome); err != nil {
		return fmt.Errorf("set android-sdk in flutter: %w", err)
	}

	ui.Success(stdout, i18n.Tr("sdk.run.cmdlineToolsInstalled", i18n.Args{"path": androidHome}))
	return nil
}

// androidCmdlineToolsChecksum fetches Google's package repository manifest
// and returns the SHA-1 it lists for the linux archive matching
// androidCmdlineToolsURL.
func androidCmdlineToolsChecksum(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, androidRepoManifestURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("query the Android SDK manifest: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the Android SDK manifest returned status %d", resp.StatusCode)
	}

	var manifest struct {
		Packages []struct {
			Archives struct {
				Archive []struct {
					Complete struct {
						Checksum struct {
							Type  string `xml:"type,attr"`
							Value string `xml:",chardata"`
						} `xml:"checksum"`
						URL string `xml:"url"`
					} `xml:"complete"`
					HostOS string `xml:"host-os"`
				} `xml:"archive"`
			} `xml:"archives"`
		} `xml:"remotePackage"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&manifest); err != nil {
		return "", fmt.Errorf("decode manifest: %w", err)
	}

	wantURL := filepath.Base(androidCmdlineToolsURL)
	for _, pkg := range manifest.Packages {
		for _, a := range pkg.Archives.Archive {
			if a.HostOS != "linux" || a.Complete.URL != wantURL {
				continue
			}
			if a.Complete.Checksum.Type != "sha1" {
				return "", fmt.Errorf("unexpected checksum type in the manifest: %q", a.Complete.Checksum.Type)
			}
			return a.Complete.Checksum.Value, nil
		}
	}
	return "", fmt.Errorf("no checksum in the manifest for %s", wantURL)
}

// temurinRepo is Adoptium's signed RPM repository for the Eclipse Temurin
// 21 JDK.
var temurinRepo = distro.SignedRepo{
	KeyURL:      "https://packages.adoptium.net/artifactory/api/gpg/key/public",
	DnfRepoPath: "/etc/yum.repos.d/adoptium.repo",
	DnfRepoBody: "[Adoptium]\nname=Adoptium\nbaseurl=https://packages.adoptium.net/artifactory/rpm/fedora/$releasever/$basearch\nenabled=1\ngpgcheck=1\ngpgkey=https://packages.adoptium.net/artifactory/api/gpg/key/public\n",
	PkgName:     "temurin-21-jdk",
}

// minJavaMajor is the oldest Java major version the Android command-line
// tools run on.
const minJavaMajor = 17

// javaVersionRe captures the version string `java -version` prints.
var javaVersionRe = regexp.MustCompile(`version "(\d+)(?:\.(\d+))?`)

// javaMajor returns the major Java version in `java -version` output
// ("21.0.4" is 21, the legacy "1.8.0_392" is 8), or 0 when none is found.
func javaMajor(output string) int {
	m := javaVersionRe.FindStringSubmatch(output)
	if m == nil {
		return 0
	}
	major, _ := strconv.Atoi(m[1])
	if major == 1 && m[2] != "" {
		major, _ = strconv.Atoi(m[2])
	}
	return major
}

// javaUsable reports whether a java of at least minJavaMajor is on PATH.
func javaUsable(ctx context.Context, exe *executor.Executor) bool {
	var stderr bytes.Buffer
	out, err := exe.Output(ctx, executor.Options{Stderr: &stderr}, "java", "-version")
	return err == nil && javaMajor(stderr.String()+out) >= minJavaMajor
}

func ensureJava(ctx context.Context, exe *executor.Executor, stdout io.Writer, family string) error {
	if javaUsable(ctx, exe) {
		return nil
	}
	return ensureJavaInstall(ctx, exe, stdout, family)
}

// requireRelease refuses the JDK and the native libraries on a
// distribution release older than their package names exist on (a
// variable so tests choose the answer).
var requireRelease = distro.RequireSupportedRelease

// ensureJavaInstall installs JDK 21 for family.
func ensureJavaInstall(ctx context.Context, exe *executor.Executor, stdout io.Writer, family string) error {
	if err := requireRelease(); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("sdk.run.java", nil))
	switch family {
	case distro.Debian:
		// Installs JDK 21 explicitly rather than the distro default JDK,
		// with a fresh package index and unattended apt options.
		return distro.InstallPkgs(ctx, exe, stdout, family, "openjdk-21-jdk")
	case distro.Fedora:
		// JDK 21 comes from Adoptium's signed repository.
		return distro.InstallFromSignedRepo(ctx, exe, stdout, family, temurinRepo)
	default:
		return i18n.NewError("sdk.javaUnsupported")
	}
}

// androidEnvLines are appended one by one, because shellrc.AppendIfMissing
// only accepts single-line entries.
var androidEnvLines = []string{
	`export ANDROID_HOME="$HOME/Android/Sdk"`,
	`export ANDROID_SDK_ROOT="$HOME/Android/Sdk"`,
	`export PATH="$PATH:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools"`,
}

// EnsureAndroidEnvInBashrc adds ANDROID_HOME/ANDROID_SDK_ROOT and the SDK's PATH.
func EnsureAndroidEnvInBashrc(stdout io.Writer, home string) {
	rc := shellrc.File(home)
	added := false
	for i, line := range androidEnvLines {
		comment := ""
		if i == 0 {
			comment = "# Android SDK"
		}
		appended, err := shellrc.AppendIfMissing(rc, comment, line)
		if err != nil {
			ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": rc, "error": err.Error()}))
			return
		}
		added = added || appended
	}
	if added {
		ui.Info(stdout, i18n.Tr("sdk.run.androidVars", i18n.Args{"path": rc}))
	}
}

// EnsureChromeWrapper makes "flutter doctor" find Chrome when it's only installed via Flatpak.
func EnsureChromeWrapper(ctx context.Context, exe *executor.Executor, stdout io.Writer, home string) error {
	wrapperPath := filepath.Join(home, ".local", "bin", "google-chrome")

	if _, err := os.Stat(wrapperPath); err == nil {
		return nil
	}

	for _, cmd := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if exe.CommandAvailable(ctx, cmd) {
			return nil
		}
	}

	if _, err := exe.Output(ctx, executor.Options{}, "flatpak", "info", chromeFlatpakID); err != nil {
		return nil //nolint:nilerr // no Chrome Flatpak: there is nothing to wrap
	}

	if err := os.MkdirAll(filepath.Dir(wrapperPath), 0o755); err != nil {
		return fmt.Errorf("create ~/.local/bin: %w", err)
	}

	script := "#!/usr/bin/env bash\nexec flatpak run " + chromeFlatpakID + " \"$@\"\n"
	if err := fsutil.WriteGenerated(wrapperPath, []byte(script), 0o755); err != nil {
		return fmt.Errorf("create the Chrome wrapper: %w", err)
	}

	localbin.EnsureInPath(stdout)
	ensureChromeEnvInBashrc(stdout, home, wrapperPath)

	ui.Success(stdout, i18n.Tr("sdk.run.chromeWrapper", i18n.Args{"path": wrapperPath}))
	return nil
}

func ensureChromeEnvInBashrc(stdout io.Writer, home, wrapperPath string) {
	rc := shellrc.File(home)
	// ShellQuote keeps $(...) and backticks in the path from expanding when
	// the shell reads the rc file.
	entry := "export CHROME_EXECUTABLE=" + executor.ShellQuote(wrapperPath)
	appended, err := shellrc.AppendIfMissing(rc, "# Chrome (Flatpak)", entry)
	if err != nil {
		ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": rc, "error": err.Error()}))
		return
	}
	if appended {
		ui.Info(stdout, i18n.Tr("sdk.run.chromeExecutable", i18n.Args{"path": rc}))
	}
}

// CloneFlutter clones the stable channel into flutterDir. The clone goes
// into flutterDir + ".partial" and is renamed only once complete, so a
// failed or cancelled clone never leaves a flutterDir that blocks the next
// install.
func CloneFlutter(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, flutterDir string) error {
	if err := os.MkdirAll(filepath.Join(home, "development"), 0o755); err != nil {
		return fmt.Errorf("create the development folder: %w", err)
	}
	partial := flutterDir + ".partial"
	if err := os.RemoveAll(partial); err != nil {
		return fmt.Errorf("remove the unfinished clone %s: %w", partial, err)
	}

	ui.Info(stdout, i18n.Tr("sdk.run.flutterClone", i18n.Args{"repo": flutterRepo}))
	// The full history is large: instead of a total time limit, git aborts
	// when the transfer stays below 1 KB/s for 2 minutes.
	if err := exe.Run(ctx,
		executor.Options{Stdout: stdout, Stderr: stdout},
		"git", "-c", "http.lowSpeedLimit=1000", "-c", "http.lowSpeedTime=120",
		"clone", "--branch", "stable", "--", flutterRepo, partial,
	); err != nil {
		_ = os.RemoveAll(partial)
		return fmt.Errorf("git clone: %w", err)
	}
	if exe.DryRun {
		return nil
	}
	if err := os.Rename(partial, flutterDir); err != nil {
		_ = os.RemoveAll(partial)
		return fmt.Errorf("move the clone into %s: %w", flutterDir, err)
	}
	return nil
}

// EnsurePathInBashrc adds flutter/bin to PATH.
func EnsurePathInBashrc(stdout io.Writer, home string) {
	rc := shellrc.File(home)
	appended, err := shellrc.AppendIfMissing(rc, "# Flutter", pathEntry)
	if err != nil {
		ui.Warning(stdout, i18n.Tr("dev.rcFailed", i18n.Args{"path": rc, "error": err.Error()}))
		return
	}
	if appended {
		ui.Info(stdout, i18n.Tr("dev.pathUpdated", i18n.Args{"path": rc}))
	}
}
