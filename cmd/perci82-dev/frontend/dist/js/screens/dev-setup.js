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

// Perci82 Dev "Desenvolvimento" checklists (Aplicativos: IA, Terminais) and
// the local-file app screens (Android Studio, Antigravity IDE).
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

MULTISELECT_SCREENS["ai-apps"] = {
  fetch: function () { return App.GetAIAppsInfo(); },
  run: function (ids) { return App.RunAIApps(ids); },
};

MULTISELECT_SCREENS.terminals = {
  fetch: function () { return App.GetTerminalsInfo(); },
  run: function (ids) { return App.RunTerminals(ids); },
};

// --- Ambiente :: Terminais, Starship tab: install state with
// Instalar/Atualizar/Desinstalar, the featured oito2 Catppuccin theme
// (one flavor at a time) and the presets of the installed Starship, each
// with a link to its page and Aplicar. The theme the config holds shows
// "Aplicado" instead of its button. -----------------------------------------
const OITO2_THEME = "oito2-catppuccin";
const STARSHIP_PRESETS_URL = "https://starship.rs/presets/";
const tabLabelStarship = document.getElementById("tab-label-starship");
const panelStarship = document.getElementById("panel-starship");
const ssStatus = document.getElementById("ss-status");
const btnSsInstall = document.getElementById("btn-ss-install");
const btnSsUpdate = document.getElementById("btn-ss-update");
const btnSsUninstall = document.getElementById("btn-ss-uninstall");
const ssNeedsInstall = document.getElementById("ss-needs-install");
const ssFlavor = document.getElementById("ss-flavor");
const btnSsOito2 = document.getElementById("btn-ss-oito2");
const ssOito2Applied = document.getElementById("ss-oito2-applied");
const ssPresets = document.getElementById("ss-presets");

// ssInfo is the last App.GetStarshipInfo() shown; ssPresetButtons the
// Aplicar buttons of the preset rows on screen.
let ssInfo = null;
let ssPresetButtons = [];

// starshipButtons lists every button of the Starship tab — disabled
// together while one of its runs is in progress.
function starshipButtons() {
  return [btnSsInstall, btnSsUpdate, btnSsUninstall, btnSsOito2].concat(ssPresetButtons);
}

function runStarship(label, fn) {
  if (running) return;
  beginRun(label, fn, { buttons: starshipButtons() });
}

// showOito2State shows Aplicar, or "Aplicado" when the config holds the
// oito2 theme in the selected flavor.
function showOito2State() {
  const info = ssInfo || {};
  const applied = info.appliedTheme === OITO2_THEME && info.appliedFlavor === ssFlavor.value;
  btnSsOito2.classList.toggle("hidden", applied);
  ssOito2Applied.classList.toggle("hidden", !applied);
  btnSsOito2.disabled = running || !info.installed;
}

function buildPresetRow(name, info) {
  const li = document.createElement("li");
  li.className = "flex items-center gap-3 py-2";
  const label = document.createElement("span");
  label.className = "flex-1 font-medium";
  label.textContent = name;
  const link = document.createElement("a");
  link.href = "#";
  link.className = "link text-sm";
  link.dataset.url = STARSHIP_PRESETS_URL + encodeURIComponent(name);
  link.textContent = t("starship.view");
  li.appendChild(label);
  li.appendChild(link);
  if (info.appliedTheme === name) {
    const badge = document.createElement("span");
    badge.className = "badge badge-success";
    badge.textContent = t("starship.applied");
    li.appendChild(badge);
    return li;
  }
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-sm btn-outline";
  btn.textContent = t("starship.apply");
  btn.disabled = running;
  btn.addEventListener("click", function () {
    runStarship(t("starship.run.apply", { name: name }), function () { return App.ApplyStarshipTheme(name, ""); });
  });
  ssPresetButtons.push(btn);
  li.appendChild(btn);
  return li;
}

