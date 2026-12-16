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

// Docker :: Criar Container and Docker :: Gerenciar Containers.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

// ===========================================================================
// "Docker :: Criar Container" / "Docker :: Gerenciar Containers".
// ===========================================================================

// --- "Docker :: Criar Container" ------------------------------------------

let __dcCatalog = null;

// dockerQuickActionBusy is true while a Start, Stop or Restart of a row
// runs.
let dockerQuickActionBusy = false;

function dcFinalKind() {
  return dcKind.value === "__app__" ? dcAppType.value : dcKind.value;
}

function renderDcFields() {
  const kind = dcFinalKind();
  const prefill = kind === "mariadb" ? { dbPass: (__dcCatalog && __dcCatalog.__genPass) || "" } : {};
  dcFields.innerHTML = buildContainerFieldsHTML("dc", kind, __dcCatalog, prefill);
  wireMoodlePHPFilter("dc");
  wireFolderURLAutofill("dc");
}

// dcKindChanged shows the fields of the chosen kind. Before the catalog
// has loaded it does nothing: the catalog's load calls it again. A
// generated MariaDB password that arrives after the kind changed again is
// dropped, so it never rebuilds the form under what the user typed.
function dcKindChanged() {
  if (!__dcCatalog) return;
  dcAppTypeWrap.classList.toggle("hidden", dcKind.value !== "__app__");
  if (dcKind.value === "mariadb") {
    App.GenMariaDBPassword().then(latestOnly("dc-genpass", function (pass) {
      __dcCatalog.__genPass = pass;
      if (dcKind.value === "mariadb") renderDcFields();
    }));
  } else {
    invalidate("dc-genpass");
    renderDcFields();
  }
}
dcKind.addEventListener("change", dcKindChanged);
dcAppType.addEventListener("change", function () {
  if (__dcCatalog) renderDcFields();
});

// renderMkcertAlert shows the warning at the top of the screen while the
// Nginx container, whose creation runs "mkcert -install" for the first
// time (catalog.mkcertReady=false), is still to be created. That command
// can prompt for an admin password on its own, outside Perci's pkexec,
// and the GUI has no way to answer that prompt.
function renderMkcertAlert(catalog) {
  const show = !catalog.mkcertReady && !catalog.nginxExists;
  dcMkcertAlert.classList.toggle("hidden", !show);
  dcMkcertAlert.innerHTML = show
    ? LUCIDE.svg("triangleAlert", { size: 18 }) +
      "<span>" + escHTML(t("docker.mkcertAlert")) + "</span>"
    : "";
}

// renderLocalhostAlert shows why no container can be created while the
// localhost folder is turned off in Configurações, and disables Criar.
function renderLocalhostAlert(catalog) {
  const alert = document.getElementById("dc-localhost-alert");
  alert.classList.toggle("hidden", !catalog.localhostOff);
  alert.innerHTML = catalog.localhostOff
    ? LUCIDE.svg("triangleAlert", { size: 18 }) +
      "<span>" + escHTML(t("docker.localhostOff")) + "</span>"
    : "";
  btnDcCreate.disabled = !!catalog.localhostOff;
}

function renderDockerCreateScreen() {
  dcHint.textContent = "";
  App.GetDockerCreateCatalog().then(function (catalog) {
    __dcCatalog = catalog;
    renderLocalhostAlert(catalog);
    renderMkcertAlert(catalog);
    dcKind.querySelector('option[value="nginx"]').disabled = catalog.nginxExists;
    dcKind.querySelector('option[value="mariadb"]').disabled = catalog.mariadbExists;
    dcKind.querySelector('option[value="selenium"]').disabled = catalog.seleniumExists;
    (catalog.services || []).forEach(function (svc) {
      const opt = dcKind.querySelector('option[value="' + svc.name + '"]');
      if (opt) opt.disabled = svc.exists;
    });
    if (dcKind.selectedOptions[0] && dcKind.selectedOptions[0].disabled) {
      dcKind.value = catalog.nginxExists ? (catalog.mariadbExists ? "__app__" : "mariadb") : "nginx";
    }
    dcKindChanged();
  });
}

btnDcCreate.addEventListener("click", function () {
  if (running) return;
  const kind = dcFinalKind();
  const req = readContainerFieldsValues("dc", kind, __dcCatalog);
  beginRun(t("docker.run.create"), function () { return App.CreateDockerContainer(req); });
});

// --- MariaDB Backup and Restore ----------------------------------------------

