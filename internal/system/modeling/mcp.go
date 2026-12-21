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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/oito2/perci82/internal/agentcli"
	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// Blender MCP servers. Both add-ons listen on the same port, so only one
// is active at a time, registered in the agents as blenderMCPName.
const (
	BlenderMCPNone      = ""
	BlenderMCPCommunity = "mcp-for-blender"
	BlenderMCPOfficial  = "blender-lab"
)

const (
	blenderMCPName   = "blender"
	aiToolkitMCPName = "ai-toolkit-cad"

	// communityAddon is the module name of the mcp-for-blender add-on,
	// which its installer copies into the add-ons folder.
	communityAddon = "blender_mcp"
	// officialAddon is the module of the Blender Lab add-on, an extension
	// of the blender_lab repository.
	officialAddon   = "bl_ext.blender_lab.mcp"
	officialAddonID = "mcp"
	labRepoID       = "blender_lab"
	labRepoURL      = "https://lab.blender.org/"
	// officialMinBlender is the oldest Blender the Blender Lab add-on runs on.
	officialMinBlender = "5.1.0"
)

// officialGitURL is the Blender Lab MCP repository; a variable so tests
// can point it elsewhere.
var officialGitURL = "https://projects.blender.org/lab/blender_mcp.git"

// switchAddonsScript runs inside Blender in background mode. Its arguments,
// after "--", are the add-on module to enable ("" for none) and the ones to
// disable; it saves the preferences. Enabling the Blender Lab add-on also
// turns on Blender's online access, without which that add-on does not
// start its server.
const switchAddonsScript = `import sys, addon_utils, bpy
args = sys.argv[sys.argv.index("--") + 1:]
enable, disable = args[0], args[1:]
for module in disable:
    addon_utils.disable(module, default_set=True)
if enable:
    if enable.startswith("bl_ext.blender_lab."):
        bpy.context.preferences.system.use_online_access = True
    addon_utils.enable(enable, default_set=True, persistent=True)
bpy.ops.wm.save_userpref()
print("PERCI_ADDONS", ",".join(sorted(k for k in bpy.context.preferences.addons.keys() if k in args)))
`

