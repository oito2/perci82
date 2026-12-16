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

// Perci82 System maintenance screens: Saúde do sistema, Diagnóstico,
// Limpeza, the update options and preview, Aplicar pendentes, the Flathub
// search and the tray setting.

import { test } from "node:test";
import assert from "node:assert/strict";
import { evalIn, loadScripts, scriptOrder } from "./harness.mjs";

const tick = () => new Promise((r) => setTimeout(r, 0));
const settle = async () => { for (let i = 0; i < 4; i++) await tick(); };

function load(fixtures = {}) {
  return loadScripts(scriptOrder(), { fixtures });
}

const callsOf = (calls, name) => calls.filter((c) => c.name === name);
const confirm = (element) => element("btn-confirm-ok").listeners.click[0]();

test("screenFor resolves Limpeza and Diagnóstico; Diagnóstico has no Execução tab", () => {
  const { ctx, element } = load();
  assert.equal(ctx.screenFor({ actionId: "cleanup" }).el, element("cleanup-container"));
  const diag = ctx.screenFor({ actionId: "system-diagnostics" });
  assert.equal(diag.el, element("sysdiag-container"));
  assert.equal(diag.noTerminal, true);
});

test("Saúde do sistema lists disks, memory and the restart notice, and fills the cards", async () => {
  const { ctx, element } = load({
    GetHealth: {
      disks: [{ path: "/", text: "2 GiB livres", low: true }],
      memory: "8 GiB disponíveis de 16 GiB",
      swap: "Sem swap",
      uptime: "1 d e 2 h",
      reboot: true,
      rebootDetail: "Pedido por: linux-base",
    },
    GetPendingCount: 3,
    GetSystemDiagnostics: [{ level: "ok" }, { level: "warning" }],
  });
  ctx.renderHealth();
  await settle();
  const rows = element("health-rows").children;
  assert.equal(rows.length, 4);
  assert.deepEqual(rows[0].children.map((c) => c.textContent), ["Disco (/)", "2 GiB livres"]);
  assert.match(rows[0].children[1].className, /text-warning/);
  assert.equal(element("health-reboot-detail").textContent, "Pedido por: linux-base");
  assert.equal(element("dashboard-pending").textContent, "3 atualização(ões) pendente(s)");
  assert.equal(element("dashboard-sysdiag").textContent, "1 problema(s)");
});

test("Diagnóstico lists the checks with a button to the screen that fixes a problem", async () => {
  const { ctx, element } = load({
    GetSystemDiagnostics: [
      { id: "disk", level: "warning", title: "Espaço em disco", detail: "Pouco espaço", action: "cleanup" },
      { id: "polkit", level: "ok", title: "PolicyKit", detail: "ok", action: "" },
    ],
  });
  ctx.renderSysdiagScreen();
  await settle();
  const cards = element("sysdiag-list").children;
  assert.equal(cards.length, 2);
  assert.equal(cards[0].children.length, 3, "the problem has a button");
  assert.equal(cards[0].children[2].textContent, "Abrir Limpeza");
  assert.equal(cards[1].children.length, 2, "an ok check has no button");
  assert.equal(element("sysdiag-summary").textContent, "1 problema(s)");
});

test("Limpeza cleans only the checked items that can be cleaned, asking before emptying the trash", async () => {
  const { ctx, element, calls } = load({
    GetCleanupItems: [
      { id: "package-cache", label: "Pacotes baixados", sizeText: "1.0 GiB", available: true },
      { id: "journal", label: "Logs", sizeText: "tamanho desconhecido", available: false },
      { id: "trash", label: "Lixeira", sizeText: "10 MiB", available: true },
    ],
  });
  ctx.renderCleanupScreen({ desc: "Libera espaço." });
  await settle();
  const items = element("cleanup-items").children;
  assert.equal(items.length, 3);
  const box = (i) => items[i].children[0];
  assert.equal(box(1).disabled, true);
  box(0).checked = true;
  box(1).checked = true;
  box(2).checked = true;
  element("btn-cleanup").listeners.click[0]();
  assert.equal(callsOf(calls, "RunCleanup").length, 0, "the trash asks first");
  confirm(element);
  assert.deepEqual(callsOf(calls, "RunCleanup").map((c) => JSON.stringify(c.args)), [JSON.stringify([["package-cache", "trash"]])]);
});

