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
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
)

// sandbox points HOME and XDG_CONFIG_HOME at temporary folders and puts a
// folder of fake commands first on PATH. It returns the home and the bin
// folder.
func sandbox(t *testing.T) (home, bin string) {
	t.Helper()
	home = t.TempDir()
	bin = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	writeScript(t, filepath.Join(bin, "update-desktop-database"), "exit 0")
	return home, bin
}

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func sumOf(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// fakeCurl makes curl copy src to its -o argument and log the URL.
func fakeCurl(t *testing.T, bin, src string) (logPath string) {
	t.Helper()
	logPath = filepath.Join(t.TempDir(), "curl.log")
	writeScript(t, filepath.Join(bin, "curl"), `out=""; url=""
while [ $# -gt 0 ]; do
  case "$1" in -o) out="$2"; shift 2 ;; http*) url="$1"; shift ;; *) shift ;; esac
done
printf '%s\n' "$url" >> "`+logPath+`"
cp "`+src+`" "$out"`)
	return logPath
}

// fakeBlenderScript is a Blender that reports version and installs
// extensions by creating their folders, unless FAIL_EXTENSIONS is set.
func fakeBlenderScript(version string) string {
	ser := series(version)
	return `if [ "$1" = "--version" ]; then echo "Blender ` + version + `"; echo "	build date: 2026-12-08"; exit 0; fi
printf '%s\n' "$*" >> "$HOME/blender-calls.log"
[ -n "$FAIL_EXTENSIONS" ] && exit 1
for last; do :; done
IFS=,
for id in $last; do mkdir -p "$XDG_CONFIG_HOME/blender/` + ser + `/extensions/blender_org/$id"; done`
}

// fakeBlenderTarball makes curl return a stand-in archive and tar extract
// a Blender of version into its -C folder.
func fakeBlenderTarball(t *testing.T, bin, version string) (archive []byte, curlLog string) {
	t.Helper()
	tpl := t.TempDir()
	writeScript(t, filepath.Join(tpl, "blender"), fakeBlenderScript(version))
	writeFile(t, filepath.Join(tpl, "blender.svg"), "<svg/>")
	writeFile(t, filepath.Join(tpl, "blender.desktop"), "[Desktop Entry]\nName=Blender\nGenericName[pt_BR]=Modelador 3D\nExec=blender %f\nIcon=blender\nType=Application\n")
	archive = []byte("stand-in for blender-" + version + "-linux-x64.tar.xz")
	src := filepath.Join(t.TempDir(), "archive")
	if err := os.WriteFile(src, archive, 0o644); err != nil {
		t.Fatal(err)
	}
	curlLog = fakeCurl(t, bin, src)
	writeScript(t, filepath.Join(bin, "tar"), `dir=""
while [ $# -gt 0 ]; do case "$1" in -C) dir="$2"; shift 2 ;; *) shift ;; esac; done
cp -R "`+tpl+`/." "$dir/"`)
	return archive, curlLog
}

// blenderServer serves a release folder with Blender 5.2, 5.3 (5.3.0 and
// 5.3.1) and 5.4 without a Linux build yet.
func blenderServer(t *testing.T, sum string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`<a href="Blender5.2/">Blender5.2/</a><a href="Blender5.3/">Blender5.3/</a><a href="Blender5.4/">Blender5.4/</a><a href="BlenderBenchmark2.0/">b</a>`))
	})
	mux.HandleFunc("/Blender5.4/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<a href="blender-5.4.0-windows-x64.zip">x</a>`))
	})
	mux.HandleFunc("/Blender5.3/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<a href="blender-5.3.0-linux-x64.tar.xz">a</a><a href="blender-5.3.1-linux-x64.tar.xz">b</a><a href="blender-5.3.1-macos-arm64.dmg">c</a>`))
	})
	mux.HandleFunc("/Blender5.3/blender-5.3.1.sha256", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 64) + "  blender-5.3.1-macos-arm64.dmg\n" + sum + "  blender-5.3.1-linux-x64.tar.xz\n"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	old := blenderReleaseBase
	blenderReleaseBase = srv.URL
	t.Cleanup(func() { blenderReleaseBase = old })
}

func runner(buf *bytes.Buffer) *executor.Executor {
	return executor.New(buf, buf)
}

