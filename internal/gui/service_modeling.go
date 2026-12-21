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

package gui

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/oito2/perci82/internal/agentcli"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/modeling"
	"github.com/oito2/perci82/internal/ui"
)

// ModelingService binds Perci82 System's "Modelagem 3D" screen: Blender
// and CrealityPrint, the Claude Code and Gemini CLI agents, the Blender
// and AI-Toolkit MCP servers and the 3D printing skills.
type ModelingService struct {
	serviceBase
}

// ModelingProgram is one row of the Programs tab or of the agents list.
type ModelingProgram struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	// Version is the installed version; empty when unknown or not installed.
	Version string `json:"version"`
	// CanUpdate tells whether the row has an Atualizar button.
	CanUpdate bool `json:"canUpdate"`
}

// ModelingSkillSet is one skill set with its install state.
type ModelingSkillSet struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	Skills    []string `json:"skills"`
	Installed bool     `json:"installed"`
}

// ModelingInfo is everything the Modelagem 3D screen shows.
type ModelingInfo struct {
	Programs []ModelingProgram `json:"programs"`
	Agents   []ModelingProgram `json:"agents"`
	// BlenderMCP is the active Blender MCP server: "mcp-for-blender",
	// "blender-lab" or "".
	BlenderMCP string `json:"blenderMcp"`
	// OfficialMCPReady tells whether the installed Blender runs the
	// Blender Lab add-on.
	OfficialMCPReady bool               `json:"officialMcpReady"`
	AIToolkitMCP     bool               `json:"aiToolkitMcp"`
	SkillSets        []ModelingSkillSet `json:"skillSets"`
}

// modelingProgramIDs are the IDs RunModelingProgram accepts.
const (
	modelingBlender  = "blender"
	modelingCreality = "crealityprint"
	modelingClaude   = "claude"
	modelingGemini   = "gemini"
)

// GetModelingInfo reads the screen's state. Nothing is changed.
func (m *ModelingService) GetModelingInfo() ModelingInfo {
	ctx := context.Background()
	home, _ := os.UserHomeDir()
	blenderVersion, blenderOK := modeling.BlenderVersion(ctx, m.exe, home)
	crealityVersion, crealityOK := modeling.CrealityPrintVersion(home)
	agents := modeling.InstalledAgents(ctx, m.exe)
	info := ModelingInfo{
		Programs: []ModelingProgram{
			{ID: modelingBlender, Name: "Blender", Installed: blenderOK, Version: blenderVersion, CanUpdate: true},
			{ID: modelingCreality, Name: "CrealityPrint", Installed: crealityOK, Version: crealityVersion, CanUpdate: true},
		},
		Agents: []ModelingProgram{
			{ID: modelingClaude, Name: "Claude Code", Installed: agents.Claude},
			{ID: modelingGemini, Name: "Gemini CLI", Installed: agents.Gemini},
		},
		BlenderMCP:       modeling.CurrentBlenderMCP(home),
		OfficialMCPReady: blenderOK && modeling.OfficialMCPSupported(blenderVersion),
		AIToolkitMCP:     modeling.AIToolkitMCPEnabled(home),
	}
	for _, set := range modeling.SkillSets {
		info.SkillSets = append(info.SkillSets, ModelingSkillSet{
			ID: set.ID, Name: set.Name, URL: set.Repo, Skills: set.Skills,
			Installed: modeling.SkillSetInstalled(home, set),
		})
	}
	return info
}

