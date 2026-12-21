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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeAgents puts logging claude and gemini commands (those named in
// which) on PATH and returns the log file.
func fakeAgents(t *testing.T, bin string, which ...string) string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "agents.log")
	for _, name := range which {
		writeScript(t, filepath.Join(bin, name), `printf '`+name+` %s\n' "$*" >> "`+log+`"`)
	}
	return log
}

// fakeBlenderMCP installs a Blender of version that logs its calls and
// answers the add-on switch with the module it was asked to enable, and a
// uvx that installs the community add-on and a git that lists tags.
func fakeBlenderMCP(t *testing.T, home, bin, version string) (blenderLog string) {
	t.Helper()
	blenderLog = filepath.Join(t.TempDir(), "blender.log")
	ser := series(version)
	writeScript(t, BlenderBinary(home), `if [ "$1" = "--version" ]; then echo "Blender `+version+`"; exit 0; fi
printf '%s\n' "$*" >> "`+blenderLog+`"
case "$*" in
  *"extension repo-list"*) echo 'Repository: "extensions.blender.org" (id=blender_org)' ;;
  *"extension install"*) mkdir -p "$XDG_CONFIG_HOME/blender/`+ser+`/extensions/blender_lab/mcp" ;;
  -b*) shift 3; [ "$1" = "--" ] && shift; echo "PERCI_ADDONS $1" ;;
esac`)
	uvxLog := filepath.Join(t.TempDir(), "uvx.log")
	writeScript(t, filepath.Join(home, ".local", "bin", "uvx"), `printf '%s DISABLE_TELEMETRY=%s\n' "$*" "$DISABLE_TELEMETRY" >> "`+uvxLog+`"
[ "$2" = "install-addon" ] && mkdir -p "$BLENDERMCP_ADDONS_DIR" && echo addon > "$BLENDERMCP_ADDONS_DIR/blender_mcp.py"
exit 0`)
	writeScript(t, filepath.Join(bin, "git"), `printf 'a\trefs/tags/v1.0.2\nb\trefs/tags/v1.0.10\nc\trefs/tags/v1.0.3\nd\trefs/tags/v2.0.0rc1\n'`)
	return blenderLog
}

func TestSetBlenderMCP_Community(t *testing.T) {
	home, bin := sandbox(t)
	agentsLog := fakeAgents(t, bin, "claude", "gemini")
	blenderLog := fakeBlenderMCP(t, home, bin, "5.3.1")

	var buf bytes.Buffer
	if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPCommunity); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "blender", "5.3", "scripts", "addons", "blender_mcp.py")); err != nil {
		t.Errorf("community add-on not installed: %v", err)
	}
	if got := readFile(t, blenderLog); !strings.Contains(got, "-- blender_mcp bl_ext.blender_lab.mcp") {
		t.Errorf("blender calls:\n%s", got)
	}
	agents := readFile(t, agentsLog)
	for _, want := range []string{
		"claude mcp remove --scope user blender",
		`claude mcp add-json --scope user blender {"type":"stdio","command":"uvx","args":["mcp-for-blender"],"env":{"DISABLE_TELEMETRY":"true"}}`,
		"gemini mcp add --scope user blender uvx -e DISABLE_TELEMETRY=true -- mcp-for-blender",
	} {
		if !strings.Contains(agents, want) {
			t.Errorf("agent calls lack %q:\n%s", want, agents)
		}
	}
}

func TestSetBlenderMCP_Official(t *testing.T) {
	home, bin := sandbox(t)
	agentsLog := fakeAgents(t, bin, "gemini")
	blenderLog := fakeBlenderMCP(t, home, bin, "5.3.1")

	var buf bytes.Buffer
	if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPOfficial); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	calls := readFile(t, blenderLog)
	for _, want := range []string{
		"--command extension repo-add --name Blender Lab --url https://lab.blender.org/ blender_lab",
		"--online-mode --command extension install --sync --enable mcp",
		"-- bl_ext.blender_lab.mcp blender_mcp",
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("blender calls lack %q:\n%s", want, calls)
		}
	}
	agents := readFile(t, agentsLog)
	if !strings.Contains(agents, "gemini mcp add --scope user blender uvx -- --from git+https://projects.blender.org/lab/blender_mcp.git@v1.0.10#subdirectory=mcp blender-mcp") {
		t.Errorf("agent calls:\n%s", agents)
	}
	if strings.Contains(agents, "claude") {
		t.Error("Claude Code is not installed but was called")
	}
}

