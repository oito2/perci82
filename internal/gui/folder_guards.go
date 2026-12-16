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

// Guards for folders and parameters that reach the services of the
// "Dev Tools" category from the frontend.

import (
	"errors"
	"path/filepath"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/dev/mcpservers"
	"github.com/oito2/perci82/internal/i18n"
)

// requireKnownFolder is requireFolder plus: the folder was picked in a
// native dialog this session, or the user registered it in an earlier one
// (the folder of a local SKILL or MCP record, or of a registered AI
// context). A folder that is neither is refused, so nothing running in the
// webview can point an action at $HOME or any other directory it names.
// The records are read from config.yaml; an unreadable config has none.
func requireKnownFolder(p string) error {
	return requireKnownFolderIn(loadConfigOrEmpty(), p)
}

// requireKnownFolderIn is requireKnownFolder with the records read from
// cfg, a config already loaded.
func requireKnownFolderIn(cfg *config.Config, p string) error {
	if err := requireFolder(p); err != nil {
		return err
	}
	if requireApprovedPath(p) == nil {
		return nil
	}
	clean := filepath.Clean(p)
	for _, r := range cfg.AgentSkills {
		if !r.Global && filepath.Clean(r.Folder) == clean {
			return nil
		}
	}
	for _, r := range cfg.MCPServers {
		if !r.Global && filepath.Clean(r.Folder) == clean {
			return nil
		}
	}
	for _, r := range cfg.AIContexts {
		if r.Path == clean {
			return nil
		}
	}
	return errors.New(i18n.Tr("path.notPicked", i18n.Args{"path": p}))
}

// loadConfigOrEmpty returns config.yaml, or an empty config when it cannot
// be read.
func loadConfigOrEmpty() *config.Config {
	cfg, err := config.Load()
	if err != nil {
		return &config.Config{}
	}
	return cfg
}

// requireKnownFolderUnlessGlobal is requireKnownFolder for actions with a
// Global/Local scope — the folder only matters for Local.
func requireKnownFolderUnlessGlobal(global bool, p string) error {
	if global {
		return nil
	}
	return requireKnownFolder(p)
}

// requireKnownFolderUnlessGlobalIn is requireKnownFolderUnlessGlobal with
// the records read from cfg, a config already loaded.
func requireKnownFolderUnlessGlobalIn(cfg *config.Config, global bool, p string) error {
	if global {
		return nil
	}
	return requireKnownFolderIn(cfg, p)
}

// requireMCPParam accepts the extra parameter of an MCP server (the folder
// Filesystem may read, the SQLite file) only when it was picked in a native
// dialog this session or is the value already recorded for (slug, global,
// folder) in cfg, a config already loaded. An empty parameter passes: the
// install refuses it with its own message.
func requireMCPParamIn(cfg *config.Config, slug string, global bool, folder, param string) error {
	sv, ok := mcpservers.BySlug(slug)
	if !ok || sv.Param == mcpservers.ParamNone || param == "" || requireApprovedPathFor(purposeMCPParam, param) == nil {
		return nil
	}
	if i := findMCPServerInstall(cfg.MCPServers, slug, global, folder); i >= 0 && cfg.MCPServers[i].Param == param {
		return nil
	}
	return errors.New(i18n.Tr("path.notPicked", i18n.Args{"path": param}))
}
