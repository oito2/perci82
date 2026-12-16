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

// Perci82 System "Linux" screens: Pós-instalação, Atualizar Sistema and the Fontes/Templates/Flatpak checklists.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

// --- "Linux :: Pós-instalação" — one row per item of the detected
// profile, each with its own "Aplicar" button. An applied item shows a
// disabled "Aplicado" button; an item whose dependsOn isn't applied yet
// has its button disabled with a "Requer: <item>" hint. ------------------

// postinstallButtons holds the "Aplicar" buttons of the rows on screen —
// all of them are disabled while one item runs.
let postinstallButtons = [];

// buildPostinstallRow builds the <li> of act: label, description and,
// when blocked by its dependency, the "Requer" hint, plus the button.
// applied maps action ID -> applied; labels maps action ID -> label.
function buildPostinstallRow(act, applied, labels) {
  const li = document.createElement("li");
  li.className = "flex items-start justify-between gap-4";

  const textWrap = document.createElement("div");
  const label = document.createElement("p");
  label.className = "font-medium";
  label.textContent = act.label;
  textWrap.appendChild(label);
  if (act.description) {
    const desc = document.createElement("p");
    desc.className = "text-sm opacity-70";
    desc.textContent = act.description;
    textWrap.appendChild(desc);
  }

  const btn = document.createElement("button");
  btn.className = "btn btn-sm btn-primary shrink-0 mr-4";
  btn.id = "pi-apply-" + act.id;
  const blocked = !!act.dependsOn && !applied[act.dependsOn];
  if (applied[act.id]) {
    btn.textContent = t("postinstall.applied");
    btn.disabled = true;
  } else {
    btn.textContent = t("postinstall.apply");
    // A row built during a run starts disabled; the screen re-renders when
    // the run ends.
    btn.disabled = blocked || running;
    if (blocked) {
      const hint = document.createElement("p");
      hint.className = "text-sm text-warning";
      hint.textContent = t("postinstall.requires", { item: labels[act.dependsOn] || act.dependsOn });
      textWrap.appendChild(hint);
    }
    btn.addEventListener("click", function () {
      beginRun(act.label, function () { return App.RunPostinstallAction(act.id); }, { buttons: postinstallButtons, maxSteps: 1 });
    });
  }

  li.appendChild(textWrap);
  li.appendChild(btn);
  return { li: li, button: btn, enabled: !applied[act.id] && !blocked };
}

function renderPostinstallScreen() {
  postinstallUnsupported.classList.add("hidden");
  postinstallSupported.classList.add("hidden");
  postinstallActionsList.innerHTML = "";
  postinstallButtons = [btnPiPending];
  btnPiPending.disabled = true;
  renderPostinstallPending();

  const status = App.GetPostinstallStatus().catch(function () { return {}; });
  Promise.all([getPostinstallProfile(), status]).then(latestOnly("postinstall", function (results) {
    const profile = results[0];
    const applied = results[1] || {};
    if (!profile || !profile.supported) {
      postinstallUnsupported.classList.remove("hidden");
      return;
    }
    postinstallSupported.classList.remove("hidden");
    postinstallTitle.textContent = t("postinstall.title", { system: profile.label });

    const actions = profile.actions || [];
    const labels = {};
    actions.forEach(function (act) { labels[act.id] = act.label; });
    postinstallActionsList.innerHTML = "";
    actions.forEach(function (act) {
      const row = buildPostinstallRow(act, applied, labels);
      // Only the buttons that can run are re-enabled when a run ends.
      if (row.enabled) postinstallButtons.push(row.button);
      postinstallActionsList.appendChild(row.li);
    });
  }));
}

// "Aplicar pendentes" lists what it would apply and asks before running.
// pendingCount is the number of items in the Itens pendentes card.
let pendingCount = 0;

// renderPostinstallPending lists, in the card, the items "Aplicar
// pendentes" would apply, in order; the button is enabled only when there
// is one.
function renderPostinstallPending() {
  pendingCount = 0;
  piPendingList.innerHTML = "";
  piPendingStatus.textContent = t("pending.checking");
  App.GetPostinstallPending().then(latestOnly("postinstall-pending", function (labels) {
    labels = labels || [];
    pendingCount = labels.length;
    piPendingStatus.textContent = labels.length ? "" : t("postinstall.nothingPending");
    labels.forEach(function (label) {
      const li = document.createElement("li");
      li.textContent = label;
      piPendingList.appendChild(li);
    });
    btnPiPending.disabled = running || labels.length === 0;
  })).catch(function (err) { piPendingStatus.textContent = t("pending.failed", { error: err }); });
}

btnPiPending.addEventListener("click", function () {
  if (running || pendingCount === 0) return;
  openConfirm(t("postinstall.applyPending"), t("postinstall.pendingConfirm", { count: pendingCount }), function () {
    beginRun(t("postinstall.applyPending"), function () { return App.RunPostinstallPending(); },
      { buttons: postinstallButtons, maxSteps: pendingCount });
  });
});