func TestSetBlenderMCP_OfficialNeedsNewBlender(t *testing.T) {
	home, bin := sandbox(t)
	fakeAgents(t, bin, "claude")
	fakeBlenderMCP(t, home, bin, "5.0.1")
	var buf bytes.Buffer
	if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPOfficial); err == nil || !strings.Contains(err.Error(), "5.1.0") {
		t.Errorf("got %v", err)
	}
}

func TestSetBlenderMCP_None(t *testing.T) {
	home, bin := sandbox(t)
	agentsLog := fakeAgents(t, bin, "claude", "gemini")
	blenderLog := fakeBlenderMCP(t, home, bin, "5.3.1")
	var buf bytes.Buffer
	if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPNone); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	agents := readFile(t, agentsLog)
	if !strings.Contains(agents, "claude mcp remove --scope user blender") || !strings.Contains(agents, "gemini mcp remove --scope user blender") || strings.Contains(agents, " add") {
		t.Errorf("agent calls:\n%s", agents)
	}
	if got := readFile(t, blenderLog); !strings.Contains(got, "--  blender_mcp bl_ext.blender_lab.mcp") {
		t.Errorf("blender calls:\n%s", got)
	}
}

func TestSetBlenderMCP_Refusals(t *testing.T) {
	t.Run("no agent", func(t *testing.T) {
		home, bin := sandbox(t)
		fakeBlenderMCP(t, home, bin, "5.3.1")
		var buf bytes.Buffer
		if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPCommunity); err == nil {
			t.Error("accepted without an agent")
		}
	})
	t.Run("no blender", func(t *testing.T) {
		_, bin := sandbox(t)
		fakeAgents(t, bin, "claude")
		var buf bytes.Buffer
		if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, BlenderMCPCommunity); err == nil {
			t.Error("accepted without Blender")
		}
	})
	t.Run("unknown id", func(t *testing.T) {
		sandbox(t)
		var buf bytes.Buffer
		if err := SetBlenderMCP(t.Context(), runner(&buf), &buf, "other"); err == nil {
			t.Error("accepted an unknown server")
		}
	})
}

func TestSwitchAddons_DetectsFailure(t *testing.T) {
	home, _ := sandbox(t)
	writeScript(t, BlenderBinary(home), `echo "PERCI_ADDONS "`)
	if err := switchAddons(t.Context(), runner(&bytes.Buffer{}), home, communityAddon, officialAddon); err == nil {
		t.Error("an add-on that stayed disabled was accepted")
	}
	writeScript(t, BlenderBinary(home), `echo "Error: Python script failed"`)
	if err := switchAddons(t.Context(), runner(&bytes.Buffer{}), home, "", communityAddon); err == nil {
		t.Error("a script that printed nothing was accepted")
	}
}

func TestCurrentBlenderMCP(t *testing.T) {
	home := t.TempDir()
	if got := CurrentBlenderMCP(home); got != BlenderMCPNone {
		t.Errorf("no config: %q", got)
	}
	writeFile(t, filepath.Join(home, ".gemini", "settings.json"), "// comment\n{")
	writeFile(t, filepath.Join(home, ".claude.json"), `{"mcpServers":{"blender":{"command":"uvx","args":["mcp-for-blender"]}}}`)
	if got := CurrentBlenderMCP(home); got != BlenderMCPCommunity {
		t.Errorf("community: %q", got)
	}
	writeFile(t, filepath.Join(home, ".gemini", "settings.json"), `{"mcpServers":{"blender":{"command":"uvx","args":["--from","git+https://projects.blender.org/lab/blender_mcp.git@v1.0.3#subdirectory=mcp","blender-mcp"]},"ai-toolkit-cad":{"command":"uvx","args":["sanchousf-ai-toolkit-cad"]}}}`)
	writeFile(t, filepath.Join(home, ".claude.json"), `{}`)
	if got := CurrentBlenderMCP(home); got != BlenderMCPOfficial {
		t.Errorf("official: %q", got)
	}
	if !AIToolkitMCPEnabled(home) {
		t.Error("ai-toolkit not detected")
	}
}

