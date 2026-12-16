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

const folder = (path, exists, suggested = "") => ({ path, exists, suggested });

const LOCKED = {
  workspace: folder("/srv/ws", true, "/srv/ws"),
  locked: true,
  localhostEnabled: true,
  localhost: folder("/srv/ws/localhost", true),
  notes: folder("", false, "/srv/ws/DevNotes"),
  backups: folder("/srv/ws/Backups", false, "/srv/ws/Backups"),
};

async function renderEnv(state) {
  const loaded = loadScripts(scriptOrder(), { fixtures: { GetWorkspaceState: state, GetTrayEnabled: false } });
  loaded.ctx.renderAppSelfConfig();
  await tick();
  await tick();
  return loaded;
}

test("Ambiente de Trabalho: a registered stack locks the workspace and the localhost switch", async () => {
  const { element } = await renderEnv(LOCKED);
  assert.equal(element("btn-sc-pick-workspace").disabled, true);
  assert.equal(element("sc-localhost-enabled").checked, true);
  assert.equal(element("sc-localhost-enabled").disabled, true);
  assert.equal(element("sc-ws-badge").textContent, "criada");
});

test("Ambiente de Trabalho: a folder that is off shows the default; one that is on shows its state", async () => {
  const { element } = await renderEnv(LOCKED);
  assert.equal(element("sc-notes-enabled").checked, false);
  assert.equal(element("sc-notes-path").textContent, "Padrão: /srv/ws/DevNotes");
  assert.equal(element("sc-backups-enabled").checked, true);
  assert.equal(element("sc-backups-badge").textContent, "não criada");
});

test("Ambiente de Trabalho: without a registered stack the workspace can change; turning DevNotes on uses the default folder", async () => {
  const free = { ...LOCKED, locked: false, backups: folder("/srv/ws/Backups", true) };
  const { element, calls } = await renderEnv(free);
  assert.equal(element("btn-sc-pick-workspace").disabled, false);
  assert.equal(element("sc-localhost-enabled").disabled, false);
  const box = element("sc-notes-enabled");
  box.checked = true;
  box.listeners.change[0]();
  assert.ok(calls.some((c) => c.name === "UseDefaultProjectNotesFolder"));
});

test("Ambiente de Trabalho: the controls stay disabled while a setting is saved, and a second change waits", async () => {
  let finish;
  const free = { ...LOCKED, locked: false, backups: folder("", false, "/srv/ws/Backups") };
  const loaded = loadScripts(scriptOrder(), { fixtures: {
    GetWorkspaceState: free, GetTrayEnabled: false,
    UseDefaultBackupsFolder: () => new Promise((r) => { finish = r; }),
  } });
  loaded.ctx.renderAppSelfConfig();
  await tick();
  await tick();
  const { element, calls } = loaded;
  const box = element("sc-backups-enabled");
  box.checked = true;
  box.listeners.change[0]();
  box.checked = false;
  box.listeners.change[0]();
  await tick();
  assert.equal(element("sc-notes-enabled").disabled, true);
  assert.equal(element("btn-sc-pick-workspace").disabled, true);
  assert.equal(calls.filter((c) => c.name === "SetBackupsPath" || c.name === "UseDefaultBackupsFolder").length, 1);
  finish();
  await tick();
  await tick();
  await tick();
  assert.equal(element("sc-notes-enabled").disabled, false);
  assert.equal(element("btn-sc-pick-workspace").disabled, false);
});

test("Ambiente de Trabalho: a failed save shows the message without the error type", async () => {
  const loaded = loadScripts(scriptOrder(), { fixtures: {
    GetWorkspaceState: LOCKED, GetTrayEnabled: false,
    SetBackupsPath: () => { const e = new Error("não grava"); e.name = "RuntimeError"; return Promise.reject(e); },
  } });
  loaded.ctx.renderAppSelfConfig();
  await tick();
  await tick();
  const box = loaded.element("sc-backups-enabled");
  box.checked = false;
  box.listeners.change[0]();
  for (let i = 0; i < 4; i++) await tick();
  const text = loaded.element("error-modal-message").textContent;
  assert.ok(!text.includes("RuntimeError"), text);
  assert.ok(text.includes("não grava"), text);
});

test("Criar Contêiner: localhost off shows the warning and disables Criar", async () => {
  const { ctx, element } = loadScripts(scriptOrder(), { fixtures: { GetDockerCreateCatalog: {
    localhostOff: true, phpVersions: ["8.3"], nodeVersions: ["22"], moodleVersions: ["5.1+"], tools: {},
  } } });
  ctx.renderDockerCreateScreen();
  await tick();
  assert.ok(element("dc-localhost-alert").innerHTML.includes("Ambiente de Trabalho"));
  assert.equal(element("btn-dc-create").disabled, true);
});
