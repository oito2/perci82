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

import { test } from "node:test";
import assert from "node:assert/strict";
import { loadScripts, scriptOrder } from "./harness.mjs";

const tick = () => new Promise((r) => setTimeout(r, 0));

const checks = [
  { id: "workspace", level: "ok", title: "Workspace", detail: "/srv/ws", action: "" },
  { id: "ports", level: "error", title: "Portas", detail: "443 ocupada", action: "" },
  { id: "images", level: "warning", title: "Imagens", detail: "nginx", action: "docker-manage" },
  { id: "orphans", level: "warning", title: "Pastas órfãs", detail: "2 pastas", action: "orphans" },
];

test("Diagnóstico: one card per check, a button only on the problems that have an action", async () => {
  const { ctx, element } = loadScripts(scriptOrder(), { fixtures: { GetDiagnostics: checks } });
  const opened = [];
  ctx.selectMenuItem = (key) => { opened.push(key); return true; };
  ctx.renderDiagnosticsScreen();
  await tick();
  const cards = element("dockerdiag-list").children;
  assert.equal(cards.length, 4);
  assert.match(cards[0].className, /alert-success/);
  assert.match(cards[1].className, /alert-error/);
  assert.equal(element("dockerdiag-summary").textContent, "3 problema(s)");
  const buttons = (card) => card.children.filter((c) => c.tagName === "BUTTON");
  assert.equal(buttons(cards[0]).length, 0);
  assert.equal(buttons(cards[1]).length, 0, "no action, no button");
  buttons(cards[3])[0].listeners.click[0]();
  assert.equal(JSON.stringify(opened), JSON.stringify(["docker-orphans|"]));

  ctx.renderDashboardDiagnostics();
  await tick();
  assert.equal(element("dashboard-diag-summary").textContent, "3 problema(s)");
  element("dashboard-diag-card").listeners.click[0]();
  assert.equal(opened[1], "docker-diagnostics|");
});

test("Pastas Órfãs: lists the folders and trashes one after confirming", async () => {
  const rows = [{ area: "html", name: "velho", path: "/srv/ws/localhost/html/velho", size: 2048, sizeText: "2.0 KiB" }];
  const { ctx, element, calls } = loadScripts(scriptOrder(), { fixtures: { GetOrphanFolders: rows, TrashOrphanFolder: null } });
  ctx.renderOrphansScreen();
  await tick();
  const tr = element("dockerorphans-rows").children[0];
  assert.equal(tr.children[0].children[0].textContent, "html/velho");
  assert.equal(tr.children[1].textContent, "2.0 KiB");
  tr.children[2].children[0].listeners.click[0]();
  assert.match(element("confirm-modal-message").textContent, /\/srv\/ws\/localhost\/html\/velho \(2\.0 KiB\)/);
  assert.equal(calls.filter((c) => c.name === "TrashOrphanFolder").length, 0, "trashed before confirming");
  element("btn-confirm-ok").listeners.click[0]();
  await tick();
  const call = calls.find((c) => c.name === "TrashOrphanFolder");
  assert.equal(JSON.stringify(call && call.args), JSON.stringify(["html", "velho"]));
});