func TestLatestBlender(t *testing.T) {
	sum := strings.Repeat("b", 64)
	blenderServer(t, sum)
	rel, err := LatestBlender(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "5.3.1" || rel.FileName != "blender-5.3.1-linux-x64.tar.xz" || rel.SHA256 != sum ||
		rel.URL != blenderReleaseBase+"/Blender5.3/blender-5.3.1-linux-x64.tar.xz" {
		t.Errorf("got %+v", rel)
	}
}

func TestLatestBlender_NoChecksum(t *testing.T) {
	blenderServer(t, "not-a-checksum")
	if _, err := LatestBlender(t.Context()); err == nil || !strings.Contains(err.Error(), "no SHA-256") {
		t.Errorf("got %v, want a missing SHA-256 error", err)
	}
}

func TestInstallBlender(t *testing.T) {
	home, bin := sandbox(t)
	archive, curlLog := fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, sumOf(archive))

	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if got := readFile(t, curlLog); !strings.Contains(got, "/Blender5.3/blender-5.3.1-linux-x64.tar.xz") {
		t.Errorf("curl URL = %q", got)
	}
	if v, ok := BlenderVersion(t.Context(), runner(&buf), home); !ok || v != "5.3.1" {
		t.Errorf("BlenderVersion = %q, %v", v, ok)
	}
	if missing := MissingBlenderExtensions(home, "5.3.1"); len(missing) != 0 {
		t.Errorf("missing extensions %v\n%s", missing, buf.String())
	}
	calls := readFile(t, filepath.Join(home, "blender-calls.log"))
	if !strings.Contains(calls, "--online-mode --command extension install --sync --enable print3d_toolbox,ThreeMF_io") {
		t.Errorf("blender calls = %q", calls)
	}

	desktop := readFile(t, filepath.Join(home, ".local", "share", "applications", blenderDesktopFile))
	dir := BlenderDir(home)
	for _, want := range []string{
		"Exec=" + filepath.Join(dir, "blender") + " %f\n",
		"TryExec=" + filepath.Join(dir, "blender") + "\n",
		"Icon=" + filepath.Join(dir, "blender.svg") + "\n",
		"GenericName[pt_BR]=Modelador 3D\n",
	} {
		if !strings.Contains(desktop, want) {
			t.Errorf("desktop entry lacks %q:\n%s", want, desktop)
		}
	}
	if target, err := os.Readlink(filepath.Join(home, ".local", "bin", "blender")); err != nil || target != BlenderBinary(home) {
		t.Errorf("launcher -> %q, %v", target, err)
	}
	if entries, _ := os.ReadDir(dataDir(home)); len(entries) != 1 {
		t.Errorf("leftovers in %s: %v", dataDir(home), entries)
	}
}

func TestInstallBlender_BadChecksumKeepsPrevious(t *testing.T) {
	home, bin := sandbox(t)
	fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, strings.Repeat("c", 64))
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.2.0"))

	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("got %v, want an integrity error", err)
	}
	if v, ok := BlenderVersion(t.Context(), runner(&buf), home); !ok || v != "5.2.0" {
		t.Errorf("previous install replaced: %q, %v", v, ok)
	}
}

func TestInstallBlender_CarriesPreferencesToNewSeries(t *testing.T) {
	home, bin := sandbox(t)
	archive, _ := fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, sumOf(archive))
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.2.6"))
	prefs := filepath.Join(home, ".config", "blender", "5.2", "config", "userpref.blend")
	writeFile(t, prefs, "prefs")

	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if got := readFile(t, filepath.Join(home, ".config", "blender", "5.3", "config", "userpref.blend")); got != "prefs" {
		t.Errorf("carried preferences = %q", got)
	}
	if !exists(prefs) {
		t.Error("the previous series' preferences were removed")
	}
}

func TestInstallBlender_ExistingSeriesPreferencesUntouched(t *testing.T) {
	home, bin := sandbox(t)
	archive, _ := fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, sumOf(archive))
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.2.6"))
	writeFile(t, filepath.Join(home, ".config", "blender", "5.2", "config", "userpref.blend"), "old")
	current := filepath.Join(home, ".config", "blender", "5.3", "config", "userpref.blend")
	writeFile(t, current, "current")

	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, current); got != "current" {
		t.Errorf("preferences of the new series overwritten: %q", got)
	}
}

