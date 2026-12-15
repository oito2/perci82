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
    btn.disabled = blocked;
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
  return { li: li, button: btn, enabled: !btn.disabled };
}

function renderPostinstallScreen() {
  postinstallUnsupported.classList.add("hidden");
  postinstallSupported.classList.add("hidden");
  postinstallActionsList.innerHTML = "";
  postinstallButtons = [btnPiPending];
  btnPiPending.disabled = running;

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
btnPiPending.addEventListener("click", function () {
  if (running) return;
  App.GetPostinstallPending().then(function (labels) {
    labels = labels || [];
    if (labels.length === 0) {
      openMessage(t("postinstall.applyPending"), t("postinstall.nothingPending"), false);
      return;
    }
    const list = labels.map(function (l, i) { return (i + 1) + ". " + l; }).join("\n");
    openConfirm(t("postinstall.applyPending"), t("postinstall.pendingConfirm", { items: list }), function () {
      beginRun(t("postinstall.applyPending"), function () { return App.RunPostinstallPending(); },
        { buttons: postinstallButtons, maxSteps: labels.length });
    });
  }).catch(function (err) { openError(err); });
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
    renderFlatpakBadges(labels);
    renderOtherFlatpaks();
  },
};

// The Flathub panel shows only on the Flatpaks screen.
function onMultiselectRender(actionId) {
  flathubPanel.classList.toggle("hidden", actionId !== "flatpak-apps");
}

// flatpakRunButtons are the buttons of the Flathub panel, disabled while a
// run is in progress.
let flatpakRunButtons = [];

// renderFlatpakBadges adds "atualização disponível" next to the installed
// applications that have an update waiting.
function renderFlatpakBadges(labels) {
  App.GetFlatpakUpdates().then(latestOnly("flatpak-badges", function (ids) {
    (ids || []).forEach(function (id) {
      const label = labels[id];
      if (!label) return;
      const badge = document.createElement("span");
      badge.className = "badge badge-sm badge-info ml-2";
      badge.textContent = t("flathub.updateBadge");
      label.appendChild(badge);
    });
  })).catch(function () {});
}

// flatpakRow builds one application row: name, summary and ID, plus a
// button.
function flatpakRow(app, button) {
  const li = document.createElement("li");
  li.className = "flex items-start justify-between gap-4";
  const text = document.createElement("div");
  const name = document.createElement("p");
  name.className = "font-medium";
  name.textContent = app.name;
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
// label, after confirm when given.
function flatpakRunButton(text, label, call, confirm) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-sm shrink-0 mr-4";
  btn.textContent = text;
  btn.disabled = running;
  btn.addEventListener("click", function () {
    if (running) return;
    const run = function () {
      beginRun(label, call, { buttons: multiselectButtons().concat(flatpakRunButtons) });
    };
    if (confirm) {
      openConfirm(label, confirm, run);
      return;
    }
    run();
  });
  flatpakRunButtons.push(btn);
  return btn;
}

// renderOtherFlatpaks lists the installed applications outside the fixed
// list, each with "Remover".
function renderOtherFlatpaks() {
  flatpakRunButtons = [];
  flathubOthers.innerHTML = "";
  flathubOthersEmpty.classList.add("hidden");
  flathubResults.innerHTML = "";
  flathubStatus.textContent = "";
  App.GetOtherFlatpaks().then(latestOnly("flatpak-others", function (apps) {
    apps = apps || [];
    flathubOthersEmpty.classList.toggle("hidden", apps.length > 0);
    apps.forEach(function (app) {
      const btn = flatpakRunButton(t("flathub.remove"), t("flathub.removing", { name: app.name }),
        function () { return App.RemoveFlatpak(app.id); }, t("flathub.removeConfirm", { name: app.name }));
      flathubOthers.appendChild(flatpakRow(app, btn));
    });
  })).catch(function () { flathubOthersEmpty.classList.remove("hidden"); });
}

// The search lists the Flathub applications found, each with "Instalar"
// (or "Instalado").
flathubForm.addEventListener("submit", function (e) {
  e.preventDefault();
  const query = flathubQuery.value.trim();
  if (query.length < 2) {
    flathubStatus.textContent = t("flathub.tooShort");
    return;
  }
  flathubResults.innerHTML = "";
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
        btn.className = "btn btn-sm shrink-0 mr-4";
        btn.textContent = t("flathub.installed");
        btn.disabled = true;
      } else {
        btn = flatpakRunButton(t("flathub.install"), t("flathub.installing", { name: app.name }),
          function () { return App.InstallFlatpak(app.id); });
      }
      flathubResults.appendChild(flatpakRow(app, btn));
    });
  })).catch(function (err) {
    btnFlathubSearch.disabled = false;
    flathubStatus.textContent = t("flathub.failed", { error: err });
  });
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
