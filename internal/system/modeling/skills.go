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
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/oito2/perci82/internal/agentcli"
	"github.com/oito2/perci82/internal/dev/localbin"
	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

//go:embed skill
var skillFS embed.FS

// SkillSet is a group of agent skills installed together.
type SkillSet struct {
	ID   string
	Name string
	// Repo is the GitHub repository the skills come from, at its latest
	// commit; "" for the skill embedded in Perci.
	Repo string
	// Skills are the skill names the set installs, as their folders are
	// named in the agents' skills folders.
	Skills []string
}

// OwnSkill is the skill Perci ships for 3D printing with Blender and
// CrealityPrint.
const OwnSkill = "oito2-3d-printing"

// SkillSets lists the 3D modeling skills offered.
var SkillSets = []SkillSet{
	{ID: OwnSkill, Name: "oito2: 3D printing", Skills: []string{OwnSkill}},
	{ID: "ai-toolkit", Name: "AI-Toolkit (sanchousf)", Repo: "https://github.com/sanchousf/ai-toolkit", Skills: []string{
		"cad-macro-automator", "cad-mesh-surgery", "cad-rigging", "cad-slicer-sandbox",
		"cad-tool", "cad-visual-inspector", "video-tool",
	}},
	{ID: "pixel-print-kit", Name: "Pixel Print Kit (barissinall)", Repo: "https://github.com/barissinall/pixel-print-kit", Skills: []string{"pixel-print-kit"}},
}

// skillsCLI pins the npm "skills" CLI that installs the third-party sets.
const skillsCLI = "skills@1.7.0"

// skillAgents are the skills CLI's names for Claude Code and the Gemini CLI.
var skillAgents = map[string]string{agentcli.ClaudeCmd: "claude-code", agentcli.GeminiCmd: "gemini-cli"}

// SkillSetByID returns the set with id.
func SkillSetByID(id string) (SkillSet, bool) {
	for _, s := range SkillSets {
		if s.ID == id {
			return s, true
		}
	}
	return SkillSet{}, false
}

// skillDirs are the folders a skill named name can be installed in: the
// agents' own folders and the shared ~/.agents/skills the skills CLI uses.
func skillDirs(home, name string) []string {
	return []string{
		filepath.Join(home, ".claude", "skills", name),
		filepath.Join(home, ".gemini", "skills", name),
		filepath.Join(home, ".agents", "skills", name),
	}
}

// SkillSetInstalled reports whether every skill of set is in one of the
// skills folders.
func SkillSetInstalled(home string, set SkillSet) bool {
	for _, name := range set.Skills {
		found := false
		for _, dir := range skillDirs(home, name) {
			if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// InstallSkillSet installs the set with id for the installed agents.
func InstallSkillSet(ctx context.Context, exe *executor.Executor, stdout io.Writer, id string) error {
	set, ok := SkillSetByID(id)
	if !ok {
		return fmt.Errorf("unknown skill set %q", id)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	agents := InstalledAgents(ctx, exe)
	if !agents.Any() {
		return errors.New(i18n.Tr("modeling.noAgent", nil))
	}
	ui.Info(stdout, i18n.Tr("modeling.run.skill", i18n.Args{"name": set.Name}))
	if set.Repo == "" {
		return installOwnSkill(stdout, home, agents)
	}
	if err := agentcli.InstallNode(ctx, exe, stdout); err != nil {
		return err
	}
	args := []string{"-y", skillsCLI, "add", set.Repo, "--skill", "*", "--global", "--yes"}
	ctx, cancel := nettimeout.Context(ctx)
	defer cancel()
	if err := runSkillsCLI(ctx, exe, stdout, home, agents, args); err != nil {
		return fmt.Errorf("install %s: %w", set.Name, err)
	}
	if !SkillSetInstalled(home, set) {
		return fmt.Errorf("install %s: the skills were not found after installing", set.Name)
	}
	ui.Info(stdout, i18n.Tr("modeling.run.skillDeps", nil))
	return nil
}

// RemoveSkillSet removes the skills of the set with id from the agents.
func RemoveSkillSet(ctx context.Context, exe *executor.Executor, stdout io.Writer, id string) error {
	set, ok := SkillSetByID(id)
	if !ok {
		return fmt.Errorf("unknown skill set %q", id)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("modeling.run.skillRemove", i18n.Args{"name": set.Name}))
	if set.Repo == "" {
		for _, dir := range skillDirs(home, OwnSkill) {
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
		return nil
	}
	args := append([]string{"-y", skillsCLI, "remove"}, set.Skills...)
	args = append(args, "--global", "--yes")
	all := Agents{Claude: true, Gemini: true}
	if err := runSkillsCLI(ctx, exe, stdout, home, all, args); err != nil {
		return fmt.Errorf("remove %s: %w", set.Name, err)
	}
	return nil
}

// runSkillsCLI runs the skills CLI with npx for the given agents, in the
// home folder and with its telemetry off.
func runSkillsCLI(ctx context.Context, exe *executor.Executor, stdout io.Writer, home string, agents Agents, args []string) error {
	if agents.Claude {
		args = append(args, "--agent", skillAgents[agentcli.ClaudeCmd])
	}
	if agents.Gemini {
		args = append(args, "--agent", skillAgents[agentcli.GeminiCmd])
	}
	opts := executor.Options{Dir: home, Stdout: stdout, Stderr: stdout, Env: []string{"DISABLE_TELEMETRY=1", "DO_NOT_TRACK=1"}}
	return exe.Run(ctx, opts, "bash", localbin.ShellArgs("npx", args...)...)
}

// installOwnSkill writes the embedded skill into the skills folder of
// each installed agent, replacing an older copy.
func installOwnSkill(stdout io.Writer, home string, agents Agents) error {
	var targets []string
	if agents.Claude {
		targets = append(targets, filepath.Join(home, ".claude", "skills", OwnSkill))
	}
	if agents.Gemini {
		targets = append(targets, filepath.Join(home, ".gemini", "skills", OwnSkill))
	}
	for _, dir := range targets {
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		err := fs.WalkDir(skillFS, path.Join("skill", OwnSkill), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(path.Join("skill", OwnSkill), p)
			data, err := skillFS.ReadFile(p)
			if err != nil {
				return err
			}
			dest := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			return fsutil.WriteFileAtomic(dest, data, 0o644)
		})
		if err != nil {
			return fmt.Errorf("write the skill into %s: %w", dir, err)
		}
		ui.Info(stdout, i18n.Tr("modeling.run.skillWritten", i18n.Args{"dir": dir}))
	}
	return nil
}