function showStarshipInfo(info) {
  ssInfo = info;
  if (!info.installed) ssStatus.textContent = t("starship.notInstalled");
  else ssStatus.textContent = info.version ? t("starship.version", { version: info.version }) : t("starship.installed");
  btnSsInstall.disabled = running || info.installed;
  btnSsUpdate.disabled = running || !info.installed;
  btnSsUninstall.disabled = running || !info.installed;
  ssNeedsInstall.classList.toggle("hidden", info.installed);

  // A flavor the user picked survives a refresh; otherwise the applied
  // one, else the default.
  const picked = ssFlavor.value;
  ssFlavor.innerHTML = "";
  (info.flavors || []).forEach(function (f) {
    const opt = document.createElement("option");
    opt.value = f.id;
    opt.textContent = f.label;
    ssFlavor.appendChild(opt);
  });
  ssFlavor.value = picked || info.appliedFlavor || info.defaultFlavor;
  showOito2State();

  ssPresets.innerHTML = "";
  ssPresetButtons = [];
  (info.presets || []).forEach(function (name) { ssPresets.appendChild(buildPresetRow(name, info)); });
}

// renderStarshipTab re-reads Starship's state into the tab.
function renderStarshipTab() {
  App.GetStarshipInfo().then(latestOnly("starship", showStarshipInfo));
}

ssFlavor.addEventListener("change", showOito2State);

btnSsInstall.addEventListener("click", function () {
  runStarship(t("itemTable.run.install", { name: "Starship" }), function () { return App.RunStarshipAction("install"); });
});
btnSsUpdate.addEventListener("click", function () {
  runStarship(t("itemTable.run.update", { name: "Starship" }), function () { return App.RunStarshipAction("update"); });
});
btnSsUninstall.addEventListener("click", function () {
  if (running) return;
  openConfirm(t("checklist.confirmRemoval"), t("starship.confirmUninstall"), function () {
    runStarship(t("itemTable.run.uninstall", { name: "Starship" }), function () { return App.RunStarshipAction("uninstall"); });
  });
});
btnSsOito2.addEventListener("click", function () {
  const flavor = ssFlavor.value;
  const known = ((ssInfo && ssInfo.flavors) || []).find(function (f) { return f.id === flavor; });
  const label = known ? known.label : flavor;
  runStarship(t("starship.run.apply", { name: "oito2 Catppuccin " + label }), function () {
    return App.ApplyStarshipTheme(OITO2_THEME, flavor);
  });
});

// Links of the tab open in the system's browser, not in the app window.
panelStarship.addEventListener("click", function (ev) {
  const a = ev.target.closest("a[data-url]");
  if (!a) return;
  ev.preventDefault();
  Browser.OpenURL(a.dataset.url);
});

// runScreenAction starts one of a screen's install/update/uninstall
// actions (opKey is the message key of the operation's name): nothing
// while another runs, then the Execução lifecycle with the screen's
// buttons disabled, and fn()'s refusal handled by failRun.
function runScreenAction(item, opKey, buttons, fn) {
  beginRun(item.title, fn, {
    buttons: buttons,
    maxSteps: 1,
    announce: t("fileapp.starting", { name: item.title, op: t(opKey) }),
  });
}

// --- "app externo via arquivo local install/(atualizar/)desinstalar"
// screens: the user points at a manually downloaded .tar.gz (Android
// Studio, Antigravity IDE) before being able to install/update —
// Desinstalar doesn't depend on any file. FILEAPP_SCREENS maps actionId
// to the bound methods; update is optional (Android Studio doesn't have
// one — it updates itself). ---------------------------------------------
const FILEAPP_SCREENS = {
  androidstudio: {
    pick: function () { return App.PickAndroidStudioTarball(); },
    fetch: function () { return App.GetAndroidStudioInfo(); },
    install: function (path) { return App.InstallAndroidStudio(path); },
    uninstall: function () { return App.UninstallAndroidStudio(); },
  },
  antigravityide: {
    pick: function () { return App.PickAntigravityIDETarball(); },
    fetch: function () { return App.GetAntigravityIDEInfo(); },
    install: function (path) { return App.InstallAntigravityIDE(path); },
    update: function (path) { return App.UpdateAntigravityIDE(path); },
    uninstall: function () { return App.UninstallAntigravityIDE(); },
  },
};