// serverConfig is an MCP server entry as the agents store it.
type serverConfig struct {
	Type    string            `json:"type,omitempty"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// Agents tells which agent CLIs are installed.
type Agents struct {
	Claude bool
	Gemini bool
}

// Any reports whether at least one agent is installed.
func (a Agents) Any() bool { return a.Claude || a.Gemini }

// InstalledAgents reports which of Claude Code and the Gemini CLI are
// installed.
func InstalledAgents(ctx context.Context, exe *executor.Executor) Agents {
	return Agents{
		Claude: agentcli.Installed(ctx, exe, agentcli.ClaudeCmd),
		Gemini: agentcli.Installed(ctx, exe, agentcli.GeminiCmd),
	}
}

// runAgent runs an agent CLI through the shell prelude, in the home
// folder, so the user scope is used and nvm's node is found.
func runAgent(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, cmd string, args ...string) error {
	return exe.Run(ctx, executor.Options{Dir: home, Stdout: stdout, Stderr: stdout}, "bash", localbin.ShellArgs(cmd, args...)...)
}

// registerServer adds (or replaces) the user-scope MCP server name in
// every installed agent.
func registerServer(ctx context.Context, exe *executor.Executor, stdout io.Writer, home string, agents Agents, name string, cfg serverConfig) error {
	if agents.Claude {
		_ = runAgent(ctx, exe, io.Discard, home, agentcli.ClaudeCmd, "mcp", "remove", "--scope", "user", name)
		claudeCfg := cfg
		claudeCfg.Type = "stdio"
		data, err := json.Marshal(claudeCfg)
		if err != nil {
			return err
		}
		if err := runAgent(ctx, exe, stdout, home, agentcli.ClaudeCmd, "mcp", "add-json", "--scope", "user", name, string(data)); err != nil {
			return fmt.Errorf("register %s in Claude Code: %w", name, err)
		}
	}
	if agents.Gemini {
		_ = runAgent(ctx, exe, io.Discard, home, agentcli.GeminiCmd, "mcp", "remove", "--scope", "user", name)
		args := []string{"mcp", "add", "--scope", "user", name, cfg.Command}
		for k, v := range cfg.Env {
			args = append(args, "-e", k+"="+v)
		}
		args = append(append(args, "--"), cfg.Args...)
		if err := runAgent(ctx, exe, stdout, home, agentcli.GeminiCmd, args...); err != nil {
			return fmt.Errorf("register %s in the Gemini CLI: %w", name, err)
		}
	}
	return nil
}

// unregisterServer removes the user-scope MCP server name from every
// installed agent; a server that is not there is not an error.
func unregisterServer(ctx context.Context, exe *executor.Executor, home string, agents Agents, name string) {
	if agents.Claude {
		_ = runAgent(ctx, exe, io.Discard, home, agentcli.ClaudeCmd, "mcp", "remove", "--scope", "user", name)
	}
	if agents.Gemini {
		_ = runAgent(ctx, exe, io.Discard, home, agentcli.GeminiCmd, "mcp", "remove", "--scope", "user", name)
	}
}

// registeredServers reads the user-scope MCP servers of Claude Code
// (~/.claude.json) and the Gemini CLI (~/.gemini/settings.json). A file
// that is missing or not plain JSON adds nothing.
func registeredServers(home string) map[string]serverConfig {
	servers := map[string]serverConfig{}
	for _, path := range []string{filepath.Join(home, ".gemini", "settings.json"), filepath.Join(home, ".claude.json")} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var doc struct {
			MCPServers map[string]serverConfig `json:"mcpServers"`
		}
		if json.Unmarshal(data, &doc) != nil {
			continue
		}
		for name, cfg := range doc.MCPServers {
			servers[name] = cfg
		}
	}
	return servers
}

// CurrentBlenderMCP returns which Blender MCP server the agents have
// registered: BlenderMCPCommunity, BlenderMCPOfficial or BlenderMCPNone.
func CurrentBlenderMCP(home string) string {
	cfg, ok := registeredServers(home)[blenderMCPName]
	if !ok {
		return BlenderMCPNone
	}
	joined := strings.Join(cfg.Args, " ")
	switch {
	case strings.Contains(joined, "projects.blender.org/lab/blender_mcp"):
		return BlenderMCPOfficial
	case strings.Contains(joined, "mcp-for-blender"):
		return BlenderMCPCommunity
	}
	return BlenderMCPNone
}

// OfficialMCPSupported reports whether Blender version runs the Blender
// Lab MCP add-on.
func OfficialMCPSupported(version string) bool {
	return !distro.VersionLess(version, officialMinBlender)
}

// AIToolkitMCPEnabled reports whether the ai-toolkit CAD server is
// registered in an agent.
func AIToolkitMCPEnabled(home string) bool {
	_, ok := registeredServers(home)[aiToolkitMCPName]
	return ok
}

// SetBlenderMCP makes id the Blender MCP server: it installs and enables
// its add-on in Blender, disables the other one and registers its server
// in the installed agents under the same name. BlenderMCPNone disables
// both add-ons and removes the server from the agents.
func SetBlenderMCP(ctx context.Context, exe *executor.Executor, stdout io.Writer, id string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if id != BlenderMCPNone && id != BlenderMCPCommunity && id != BlenderMCPOfficial {
		return fmt.Errorf("unknown Blender MCP server %q", id)
	}
	agents := InstalledAgents(ctx, exe)
	version, blenderOK := BlenderVersion(ctx, exe, home)

	if id == BlenderMCPNone {
		unregisterServer(ctx, exe, home, agents, blenderMCPName)
		if blenderOK {
			if err := switchAddons(ctx, exe, home, "", communityAddon, officialAddon); err != nil {
				return err
			}
		}
		ui.Success(stdout, i18n.Tr("modeling.run.mcpOff", nil))
		return nil
	}

	if !agents.Any() {
		return errors.New(i18n.Tr("modeling.noAgent", nil))
	}
	if !blenderOK {
		return errors.New(i18n.Tr("modeling.mcpNeedsBlender", nil))
	}
	if err := ensureUV(ctx, exe, stdout); err != nil {
		return err
	}

	var cfg serverConfig
	switch id {
	case BlenderMCPCommunity:
		if err := installCommunityAddon(ctx, exe, stdout, home, version); err != nil {
			return err
		}
		if err := switchAddons(ctx, exe, home, communityAddon, officialAddon); err != nil {
			return err
		}
		cfg = serverConfig{Command: "uvx", Args: []string{"mcp-for-blender"}, Env: map[string]string{"DISABLE_TELEMETRY": "true"}}
	case BlenderMCPOfficial:
		if !OfficialMCPSupported(version) {
			return errors.New(i18n.Tr("modeling.officialNeedsBlender", i18n.Args{"min": officialMinBlender, "version": version}))
		}
		if err := ensureGit(ctx, exe, stdout); err != nil {
			return err
		}
		tag, err := latestOfficialTag(ctx, exe)
		if err != nil {
			return err
		}
		if err := installOfficialAddon(ctx, exe, stdout, home, version); err != nil {
			return err
		}
		if err := switchAddons(ctx, exe, home, officialAddon, communityAddon); err != nil {
			return err
		}
		ui.Info(stdout, i18n.Tr("modeling.run.onlineAccess", nil))
		cfg = serverConfig{Command: "uvx", Args: []string{"--from", "git+" + officialGitURL + "@" + tag + "#subdirectory=mcp", "blender-mcp"}}
	}

	ui.Info(stdout, i18n.Tr("modeling.run.mcpRegister", i18n.Args{"name": blenderMCPName}))
	if err := registerServer(ctx, exe, stdout, home, agents, blenderMCPName, cfg); err != nil {
		return err
	}
	ui.Success(stdout, i18n.Tr("modeling.run.mcpOn", nil))
	return nil
}

// SetAIToolkitMCP registers (enabled) or removes the ai-toolkit CAD MCP
// server in the installed agents.
func SetAIToolkitMCP(ctx context.Context, exe *executor.Executor, stdout io.Writer, enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	agents := InstalledAgents(ctx, exe)
	if !enabled {
		unregisterServer(ctx, exe, home, agents, aiToolkitMCPName)
		ui.Success(stdout, i18n.Tr("modeling.run.toolkitOff", nil))
		return nil
	}
	if !agents.Any() {
		return errors.New(i18n.Tr("modeling.noAgent", nil))
	}
	if err := ensureUV(ctx, exe, stdout); err != nil {
		return err
	}
	cfg := serverConfig{Command: "uvx", Args: []string{"sanchousf-ai-toolkit-cad"}}
	if err := registerServer(ctx, exe, stdout, home, agents, aiToolkitMCPName, cfg); err != nil {
		return err
	}
	ui.Success(stdout, i18n.Tr("modeling.run.toolkitOn", nil))
	return nil
}

// ensureUV installs uv, which runs every MCP server, when it is missing.
func ensureUV(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	if agentcli.UVInstalled(ctx, exe) {
		return nil
	}
	return agentcli.InstallUV(ctx, exe, stdout)
}

// ensureGit installs git, which uv needs to fetch the Blender Lab server,
// when it is missing.
func ensureGit(ctx context.Context, exe *executor.Executor, stdout io.Writer) error {
	if exe.CommandAvailable(ctx, "git") {
		return nil
	}
	ui.Info(stdout, i18n.Tr("modeling.run.git", nil))
	return distro.InstallPkgs(ctx, exe, stdout, detectFamily(), "git")
}

var releaseTagRe = regexp.MustCompile(`refs/tags/v(\d+\.\d+\.\d+)$`)

// latestOfficialTag returns the newest vX.Y.Z tag of the Blender Lab MCP
// repository.
func latestOfficialTag(ctx context.Context, exe *executor.Executor) (string, error) {
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	out, err := exe.Output(ctx, executor.Options{}, "git", "ls-remote", "--tags", "--refs", officialGitURL)
	if err != nil {
		return "", fmt.Errorf("list the Blender Lab MCP releases: %w", err)
	}
	best := ""
	for _, line := range strings.Split(out, "\n") {
		m := releaseTagRe.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil && (best == "" || distro.VersionLess(best, m[1])) {
			best = m[1]
		}
	}
	if best == "" {
		return "", errors.New("the Blender Lab MCP repository has no release tag")
	}
	return "v" + best, nil
}

// installCommunityAddon copies the mcp-for-blender add-on into the
// add-ons folder of the installed Blender's series.
func installCommunityAddon(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, version string) error {
	dir := filepath.Join(blenderConfigDir(home), series(version), "scripts", "addons")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("modeling.run.addon", i18n.Args{"name": "MCP for Blender"}))
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	opts := executor.Options{Stdout: stdout, Stderr: stdout, Env: []string{"BLENDERMCP_ADDONS_DIR=" + dir, "DISABLE_TELEMETRY=true"}}
	if err := exe.Run(ctx, opts, "bash", localbin.ShellArgs("uvx", "mcp-for-blender", "install-addon")...); err != nil {
		return fmt.Errorf("install the MCP for Blender add-on: %w", err)
	}
	if _, err := os.Stat(filepath.Join(dir, communityAddon+".py")); err != nil {
		return fmt.Errorf("the MCP for Blender add-on is not in %s", dir)
	}
	return nil
}

// installOfficialAddon adds the Blender Lab extensions repository when it
// is missing and installs the MCP extension from it.
func installOfficialAddon(ctx context.Context, exe *executor.Executor, stdout io.Writer, home, version string) error {
	extDir := filepath.Join(blenderConfigDir(home), series(version), "extensions", labRepoID, officialAddonID)
	if info, err := os.Stat(extDir); err == nil && info.IsDir() {
		return nil
	}
	ui.Info(stdout, i18n.Tr("modeling.run.addon", i18n.Args{"name": "Blender Lab MCP"}))
	opts := executor.Options{Stdout: stdout, Stderr: stdout}
	if !labRepoListed(ctx, exe, home) {
		if err := exe.Run(ctx, opts, BlenderBinary(home), "--command", "extension", "repo-add",
			"--name", "Blender Lab", "--url", labRepoURL, labRepoID); err != nil {
			return fmt.Errorf("add the Blender Lab repository: %w", err)
		}
	}
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	err := exe.Run(ctx, opts, BlenderBinary(home), "--online-mode", "--command", "extension", "install", "--sync", "--enable", officialAddonID)
	if info, statErr := os.Stat(extDir); statErr != nil || !info.IsDir() {
		if err == nil {
			err = errors.New("not found after installing")
		}
		return fmt.Errorf("install the Blender Lab MCP add-on: %w", err)
	}
	return nil
}

// labRepoListed reports whether Blender already has the Blender Lab
// repository.
func labRepoListed(ctx context.Context, exe *executor.Executor, home string) bool {
	out, err := exe.Output(ctx, executor.Options{}, BlenderBinary(home), "--command", "extension", "repo-list")
	return err == nil && strings.Contains(out, "(id="+labRepoID+")")
}

// switchAddons enables enable ("" for none) and disables the others in
// the user's Blender preferences, with Blender in background mode.
func switchAddons(ctx context.Context, exe *executor.Executor, home, enable string, disable ...string) error {
	tmp, err := os.CreateTemp("", "perci-blender-*.py")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.WriteString(switchAddonsScript); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	args := append([]string{"-b", "--python", tmp.Name(), "--", enable}, disable...)
	out, err := exe.Output(ctx, executor.Options{}, BlenderBinary(home), args...)
	if err != nil {
		return fmt.Errorf("change the Blender add-ons: %w", err)
	}
	enabled, found := "", false
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(line, "PERCI_ADDONS "); ok {
			enabled, found = strings.TrimSpace(rest), true
		}
	}
	if !found || enabled != enable {
		return fmt.Errorf("change the Blender add-ons: enabled %q, wanted %q", enabled, enable)
	}
	return nil
}
