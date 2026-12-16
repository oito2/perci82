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

// Perci82 Dev parts of Home: the Docker and repositories summary of Visão
// Geral, Desinstalar with its backups, and the workspace, project notes and
// tray settings of Configurações.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

const dashboardReposSummary = document.getElementById("dashboard-repos-summary");

// renderAppDashboardStats fills the "Contêineres Docker", "Diagnóstico" and
// "Repositórios" cards of Visão Geral.
function renderAppDashboardStats() {
  App.GetContainerRows().then(function (rows) {
    rows = rows || [];
    if (rows.length === 0) {
      dashboardDockerSummary.textContent = t("dashboard.dockerNone");
      return;
    }
    if (rows[0].dockerError) {
      dashboardDockerSummary.textContent = t("dashboard.dockerUnreachable");
      return;
    }
    const running = rows.filter(function (r) { return r.status === "running"; }).length;
    dashboardDockerSummary.textContent = t("dashboard.dockerRunning", { running: running, total: rows.length });
  });
  renderDashboardDiagnostics();
  App.GetRepositorySummary().then(function (sum) {
    dashboardReposSummary.textContent = !sum || sum.accounts === 0
      ? t("dashboard.reposNone")
      : t("dashboard.reposSummary", { accounts: sum.accounts, repos: sum.repos });
  }).catch(function () {
    dashboardReposSummary.textContent = "—";
  });
}

// --- "Desinstalar Perci82 Dev" (Visão Geral): the modal's options are
// unchecked each time (wireUninstall). Its "Desinstalar" asks, one after
// the other, where to save each backup that was checked (Docker in the
// format "Docker :: Exportar/Importar" reads, repositories in the one of
// "Repositórios :: Gerenciar Repositórios", AI contexts in the one of
// "Contextos de IA :: Exportar/Importar") and then starts the uninstall. A
// cancelled "Salvar Como" dialog aborts the whole uninstall instead of
// going on without the requested backup. Success closes the window
// (App.RunSelfUninstall handles that). -----------------------------------
wireUninstall({
  options: [su2BackupConfig, su2BackupRepos, su2BackupAI, su2RemoveDocker, su2RemoveConfig],
  collect: function () {
    const removeConfig = su2RemoveConfig.checked;
    const removeDocker = su2RemoveDocker.checked;

    // pick asks for one backup's path when wanted is set; "" means not
    // wanted, null means the dialog was cancelled.
    function pick(wanted, picker) {
      if (!wanted) return Promise.resolve("");
      return picker().then(function (path) { return path || null; });
    }

    // Each picker opens only after the previous one got a path; the first
    // cancelled dialog stops the chain.
    const wanted = [
      [su2BackupConfig.checked, App.PickUninstallBackupPath],
      [su2BackupRepos.checked, App.PickUninstallReposBackupPath],
      [su2BackupAI.checked, App.PickUninstallAIContextsBackupPath],
    ];
    return wanted.reduce(function (chain, w) {
      return chain.then(function (paths) {
        if (paths.indexOf(null) >= 0) return paths.concat([null]);
        return pick(w[0], w[1]).then(function (path) { return paths.concat([path]); });
      });
    }, Promise.resolve([])).then(function (paths) {
      if (paths.indexOf(null) >= 0) {
        openMessage(t("uninstall.cancelledTitle"), t("uninstall.cancelled"), false);
        return null;
      }
      return [removeConfig, removeDocker, paths[0], paths[1], paths[2]];
    }).catch(function (err) {
      openError(t("uninstall.pickFailed", { error: err }));
      return null;
    });
  },
});

// Bandeja do sistema — applies right away, same "no Salvar button"
// convention as the rest of the screen; unlike SetAppIcon, SetTrayEnabled
// has real immediate effect (SystemTray.New()/Destroy() at runtime, not
// just on the next launch). Reverts the checkbox if the call fails, so
// it doesn't lie about the actual state.
scTrayEnabled.addEventListener("change", function () {
  const enabled = scTrayEnabled.checked;
  App.SetTrayEnabled(enabled).catch(function (err) {
    scTrayEnabled.checked = !enabled;
    openError(t(enabled ? "settings.trayOnFailed" : "settings.trayOffFailed", { error: err }));
  });
});

// --- Ambiente de Trabalho ----------------------------------------------------
// The workspace, its structure and the badges come from
// App.GetWorkspaceState; every change is saved right away and the tab is
// rendered again from the saved state.

