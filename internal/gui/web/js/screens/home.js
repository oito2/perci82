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

// Visão Geral (dashboard, Atualização, Desinstalar) and Configurações (theme,
// language), shared by both applications. Each application
// defines renderAppDashboardStats() and renderAppSelfConfig() for its own
// parts of these screens, and the Desinstalar button's handler.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

// --- "Home :: Visão Geral" (dashboard — also the screen's initial
// state: #dashboard-container is visible by default, without going
// through selectItem). Brings together 3 blocks: the stats (GetAppVersion plus
// renderAppDashboardStats), "Atualização" and "Desinstalar".
// dashboardRunningAction marks the uninstall as the action in progress —
// App's "action-done" event only has the actionId "dashboard" to go on.
// -------------------------------------------------------------------------
let dashboardRunningAction = null;

// The cards of Visão Geral (renderAppDashboardStats) run system and Docker
// queries: reopening the screen re-reads them at most every minute, unless
// forced or invalidated by an action that ended (invalidateDashboardStats).
const DASHBOARD_RECHECK_MS = 60 * 1000;
let dashboardStatsAt = 0;

function renderDashboardStats(force) {
  App.GetAppVersion().then(function (v) {
    dashboardVersion.textContent = v;
  });
  if (!force && dashboardStatsAt && Date.now() - dashboardStatsAt < DASHBOARD_RECHECK_MS) return;
  dashboardStatsAt = Date.now();
  renderAppDashboardStats();
}

// invalidateDashboardStats makes the next visit to Visão Geral read its
// cards again — called when an action ends, since it may have changed
// what they count.
function invalidateDashboardStats() {
  dashboardStatsAt = 0;
}

// --- "Atualização" (embedded in Visão Geral) ----------------------
// Reopening Visão Geral re-checks the newest version at most every 10
// minutes; force (the "Verificar" button) always does. The package manager
// installs the update.
const SELF_UPDATE_RECHECK_MS = 10 * 60 * 1000;
let selfUpdateCheckedAt = 0;
// selfUpdateState is what the status line shows: { key, args } of its
// message and the version badge's — kept so a language switch rewrites
// them without a new check.
let selfUpdateState = { key: "dashboard.checking", args: null, badge: null };

// The version badge of Visão Geral, when the page has one: "up to date" or
// "update available" after a successful check, hidden otherwise.
const dashboardVersionBadge = document.getElementById("dashboard-version-badge");
const VERSION_BADGES = {
  upToDate: { key: "dashboard.badgeUpToDate", cls: "badge badge-sm badge-success" },
  update: { key: "dashboard.badgeUpdate", cls: "badge badge-sm badge-warning" },
};

function showSelfUpdateState(key, args, badge) {
  selfUpdateState = { key: key, args: args || null, badge: badge || null };
  suStatus.textContent = t(key, args);
  if (!dashboardVersionBadge) return;
  const b = VERSION_BADGES[badge];
  dashboardVersionBadge.className = b ? b.cls : "badge badge-sm hidden";
  dashboardVersionBadge.textContent = b ? t(b.key) : "";
}

// The upgrade row of "Atualização": the package manager's command, shown
// when a newer release exists and the app runs from its package.
const suUpgrade = document.getElementById("su-upgrade");
const suUpgradeCmd = document.getElementById("su-upgrade-cmd");
const btnSuCopy = document.getElementById("btn-su-copy");

function showUpgradeCommand(command) {
  suUpgradeCmd.textContent = command || "";
  suUpgrade.classList.toggle("hidden", !command);
}

// packageInfo resolves to App.GetPackageInfo()'s answer, {} when it fails.
function packageInfo() {
  return App.GetPackageInfo().catch(function () { return {}; });
}

function loadSelfUpdateStatus(force) {
  if (!force && selfUpdateCheckedAt && Date.now() - selfUpdateCheckedAt < SELF_UPDATE_RECHECK_MS) return;
  selfUpdateCheckedAt = Date.now();
  showSelfUpdateState("dashboard.checking");
  showUpgradeCommand("");
  Promise.all([App.GetSelfUpdateInfo(), packageInfo()]).then(function (res) {
    const info = res[0];
    const pkg = res[1] || {};
    if (info.error) {
      selfUpdateCheckedAt = 0; // retried on the next visit
      showSelfUpdateState("dashboard.checkFailed", { error: info.error });
      return;
    }
    if (info.updateAvailable) {
      showSelfUpdateState("dashboard.updateAvailable", { app: document.title, version: info.latestVersion }, "update");
      if (pkg.packaged) showUpgradeCommand(pkg.upgradeCommand);
    } else {
      showSelfUpdateState("dashboard.upToDate", { app: document.title }, "upToDate");
    }
  }).catch(function (err) {
    selfUpdateCheckedAt = 0;
    showSelfUpdateState("dashboard.checkFailed", { error: err });
  });
}

// A language switch rewrites the status line in the new language.
onLocaleChange(function () { showSelfUpdateState(selfUpdateState.key, selfUpdateState.args, selfUpdateState.badge); });

