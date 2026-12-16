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

// Perci82 System parts of Visão Geral (detected system and desktop,
// Saúde do sistema, Desinstalar) and of Configurações (tray, Flatpak
// scope).
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

// renderAppDashboardStats fills the "Sistema" and "Ambiente" cards of
// Visão Geral.
const dashboardDesktopLabel = document.getElementById("dashboard-desktop-label");
function renderAppDashboardStats() {
  App.GetSystemInfo().then(function (info) {
    dashboardSystemLabel.textContent = (info && info.system) || t("shell.unknownSystem");
    dashboardDesktopLabel.textContent = (info && info.desktop) || t("shell.unknownSystem");
  });
  renderHealth();
}

// --- "Desinstalar Perci82 System" (Visão Geral): the modal's only option
// is "Também remover configurações", unchecked each time (wireUninstall). -
wireUninstall({
  options: [su2RemoveConfig],
  collect: function () { return [su2RemoveConfig.checked]; },
});

// Escopo de instalação Flatpak — applies right away, like Tema,
// with no "Salvar" button at all; the select goes back when the call
// fails. flatpakScopeSaved is the scope last read or saved.
let flatpakScopeSaved = "system";
scFlatpak.addEventListener("change", function () {
  const chosen = scFlatpak.value;
  const previous = flatpakScopeSaved;
  App.SetFlatpakScope(chosen).then(function () {
    flatpakScopeSaved = chosen;
  }).catch(function (err) {
    if (scFlatpak.value === chosen) scFlatpak.value = previous;
    openError(t("settings.flatpakScopeSaveFailed", { error: err }));
  });
});

// Bandeja do sistema — applies right away; the checkbox goes back when the
// call fails, so it never shows a state that wasn't applied.
const scTrayEnabled = document.getElementById("sc-tray-enabled");
scTrayEnabled.addEventListener("change", function () {
  const enabled = scTrayEnabled.checked;
  App.SetTrayEnabled(enabled).catch(function (err) {
    scTrayEnabled.checked = !enabled;
    openError(t(enabled ? "settings.trayOnFailed" : "settings.trayOffFailed", { error: err }));
  });
});

// renderAppSelfConfig shows the persisted tray setting and Flatpak scope
// in Configurações.
function renderAppSelfConfig() {
  App.GetTrayEnabled().then(function (enabled) {
    scTrayEnabled.checked = !!enabled;
  });
  App.GetFlatpakScope().then(function (scope) {
    flatpakScopeSaved = scope === "user" ? "user" : "system";
    scFlatpak.value = flatpakScopeSaved;
  });
}