func TestInstallBlender_ExtensionFailureWarns(t *testing.T) {
	home, bin := sandbox(t)
	archive, _ := fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, sumOf(archive))
	t.Setenv("FAIL_EXTENSIONS", "1")

	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatalf("an extension failure must not fail the install: %v", err)
	}
	if !strings.Contains(buf.String(), "print3d_toolbox, ThreeMF_io") {
		t.Errorf("no warning naming the extensions:\n%s", buf.String())
	}
	if len(MissingBlenderExtensions(home, "5.3.1")) != 2 {
		t.Error("extensions reported as installed")
	}
}

func TestUpdateBlender_UpToDateInstallsOnlyMissingExtensions(t *testing.T) {
	home, bin := sandbox(t)
	_, curlLog := fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, strings.Repeat("d", 64))
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.3.1"))
	if err := os.MkdirAll(filepath.Join(home, ".config", "blender", "5.3", "extensions", "blender_org", "print3d_toolbox"), 0o755); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := UpdateBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	if exists(curlLog) {
		t.Error("an up-to-date Blender was downloaded again")
	}
	calls := readFile(t, filepath.Join(home, "blender-calls.log"))
	if !strings.HasSuffix(strings.TrimSpace(calls), "--enable ThreeMF_io") {
		t.Errorf("blender calls = %q", calls)
	}
	if !strings.Contains(buf.String(), "5.3.1") {
		t.Errorf("no up-to-date message:\n%s", buf.String())
	}
}