// DB_ALL is the select value for "every database" (Backup) or "as it is in
// the file" (Restore); DB_NEW asks for the name of a new database.
const DB_ALL = "";
const DB_NEW = "\u0000new";
const VALID_DB_NAME = /^[A-Za-z0-9_$][A-Za-z0-9_$-]{0,63}$/;

// fillDatabaseSelect replaces select's options with the first option
// (value DB_ALL, label firstLabel), one per database and, when withNew,
// a last option to type a new database's name.
function fillDatabaseSelect(select, firstLabel, names, withNew) {
  select.innerHTML = "";
  const add = function (value, label) {
    const opt = document.createElement("option");
    opt.value = value;
    opt.textContent = label;
    select.appendChild(opt);
  };
  add(DB_ALL, firstLabel);
  (names || []).forEach(function (n) { add(n, n); });
  if (withNew) add(DB_NEW, t("db.restore.new"));
  select.value = DB_ALL;
}

// loadDatabases lists MariaDB's databases; on failure it shows the reason
// in hint and resolves to an empty list, so "all databases" still works.
function loadDatabases(hint) {
  hint.textContent = t("db.loading");
  return App.ListMariaDBDatabases().then(function (names) {
    hint.textContent = "";
    return names || [];
  }).catch(function (err) {
    hint.textContent = t("db.listFailed", { error: err });
    return [];
  });
}

// openBackupModal asks which database to dump, then opens the save dialog
// (in the backups folder when one is set) and runs the backup.
function openBackupModal() {
  const modal = document.getElementById("db-backup-modal");
  const select = document.getElementById("dbb-database");
  const hint = document.getElementById("dbb-hint");
  fillDatabaseSelect(select, t("db.all"), [], false);
  showDialog(modal);
  loadDatabases(hint).then(function (names) {
    fillDatabaseSelect(select, t("db.all"), names, false);
  });
  document.getElementById("btn-dbb-continue").onclick = function () {
    const database = select.value;
    modal.close();
    App.PickBackupPath(database).then(function (path) {
      if (!path || running) return; // re-checked: the dialog is async
      beginRun(t("docker.run.backup"), function () { return App.BackupMariaDBContainer(database, path); });
    }).catch(function (err) { openError(errorText(err)); });
  };
}

// restoreTarget returns the database the Restore modal points at: DB_ALL,
// an existing database or the typed new name.
function restoreTarget() {
  const value = document.getElementById("dbr-target").value;
  return value === DB_NEW ? document.getElementById("dbr-new").value.trim() : value;
}

// updateRestoreModal shows the new-name field and the warning for the
// current choice, and enables Restore only with a valid target.
function updateRestoreModal() {
  const isNew = document.getElementById("dbr-target").value === DB_NEW;
  document.getElementById("dbr-new-wrap").classList.toggle("hidden", !isNew);
  const target = restoreTarget();
  const valid = target === DB_ALL || VALID_DB_NAME.test(target);
  document.getElementById("btn-dbr-restore").disabled = !valid;
  document.getElementById("dbr-warning").textContent = target === DB_ALL
    ? t("docker.restoreConfirm")
    : (valid ? t("db.restore.intoWarning", { name: target }) : t("db.restore.badName"));
}

// openRestoreModal asks where the dump at path goes, then runs the
// restore.
function openRestoreModal(path) {
  const modal = document.getElementById("db-restore-modal");
  const select = document.getElementById("dbr-target");
  const hint = document.getElementById("dbr-hint");
  document.getElementById("dbr-file").textContent = path;
  document.getElementById("dbr-new").value = "";
  fillDatabaseSelect(select, t("db.restore.asIs"), [], true);
  select.onchange = updateRestoreModal;
  document.getElementById("dbr-new").oninput = updateRestoreModal;
  updateRestoreModal();
  showDialog(modal);
  loadDatabases(hint).then(function (names) {
    fillDatabaseSelect(select, t("db.restore.asIs"), names, true);
    updateRestoreModal();
  });
  document.getElementById("btn-dbr-restore").onclick = function () {
    const target = restoreTarget();
    if (running || !(target === DB_ALL || VALID_DB_NAME.test(target))) return;
    modal.close();
    beginRun(t("docker.run.restore"), function () { return App.RestoreMariaDBContainer(target, path); });
  };
}

// --- "Docker :: Gerenciar Containers" --------------------------------------

// iconButton builds a table row's icon-only action button: no background
// in any state, the icon takes the theme's accent color on hover (the
// error color for the trash icon).
function iconButton(name, title) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-xs o2-icon-btn" + (name === "trash2" ? " o2-icon-danger" : "");
  btn.title = title;
  btn.setAttribute("aria-label", title); // icon only: title alone isn't announced reliably
  btn.innerHTML = LUCIDE.svg(name, { size: 16 });
  return btn;
}

