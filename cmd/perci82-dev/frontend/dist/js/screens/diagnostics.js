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

// Docker :: Diagnóstico and Docker :: Pastas Órfãs, plus the "Diagnóstico"
// card of Visão Geral.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

const dockerdiagContainer = document.getElementById("dockerdiag-container");
const dockerdiagList = document.getElementById("dockerdiag-list");
const dockerdiagSummary = document.getElementById("dockerdiag-summary");
const btnDockerdiagRefresh = document.getElementById("btn-dockerdiag-refresh");
const dockerorphansContainer = document.getElementById("dockerorphans-container");
const dockerorphansRows = document.getElementById("dockerorphans-rows");
const dockerorphansEmpty = document.getElementById("dockerorphans-empty");
const dashboardDiagCard = document.getElementById("dashboard-diag-card");
const dashboardDiagSummary = document.getElementById("dashboard-diag-summary");

// DIAG_ACTIONS maps a check's action to the menu item that fixes it and
// the message key of its button.
const DIAG_ACTIONS = {
  settings: { key: "self-config|", label: "diag.action.settings" },
  prereqs: { key: "prereqs|", label: "diag.action.prereqs" },
  "docker-manage": { key: "docker-manage|", label: "diag.action.manage" },
  devfolders: { key: "moodleplugins|", label: "diag.action.devFolders" },
  orphans: { key: "docker-orphans|", label: "diag.action.orphans" },
};

// DIAG_LEVELS maps a check's level to its alert class and icon.
const DIAG_LEVELS = {
  ok: { cls: "alert-success", icon: "circleCheck" },
  warning: { cls: "alert-warning", icon: "triangleAlert" },
  error: { cls: "alert-error", icon: "circleX" },
};

// problemCount is the number of checks that are not "ok".
function problemCount(checks) {
  return (checks || []).filter(function (c) { return c.level !== "ok"; }).length;
}

// problemsText is the summary of a diagnosis: no problem, or how many.
function problemsText(count) {
  return count === 0 ? t("diag.noProblems") : t("diag.problems", { count: count });
}

// buildDiagnosticCard builds one check: its level, title, detail and,
// for a problem, the button to the screen that fixes it.
function buildDiagnosticCard(check) {
  const level = DIAG_LEVELS[check.level] || DIAG_LEVELS.warning;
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
  const action = check.level !== "ok" && DIAG_ACTIONS[check.action];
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

// renderDiagnosticsScreen runs the checks and lists them.
function renderDiagnosticsScreen() {
  dockerdiagList.innerHTML = "";
  dockerdiagSummary.textContent = t("diag.running");
  btnDockerdiagRefresh.disabled = true;
  App.GetDiagnostics().then(latestOnly("dockerdiag", function (checks) {
    checks = checks || [];
    btnDockerdiagRefresh.disabled = false;
    dockerdiagSummary.textContent = problemsText(problemCount(checks));
    checks.forEach(function (c) { dockerdiagList.appendChild(buildDiagnosticCard(c)); });
  })).catch(function (err) {
    btnDockerdiagRefresh.disabled = false;
    dockerdiagSummary.textContent = "";
    openError(t("diag.failed", { error: err }));
  });
}
btnDockerdiagRefresh.addEventListener("click", renderDiagnosticsScreen);

// renderDashboardDiagnostics fills the "Diagnóstico" card of Visão Geral
// with the number of problems.
function renderDashboardDiagnostics() {
  dashboardDiagSummary.textContent = "—";
  App.GetDiagnostics().then(function (checks) {
    dashboardDiagSummary.textContent = problemsText(problemCount(checks));
  }).catch(function () {
    dashboardDiagSummary.textContent = "—";
  });
}
dashboardDiagCard.addEventListener("click", function () { selectMenuItem("docker-diagnostics|"); });

// buildOrphanRow builds one orphan folder row: area/name with its path,
// size and "Mover para a lixeira", which asks first.
function buildOrphanRow(row) {
  const tr = document.createElement("tr");
  const nameTd = document.createElement("td");
  const name = document.createElement("p");
  name.className = "font-medium";
  name.textContent = row.area + "/" + row.name;
  const path = document.createElement("p");
  path.className = "text-xs opacity-60 o2-wrap";
  path.textContent = row.path;
  nameTd.appendChild(name);
  nameTd.appendChild(path);
  const sizeTd = document.createElement("td");
  sizeTd.textContent = row.sizeText;
  const actionsTd = document.createElement("td");
  const btn = iconButton("trash2", t("orphans.trash"));
  btn.addEventListener("click", function () {
    openConfirm(t("orphans.confirmTitle"), t("orphans.confirm", { path: row.path, size: row.sizeText }), function () {
      App.TrashOrphanFolder(row.area, row.name).then(renderOrphansScreen).catch(function (err) {
        openError(t("orphans.trashFailed", { error: err }));
        renderOrphansScreen();
      });
    });
  });
  actionsTd.appendChild(btn);
  tr.appendChild(nameTd);
  tr.appendChild(sizeTd);
  tr.appendChild(actionsTd);
  return tr;
}

// renderOrphansScreen lists the orphan folders.
function renderOrphansScreen() {
  dockerorphansRows.innerHTML = "";
  dockerorphansEmpty.classList.add("hidden");
  App.GetOrphanFolders().then(latestOnly("dockerorphans", function (rows) {
    rows = rows || [];
    dockerorphansRows.innerHTML = "";
    dockerorphansEmpty.classList.toggle("hidden", rows.length > 0);
    rows.forEach(function (row) { dockerorphansRows.appendChild(buildOrphanRow(row)); });
  })).catch(function (err) { openError(t("orphans.listFailed", { error: err })); });
}
