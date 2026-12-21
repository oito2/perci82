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

package agentcli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// isolate gives the test its own HOME (bash as the shell) and a PATH with
// only a fake-command folder and the system folders.
func isolate(t *testing.T) (home, bin string) {
	t.Helper()
	home = t.TempDir()
	bin = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	return home, bin
}

func script(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestInstallGemini_DryRun(t *testing.T) {
	isolate(t)
	var buf bytes.Buffer
	exe := &executor.Executor{DryRun: true, UsePolicyKit: true, Stdout: &buf, Stderr: &buf}
	if err := InstallGemini(t.Context(), exe, &buf); err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); !strings.Contains(out, geminiPackage) || strings.Contains(out, "pkexec") {
		t.Errorf("output:\n%s", out)
	}
}

// The Gemini CLI is installed only on a Node.js new enough for it.
func TestGeminiInstallScript(t *testing.T) {
	for _, tc := range []struct {
		node    string
		wantErr bool
	}{
		{"18.19.1", true},
		{"20.0.0", false},
		{"24.11.0", false},
	} {
		t.Run(tc.node, func(t *testing.T) {
			home, bin := isolate(t)
			npmLog := filepath.Join(home, "npm.log")
			script(t, filepath.Join(bin, "node"), "echo "+tc.node)
			script(t, filepath.Join(bin, "npm"), `printf '%s\n' "$*" > "`+npmLog+`"`)
			cmd := exec.CommandContext(t.Context(), "bash", "-c", geminiInstallScript, "--",
				geminiPackage, geminiNodeMajor, "no npm", "needs Node.js 20, found {version}")
			cmd.Env = os.Environ()
			out, err := cmd.CombinedOutput()
			_, statErr := os.Stat(npmLog)
			if tc.wantErr {
				if err == nil || !strings.Contains(string(out), "found "+tc.node) {
					t.Errorf("err = %v, output %q", err, out)
				}
				if statErr == nil {
					t.Error("npm ran on an old Node.js")
				}
				return
			}
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if got, _ := os.ReadFile(npmLog); strings.TrimSpace(string(got)) != "install -g "+geminiPackage {
				t.Errorf("npm args = %q", got)
			}
		})
	}
}

func TestGeminiInstallScript_NoNPM(t *testing.T) {
	isolate(t)
	cmd := exec.CommandContext(t.Context(), "bash", "-c", geminiInstallScript, "--", geminiPackage, geminiNodeMajor, "no npm here", "old")
	cmd.Env = append(os.Environ(), "PATH="+t.TempDir())
	cmd.Path = "/bin/bash"
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "no npm here") {
		t.Errorf("err = %v, output %q", err, out)
	}
}

// uvTarball returns a tar.gz laid out like the uv release and its SHA-256.
func uvTarball(t *testing.T) (path, sum string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range uvCommands {
		body := "#!/bin/sh\necho " + name + "\n"
		if err := tw.WriteHeader(&tar.Header{Name: uvArchive + "/" + name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(t.TempDir(), "uv.tar.gz")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(buf.Bytes())
	return path, hex.EncodeToString(s[:])
}

// fakeCurl makes curl copy src to its -o argument and log the URL.
func fakeCurl(t *testing.T, bin, src string) (logPath string) {
	t.Helper()
	logPath = filepath.Join(t.TempDir(), "curl.log")
	script(t, filepath.Join(bin, "curl"), `out=""; url=""
while [ $# -gt 0 ]; do
  case "$1" in -o) out="$2"; shift 2 ;; http*) url="$1"; shift ;; *) shift ;; esac
done
printf '%s\n' "$url" >> "`+logPath+`"
cp "`+src+`" "$out"`)
	return logPath
}

func withUV(t *testing.T, sum string) {
	t.Helper()
	oldSum, oldArch := uvSHA256, uvArch
	uvSHA256, uvArch = sum, "amd64"
	t.Cleanup(func() { uvSHA256, uvArch = oldSum, oldArch })
}

func TestInstallUV(t *testing.T) {
	home, bin := isolate(t)
	archive, sum := uvTarball(t)
	curlLog := fakeCurl(t, bin, archive)
	withUV(t, sum)

	var buf bytes.Buffer
	if err := InstallUV(t.Context(), executor.New(&buf, &buf), &buf); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if got, _ := os.ReadFile(curlLog); !strings.Contains(string(got), "/astral-sh/uv/releases/download/"+uvVersion+"/"+uvArchive+".tar.gz") {
		t.Errorf("curl URL = %q", got)
	}
	for _, name := range uvCommands {
		info, err := os.Stat(filepath.Join(home, ".local", "bin", name))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Errorf("%s: %v %v", name, info, err)
		}
	}
	if !UVInstalled(t.Context(), executor.New(&buf, &buf)) {
		t.Error("UVInstalled = false after installing")
	}
	if rc, _ := os.ReadFile(filepath.Join(home, ".bashrc")); !strings.Contains(string(rc), ".local/bin") {
		t.Error("~/.local/bin not added to PATH")
	}

	if err := UninstallUV(&buf); err != nil {
		t.Fatal(err)
	}
	for _, name := range uvCommands {
		if _, err := os.Lstat(filepath.Join(home, ".local", "bin", name)); !os.IsNotExist(err) {
			t.Errorf("%s left behind", name)
		}
	}
	if err := UninstallUV(&buf); err != nil {
		t.Errorf("uninstalling twice: %v", err)
	}
}

func TestInstallUV_BadChecksum(t *testing.T) {
	home, bin := isolate(t)
	archive, _ := uvTarball(t)
	fakeCurl(t, bin, archive)
	withUV(t, strings.Repeat("0", 64))

	var buf bytes.Buffer
	if err := InstallUV(t.Context(), executor.New(&buf, &buf), &buf); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".local", "bin", "uvx")); !os.IsNotExist(err) {
		t.Error("uvx installed from an archive that failed the check")
	}
}

func TestInstallUV_OtherArchitecture(t *testing.T) {
	isolate(t)
	withUV(t, uvSHA256)
	uvArch = "arm64"
	var buf bytes.Buffer
	if err := InstallUV(t.Context(), executor.New(&buf, &buf), &buf); err == nil || !strings.Contains(err.Error(), "arm64") {
		t.Errorf("got %v", err)
	}
}