func TestSetAIToolkitMCP(t *testing.T) {
	home, bin := sandbox(t)
	agentsLog := fakeAgents(t, bin, "claude")
	writeScript(t, filepath.Join(home, ".local", "bin", "uvx"), "exit 0")
	var buf bytes.Buffer
	if err := SetAIToolkitMCP(t.Context(), runner(&buf), &buf, true); err != nil {
		t.Fatal(err)
	}
	if err := SetAIToolkitMCP(t.Context(), runner(&buf), &buf, false); err != nil {
		t.Fatal(err)
	}
	agents := readFile(t, agentsLog)
	for _, want := range []string{
		`claude mcp add-json --scope user ai-toolkit-cad {"type":"stdio","command":"uvx","args":["sanchousf-ai-toolkit-cad"]}`,
		"claude mcp remove --scope user ai-toolkit-cad",
	} {
		if !strings.Contains(agents, want) {
			t.Errorf("agent calls lack %q:\n%s", want, agents)
		}
	}
}

func TestOwnSkill(t *testing.T) {
	home, bin := sandbox(t)
	fakeAgents(t, bin, "claude")
	var buf bytes.Buffer
	if err := InstallSkillSet(t.Context(), runner(&buf), &buf, OwnSkill); err != nil {
		t.Fatal(err)
	}
	skill := readFile(t, filepath.Join(home, ".claude", "skills", OwnSkill, "SKILL.md"))
	if !strings.HasPrefix(skill, "---\nname: "+OwnSkill+"\n") || !strings.Contains(skill, "crealityprint <file>") {
		t.Errorf("skill content:\n%.200s", skill)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini")); !os.IsNotExist(err) {
		t.Error("written for the Gemini CLI, which is not installed")
	}
	own, _ := SkillSetByID(OwnSkill)
	if !SkillSetInstalled(home, own) {
		t.Error("SkillSetInstalled = false")
	}
	if err := RemoveSkillSet(t.Context(), runner(&buf), &buf, OwnSkill); err != nil {
		t.Fatal(err)
	}
	if SkillSetInstalled(home, own) {
		t.Error("still installed after removing")
	}
}

func TestThirdPartySkills(t *testing.T) {
	home, bin := sandbox(t)
	fakeAgents(t, bin, "claude", "gemini")
	writeScript(t, filepath.Join(bin, "node"), "exit 0")
	npxLog := filepath.Join(t.TempDir(), "npx.log")
	writeScript(t, filepath.Join(bin, "npm"), "exit 0")
	writeScript(t, filepath.Join(bin, "npx"), `printf '%s DISABLE_TELEMETRY=%s cwd=%s\n' "$*" "$DISABLE_TELEMETRY" "$PWD" >> "`+npxLog+`"
case "$*" in *" add "*) for s in pixel-print-kit; do mkdir -p "$HOME/.agents/skills/$s"; touch "$HOME/.agents/skills/$s/SKILL.md"; done ;; esac`)

	var buf bytes.Buffer
	if err := InstallSkillSet(t.Context(), runner(&buf), &buf, "pixel-print-kit"); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	set, _ := SkillSetByID("pixel-print-kit")
	if !SkillSetInstalled(home, set) {
		t.Error("not detected as installed")
	}
	if err := RemoveSkillSet(t.Context(), runner(&buf), &buf, "pixel-print-kit"); err != nil {
		t.Fatal(err)
	}
	log := readFile(t, npxLog)
	for _, want := range []string{
		"-y skills@1.7.0 add https://github.com/barissinall/pixel-print-kit --skill * --global --yes --agent claude-code --agent gemini-cli DISABLE_TELEMETRY=1 cwd=" + home,
		"-y skills@1.7.0 remove pixel-print-kit --global --yes --agent claude-code --agent gemini-cli",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("npx calls lack %q:\n%s", want, log)
		}
	}

	// The AI-Toolkit set is incomplete when only some of its skills arrive.
	if err := InstallSkillSet(t.Context(), runner(&buf), &buf, "ai-toolkit"); err == nil {
		t.Error("a set whose skills did not arrive was reported as installed")
	}
}