const scWsPath = document.getElementById("sc-ws-path");
const scWsBadge = document.getElementById("sc-ws-badge");
const scWsLocked = document.getElementById("sc-ws-locked");
const scLocalhostEnabled = document.getElementById("sc-localhost-enabled");
const scLocalhostBadge = document.getElementById("sc-localhost-badge");
const scLocalhostPath = document.getElementById("sc-localhost-path");
const scNotesEnabled = document.getElementById("sc-notes-enabled");
const scNotesBadge = document.getElementById("sc-notes-badge");
const scNotesPath = document.getElementById("sc-notes-path");
const btnScPickNotes = document.getElementById("btn-sc-pick-notes");
const scBackupsEnabled = document.getElementById("sc-backups-enabled");
const scBackupsBadge = document.getElementById("sc-backups-badge");
const scBackupsPath = document.getElementById("sc-backups-path");
const btnScPickBackups = document.getElementById("btn-sc-pick-backups");
const btnScCreateStructure = document.getElementById("btn-sc-create-structure");

// setFolderBadge shows whether a folder that is on exists on disk; a
// folder that is off gets no badge.
function setFolderBadge(badge, on, exists) {
  badge.classList.toggle("hidden", !on);
  badge.classList.toggle("badge-success", exists);
  badge.classList.toggle("badge-warning", !exists);
  badge.textContent = t(exists ? "settings.folder.exists" : "settings.folder.missing");
}

// scSaving is true while a setting of the tab is being saved; scState is
// the state the tab shows.
let scSaving = false;
let scState = null;

// applyScLocks disables every control of the tab while a setting is being
// saved, and otherwise the ones the shown state locks: the workspace and
// the localhost switch while a stack is registered.
function applyScLocks() {
  [btnScPickWorkspace, scLocalhostEnabled, scNotesEnabled, btnScPickNotes,
    scBackupsEnabled, btnScPickBackups, btnScCreateStructure].forEach(function (el) {
    el.disabled = scSaving;
  });
  if (scSaving || !scState) return;
  btnScPickWorkspace.disabled = scState.locked;
  scLocalhostEnabled.disabled = scState.locked && scState.localhostEnabled;
}

// renderScWorkspace fills the Ambiente de Trabalho tab from state.
function renderScWorkspace(state) {
  scState = state;
  const ws = state.workspace;
  scWsPath.textContent = ws.path || t("settings.workspace.default", { path: ws.suggested });
  setFolderBadge(scWsBadge, true, ws.exists);
  scWsLocked.classList.toggle("hidden", !state.locked);

  scLocalhostEnabled.checked = state.localhostEnabled;
  setFolderBadge(scLocalhostBadge, state.localhostEnabled, state.localhost.exists);
  scLocalhostPath.textContent = state.localhost.path;

  const notesOn = !!state.notes.path;
  scNotesEnabled.checked = notesOn;
  setFolderBadge(scNotesBadge, notesOn, state.notes.exists);
  scNotesPath.textContent = notesOn ? state.notes.path : t("settings.folder.suggested", { path: state.notes.suggested });

  const backupsOn = !!state.backups.path;
  scBackupsEnabled.checked = backupsOn;
  setFolderBadge(scBackupsBadge, backupsOn, state.backups.exists);
  scBackupsPath.textContent = backupsOn ? state.backups.path : t("settings.folder.suggested", { path: state.backups.suggested });

  const missing = !ws.exists ||
    (state.localhostEnabled && !state.localhost.exists) ||
    (notesOn && !state.notes.exists) ||
    (backupsOn && !state.backups.exists);
  btnScCreateStructure.classList.toggle("hidden", !missing);
  applyScLocks();
}

// loadScWorkspace fetches the saved state and renders the tab; only the
// answer of the latest request is shown.
function loadScWorkspace() {
  return App.GetWorkspaceState().then(latestOnly("sc-workspace", renderScWorkspace)).catch(function (err) {
    openError(errorText(err));
  });
}

// saveScSetting runs a saving call, reports its failure with errKey and
// renders the tab again from the saved state either way. One call runs at
// a time: the tab's controls stay disabled until it ends, and a call made
// meanwhile is ignored.
function saveScSetting(call, errKey) {
  if (scSaving) return Promise.resolve();
  scSaving = true;
  applyScLocks();
  return call().catch(function (err) {
    openError(t(errKey, { error: err }));
  }).then(function () {
    scSaving = false;
    return loadScWorkspace();
  }).then(applyScLocks);
}

btnScPickWorkspace.addEventListener("click", function () {
  App.PickWorkspaceFolder().then(function (path) {
    if (!path) return; // user cancelled the dialog
    saveScSetting(function () { return App.SetWorkspacePath(path); }, "settings.workspace.saveFailed");
  });
});

scLocalhostEnabled.addEventListener("change", function () {
  const on = scLocalhostEnabled.checked;
  saveScSetting(function () { return App.SetLocalhostEnabled(on); }, "settings.saveFailed");
});