// --- "Linux :: Atualizar Sistema" — a status bar with just "Sistema",
// fed by the same source (GetPostinstallProfile) as the "Sistema" stat on
// Home :: Visão Geral. #simple-container is only used by this screen
// today (every other item with an ActionID falls into one of the
// dedicated modes below), so this runs without checking which item is
// selected. --------------------------------------------------------------
function loadSimpleSystemStat() {
  simpleSystemLabel.textContent = "—";
  getPostinstallProfile().then(function (profile) {
    simpleSystemLabel.textContent = (profile && profile.supported) ? profile.label : t("shell.unknownSystem");
  });
}

// --- "Linux" checklists (fonts, templates, Flatpak apps) --------------------
MULTISELECT_SCREENS.fonts = {
  fetch: function () { return App.GetFontsInfo(); },
  run: function (ids) { return App.RunFonts(ids); },
};
MULTISELECT_SCREENS.templates = {
  fetch: function () { return App.GetTemplatesInfo(); },
  run: function (ids) { return App.RunTemplates(ids); },
};
MULTISELECT_SCREENS["flatpak-apps"] = {
  fetch: function () { return App.GetFlatpakAppsInfo(); },
  run: function (ids) { return App.RunFlatpakApps(ids); },
  afterRender: function (items, labels) {
    const updates = App.GetFlatpakUpdates().catch(function () { return []; });
    renderFlatpakBadges(labels, updates);
    renderInstalledFlatpaks(updates);
  },
};

// flatpakSearchButtons and flatpakInstalledButtons are the buttons of
// Buscar no Flathub and of Aplicativos instalados, disabled while a run is
// in progress. Each list is rebuilt only with its own section, so
// re-rendering one keeps the other's buttons.
let flatpakSearchButtons = [];
let flatpakInstalledButtons = [];

// updateBadge builds the "atualização disponível" badge.
function updateBadge() {
  const badge = document.createElement("span");
  badge.className = "badge badge-sm badge-info ml-2";
  badge.textContent = t("flathub.updateBadge");
  return badge;
}

// renderFlatpakBadges marks the suggested applications that have an update
// waiting; updates resolves to their IDs.
function renderFlatpakBadges(labels, updates) {
  updates.then(latestOnly("flatpak-badges", function (ids) {
    (ids || []).forEach(function (id) {
      if (labels[id]) labels[id].appendChild(updateBadge());
    });
  }));
}

// flatpakRow builds one application row: name, summary and ID, plus a
// button; update marks an application with an update waiting.
function flatpakRow(app, button, update) {
  const li = document.createElement("li");
  li.className = "flex items-start justify-between gap-4";
  const text = document.createElement("div");
  const name = document.createElement("p");
  name.className = "font-medium";
  name.textContent = app.name;
  if (update) name.appendChild(updateBadge());
  text.appendChild(name);
  if (app.summary) {
    const summary = document.createElement("p");
    summary.className = "text-sm opacity-70";
    summary.textContent = app.summary;
    text.appendChild(summary);
  }
  const id = document.createElement("p");
  id.className = "text-xs opacity-50 o2-wrap";
  id.textContent = app.id;
  text.appendChild(id);
  li.appendChild(text);
  li.appendChild(button);
  return li;
}

// flatpakRunButton builds a button that runs call as an action labeled
// label, after confirm when given, and adds it to list.
function flatpakRunButton(list, text, label, call, confirm) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-sm shrink-0";
  btn.textContent = text;
  btn.disabled = running;
  btn.addEventListener("click", function () {
    if (running) return;
    const run = function () {
      beginRun(label, call, { buttons: multiselectButtons().concat(flatpakSearchButtons, flatpakInstalledButtons) });
    };
    if (confirm) {
      openConfirm(label, confirm, run);
      return;
    }
    run();
  });
  list.push(btn);
  return btn;
}

// renderInstalledFlatpaks lists every installed application, each with
// "Remover"; updates resolves to the IDs with an update waiting.
function renderInstalledFlatpaks(updates) {
  flatpakInstalledButtons = [];
  flatpakInstalled.innerHTML = "";
  flatpakInstalledStatus.textContent = t("pending.checking");
  Promise.all([App.GetInstalledFlatpaks(), updates]).then(latestOnly("flatpak-installed", function (results) {
    const apps = results[0] || [];
    const waiting = results[1] || [];
    flatpakInstalledStatus.textContent = apps.length ? t("flathub.installedCount", { count: apps.length }) : t("flathub.installedEmpty");
    apps.forEach(function (app) {
      const btn = flatpakRunButton(flatpakInstalledButtons, t("flathub.remove"), t("flathub.removing", { name: app.name }),
        function () { return App.RemoveFlatpak(app.id); }, t("flathub.removeConfirm", { name: app.name }));
      flatpakInstalled.appendChild(flatpakRow(app, btn, waiting.indexOf(app.id) >= 0));
    });
  })).catch(function () { flatpakInstalledStatus.textContent = t("flathub.installedEmpty"); });
}

