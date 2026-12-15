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

// Perci82 System maintenance: the "Saúde do sistema" section of Visão
// Geral and its cards, Diagnóstico and Limpeza.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

const healthReboot = document.getElementById("health-reboot");
const healthRebootDetail = document.getElementById("health-reboot-detail");
const healthRows = document.getElementById("health-rows");
const dashboardPendingCard = document.getElementById("dashboard-pending-card");
const dashboardPending = document.getElementById("dashboard-pending");
const dashboardSysdiagCard = document.getElementById("dashboard-sysdiag-card");
const dashboardSysdiag = document.getElementById("dashboard-sysdiag");
const sysdiagContainer = document.getElementById("sysdiag-container");
const sysdiagSummary = document.getElementById("sysdiag-summary");
const sysdiagList = document.getElementById("sysdiag-list");
const btnSysdiagRefresh = document.getElementById("btn-sysdiag-refresh");
const cleanupContainer = document.getElementById("cleanup-container");
const cleanupIntro = document.getElementById("cleanup-intro");
const cleanupItems = document.getElementById("cleanup-items");
const btnCleanup = document.getElementById("btn-cleanup");

// --- Saúde do sistema ---------------------------------------------------

// healthRow builds one "key: value" row; warn marks the value.
function healthRow(key, value, warn) {
  const row = document.createElement("div");
  row.className = "o2-row";
  const k = document.createElement("span");
  k.className = "o2-grow opacity-70";
  k.textContent = key;
  const v = document.createElement("span");
  v.className = warn ? "text-warning font-semibold" : "";
  v.textContent = value;
  row.appendChild(k);
  row.appendChild(v);
  return row;
}

// renderHealth fills "Saúde do sistema" and its two cards.
function renderHealth() {
  healthRows.innerHTML = "";
  healthReboot.classList.add("hidden");
  App.GetHealth().then(latestOnly("health", function (info) {
    info = info || {};
    healthRows.innerHTML = "";
    (info.disks || []).forEach(function (d) {
      healthRows.appendChild(healthRow(t("health.diskLabel", { path: d.path }), d.text, d.low));
    });
    if (info.memory) healthRows.appendChild(healthRow(t("health.memoryLabel"), info.memory, false));
    if (info.swap) healthRows.appendChild(healthRow(t("health.swapLabel"), info.swap, false));
    if (info.uptime) healthRows.appendChild(healthRow(t("health.uptimeLabel"), info.uptime, false));
    healthReboot.classList.toggle("hidden", !info.reboot);
    healthRebootDetail.textContent = info.rebootDetail || "";
  })).catch(function () {});

  dashboardPending.textContent = t("pending.checking");
  App.GetPendingCount().then(latestOnly("pending-count", function (count) {
    dashboardPending.textContent = count ? t("pending.total", { count: count }) : t("pending.none");
  })).catch(function () { dashboardPending.textContent = "—"; });

  dashboardSysdiag.textContent = "—";
  App.GetSystemDiagnostics().then(latestOnly("sysdiag-count", function (checks) {
    dashboardSysdiag.textContent = sysdiagProblemsText(sysdiagProblemCount(checks));
  })).catch(function () { dashboardSysdiag.textContent = "—"; });
}
dashboardPendingCard.addEventListener("click", function () { selectMenuItem("system-update|"); });
dashboardSysdiagCard.addEventListener("click", function () { selectMenuItem("system-diagnostics|"); });

// --- Diagnóstico -----------------------------------------------------------

// SYSDIAG_ACTIONS maps a check's action to the menu item that fixes it and
// the message key of its button.
const SYSDIAG_ACTIONS = {
  update: { key: "system-update|", label: "sysdiag.action.update" },
  cleanup: { key: "cleanup|", label: "sysdiag.action.cleanup" },
  flatpaks: { key: "flatpak-apps|", label: "sysdiag.action.flatpaks" },
};

// SYSDIAG_LEVELS maps a check's level to its alert class and icon.
const SYSDIAG_LEVELS = {
  ok: { cls: "alert-success", icon: "circleCheck" },
  warning: { cls: "alert-warning", icon: "triangleAlert" },
  error: { cls: "alert-error", icon: "circleX" },
};