scNotesEnabled.addEventListener("change", function () {
  const call = scNotesEnabled.checked
    ? function () { return App.UseDefaultProjectNotesFolder(); }
    : function () { return App.SetProjectNotesPath(""); };
  saveScSetting(call, "notes.saveFailed");
});

btnScPickNotes.addEventListener("click", function () {
  App.PickProjectNotesFolder().then(function (path) {
    if (!path) return; // "" when the dialog was cancelled
    saveScSetting(function () { return App.SetProjectNotesPath(path); }, "notes.saveFailed");
  });
});

scBackupsEnabled.addEventListener("change", function () {
  const call = scBackupsEnabled.checked
    ? function () { return App.UseDefaultBackupsFolder(); }
    : function () { return App.SetBackupsPath(""); };
  saveScSetting(call, "settings.saveFailed");
});

btnScPickBackups.addEventListener("click", function () {
  App.PickBackupsFolder().then(function (path) {
    if (!path) return;
    saveScSetting(function () { return App.SetBackupsPath(path); }, "settings.saveFailed");
  });
});

btnScCreateStructure.addEventListener("click", function () {
  saveScSetting(function () { return App.CreateWorkspaceStructure(); }, "settings.structure.createFailed");
});

// --- Normalizar permissões -------------------------------------------------

const permModal = document.getElementById("perm-modal");
const permStatus = document.getElementById("perm-status");
const permList = document.getElementById("perm-list");
const btnPermOpen = document.getElementById("btn-perm-open");
const btnPermApply = document.getElementById("btn-perm-apply");

// permFolders holds the folders of the last GetPermissionFolders.
let permFolders = [];

// checkedPermFolders returns the paths of the checked folders.
function checkedPermFolders() {
  return Array.from(permList.querySelectorAll("input[data-path]"))
    .filter(function (box) { return box.checked; })
    .map(function (box) { return box.dataset.path; });
}

// updatePermApply enables Aplicar ajustes when a checked folder has
// items to change.
function updatePermApply() {
  const chosen = checkedPermFolders();
  btnPermApply.disabled = !permFolders.some(function (f) {
    return f.toFix > 0 && chosen.indexOf(f.path) >= 0;
  });
}

// buildPermRow returns the checkbox row of one folder: its label relative
// to the workspace and how many items would change.
function buildPermRow(folder) {
  const label = document.createElement("label");
  label.className = "label cursor-pointer justify-start gap-3";
  const box = document.createElement("input");
  box.type = "checkbox";
  box.className = "checkbox";
  box.dataset.path = folder.path;
  box.checked = folder.checked;
  box.addEventListener("change", updatePermApply);
  label.appendChild(box);
  const name = document.createElement("span");
  name.className = "label-text grow";
  name.textContent = folder.label;
  name.title = folder.path;
  label.appendChild(name);
  const count = document.createElement("span");
  count.className = "badge badge-sm " + (folder.toFix > 0 ? "badge-warning" : "badge-ghost");
  count.textContent = t("perm.count", { count: folder.toFix });
  if (folder.foreign > 0) count.title = t("perm.foreign", { count: folder.foreign });
  label.appendChild(count);
  return label;
}

// openPermModal lists the workspace's MEGA sync folders, counting their
// items first.
function openPermModal() {
  permFolders = [];
  permList.innerHTML = "";
  btnPermApply.disabled = true;
  permStatus.textContent = t("perm.scanning");
  showDialog(permModal);
  App.GetPermissionFolders().then(function (folders) {
    permFolders = folders || [];
    permStatus.textContent = permFolders.length ? t("perm.choose") : t("perm.none");
    permFolders.forEach(function (f) { permList.appendChild(buildPermRow(f)); });
    updatePermApply();
  }).catch(function (err) {
    permStatus.textContent = "";
    permModal.close();
    openError(errorText(err));
  });
}

btnPermOpen.addEventListener("click", function () {
  if (running) return;
  openPermModal();
});

btnPermApply.addEventListener("click", function () {
  const chosen = checkedPermFolders();
  if (running || !chosen.length) return;
  permModal.close();
  // Configurações has no inner tabs; the run log needs them.
  tabLabelDesc.classList.remove("hidden");
  tabLabelTerminal.classList.remove("hidden");
  beginRun(t("perm.title"), function () { return App.NormalizePermissions(chosen); });
});

// renderAppSelfConfig fills the tray toggle and the Ambiente de Trabalho
// tab of Configurações.
function renderAppSelfConfig() {
  App.GetTrayEnabled().then(function (enabled) {
    scTrayEnabled.checked = enabled;
  });
  loadScWorkspace();
}
