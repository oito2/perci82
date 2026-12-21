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

// Perci82 System screen registrations: which container each menu item
// shows, how it renders and what refreshes it after an action. Loaded last,
// once every screen script has defined its render functions.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

SCREENS.postinstall = { el: postinstallContainer, render: renderPostinstallScreen };
SCREENS["system-update"] = {
  el: simpleContainer,
  render: function (it) {
    contentDesc.textContent = it.desc;
    loadSimpleSystemStat();
    loadUpdateTools();
    renderPendingPreview(false);
    updateExecutarButton();
  },
};
// Flatpaks is a checklist with two more inner tabs: Buscar no Flathub and
// Aplicativos instalados.
SCREENS["flatpak-apps"] = {
  el: multiselectContainer,
  alsoShow: [tabLabelFlathubSearch, tabLabelFlatpakInstalled],
  render: renderMultiselectScreen,
};
// Modelagem 3D: Programas plus the Agentes de IA tab.
SCREENS.modeling = { el: modelingContainer, alsoShow: [tabLabelModelingAI], render: renderModelingScreen };
SCREENS.cleanup = { el: cleanupContainer, render: renderCleanupScreen };
SCREENS["system-diagnostics"] = { el: sysdiagContainer, render: renderSysdiagScreen, noTerminal: true };

// Re-fetches which items are applied now.
ACTION_DONE_HANDLERS.postinstall = function () { renderPostinstallScreen(); };
// Re-evaluates the "Executar" button and lists what is still pending.
ACTION_DONE_HANDLERS["system-update"] = function () {
  updateExecutarButton();
  renderPendingPreview(false);
};
// Measures the items again.
ACTION_DONE_HANDLERS.cleanup = function () { renderCleanupScreen(window.__selectedItem); };
// Lists the applications again, with their new installed state, and
// repeats the Flathub search on screen.
ACTION_DONE_HANDLERS["flatpak-apps"] = function () {
  renderMultiselectScreen(window.__selectedItem);
  if (flathubResults.children.length > 0) runFlathubSearch();
};
// Re-reads the programs, agents, MCP servers and skills.
ACTION_DONE_HANDLERS.modeling = function () { refreshModelingScreen(); };