btnSuCheck.addEventListener("click", function () {
  if (running) return;
  loadSelfUpdateStatus(true);
});

// copyText copies text and shows "Copiado" on button for a moment.
function copyText(button, text) {
  Clipboard.SetText(text).then(function () {
    button.textContent = t("oito2.copied");
    setTimeout(function () { button.textContent = t("action.copy"); }, 1500);
  }).catch(function () { openError(t("oito2.copyFailed")); });
}

btnSuCopy.addEventListener("click", function () { copyText(btnSuCopy, suUpgradeCmd.textContent); });

// --- After "Desinstalar" -----------------------------------------------
// A successful uninstall cleaned up what is the user's: the window shows
// the command that removes the package, and "Fechar" quits the app.
const uninstallDoneModal = document.getElementById("uninstall-done-modal");
const uninstallDoneText = document.getElementById("uninstall-done-text");
const uninstallDoneRow = document.getElementById("uninstall-done-row");
const uninstallDoneCmd = document.getElementById("uninstall-done-cmd");
const btnUninstallDoneCopy = document.getElementById("btn-uninstall-done-copy");

function showUninstallDone() {
  return packageInfo().then(function (pkg) {
    const command = (pkg && pkg.packaged && pkg.removeCommand) || "";
    uninstallDoneText.textContent = t(command ? "dashboard.uninstallDonePackaged" : "dashboard.uninstallDoneOther", { app: document.title });
    uninstallDoneCmd.textContent = command;
    uninstallDoneRow.classList.toggle("hidden", !command);
    showDialog(uninstallDoneModal);
  });
}

btnUninstallDoneCopy.addEventListener("click", function () { copyText(btnUninstallDoneCopy, uninstallDoneCmd.textContent); });
document.getElementById("btn-uninstall-done-quit").addEventListener("click", function () {
  App.QuitApp().catch(function (err) { openError(err); });
});

// --- "Home :: Configurar" (self-config) ---------------------------------
// Tema — "Definido pelo sistema" or one of the OITO2 presets; a click
// applies and persists right away, with no "Salvar" button involved, and
// goes back to the previous theme when it can't be saved.
function renderThemeGrid(current) {
  App.GetThemeOptions().then(function (options) {
    cfgThemeGrid.innerHTML = "";
    (options || []).forEach(function (option) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "btn btn-sm justify-start" + (option.id === current ? " btn-active" : "");
      if (option.id === "system") {
        // Relabeled by applyI18n on a language switch.
        btn.setAttribute("data-i18n", "settings.system");
        btn.textContent = t("settings.system");
      } else {
        btn.textContent = option.label;
      }
      // A theme that can't be saved is undone, so the grid never shows a
      // choice that wasn't applied.
      btn.addEventListener("click", function () {
        const previous = themeChoice;
        applyTheme(option.id);
        App.SetTheme(option.id).catch(function (err) {
          applyTheme(previous);
          renderThemeGrid(previous);
          openError(t("settings.themeSaveFailed", { error: err }));
        });
        renderThemeGrid(option.id);
      });
      cfgThemeGrid.appendChild(btn);
    });
  });
}

// Idioma — "Definido pelo sistema" or one of the supported languages,
// each under its own name; a change persists it and switches the
// interface at once.
const cfgLanguage = document.getElementById("cfg-language");

function renderLanguageSelect() {
  Promise.all([App.GetLanguageOptions(), App.GetLanguage()]).then(function (r) {
    const current = (r[1] && r[1].choice) || "system";
    cfgLanguage.innerHTML = "";
    (r[0] || []).forEach(function (option) {
      const opt = document.createElement("option");
      opt.value = option.id;
      if (option.id === "system") {
        // Relabeled by applyI18n on a language switch.
        opt.setAttribute("data-i18n", "settings.system");
        opt.textContent = t("settings.system");
      } else {
        opt.textContent = option.label;
      }
      cfgLanguage.appendChild(opt);
    });
    cfgLanguage.value = current;
  });
}

cfgLanguage.addEventListener("change", function () {
  App.SetLanguage(cfgLanguage.value).then(function (state) {
    return setLocale(state.locale);
  }).catch(function (err) {
    openError(t("settings.languageSaveFailed", { error: err }));
    renderLanguageSelect();
  });
});

function renderSelfConfigScreen() {
  App.GetTheme().then(renderThemeGrid);
  renderLanguageSelect();
  renderAppSelfConfig();
}

// Re-runs the whole Visão Geral screen — on every selection of the
// section (the buttons' click listeners were attached once, outside
// selectItem's dispatch, since this screen isn't recreated like the
// others).
function renderDashboardScreen() {
  renderDashboardStats();
  loadSelfUpdateStatus();
}

SCREENS.dashboard = { el: dashboardContainer, render: renderDashboardScreen };
SCREENS["self-config"] = { el: selfconfigContainer, noTerminal: true, render: renderSelfConfigScreen };