function openEditModal(row) {
  Promise.all([
    App.GetContainerForEdit(row.family, row.folder),
    App.GetDockerCreateCatalog(),
  ]).then(function (results) {
    const values = results[0];
    const catalog = results[1];
    editModalTitle.textContent = t("docker.editTitle", { name: row.name });
    editFields.innerHTML = buildContainerFieldsHTML("edit", values.kind, catalog, values);
    wireMoodlePHPFilter("edit");
    wireFolderURLAutofill("edit");
    const folderEl = document.getElementById("edit-folder");
    if (folderEl && row.family === "app") folderEl.disabled = true; // the folder is the container's identity: not editable

    btnEditSave.onclick = function () {
      const req = readContainerFieldsValues("edit", values.kind, catalog);
      req.folder = values.folder; // the original folder, even though its field is disabled
      editModal.close();
      beginRun(t("docker.run.edit", { name: row.name }), function () { return App.UpdateDockerContainer(req); });
    };
    editModal.showModal();
  }).catch(function (err) { openError(t("docker.editLoadFailed", { error: err })); });
}

// cronFailed reports whether an app's cron needs attention: its timer is
// not active or its last run failed.
function cronFailed(cron) {
  return !cron.timerActive || (!!cron.lastRun && !cron.running && cron.exitCode !== 0);
}

// cronText is the line under an app with its cron on: the timer state and
// the last run.
function cronText(folder, cron) {
  if (!cron.timerActive) return t("docker.cron.inactive", { app: folder });
  if (cron.running) return t("docker.cron.running");
  if (!cron.lastRun) return t("docker.cron.never");
  if (cron.exitCode !== 0) return t("docker.cron.failed", { time: cron.lastRun, code: cron.exitCode, app: folder });
  return t("docker.cron.last", { time: cron.lastRun });
}