// linkifyDesc escapes the text and turns http(s) URLs into clickable
// links — used only by renderFileAppScreen (Android Studio/Antigravity
// IDE carry the download link inside their own desc). The click is
// intercepted (see the fileappDesc listener right below) and opens in
// the system's default browser via Browser.OpenURL — a plain <a href>
// would navigate the Wails window itself away from the app.
// Every piece is escaped exactly once, from the raw text: the text between
// URLs with escHTML, each URL with escAttr (attribute) and escHTML (label).
function linkifyDesc(text) {
  let out = "";
  let last = 0;
  text.replace(/https?:\/\/[^\s<>"]+/g, function (url, idx) {
    out += escHTML(text.slice(last, idx)) +
      '<a href="#" class="link link-primary" data-url="' + escAttr(url) + '">' + escHTML(url) + "</a>";
    last = idx + url.length;
    return url;
  });
  return out + escHTML(text.slice(last));
}

fileappDesc.addEventListener("click", function (ev) {
  const a = ev.target.closest("a[data-url]");
  if (!a) return;
  ev.preventDefault();
  Browser.OpenURL(a.dataset.url);
});

function renderFileAppScreen(item) {
  fileappDesc.innerHTML = linkifyDesc(item.desc || "");
  fileappNotes.innerHTML = "";
  (item.notes || []).forEach(function (n) {
    const li = document.createElement("li");
    li.textContent = n;
    fileappNotes.appendChild(li);
  });

  const cfg = FILEAPP_SCREENS[item.actionId];
  window.__fileappPath = "";
  fileappPath.textContent = t("fileapp.noFile");
  btnFileappInstall.disabled = true;
  btnFileappUninstall.disabled = true;

  if (cfg.update) {
    btnFileappUpdate.classList.remove("hidden");
    btnFileappUpdate.disabled = true;
  } else {
    btnFileappUpdate.classList.add("hidden");
  }

  cfg.fetch().then(latestOnly("fileapp", function (info) {
    btnFileappUninstall.disabled = !info.installed;
  }));

  btnFileappPick.onclick = function () {
    cfg.pick().then(function (path) {
      if (!path) return; // user cancelled the dialog
      window.__fileappPath = path;
      fileappPath.textContent = path;
      btnFileappInstall.disabled = false;
      if (cfg.update) btnFileappUpdate.disabled = false;
    });
  };

  const buttons = [btnFileappInstall, btnFileappUpdate, btnFileappUninstall];
  btnFileappInstall.onclick = function () {
    if (!window.__fileappPath) return;
    runScreenAction(item, "fileapp.op.install", buttons, function () { return cfg.install(window.__fileappPath); });
  };
  btnFileappUpdate.onclick = function () {
    if (!window.__fileappPath || !cfg.update) return;
    runScreenAction(item, "fileapp.op.update", buttons, function () { return cfg.update(window.__fileappPath); });
  };
  // Uninstalling asks first, like every other uninstall.
  btnFileappUninstall.onclick = function () {
    if (running) return;
    openConfirm(t("checklist.confirmRemoval"), t("itemTable.confirmUninstall", { name: item.title }), function () {
      runScreenAction(item, "fileapp.op.uninstall", buttons, cfg.uninstall);
    });
  };
}

SCREEN_FAMILIES.push({
  has: function (id) { return !!FILEAPP_SCREENS[id]; },
  el: fileappContainer,
  render: renderFileAppScreen,
  // Shares its container's buttons with the screen's own render, so it
  // uses the render's latestOnly key.
  done: function (run) {
    const cfg = FILEAPP_SCREENS[window.__selectedItem.actionId];
    const hasPath = !!window.__fileappPath;
    cfg.fetch().then(latestOnly("fileapp", function (info) {
      btnFileappInstall.disabled = !hasPath;
      if (cfg.update) btnFileappUpdate.disabled = !hasPath;
      btnFileappUninstall.disabled = !info.installed;
    }));
  },
});