test("Atualizar sends every option and enables only the tools that can run", async () => {
  const { ctx, element, calls } = load({
    GetUpdateTools: { snapshotReason: "O Timeshift não está instalado.", firmware: true },
    GetPendingUpdates: { total: 0, groups: [] },
  });
  ctx.loadUpdateTools();
  await settle();
  assert.equal(element("su-opt-snapshot").disabled, true);
  assert.equal(element("su-opt-snapshot-reason").textContent, "O Timeshift não está instalado.");
  assert.equal(element("su-opt-firmware").disabled, false);
  element("su-opt-journal").checked = true;
  element("su-opt-autoremove").checked = false;
  element("su-opt-firmware").checked = true;
  element("su-opt-snapshot").checked = true;
  evalIn(ctx, 'ACTIONS["system-update"]()');
  assert.deepEqual(JSON.parse(JSON.stringify(callsOf(calls, "RunSystemUpdate")[0].args)),
    [{ cleanJournal: true, autoremove: false, snapshot: false, firmware: true }]);
});

test("the update preview lists each group and forces a new check on Verificar", async () => {
  const { ctx, element, calls } = load({
    GetPendingUpdates: {
      total: 2,
      listsNote: "A lista de pacotes é de 2026-12-15 09:30",
      groups: [
        { kind: "packages", title: "Pacotes do sistema", items: ["firefox 130.0", "libc6 2.39"], failed: false },
        { kind: "snap", title: "Snaps", items: [], failed: true },
      ],
    },
  });
  ctx.renderPendingPreview(false);
  await settle();
  assert.equal(element("su-preview-status").textContent, "2 atualização(ões) pendente(s)");
  assert.equal(element("su-preview-lists").textContent, "A lista de pacotes é de 2026-12-15 09:30");
  const groups = element("su-preview-groups").children;
  assert.equal(groups[0].children[0].textContent, "Pacotes do sistema (2)");
  assert.equal(groups[0].children[1].children.length, 2);
  assert.equal(groups[1].children[0].textContent, "Snaps: não foi possível verificar");
  element("btn-su-preview").listeners.click[0]();
  assert.deepEqual(callsOf(calls, "GetPendingUpdates").map((c) => c.args[0]), [false, true]);
});

test("Itens pendentes lists the items in the card, and Aplicar pendentes runs them after the confirmation", async () => {
  const { ctx, element, calls } = load({
    GetPostinstallProfile: { supported: true, label: "Ubuntu", actions: [] },
    GetPostinstallPending: ["Atualizar lista", "TRIM"],
  });
  ctx.renderPostinstallScreen();
  await settle();
  assert.deepEqual(element("pi-pending-list").children.map((li) => li.textContent), ["Atualizar lista", "TRIM"]);
  assert.equal(element("btn-pi-pending").disabled, false);
  element("btn-pi-pending").listeners.click[0]();
  assert.match(element("confirm-modal-message").textContent, /\b2 itens/);
  confirm(element);
  assert.equal(callsOf(calls, "RunPostinstallPending").length, 1);
});

test("Itens pendentes: with nothing pending, the button stays off", async () => {
  const { ctx, element } = load({
    GetPostinstallProfile: { supported: true, label: "Ubuntu", actions: [] },
    GetPostinstallPending: [],
  });
  ctx.renderPostinstallScreen();
  await settle();
  assert.equal(element("pi-pending-list").children.length, 0);
  assert.match(element("pi-pending-status").textContent, /Nenhum item pendente/);
  assert.equal(element("btn-pi-pending").disabled, true);
});