function buildDockerRow(row) {
  const tr = document.createElement("tr");

  const tdType = document.createElement("td");
  tdType.textContent = row.family === "app"
    ? row.name + " (" + (CONTAINER_TYPE_LABELS[row.type] || row.type) + ")"
    : (CONTAINER_TYPE_LABELS[row.type] || row.type);
  if (row.cron) {
    const cron = document.createElement("p");
    cron.className = "text-xs o2-wrap " + (cronFailed(row.cron) ? "text-error" : "opacity-60");
    cron.textContent = cronText(row.folder, row.cron);
    tdType.appendChild(cron);
  }
  tr.appendChild(tdType);

  const tdStatus = document.createElement("td");
  tdStatus.innerHTML = statusBadgeHTML(row.status, row.dockerError);
  tr.appendChild(tdStatus);

  function setRowLoading() {
    tdStatus.innerHTML = '<span class="loading loading-spinner loading-sm"></span>';
  }
  // refreshRowStatus re-reads the table once, keeping the rows on screen
  // until the new ones arrive.
  function refreshRowStatus() {
    renderDockerListScreen(true);
  }
  // A quick action runs one at a time, on any row: the backend refuses a
  // second one while the first runs.
  function wireQuickAction(btn, fn) {
    btn.addEventListener("click", function () {
      if (running || dockerQuickActionBusy) return;
      dockerQuickActionBusy = true;
      invalidateDashboardStats();
      setRowLoading();
      fn().then(refreshRowStatus).catch(function (err) {
        refreshRowStatus();
        openError(errorText(err));
      }).finally(function () { dockerQuickActionBusy = false; });
    });
  }

  const tdActions = document.createElement("td");
  const wrap = document.createElement("div");
  wrap.className = "flex gap-1 flex-wrap";

  const btnStart = iconButton("play", t("docker.start"));
  wireQuickAction(btnStart, function () { return App.StartDockerContainer(row.folder); });
  wrap.appendChild(btnStart);

  const btnStop = iconButton("square", t("docker.stop"));
  wireQuickAction(btnStop, function () { return App.StopDockerContainer(row.folder); });
  wrap.appendChild(btnStop);

  const btnRestart = iconButton("rotateCw", t("docker.restart"));
  wireQuickAction(btnRestart, function () { return App.RestartDockerContainer(row.folder); });
  wrap.appendChild(btnRestart);

  const btnRecreate = iconButton("refreshCw", t("docker.recreate"));
  btnRecreate.addEventListener("click", function () {
    if (running) return;
    openConfirm(t("docker.recreate"), t("docker.recreateConfirm", { name: row.name }), function () {
      if (running) return; // re-checked: the confirm dialog is async
      beginRun(t("docker.run.recreate", { name: row.name }), function () { return App.RecreateDockerContainer(row.family, row.folder); });
    });
  });
  wrap.appendChild(btnRecreate);

  const btnUpdateImage = iconButton("circleArrowUp", t("docker.updateImage"));
  btnUpdateImage.addEventListener("click", function () {
    if (running) return;
    openConfirm(t("docker.updateImage"), updateImageMessage(row), function () {
      if (running) return; // re-checked: the confirm dialog is async
      beginRun(t("docker.run.updateImage", { name: row.name }), function () { return App.UpdateDockerContainerImage(row.family, row.folder); });
    });
  });
  wrap.appendChild(btnUpdateImage);

  if (row.legacyCommands) {
    const btnMigrate = iconButton("terminal", t("docker.migrate"));
    btnMigrate.classList.add("text-warning");
    btnMigrate.addEventListener("click", function () {
      if (running) return;
      openConfirm(t("docker.migrate"), t("docker.migrateConfirm", { name: row.name, folder: row.folder }), function () {
        if (running) return; // re-checked: the confirm dialog is async
        beginRun(t("docker.run.migrate", { folder: row.folder }), function () { return App.MigrateAppCommand(row.folder); });
      });
    });
    wrap.appendChild(btnMigrate);
  }

  if (row.family === "app" && row.type === "moodle") {
    const btnMoodle = iconButton("settings", t("docker.moodle.title"));
    btnMoodle.addEventListener("click", function () { openMoodleSetup(row); });
    wrap.appendChild(btnMoodle);
  }
  if (row.canInstallMoodle) {
    const btnInstall = iconButton("package", t("docker.install.title"));
    btnInstall.addEventListener("click", function () { openMoodleInstall(row); });
    wrap.appendChild(btnInstall);
  }

  if (row.webUrl) {
    const btnOpen = iconButton("externalLink", t("docker.openService"));
    btnOpen.addEventListener("click", function () { Browser.OpenURL(row.webUrl); });
    wrap.appendChild(btnOpen);
  }

  const btnLogs = iconButton("scrollText", t("docker.logs"));
  btnLogs.addEventListener("click", function () { openLogs(row.folder, row.name); });
  wrap.appendChild(btnLogs);

  if (row.canEdit) {
    const btnEdit = iconButton("pencil", t("docker.edit"));
    btnEdit.addEventListener("click", function () {
      if (running) return;
      openEditModal(row);
    });
    wrap.appendChild(btnEdit);
  }

  if (row.hasDb) {
    const btnBackup = iconButton("download", t("docker.backup"));
    btnBackup.addEventListener("click", function () {
      if (running) return;
      openBackupModal();
    });
    wrap.appendChild(btnBackup);

    const btnRestore = iconButton("upload", t("docker.restore"));
    btnRestore.addEventListener("click", function () {
      if (running) return;
      App.PickRestorePath().then(function (path) {
        if (!path || running) return; // re-checked: the dialog is async
        openRestoreModal(path);
      });
    });
    wrap.appendChild(btnRestore);
  }

  const btnRemove = iconButton("trash2", t("docker.remove"));
  btnRemove.addEventListener("click", function () {
    if (running) return;
    openConfirm(t("docker.remove"), t("docker.removeConfirm", { name: row.name }), function () {
      setRowLoading();
      App.RemoveDockerContainer(row.family, row.folder).then(function () {
        renderDockerListScreen();
      }).catch(function (err) {
        refreshRowStatus();
        openError(errorText(err));
      });
    });
  });
  wrap.appendChild(btnRemove);

  tdActions.appendChild(wrap);
  tr.appendChild(tdActions);
  return tr;
}

// updateImageMessage is the confirmation text of a row's "Atualizar
// imagem": what is downloaded and recreated, and what is kept.
function updateImageMessage(row) {
  const kept = " " + t("docker.updateImageKept");
  if (row.family === "mariadb") return t("docker.updateImageMariaDB") + kept;
  if (row.family === "nginx") return t("docker.updateImageNginx") + kept;
  if (row.family === "selenium") return t("docker.updateImageSelenium") + kept;
  if (row.family === "service") return t("docker.updateImageService", { name: row.name }) + kept;
  return t("docker.updateImageApp", { name: row.name }) + kept;
}

// --- "Configuração do Moodle" ---------------------------------------------

// __moodleSetup holds the MoodleSetup shown in the Moodle modal, for its
// copy buttons.
let __moodleSetup = null;

