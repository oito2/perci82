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

// Package agentcli installs and removes, for both Perci82 apps, the AI
// agent command-line tools (Claude Code, Gemini CLI) and the runtimes
// their tools need: Node.js through nvm, and uv. Everything goes into the
// user's home, with no password.
package agentcli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodeInstallScript_PinnedAndBounded(t *testing.T) {
	for _, want := range []string{"/nvm-sh/nvm/" + nvmVersion + "/install.sh", "--connect-timeout 10", "--max-time 600"} {
		if !strings.Contains(nodeInstallScript, want) {
			t.Errorf("script lacks %q", want)
		}
	}
	if strings.Contains(nodeInstallScript, "/HEAD/") {
		t.Error("nvm installer is not pinned")
	}
	if out, err := exec.CommandContext(t.Context(), "bash", "-n", "-c", nodeInstallScript).CombinedOutput(); err != nil {
		t.Fatalf("bash -n: %v\n%s", err, out)
	}
}

func TestUninstallNode_RemovesNVMLinesFromRC(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	block := "\n" + strings.Join(nvmRCLines, "\n") + "\n"
	bashrc := "alias ll='ls -l'\n" + block + "export EDITOR=vim\n"
	zshrc := "# zsh\n" + block
	for name, content := range map[string]string{".bashrc": bashrc, ".zshrc": zshrc} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := UninstallNode(&bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	gotB, _ := os.ReadFile(filepath.Join(home, ".bashrc"))
	if string(gotB) != "alias ll='ls -l'\nexport EDITOR=vim\n" {
		t.Errorf(".bashrc = %q", gotB)
	}
	gotZ, _ := os.ReadFile(filepath.Join(home, ".zshrc"))
	if strings.Contains(string(gotZ), "NVM_DIR") {
		t.Errorf(".zshrc = %q", gotZ)
	}
}

// nvm's installer runs only after its SHA-256 matches: a changed download
// stops the script before anything runs.
func TestNodeInstallScript_ChecksTheInstaller(t *testing.T) {
	home := t.TempDir()
	bin := t.TempDir()
	ran := filepath.Join(home, "ran")
	curl := "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = -o ] && { shift; out=$1; }; shift; done\nprintf 'touch %s\\n' '" + ran + "' > \"$out\"\n"
	if err := os.WriteFile(filepath.Join(bin, "curl"), []byte(curl), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", "-c", nodeInstallScript)
	cmd.Env = []string{"HOME=" + home, "PATH=" + bin + ":" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "checksum mismatch") {
		t.Errorf("a changed installer was accepted: %v\n%s", err, out)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Error("the changed installer ran")
	}
}

func TestUninstallNode_RemovesNVMDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".nvm", "versions"), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := UninstallNode(&buf); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".nvm")); !os.IsNotExist(err) {
		t.Error("~/.nvm not removed")
	}
}
