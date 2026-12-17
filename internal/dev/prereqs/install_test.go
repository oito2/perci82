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

package prereqs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

// dryRun is a DryRun executor whose LookPath reports exactly present as
// installed.
func dryRun(buf *bytes.Buffer, present ...string) *executor.Executor {
	set := map[string]bool{}
	for _, p := range present {
		set[p] = true
	}
	return &executor.Executor{DryRun: true, UsePolicyKit: true, Stdout: buf, Stderr: buf,
		LookPath: func(name string) (string, error) {
			if set[name] {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found")
		}}
}

// fakeBin writes executable scripts (name → body) into a new directory
// placed first on PATH, alongside the real bash.
func fakeBin(t *testing.T, scripts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bash, ok := executor.New(nil, nil).Which("bash")
	if !ok {
		t.Skip("bash not available")
	}
	if err := os.Symlink(bash, filepath.Join(dir, "bash")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return dir
}

// Every catalogue item installs, updates and uninstalls on both families
// without error, asking for the password at most once.
func TestInstallUninstall_EveryItemAtMostOnePrompt(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CARGO_HOME", "")
	// appimagetool needs its release API; served locally below.
	asset := amd64Asset(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"assets":[{"name":%q,"digest":"sha256:%s"}]}`,
			asset, strings.Repeat("0", 64))
	}))
	defer srv.Close()
	withGitHub(t, srv.URL)
	// The DryRun executor runs no package-manager simulation; the removal
	// check itself is covered with a fake dnf and apt-get in remove_test.go.
	origCheck := checkRemoval
	checkRemoval = func(context.Context, *executor.Executor, string, ...string) error { return nil }
	t.Cleanup(func() { checkRemoval = origCheck })

	for _, family := range []string{distro.Debian, distro.Fedora} {
		for _, p := range Catalogue {
			for op, run := range map[string]func(*executor.Executor, *bytes.Buffer) error{
				"install": func(exe *executor.Executor, buf *bytes.Buffer) error {
					return installFor(context.Background(), exe, buf, p, family)
				},
				"update": func(exe *executor.Executor, buf *bytes.Buffer) error {
					return updateFor(context.Background(), exe, buf, p, family)
				},
				"uninstall": func(exe *executor.Executor, buf *bytes.Buffer) error {
					return uninstallFor(context.Background(), exe, buf, p, family)
				},
			} {
				var buf bytes.Buffer
				err := run(dryRun(&buf, "go", "wails3", "cargo", "pipx"), &buf)
				// appimagetool's install/update can't pass the checksum gate
				// under DryRun (nothing is downloaded) — and must stop before
				// root.
				switch {
				case p.ID == "appimagetool" && op != "uninstall":
					if err == nil || !strings.Contains(err.Error(), "integrity") {
						t.Errorf("%s %s: err = %v, want the integrity gate", family, op, err)
					}
				case err != nil:
					t.Errorf("%s %s %s: %v", family, p.ID, op, err)
				}
				n := strings.Count(buf.String(), "pkexec")
				if n > 1 {
					t.Errorf("%s %s %s: %d password prompts:\n%s", family, p.ID, op, n, buf.String())
				}
				if op == "uninstall" && family == distro.Fedora && removalPackagesFor(t.Context(), nil, p.ID, family) != nil && n != 1 {
					t.Errorf("%s %s %s: the removal didn't reach its root step:\n%s", family, p.ID, op, buf.String())
				}
			}
		}
	}
}

func TestInstallFor_UnsupportedFamily(t *testing.T) {
	var buf bytes.Buffer
	for _, id := range []string{"git", "gh", "docker"} {
		p := Prereq{ID: id, Name: id}
		if err := installFor(context.Background(), dryRun(&buf), &buf, p, distro.Unknown); err == nil {
			t.Errorf("%s: install on an unknown family must fail", id)
		}
	}
	if err := installFor(context.Background(), dryRun(&buf), &buf, Prereq{ID: "nope", Name: "Nope"}, distro.Debian); err == nil {
		t.Error("an unknown prerequisite must fail")
	}
	if err := uninstallFor(context.Background(), dryRun(&buf), &buf, Prereq{ID: "nope", Name: "Nope"}, distro.Debian); err == nil {
		t.Error("an unknown prerequisite must fail")
	}
	if err := updateFor(context.Background(), dryRun(&buf), &buf, Prereq{ID: "nope", Name: "Nope"}, distro.Debian); err == nil {
		t.Error("an unknown prerequisite must fail")
	}
	if err := updateFor(context.Background(), dryRun(&buf), &buf, Prereq{ID: "git", Name: "Git"}, distro.Unknown); err == nil {
		t.Error("update on an unknown family must fail")
	}
}

// Updating a package item only upgrades its own packages, never installs
// new ones; on Debian the index refresh shares the same password prompt.
func TestUpdateFor_UpgradesOnlyTheItemPackages(t *testing.T) {
	gtk := Prereq{ID: "gtk4dev", Name: "GTK4 Dev Headers"}
	var deb bytes.Buffer
	if err := updateFor(context.Background(), dryRun(&deb), &deb, gtk, distro.Debian); err != nil {
		t.Fatal(err)
	}
	if out := deb.String(); !strings.Contains(out, "'install' '--only-upgrade' '-y' '--' 'libgtk-4-dev'") || strings.Count(out, "pkexec") != 1 {
		t.Errorf("debian update:\n%s", out)
	}
	var fed bytes.Buffer
	if err := updateFor(context.Background(), dryRun(&fed), &fed, gtk, distro.Fedora); err != nil {
		t.Fatal(err)
	}
	if out := fed.String(); !strings.Contains(out, "dnf upgrade -y -- gtk4-devel") {
		t.Errorf("fedora update:\n%s", out)
	}
}

// Node.js updates through nvm with no privilege; the script is valid bash.
func TestUpdateNode(t *testing.T) {
	var buf bytes.Buffer
	if err := updateFor(context.Background(), dryRun(&buf), &buf, Prereq{ID: "node", Name: "Node.js"}, distro.Debian); err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); strings.Contains(out, "pkexec") || !strings.Contains(out, "--reinstall-packages-from") {
		t.Errorf("node update:\n%s", out)
	}
	if out, err := exec.CommandContext(t.Context(), "bash", "-n", "-c", nodeUpdateScript).CombinedOutput(); err != nil {
		t.Fatalf("nodeUpdateScript: %v\n%s", err, out)
	}
}

// Every requirement exists, and every Catalogue item comes after the
// Catalogue items it requires.
func TestCatalogue_RequirementsComeFirst(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Catalogue {
		for _, req := range p.Requires {
			if _, external := externalRequirements[req]; external {
				continue
			}
			if !seen[req] {
				t.Errorf("%s requires %q, which is not listed before it", p.ID, req)
			}
		}
		seen[p.ID] = true
	}
}

// Missing requirements are reported by label: Catalogue items by Name,
// external ones by their label.
func TestMissingRequirements(t *testing.T) {
	var buf bytes.Buffer
	node := Prereq{ID: "node", Name: "Node.js", Requires: []string{"curl"}}
	wails := Prereq{ID: "wails3", Name: "Wails3 CLI", Requires: []string{"go"}}
	ctx := context.Background()
	if got := MissingRequirements(ctx, dryRun(&buf), node, map[string]bool{}); !slices.Equal(got, []string{"Curl"}) {
		t.Errorf("node without curl: %v", got)
	}
	if got := MissingRequirements(ctx, dryRun(&buf), node, map[string]bool{"Curl": true}); len(got) != 0 {
		t.Errorf("node with curl: %v", got)
	}
	if got := MissingRequirements(ctx, dryRun(&buf), wails, nil); !slices.Equal(got, []string{"Go (Linguagens e SDKs)"}) {
		t.Errorf("wails3 without go: %v", got)
	}
	if got := MissingRequirements(ctx, dryRun(&buf, "go"), wails, nil); len(got) != 0 {
		t.Errorf("wails3 with go: %v", got)
	}
}

// Docker: engine, service and group in one batch; the group step only
// when the user isn't in it yet.
func TestInstallDocker_OneBatch(t *testing.T) {
	var buf bytes.Buffer
	if err := installDocker(context.Background(), dryRun(&buf), &buf, distro.Debian); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"'docker.io'", "/systemctl' 'enable' '--now' 'docker'"} {
		if !strings.Contains(out, want) {
			t.Errorf("batch missing %s:\n%s", want, out)
		}
	}
	if strings.Count(out, "pkexec") != 1 {
		t.Errorf("want one prompt:\n%s", out)
	}
}

// isInstalled answers from what's on PATH (and pkg-config/dpkg/rpm for
// the packages without a command).
func TestIsInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	gobin := t.TempDir()
	if err := os.WriteFile(filepath.Join(gobin, "wails3"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, map[string]string{
		"git":         "",
		"ninja-build": "",
		"pkg-config":  `[ "$2" = gtk4 ]`,
		"dpkg":        `[ "$2" = libfuse2t64 ]`,
		"go":          `[ "$2" = GOBIN ] && echo '` + gobin + `'`,
	})
	exe := executor.New(nil, nil)

	want := map[string]bool{
		"git": true, "ninja": true, "gtk4dev": true, "wails3": true, "libfuse2": distro.Detect() != distro.Fedora,
		"curl": false, "gtk3dev": false, "webkitgtk6dev": false, "docker": false, "node": false, "unknown-id": false,
	}
	for id, installed := range want {
		if got := isInstalled(context.Background(), exe, id); got != installed {
			t.Errorf("isInstalled(%s) = %v, want %v", id, got, installed)
		}
	}

	// node: detected through nvm, not the process PATH.
	if err := os.MkdirAll(filepath.Join(home, ".nvm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".nvm", "nvm.sh"), []byte("node() { :; }\nnpm() { :; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isInstalled(context.Background(), exe, "node") {
		t.Error("node via nvm not detected")
	}
}

// InstalledMap reports every catalogue item, keyed by name.
func TestInstalledMap(t *testing.T) {
	fakeBin(t, map[string]string{"git": ""})
	t.Setenv("HOME", t.TempDir())
	m := InstalledMap(context.Background(), executor.New(nil, nil))
	if len(m) != len(Catalogue) || !m["Git"] || m["Curl"] {
		t.Errorf("InstalledMap = %v", m)
	}
}

func TestGoBinDir(t *testing.T) {
	fakeBin(t, map[string]string{"go": `[ "$2" = GOPATH ] && echo /home/u/go`})
	if got := goBinDir(context.Background(), executor.New(nil, nil)); got != "/home/u/go/bin" {
		t.Errorf("goBinDir = %q, want GOPATH/bin when GOBIN is empty", got)
	}
}

func TestUninstallWails3(t *testing.T) {
	gobin := t.TempDir()
	bin := filepath.Join(gobin, "wails3")
	if err := os.WriteFile(bin, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, map[string]string{"go": `[ "$2" = GOBIN ] && echo '` + gobin + `'`})
	if err := uninstallWails3(context.Background(), executor.New(nil, nil)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bin); !os.IsNotExist(err) {
		t.Error("wails3 not removed")
	}
}

func TestInstallWails3_NeedsGo(t *testing.T) {
	var buf bytes.Buffer
	if err := installWails3(context.Background(), dryRun(&buf), &buf); err == nil || !strings.Contains(err.Error(), "go não encontrado") {
		t.Errorf("err = %v", err)
	}
}

func TestUninstallNode_RemovesNVMDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".nvm", "versions"), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := uninstallNode(&buf); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".nvm")); !os.IsNotExist(err) {
		t.Error("~/.nvm not removed")
	}
}

func withGitHub(t *testing.T, base string) {
	t.Helper()
	origAPI, origDL := githubAPIBase, githubDownloadBase
	githubAPIBase, githubDownloadBase = base, base
	t.Cleanup(func() { githubAPIBase, githubDownloadBase = origAPI, origDL })
}

// amd64Asset sets the architecture to amd64 for the test and returns the
// appimagetool asset name for it.
func amd64Asset(t *testing.T) string {
	t.Helper()
	old := goarch
	t.Cleanup(func() { goarch = old })
	goarch = "amd64"
	return "appimagetool-x86_64.AppImage"
}

// Only amd64 and arm64 have an appimagetool; any other architecture fails
// before anything is downloaded or run with privileges.
func TestInstallAppImageTool_UnsupportedArchitecture(t *testing.T) {
	amd64Asset(t)
	if got, err := appImageToolArch(); err != nil || got != "x86_64" {
		t.Errorf("amd64: %q, %v", got, err)
	}
	goarch = "arm64"
	if got, err := appImageToolArch(); err != nil || got != "aarch64" {
		t.Errorf("arm64: %q, %v", got, err)
	}
	goarch = "ppc64le"
	var buf bytes.Buffer
	err := installAppImageTool(context.Background(), executor.New(&buf, &buf), &buf, executor.Options{Stdout: &buf, Stderr: &buf})
	if err == nil || !strings.Contains(err.Error(), "ppc64le") {
		t.Errorf("err = %v, want an architecture error", err)
	}
	if buf.Len() != 0 {
		t.Errorf("the install went on:\n%s", buf.String())
	}
}

func TestAppImageToolChecksum(t *testing.T) {
	asset := amd64Asset(t)
	for _, tc := range []struct {
		name, body string
		status     int
		want       string
		errSub     string
	}{
		{"ok", fmt.Sprintf(`{"assets":[{"name":%q,"digest":"sha256:abc"}]}`, asset), 200, "abc", ""},
		{"missing", `{"assets":[{"name":"other","digest":"sha256:abc"}]}`, 200, "", "not found"},
		{"bad digest", fmt.Sprintf(`{"assets":[{"name":%q,"digest":"md5:abc"}]}`, asset), 200, "", "digest"},
		{"http error", `{}`, 500, "", "status 500"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/releases/tags/"+appImageToolVersion) {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			withGitHub(t, srv.URL)
			got, err := appImageToolChecksum(context.Background(), asset)
			if tc.errSub != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errSub) {
					t.Fatalf("err = %v, want %q", err, tc.errSub)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

// Zizmor and Lychee are found on PATH or where pipx and cargo put them.
func TestIsInstalled_LintTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CARGO_HOME", "")
	fakeBin(t, nil)
	exe := executor.New(nil, nil)
	for _, id := range []string{"zizmor", "lychee"} {
		if isInstalled(context.Background(), exe, id) {
			t.Errorf("%s installed in an empty HOME", id)
		}
	}
	for _, f := range []string{filepath.Join(home, ".local", "bin", "zizmor"), filepath.Join(home, ".cargo", "bin", "lychee")} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"zizmor", "lychee"} {
		if !isInstalled(context.Background(), exe, id) {
			t.Errorf("%s not detected", id)
		}
	}
}

// Lychee builds the pinned version with rustup's cargo, which needs no
// PATH entry, on two jobs; without cargo it stops before anything runs.
func TestInstallLychee(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CARGO_HOME", "")
	var buf bytes.Buffer
	if err := installCargoTool(context.Background(), dryRun(&buf), &buf, cargoTools["lychee"]); err == nil || !strings.Contains(err.Error(), "cargo não encontrado") {
		t.Errorf("without cargo: err = %v", err)
	}
	lychee := Prereq{ID: "lychee", Name: "Lychee", Requires: []string{"cargo"}}
	if got := MissingRequirements(context.Background(), dryRun(&buf), lychee, nil); !slices.Equal(got, []string{"Rust (Linguagens e SDKs)"}) {
		t.Errorf("lychee without cargo: %v", got)
	}
	cargo := filepath.Join(home, ".cargo", "bin", "cargo")
	if err := os.MkdirAll(filepath.Dir(cargo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cargo, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := MissingRequirements(context.Background(), dryRun(&buf), lychee, nil); len(got) != 0 {
		t.Errorf("lychee with cargo: %v", got)
	}
	buf.Reset()
	if err := installCargoTool(context.Background(), dryRun(&buf), &buf, cargoTools["lychee"]); err != nil {
		t.Fatal(err)
	}
	if want := "/.cargo/bin/cargo [install --locked -j 2 lychee@" + lycheeVersion + "]"; !strings.Contains(buf.String(), want) || strings.Contains(buf.String(), "pkexec") {
		t.Errorf("run = %s, want %s without a password", buf.String(), want)
	}
}

// Zizmor installs the pinned version with pipx, adding the pipx package
// (one password prompt) only when pipx is missing.
func TestInstallZizmor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, present := range []bool{true, false} {
		var buf bytes.Buffer
		exe := dryRun(&buf)
		if present {
			exe = dryRun(&buf, "pipx")
		}
		if err := installZizmor(context.Background(), exe, &buf, distro.Debian); err != nil {
			t.Fatal(err)
		}
		out := buf.String()
		if !strings.Contains(out, "pipx [install --force zizmor=="+zizmorVersion+"]") {
			t.Errorf("pipx present=%v: %s", present, out)
		}
		if prompts := strings.Count(out, "pkexec"); (prompts == 1) == present || prompts > 1 {
			t.Errorf("pipx present=%v: %d password prompts:\n%s", present, prompts, out)
		}
	}
}

// Every Go tool installs its pinned package with go install and is found
// in Go's binary folder; uninstalling removes only its command.
func TestGoTools(t *testing.T) {
	gobin := t.TempDir()
	fakeBin(t, map[string]string{"go": `[ "$2" = GOBIN ] && echo '` + gobin + `'`})
	exe := executor.New(nil, nil)
	for id, tool := range goTools {
		if !strings.HasSuffix(tool.pkg, "/"+tool.bin) || !strings.HasPrefix(tool.version, "v") {
			t.Errorf("%s: package %s, version %s", id, tool.pkg, tool.version)
		}
		if !slices.ContainsFunc(Catalogue, func(p Prereq) bool { return p.ID == id && slices.Equal(p.Requires, []string{"go"}) }) {
			t.Errorf("%s is not a catalogue item requiring Go", id)
		}
		if isInstalled(context.Background(), exe, id) {
			t.Errorf("%s installed before the file exists", id)
		}
		bin := filepath.Join(gobin, tool.bin)
		if err := os.WriteFile(bin, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		if !isInstalled(context.Background(), exe, id) {
			t.Errorf("%s not detected in Go's binary folder", id)
		}
		if err := uninstallGoTool(context.Background(), exe, tool); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(bin); !os.IsNotExist(err) {
			t.Errorf("%s not removed", id)
		}
	}
	var buf bytes.Buffer
	if err := installGoTool(context.Background(), dryRun(&buf, "go"), &buf, goTools["actionlint"]); err != nil {
		t.Fatal(err)
	}
	if want := "go [install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12]"; !strings.Contains(buf.String(), want) || strings.Contains(buf.String(), "pkexec") {
		t.Errorf("run = %s, want %s without a password", buf.String(), want)
	}
	if err := installGoTool(context.Background(), dryRun(&buf), &buf, goTools["shfmt"]); err == nil {
		t.Error("installed without Go")
	}
}

// Every Rust tool is a catalogue item requiring cargo.
func TestCargoTools_RequireCargo(t *testing.T) {
	for id := range cargoTools {
		if !slices.ContainsFunc(Catalogue, func(p Prereq) bool { return p.ID == id && slices.Equal(p.Requires, []string{"cargo"}) }) {
			t.Errorf("%s is not a catalogue item requiring cargo", id)
		}
	}
}

// The distro packages of ShellCheck, Jq and Xmllint; Fedora's xmllint
// comes with libxml2, which an uninstall keeps.
func TestLintToolPackages(t *testing.T) {
	cases := map[string][2]string{"shellcheck": {"shellcheck", "ShellCheck"}, "jq": {"jq", "jq"}, "xmllint": {"libxml2-utils", "libxml2"}}
	for id, want := range cases {
		for i, family := range []string{distro.Debian, distro.Fedora} {
			if got := packagesFor(t.Context(), nil, id, family); !slices.Equal(got, []string{want[i]}) {
				t.Errorf("packagesFor(%s, %s) = %v", id, family, got)
			}
		}
	}
	if got := removalPackagesFor(t.Context(), nil, "xmllint", distro.Fedora); got != nil {
		t.Errorf("Fedora xmllint removal = %v, want nothing", got)
	}
	var buf bytes.Buffer
	if err := uninstallFor(t.Context(), dryRun(&buf), &buf, Prereq{ID: "xmllint", Name: "Xmllint"}, distro.Fedora); err != nil || strings.Contains(buf.String(), "pkexec") {
		t.Errorf("Fedora xmllint uninstall: err = %v\n%s", err, buf.String())
	}
}