test("Flatpaks: its own inner tabs, update badges, the Flathub search and every installed app", async () => {
  const { ctx, element, calls } = load({
    GetFlatpakAppsInfo: [{ id: "org.gnome.Loupe", label: "Loupe", installed: true }],
    GetFlatpakUpdates: ["org.gnome.Loupe"],
    GetInstalledFlatpaks: [
      { id: "org.gnome.Loupe", name: "Loupe", installed: true },
      { id: "org.example.Other", name: "Other", installed: true },
    ],
    SearchFlathub: [
      { id: "org.example.New", name: "New", summary: "Novo", installed: false },
      { id: "org.example.Other", name: "Other", installed: true },
    ],
  });
  const screen = ctx.screenFor({ actionId: "flatpak-apps" });
  assert.equal(screen.alsoShow.length, 2);
  assert.equal(screen.alsoShow[0], element("tab-label-flathub-search"));
  assert.equal(screen.alsoShow[1], element("tab-label-flatpak-installed"));
  screen.render({ actionId: "flatpak-apps", title: "Flatpaks" });
  await settle();
  const label = element("multiselect-items").children[0].children[1].children[0];
  assert.equal(label.children[0].textContent, "atualização disponível");
  const installed = element("flatpak-installed").children;
  assert.equal(installed.length, 2);
  assert.equal(installed[0].children[0].children[0].children[0].textContent, "atualização disponível", "Loupe has an update");
  assert.equal(installed[1].children[0].children[0].children.length, 0, "Other has none");
  assert.equal(element("flatpak-installed-status").textContent, "2 aplicativo(s) instalado(s).");

  element("flathub-query").value = "new";
  element("flathub-form").listeners.submit[0]({ preventDefault() {} });
  await settle();
  const results = element("flathub-results").children;
  assert.equal(results.length, 2);
  assert.equal(results[1].children[1].disabled, true, "an installed app can't be installed again");
  results[0].children[1].listeners.click[0]();
  assert.deepEqual(callsOf(calls, "InstallFlatpak").map((c) => c.args[0]), ["org.example.New"]);

  ctx.__selectedItem = { actionId: "flatpak-apps", title: "Flatpaks", desc: "" };
  ctx.doneHandlerFor("flatpak-apps")({ buttons: [], actionId: "flatpak-apps" });
  assert.equal(callsOf(calls, "SearchFlathub").length, 2, "the search on screen runs again after a run");
});

test("Flatpaks: re-rendering the installed list keeps the search buttons among those a run disables", async () => {
  const { ctx, element } = load({
    GetFlatpakAppsInfo: [],
    GetFlatpakUpdates: [],
    GetInstalledFlatpaks: [{ id: "org.example.Other", name: "Other", installed: true }],
    SearchFlathub: [{ id: "org.example.New", name: "New", installed: false }],
    InstallFlatpak: () => new Promise(() => {}),
  });
  const screen = ctx.screenFor({ actionId: "flatpak-apps" });
  screen.render({ actionId: "flatpak-apps", title: "Flatpaks" });
  await settle();
  element("flathub-query").value = "new";
  element("flathub-form").listeners.submit[0]({ preventDefault() {} });
  await settle();
  ctx.renderInstalledFlatpaks(Promise.resolve([]));
  await settle();
  const install = element("flathub-results").children[0].children[1];
  const remove = element("flatpak-installed").children[0].children[1];
  install.listeners.click[0]();
  assert.equal(install.disabled, true, "the search's Install is disabled during the run");
  assert.equal(remove.disabled, true, "the installed list's Remove is disabled during the run");
});

test("Configurações: the tray toggle shows and saves Perci82 System's setting", async () => {
  const { ctx, element, calls } = load({ GetTrayEnabled: true, GetFlatpakScope: "system" });
  ctx.renderAppSelfConfig();
  await settle();
  assert.equal(element("sc-tray-enabled").checked, true);
  element("sc-tray-enabled").checked = false;
  element("sc-tray-enabled").listeners.change[0]();
  assert.deepEqual(callsOf(calls, "SetTrayEnabled").map((c) => c.args[0]), [false]);
});

test("Visão Geral: reopening it re-reads health, pending and diagnostics at most every minute, and after an action", () => {
  const run = evalIn;
  const { ctx, calls } = loadScripts(scriptOrder(), { fixtures: { GetHealth: {}, GetPendingCount: 0, GetSystemDiagnostics: [] } });
  const reads = () => ["GetHealth", "GetPendingCount", "GetSystemDiagnostics"].map((n) => calls.filter((c) => c.name === n).length);
  ctx.renderDashboardScreen();
  ctx.renderDashboardScreen();
  assert.deepEqual(reads(), [1, 1, 1], "a second visit within the minute reads nothing");

  run(ctx, "dashboardStatsAt -= 61 * 1000");
  ctx.renderDashboardScreen();
  assert.deepEqual(reads(), [2, 2, 2], "read again after a minute");

  run(ctx, "running = true; activeRun = { actionId: 'system-update', buttons: [], runId: 1 }");
  ctx.finishRun({ ok: true });
  ctx.renderDashboardScreen();
  assert.deepEqual(reads(), [3, 3, 3], "read again after an action ended");
});