func TestUpdateBlender_AllExtensionsPresentRunsNothing(t *testing.T) {
	home, bin := sandbox(t)
	fakeBlenderTarball(t, bin, "5.3.1")
	blenderServer(t, strings.Repeat("d", 64))
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.3.1"))
	for _, id := range BlenderExtensions {
		if err := os.MkdirAll(filepath.Join(home, ".config", "blender", "5.3", "extensions", "blender_org", id), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := UpdateBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(home, "blender-calls.log")) {
		t.Error("blender ran although every extension is installed")
	}
}

func TestUninstallBlender(t *testing.T) {
	home, _ := sandbox(t)
	writeScript(t, BlenderBinary(home), fakeBlenderScript("5.3.1"))
	desktop := filepath.Join(home, ".local", "share", "applications", blenderDesktopFile)
	writeFile(t, desktop, "[Desktop Entry]\n")
	launcher := filepath.Join(home, ".local", "bin", "blender")
	if err := os.MkdirAll(filepath.Dir(launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(BlenderBinary(home), launcher); err != nil {
		t.Fatal(err)
	}
	prefs := filepath.Join(home, ".config", "blender", "5.3", "config", "userpref.blend")
	writeFile(t, prefs, "prefs")

	var buf bytes.Buffer
	if err := UninstallBlender(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{BlenderDir(home), desktop, launcher} {
		if exists(p) {
			t.Errorf("%s left behind", p)
		}
	}
	if !exists(prefs) {
		t.Error("preferences removed")
	}
}

func TestLinkLauncher_KeepsForeignFile(t *testing.T) {
	home, _ := sandbox(t)
	own := filepath.Join(home, "own")
	path := filepath.Join(home, ".local", "bin", "blender")
	writeScript(t, path, "echo distro blender")

	var buf bytes.Buffer
	linkLauncher(&buf, home, "blender", filepath.Join(own, "blender"), own)
	if got := readFile(t, path); !strings.Contains(got, "distro blender") {
		t.Errorf("foreign launcher replaced: %q", got)
	}
	if !strings.Contains(buf.String(), path) {
		t.Errorf("no warning: %q", buf.String())
	}
	removeLauncher(home, "blender", own)
	if !exists(path) {
		t.Error("removeLauncher removed a foreign file")
	}
}

func TestRequireAMD64(t *testing.T) {
	old := goarch
	goarch = "arm64"
	t.Cleanup(func() { goarch = old })
	sandbox(t)
	var buf bytes.Buffer
	if err := InstallBlender(t.Context(), runner(&buf), &buf); err == nil || !strings.Contains(err.Error(), "arm64") {
		t.Errorf("Blender: got %v", err)
	}
	if err := InstallCrealityPrint(t.Context(), runner(&buf), &buf); err == nil || !strings.Contains(err.Error(), "arm64") {
		t.Errorf("CrealityPrint: got %v", err)
	}
}

func TestDesktopExec(t *testing.T) {
	for in, want := range map[string]string{
		"/home/ana/.local/share/perci82/blender/blender": "/home/ana/.local/share/perci82/blender/blender",
		"/home/ana silva/b": `"/home/ana silva/b"`,
		`/home/a$b/c"d`:     `"/home/a\$b/c\"d"`,
	} {
		if got := desktopExec(in); got != want {
			t.Errorf("desktopExec(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBlenderDesktopEntry_Fallback(t *testing.T) {
	dir := t.TempDir()
	got := blenderDesktopEntry(dir)
	if !strings.HasPrefix(got, "[Desktop Entry]\n") || !strings.Contains(got, "Exec="+filepath.Join(dir, "blender")+" %f") {
		t.Errorf("fallback entry:\n%s", got)
	}
}

// crealityServer serves rel as GitHub's latest-release answer.
func crealityServer(t *testing.T, rel ghRelease) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(rel)
	}))
	t.Cleanup(srv.Close)
	old := crealityLatestAPI
	crealityLatestAPI = srv.URL
	t.Cleanup(func() { crealityLatestAPI = old })
}

func crealityRelease(sum string) ghRelease {
	return ghRelease{TagName: "v7.3.3", Assets: []ghAsset{
		{Name: "CrealityPrint-V7.3.3.6461-x86_64-Release.AppImage", URL: "https://example.invalid/6461", Digest: "sha256:" + strings.Repeat("1", 64)},
		{Name: "CrealityPrint-V7.3.3.6465-x86_64-Release.AppImage", URL: "https://example.invalid/6465", Digest: "sha256:" + sum},
		{Name: "CrealityPrint-V7.3.3.6470-x86_64-Release.AppImage", URL: "https://example.invalid/nodigest"},
		{Name: "CrealityPrint-ubuntu2404-V7.3.3.6499-x86_64-Release.AppImage", URL: "https://example.invalid/distro", Digest: "sha256:" + strings.Repeat("2", 64)},
		{Name: "CrealityPrint-Linux-flatpak_V7.3.3-Release_x86_64.flatpak", URL: "https://example.invalid/flatpak", Digest: "sha256:" + strings.Repeat("3", 64)},
	}}
}

func TestLatestCrealityPrint(t *testing.T) {
	sum := strings.Repeat("e", 64)
	crealityServer(t, crealityRelease(sum))
	rel, err := LatestCrealityPrint(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "7.3.3.6465" || rel.URL != "https://example.invalid/6465" || rel.SHA256 != sum {
		t.Errorf("got %+v", rel)
	}
}

func TestLatestCrealityPrint_Refusals(t *testing.T) {
	pre := crealityRelease(strings.Repeat("e", 64))
	pre.Prerelease = true
	crealityServer(t, pre)
	if _, err := LatestCrealityPrint(t.Context()); err == nil {
		t.Error("a pre-release was accepted")
	}
	crealityServer(t, ghRelease{TagName: "v7.3.3", Assets: []ghAsset{
		{Name: "CrealityPrint-V7.3.3.6465-x86_64-Release.AppImage", URL: "http://example.invalid/x", Digest: "sha256:" + strings.Repeat("e", 64)},
	}})
	if _, err := LatestCrealityPrint(t.Context()); err == nil {
		t.Error("an AppImage over plain HTTP was accepted")
	}
}

// fakeAppImage is an AppImage that extracts its icon on --appimage-extract.
const fakeAppImage = `#!/bin/sh
if [ "$1" = "--appimage-extract" ]; then mkdir -p squashfs-root && printf 'PNG' > "squashfs-root/$2"; fi`

func TestInstallCrealityPrint(t *testing.T) {
	home, bin := sandbox(t)
	old := detectFamily
	detectFamily = func() string { return distro.Fedora }
	t.Cleanup(func() { detectFamily = old })
	writeScript(t, filepath.Join(bin, "rpm"), "exit 0")
	src := filepath.Join(t.TempDir(), "app")
	if err := os.WriteFile(src, []byte(fakeAppImage), 0o644); err != nil {
		t.Fatal(err)
	}
	curlLog := fakeCurl(t, bin, src)
	crealityServer(t, crealityRelease(sumOf([]byte(fakeAppImage))))
	dir := CrealityPrintDir(home)
	previous := filepath.Join(dir, "CrealityPrint-V7.3.2.6412-x86_64-Release.AppImage")
	writeScript(t, previous, "exit 0")

	var buf bytes.Buffer
	if err := InstallCrealityPrint(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if got := readFile(t, curlLog); strings.TrimSpace(got) != "https://example.invalid/6465" {
		t.Errorf("curl URL = %q", got)
	}
	appImage := filepath.Join(dir, "CrealityPrint-V7.3.3.6465-x86_64-Release.AppImage")
	if v, ok := CrealityPrintVersion(home); !ok || v != "7.3.3.6465" {
		t.Errorf("CrealityPrintVersion = %q, %v", v, ok)
	}
	if exists(previous) {
		t.Error("the previous AppImage was kept")
	}
	if got := readFile(t, filepath.Join(dir, crealityIcon)); got != "PNG" {
		t.Errorf("icon = %q", got)
	}
	desktop := readFile(t, filepath.Join(home, ".local", "share", "applications", crealityDesktopFile))
	for _, want := range []string{"Exec=" + appImage + " %F\n", "Icon=" + filepath.Join(dir, crealityIcon) + "\n", "TryExec=" + appImage + "\n"} {
		if !strings.Contains(desktop, want) {
			t.Errorf("desktop entry lacks %q:\n%s", want, desktop)
		}
	}
	if target, err := os.Readlink(filepath.Join(home, ".local", "bin", CrealityPrintLauncher)); err != nil || target != appImage {
		t.Errorf("launcher -> %q, %v", target, err)
	}

	// Already the latest: nothing is downloaded again.
	if err := os.Remove(curlLog); err != nil {
		t.Fatal(err)
	}
	if err := UpdateCrealityPrint(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	if exists(curlLog) {
		t.Error("an up-to-date CrealityPrint was downloaded again")
	}

	if err := UninstallCrealityPrint(t.Context(), runner(&buf), &buf); err != nil {
		t.Fatal(err)
	}
	if exists(dir) || exists(filepath.Join(home, ".local", "bin", CrealityPrintLauncher)) ||
		exists(filepath.Join(home, ".local", "share", "applications", crealityDesktopFile)) {
		t.Error("uninstall left files behind")
	}
}

func TestInstallCrealityPrint_BadChecksum(t *testing.T) {
	home, bin := sandbox(t)
	old := detectFamily
	detectFamily = func() string { return distro.Fedora }
	t.Cleanup(func() { detectFamily = old })
	writeScript(t, filepath.Join(bin, "rpm"), "exit 0")
	src := filepath.Join(t.TempDir(), "app")
	if err := os.WriteFile(src, []byte(fakeAppImage), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeCurl(t, bin, src)
	crealityServer(t, crealityRelease(strings.Repeat("f", 64)))

	var buf bytes.Buffer
	if err := InstallCrealityPrint(t.Context(), runner(&buf), &buf); err == nil {
		t.Fatal("a file with the wrong checksum was installed")
	}
	if entries, _ := os.ReadDir(CrealityPrintDir(home)); len(entries) != 0 {
		t.Errorf("leftovers: %v", entries)
	}
}

func TestEnsureFUSE2(t *testing.T) {
	old := detectFamily
	t.Cleanup(func() { detectFamily = old })

	t.Run("debian missing installs libfuse2t64", func(t *testing.T) {
		detectFamily = func() string { return distro.Debian }
		var buf bytes.Buffer
		exe := &executor.Executor{DryRun: true, UsePolicyKit: true, Stdout: &buf, Stderr: &buf}
		if err := ensureFUSE2(t.Context(), exe, &buf); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "'install' '-y' '--' 'libfuse2t64'") {
			t.Errorf("output:\n%s", buf.String())
		}
	})
	t.Run("debian installed", func(t *testing.T) {
		_, bin := sandbox(t)
		detectFamily = func() string { return distro.Debian }
		writeScript(t, filepath.Join(bin, "dpkg-query"), "printf 'install ok installed'")
		var buf bytes.Buffer
		if err := ensureFUSE2(t.Context(), runner(&buf), &buf); err != nil {
			t.Fatal(err)
		}
		if buf.Len() != 0 {
			t.Errorf("output:\n%s", buf.String())
		}
	})
	t.Run("unknown family warns", func(t *testing.T) {
		detectFamily = func() string { return distro.Unknown }
		var buf bytes.Buffer
		if err := ensureFUSE2(t.Context(), runner(&buf), &buf); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "FUSE 2") {
			t.Errorf("output:\n%s", buf.String())
		}
	})
}