function sysdiagProblemCount(checks) {
  return (checks || []).filter(function (c) { return c.level !== "ok"; }).length;
}

function sysdiagProblemsText(count) {
  return count === 0 ? t("sysdiag.noProblems") : t("sysdiag.problems", { count: count });
}

// buildSysdiagCard builds one check: its level, title, detail and, for a
// problem, the button to the screen that fixes it.
function buildSysdiagCard(check) {
  const level = SYSDIAG_LEVELS[check.level] || SYSDIAG_LEVELS.warning;
  const card = document.createElement("div");
  card.setAttribute("role", "status");
  card.className = "alert alert-soft items-start " + level.cls;
  const icon = document.createElement("span");
  icon.innerHTML = LUCIDE.svg(level.icon, { size: 18 });
  card.appendChild(icon);
  const body = document.createElement("div");
  body.className = "flex-1";
  const title = document.createElement("p");
  title.className = "font-semibold";
  title.textContent = check.title;
  const detail = document.createElement("p");
  detail.className = "text-sm o2-wrap";
  detail.textContent = check.detail;
  body.appendChild(title);
  body.appendChild(detail);
  card.appendChild(body);
  const action = check.level !== "ok" && SYSDIAG_ACTIONS[check.action];
  if (action) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "btn btn-sm";
    btn.textContent = t(action.label);
    btn.addEventListener("click", function () { selectMenuItem(action.key); });
    card.appendChild(btn);
  }
  return card;
}

// renderSysdiagScreen runs the checks and lists them.
function renderSysdiagScreen() {
  sysdiagList.innerHTML = "";
  sysdiagSummary.textContent = t("sysdiag.running");
  btnSysdiagRefresh.disabled = true;
  App.GetSystemDiagnostics().then(latestOnly("sysdiag", function (checks) {
    checks = checks || [];
    btnSysdiagRefresh.disabled = false;
    sysdiagSummary.textContent = sysdiagProblemsText(sysdiagProblemCount(checks));
    checks.forEach(function (c) { sysdiagList.appendChild(buildSysdiagCard(c)); });
  })).catch(function (err) {
    btnSysdiagRefresh.disabled = false;
    sysdiagSummary.textContent = "";
    openError(t("sysdiag.failed", { error: err }));
  });
}
btnSysdiagRefresh.addEventListener("click", renderSysdiagScreen);

// --- Limpeza -----------------------------------------------------------------

// cleanupChecks maps an item ID to its checkbox, for the items on screen.
let cleanupChecks = {};

// renderCleanupScreen measures the items and lists them, none checked.
function renderCleanupScreen(item) {
  cleanupIntro.textContent = (item && item.desc) || "";
  cleanupItems.innerHTML = "";
  cleanupChecks = {};
  btnCleanup.disabled = true;
  App.GetCleanupItems().then(latestOnly("cleanup", function (items) {
    (items || []).forEach(function (it) {
      const built = buildChecklistItemLI("cl-check-", { id: it.id, label: it.label, description: it.description }, { withDescription: true });
      built.checkbox.disabled = !it.available;
      const size = document.createElement("span");
      size.className = "badge badge-sm badge-ghost ml-2";
      size.textContent = it.sizeText;
      built.label.appendChild(size);
      cleanupChecks[it.id] = built.checkbox;
      cleanupItems.appendChild(built.li);
    });
    btnCleanup.disabled = running;
  })).catch(function (err) { openError(err); });
}

btnCleanup.addEventListener("click", function () {
  if (running) return;
  const ids = Object.keys(cleanupChecks).filter(function (id) {
    return cleanupChecks[id].checked && !cleanupChecks[id].disabled;
  });
  if (ids.length === 0) {
    openMessage(t("cleanup.button"), t("cleanup.nothingChecked"), false);
    return;
  }
  const run = function () {
    beginRun(t("cleanup.button"), function () { return App.RunCleanup(ids); }, { buttons: [btnCleanup] });
  };
  if (ids.indexOf("trash") >= 0) {
    openConfirm(t("cleanup.button"), t("cleanup.trashConfirm"), run);
    return;
  }
  run();
});