// behatCommandsText is the text of the modal's Behat command block: the
// test site's initialization, then one run command per plugin component.
function behatCommandsText(behat) {
  return [behat.initCommand].concat(behat.runCommands || []).join("\n");
}

// openMoodleInstall asks which stable branch to put in the empty folder
// of a Moodle app row, listing the ones of its Moodle version (newest
// first), then runs the installation.
function openMoodleInstall(row) {
  const modal = document.getElementById("moodle-install-modal");
  const select = document.getElementById("mi-branch");
  const hint = document.getElementById("mi-hint");
  const btn = document.getElementById("btn-mi-install");
  document.getElementById("mi-app").textContent = row.name + " (" + row.folder + ")";
  select.innerHTML = "";
  btn.disabled = true;
  hint.textContent = t("docker.install.loading");
  showDialog(modal);
  App.GetMoodleBranches(row.folder).then(latestOnly("moodle-branches", function (branches) {
    branches = branches || [];
    branches.forEach(function (b) {
      const opt = document.createElement("option");
      opt.value = b.name;
      opt.textContent = b.version + " (" + b.name + ")";
      select.appendChild(opt);
    });
    if (branches.length) select.value = branches[0].name;
    btn.disabled = branches.length === 0;
    hint.textContent = branches.length ? t("docker.install.hint") : t("docker.install.noBranches");
  })).catch(function (err) {
    hint.textContent = errorText(err);
  });
  btn.onclick = function () {
    const branch = select.value;
    if (!branch || running) return;
    modal.close();
    beginRun(t("docker.install.title"), function () { return App.InstallMoodle(row.folder, branch); });
  };
}

// openMoodleSetup fills and shows the Moodle modal of a Moodle app row: the
// config.php lines, how the Composer dependencies are installed and, with
// the Behat test site on, the Behat commands and whether @javascript
// scenarios run.
function openMoodleSetup(row) {
  App.GetMoodleSetup(row.folder).then(function (setup) {
    __moodleSetup = setup;
    moodleModalTitle.textContent = t("docker.moodle.titleFor", { name: row.name });
    moodleModalIntro.textContent = t("docker.moodle.intro", { url: setup.wwwroot });
    moodleModalConfig.textContent = setup.configPhp;
    moodleModalComposer.textContent = t("docker.moodle.composer", { folder: row.folder });
    const behat = setup.behat;
    moodleModalBehat.classList.toggle("hidden", !behat);
    moodleModalCommands.textContent = behat ? behatCommandsText(behat) : "";
    moodleModalNote.textContent = !behat ? "" :
      t(behat.selenium ? "docker.moodle.withSelenium" : "docker.moodle.withoutSelenium", { url: behat.wwwroot });
    showDialog(moodleModal);
  }).catch(function (err) { openError(errorText(err)); });
}

// copyMoodleText copies text to the clipboard and briefly says so on btn.
function copyMoodleText(btn, text) {
  Clipboard.SetText(text).then(function () {
    btn.textContent = t("docker.moodle.copied");
    setTimeout(function () { btn.textContent = t("docker.moodle.copy"); }, 1500);
  }).catch(function (err) { openError(errorText(err)); });
}

btnMoodleCopyConfig.addEventListener("click", function () {
  if (__moodleSetup) copyMoodleText(btnMoodleCopyConfig, __moodleSetup.configPhp);
});
btnMoodleCopyCommands.addEventListener("click", function () {
  if (__moodleSetup && __moodleSetup.behat) copyMoodleText(btnMoodleCopyCommands, behatCommandsText(__moodleSetup.behat));
});

btnDockerlistUpdateAll.addEventListener("click", function () {
  if (running) return;
  openConfirm(t("docker.updateImages"), t("docker.updateImagesConfirm"),
    function () {
      if (running) return; // re-checked: the confirm dialog is async
      beginRun(t("docker.updateImages"), function () { return App.UpdateAllDockerImages(); });
    });
});

// renderDockerListScreen reads the containers and rebuilds the table; with
// keepRows true the current rows stay until the new ones arrive (the
// screen dispatch passes the menu item, which keeps nothing).
function renderDockerListScreen(keepRows) {
  if (keepRows !== true) dockerlistRows.innerHTML = "";
  App.GetContainerRows().then(latestOnly("dockerlist", function (rows) {
    rows = rows || [];
    dockerlistRows.innerHTML = "";
    dockerlistEmpty.classList.toggle("hidden", rows.length > 0);
    dockerlistToolbar.classList.toggle("hidden", rows.length === 0);
    rows.forEach(function (row) { dockerlistRows.appendChild(buildDockerRow(row)); });
  }));
}