// runFlathubSearch lists the Flathub applications found for the query, each
// with "Instalar" (or "Instalado").
function runFlathubSearch() {
  const query = flathubQuery.value.trim();
  if (query.length < 2) {
    flathubStatus.textContent = t("flathub.tooShort");
    return;
  }
  flathubResults.innerHTML = "";
  flatpakSearchButtons = [];
  flathubStatus.textContent = t("flathub.searching");
  btnFlathubSearch.disabled = true;
  App.SearchFlathub(query).then(latestOnly("flathub-search", function (apps) {
    btnFlathubSearch.disabled = false;
    apps = apps || [];
    flathubStatus.textContent = apps.length ? t("flathub.found", { count: apps.length }) : t("flathub.none");
    apps.forEach(function (app) {
      let btn;
      if (app.installed) {
        btn = document.createElement("button");
        btn.type = "button";
        btn.className = "btn btn-sm shrink-0";
        btn.textContent = t("flathub.installed");
        btn.disabled = true;
      } else {
        btn = flatpakRunButton(flatpakSearchButtons, t("flathub.install"), t("flathub.installing", { name: app.name }),
          function () { return App.InstallFlatpak(app.id); });
      }
      flathubResults.appendChild(flatpakRow(app, btn, false));
    });
  })).catch(function (err) {
    btnFlathubSearch.disabled = false;
    flathubStatus.textContent = t("flathub.failed", { error: err });
  });
}
flathubForm.addEventListener("submit", function (e) {
  e.preventDefault();
  runFlathubSearch();
});

// --- "Linux :: Atualizar Sistema": the simple screen (description + a
// single "Executar" button bound through ACTIONS) ------------------------------
ACTIONS["system-update"] = function () {
  return App.RunSystemUpdate({
    cleanJournal: suOptJournal.checked,
    autoremove: suOptAutoremove.checked,
    snapshot: suOptSnapshot.checked && !suOptSnapshot.disabled,
    firmware: suOptFirmware.checked && !suOptFirmware.disabled,
  });
};

// loadUpdateTools enables the Timeshift and fwupd options the system can
// run, showing why the others are off.
function loadUpdateTools() {
  App.GetUpdateTools().then(function (tools) {
    tools = tools || {};
    suOptSnapshot.disabled = !!tools.snapshotReason;
    if (suOptSnapshot.disabled) suOptSnapshot.checked = false;
    suOptSnapshotReason.textContent = tools.snapshotReason || "";
    suOptFirmware.disabled = !tools.firmware;
    if (suOptFirmware.disabled) suOptFirmware.checked = false;
    suOptFirmwareReason.textContent = tools.firmware ? "" : t("update.firmwareMissing");
  }).catch(function () {});
}

// renderPendingPreview lists what is pending, grouped; force asks the
// tools again instead of reusing a recent check.
function renderPendingPreview(force) {
  suPreviewGroups.innerHTML = "";
  suPreviewLists.classList.add("hidden");
  suPreviewStatus.textContent = t("pending.checking");
  btnSuPreview.disabled = true;
  App.GetPendingUpdates(force).then(latestOnly("pending-preview", function (info) {
    btnSuPreview.disabled = false;
    info = info || { total: 0, groups: [] };
    suPreviewStatus.textContent = info.total ? t("pending.total", { count: info.total }) : t("pending.none");
    if (info.listsNote) {
      suPreviewLists.textContent = info.listsNote;
      suPreviewLists.classList.remove("hidden");
    }
    (info.groups || []).forEach(function (g) {
      const box = document.createElement("details");
      box.className = "o2-card";
      const summary = document.createElement("summary");
      summary.className = "cursor-pointer font-medium";
      summary.textContent = g.failed ? t("pending.groupFailed", { title: g.title })
        : t("pending.group", { title: g.title, count: (g.items || []).length });
      box.appendChild(summary);
      const ul = document.createElement("ul");
      ul.className = "text-sm opacity-80 mt-2 o2-wrap";
      (g.items || []).forEach(function (line) {
        const li = document.createElement("li");
        li.textContent = line;
        ul.appendChild(li);
      });
      box.appendChild(ul);
      suPreviewGroups.appendChild(box);
    });
  })).catch(function (err) {
    btnSuPreview.disabled = false;
    suPreviewStatus.textContent = t("pending.failed", { error: err });
  });
}
btnSuPreview.addEventListener("click", function () { renderPendingPreview(true); });

function updateExecutarButton() {
  const item = window.__selectedItem;
  if (!item) {
    btnExecutar.disabled = true;
    btnExecutar.textContent = t("action.run");
    executarHint.textContent = t("action.selectItem");
    return;
  }
  if (!item.actionId) {
    btnExecutar.disabled = true;
    btnExecutar.textContent = item.button || t("action.run");
    executarHint.textContent = t("action.notImplemented");
    return;
  }
  btnExecutar.disabled = running;
  btnExecutar.textContent = item.button || t("action.run");
  executarHint.textContent = running ? t("action.runningHint") : "";
}

btnExecutar.addEventListener("click", function () {
  const item = window.__selectedItem;
  if (!item || !item.actionId || running) return;
  const fn = ACTIONS[item.actionId];
  if (!fn) {
    executarHint.textContent = t("action.noHandler", { id: item.actionId });
    return;
  }

  beginRun(item.title, fn);
  updateExecutarButton();
});