// RunModelingProgram runs op ("install", "update" or "uninstall") on the
// program or agent id. Agents have no update: Claude Code updates itself
// and the Gemini CLI follows Perci's pinned version.
func (m *ModelingService) RunModelingProgram(id, op string) error {
	ctx := context.Background()
	return runManagedItemAction(&m.serviceBase, id, op, func(id string) (managedItem, bool) {
		home, _ := os.UserHomeDir()
		withCtx := func(f func(context.Context, *executor.Executor, io.Writer) error) func(io.Writer) error {
			return func(w io.Writer) error { return f(ctx, m.exe, w) }
		}
		noUpdate := func(io.Writer) error {
			return fmt.Errorf("%s has no update", id)
		}
		switch id {
		case modelingBlender:
			return managedItem{
				name:      "Blender",
				installed: func() bool { _, ok := modeling.BlenderVersion(ctx, m.exe, home); return ok },
				missing:   func() []string { return nil },
				install:   withCtx(modeling.InstallBlender),
				update:    withCtx(modeling.UpdateBlender),
				uninstall: withCtx(modeling.UninstallBlender),
			}, true
		case modelingCreality:
			return managedItem{
				name:      "CrealityPrint",
				installed: func() bool { _, ok := modeling.CrealityPrintVersion(home); return ok },
				missing:   func() []string { return nil },
				install:   withCtx(modeling.InstallCrealityPrint),
				update:    withCtx(modeling.UpdateCrealityPrint),
				uninstall: withCtx(modeling.UninstallCrealityPrint),
			}, true
		case modelingClaude:
			return managedItem{
				name:      "Claude Code",
				installed: func() bool { return agentcli.Installed(ctx, m.exe, agentcli.ClaudeCmd) },
				missing:   func() []string { return nil },
				install:   withCtx(agentcli.InstallClaude),
				update:    noUpdate,
				uninstall: withCtx(agentcli.UninstallClaude),
			}, true
		case modelingGemini:
			return managedItem{
				name:      "Gemini CLI",
				installed: func() bool { return agentcli.Installed(ctx, m.exe, agentcli.GeminiCmd) },
				missing:   func() []string { return nil },
				install:   withCtx(agentcli.InstallGemini),
				update:    noUpdate,
				uninstall: withCtx(agentcli.UninstallGemini),
			}, true
		}
		return managedItem{}, false
	})
}

// SetBlenderMCP makes id ("mcp-for-blender", "blender-lab" or "" for
// none) the Blender MCP server of the installed agents.
func (m *ModelingService) SetBlenderMCP(id string) error {
	switch id {
	case modeling.BlenderMCPNone, modeling.BlenderMCPCommunity, modeling.BlenderMCPOfficial:
	default:
		return fmt.Errorf("unknown Blender MCP server: %q", id)
	}
	return m.runAction(func(stdout io.Writer) error {
		ui.Step(stdout, 1, 1, i18n.Tr("modeling.run.mcpStep", nil))
		return modeling.SetBlenderMCP(context.Background(), m.exe, stdout, id)
	})
}

// SetAIToolkitMCP registers (enabled) or removes the AI-Toolkit CAD MCP
// server in the installed agents.
func (m *ModelingService) SetAIToolkitMCP(enabled bool) error {
	return m.runAction(func(stdout io.Writer) error {
		ui.Step(stdout, 1, 1, i18n.Tr("modeling.run.toolkitStep", nil))
		return modeling.SetAIToolkitMCP(context.Background(), m.exe, stdout, enabled)
	})
}

// RunSkillSet installs (install) or removes the skill set id.
func (m *ModelingService) RunSkillSet(id string, install bool) error {
	set, ok := modeling.SkillSetByID(id)
	if !ok {
		return fmt.Errorf("unknown skill set: %q", id)
	}
	return m.runAction(func(stdout io.Writer) error {
		ctx := context.Background()
		if install {
			ui.Step(stdout, 1, 1, i18n.Tr("managed.installing", i18n.Args{"name": set.Name}))
			return modeling.InstallSkillSet(ctx, m.exe, stdout, id)
		}
		ui.Step(stdout, 1, 1, i18n.Tr("managed.uninstalling", i18n.Args{"name": set.Name}))
		return modeling.RemoveSkillSet(ctx, m.exe, stdout, id)
	})
}
