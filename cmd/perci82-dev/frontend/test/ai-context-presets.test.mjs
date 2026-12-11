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
import { evalIn, loadScripts, scriptOrder } from "./harness.mjs";

const tick = () => new Promise((r) => setTimeout(r, 0));

const PRESETS = [
  { name: "Plugin Moodle", models: ["Moodle", "Documentação de projeto"] },
  { name: "Aplicativo Rust + Tauri v2", models: ["Rust + Tauri v2"], hint: "Marque também o complemento do frontend." },
];
const ITEMS = [
  { id: "Moodle", label: "Moodle", description: "Plugins Moodle.", base: "", status: "" },
  { id: "Rust + Tauri v2", label: "Rust + Tauri v2", description: "Tauri.", base: "", status: "applied" },
  { id: "Documentação de projeto", label: "Documentação de projeto", description: "Docs.", base: "", status: "" },
];

const AGENTS = [
  { id: "claude", label: "Claude Code", selected: true },
  { id: "codex", label: "ChatGPT CLI (Codex)", selected: false },
];

async function render(fixtures = {}) {
  const loaded = loadScripts(scriptOrder(), {
    fixtures: {
      GetAIContextPresets: PRESETS, GetAIContextItems: ITEMS, GetAIContextAgents: AGENTS,
      PreviewAIContext: [{ path: "AGENTS.md", action: "update" }], ...fixtures,
    },
  });
  await tick();
  evalIn(loaded.ctx, 'aicFolder = "/ws/proj";');
  loaded.ctx.renderAicItems();
  await tick();
  await tick();
  if (!loaded.element("aic-name").value) loaded.element("aic-name").value = "Proj";
  const checked = () => loaded.element("aic-items").children.map((li) => li.children[0].checked);
  return { ...loaded, checked };
}

test("IA: Contextos: a project type checks exactly its models and shows its hint", async () => {
  const { element, checked } = await render();
  const select = element("aic-preset");
  assert.equal(select.disabled, false);
  assert.deepEqual(select.children.map((o) => o.textContent), ["Customizado", "Plugin Moodle", "Aplicativo Rust + Tauri v2"]);

  select.value = "Plugin Moodle";
  select.onchange();
  assert.deepEqual(checked(), [true, false, true]);

  select.value = "Aplicativo Rust + Tauri v2";
  select.onchange();
  assert.deepEqual(checked(), [false, true, false]);
  assert.match(element("aic-preset-hint").textContent, /complemento do frontend/);
});

test("IA: Contextos: changing a checkbox by hand returns to Customizado", async () => {
  const { element } = await render();
  const select = element("aic-preset");
  select.value = "Plugin Moodle";
  select.onchange();
  const firstBox = element("aic-items").children[0].children[0];
  firstBox.listeners.change.forEach((fn) => fn());
  assert.equal(select.value, "");
  assert.equal(element("aic-preset-hint").textContent, "");
});

test("IA: Contextos: Aplicar sends the checked agents and needs at least one", async () => {
  const { ctx, element, calls } = await render();
  const boxes = element("aic-agents").children.map((label) => label.children[0]);
  assert.deepEqual(boxes.map((b) => [b.dataset.agent, b.checked]), [["claude", true], ["codex", false]]);
  boxes[1].checked = true;
  element("btn-aic-apply").onclick();
  await tick();
  assert.match(element("aic-confirm-message").textContent, /atualizar: AGENTS\.md/);
  element("aic-confirm-backup").checked = true;
  element("btn-aic-confirm-ok").listeners.click.forEach((fn) => fn({}));
  const apply = calls.find((c) => c.name === "ApplyAIContext");
  assert.deepEqual(JSON.parse(JSON.stringify(apply.args[4])), ["claude", "codex"]);
  assert.equal(apply.args[5], "", "an unchanged notes folder is not sent");
  assert.equal(apply.args[6], "", "no notes group");
  assert.equal(apply.args[7], true, "the checked box asks for the backup");

  evalIn(ctx, "running = false; activeRun = null");
  boxes.forEach((b) => { b.checked = false; });
  element("btn-aic-apply").onclick();
  assert.equal(calls.filter((c) => c.name === "ApplyAIContext").length, 1, "no agent checked: nothing runs");
  assert.match(element("error-modal-message").textContent, /ao menos um agente/);
});

test("IA: Contextos: complements sit under their base, which a complement checks, and states show as badges", async () => {
  const items = [
    { id: "Go", label: "Go", description: "Go.", base: "", status: "outdated" },
    { id: "Go: Wails v3", label: "Go: Wails v3", description: "Wails.", base: "Go", status: "" },
  ];
  const { element } = await render({ GetAIContextItems: items });
  const [goLi, wailsLi] = element("aic-items").children;
  assert.match(wailsLi.className, /ml-8/);
  assert.doesNotMatch(goLi.className, /ml-8/);
  const badge = goLi.children[1].children[0].children[0];
  assert.equal(badge.textContent, "desatualizado");
  goLi.children[0].checked = false;
  wailsLi.children[0].checked = true;
  wailsLi.children[0].listeners.change.forEach((fn) => fn());
  assert.equal(goLi.children[0].checked, true, "checking a complement checks its base");
});

test("IA: Contextos: a folder without standards starts on the suggested project type", async () => {
  const fresh = ITEMS.map((it) => ({ ...it, status: "" }));
  const { element, checked } = await render({ GetAIContextItems: fresh, GetAIContextSuggestedPreset: "Plugin Moodle" });
  await tick();
  assert.equal(element("aic-preset").value, "Plugin Moodle");
  assert.deepEqual(checked(), [true, false, true]);
  assert.match(element("aic-preset-hint").textContent, /Sugerido pelos arquivos/);

  const applied = await render({ GetAIContextSuggestedPreset: "Plugin Moodle" });
  await tick();
  assert.equal(applied.element("aic-preset").value, "", "a folder with standards keeps its own choice");
});

test("IA: Contextos: Aplicar with nothing to change says so and runs nothing", async () => {
  const record = { registered: true, hasContext: true, name: "Proj", models: ["Rust + Tauri v2"], agents: ["claude"] };
  const { element, calls } = await render({ PreviewAIContext: [], GetAIContextRecord: record });
  element("btn-aic-apply").onclick();
  await tick();
  assert.match(element("error-modal-title").textContent || element("error-modal-message").textContent, /Nada a mudar|já estão/);
  assert.equal(calls.filter((c) => c.name === "ApplyAIContext").length, 0);
});


test("IA: Contextos: the notes folder field is off without project notes", async () => {
  const { element } = await render();
  assert.equal(element("aic-notes").disabled, true);
  assert.equal(element("btn-aic-notes-pick").disabled, true);
  assert.match(element("aic-notes-hint").textContent, /Configurações/);
});

test("IA: Contextos: Aplicar sends a changed notes folder, picked or typed", async () => {
  const record = {
    registered: true, hasContext: true, name: "Proj", models: ["Rust + Tauri v2"], agents: ["claude"],
    notesBase: "/notas", notes: "/notas/proj",
  };
  const { element, calls } = await render({ GetAIContextRecord: record, PickAIContextNotesFolder: "/notas/clientes/proj" });
  assert.equal(element("aic-notes").disabled, false);
  assert.equal(element("aic-notes").value, "/notas/proj");
  assert.match(element("aic-notes-hint").textContent, /\/notas/);

  element("btn-aic-notes-pick").listeners.click.forEach((fn) => fn({ preventDefault() {} }));
  await tick();
  assert.equal(element("aic-notes").value, "/notas/clientes/proj");
  element("btn-aic-apply").onclick();
  await tick();
  const preview = calls.find((c) => c.name === "PreviewAIContext");
  assert.equal(preview.args[3], "/notas/clientes/proj");
  element("btn-aic-confirm-ok").listeners.click.forEach((fn) => fn({}));
  const apply = calls.find((c) => c.name === "ApplyAIContext");
  assert.equal(apply.args[5], "/notas/clientes/proj");
});

test("IA: Contextos: a typed notes folder equal to the current one is not sent", async () => {
  const record = {
    registered: true, hasContext: true, name: "Proj", models: ["Rust + Tauri v2"], agents: ["claude"],
    notesBase: "/notas", notes: "/notas/proj",
  };
  const { element, calls } = await render({ GetAIContextRecord: record, PreviewAIContext: [] });
  element("aic-notes").value = " /notas/proj/ ";
  element("btn-aic-apply").onclick();
  await tick();
  assert.equal(calls.find((c) => c.name === "PreviewAIContext").args[3], "");
  assert.equal(calls.filter((c) => c.name === "ApplyAIContext").length, 0, "nothing to change");
});

// renderIn renders the form for /ws/proj with the Moodle group known.
async function renderIn(fixtures) {
  const loaded = loadScripts(scriptOrder(), {
    fixtures: {
      GetAIContextPresets: PRESETS, GetAIContextItems: ITEMS, GetAIContextAgents: AGENTS,
      PreviewAIContext: [{ path: "AGENTS.md", action: "update" }], ...fixtures,
    },
  });
  await tick();
  evalIn(loaded.ctx, `aicGroups = [{ name: "Moodle", dir: "/notas/edu/mdle", instructions: "", members: 1 }];
    renderAicGroupSelect(); aicFolder = "/ws/proj";`);
  loaded.ctx.renderAicItems();
  await tick();
  await tick();
  return loaded;
}

// chooseGroup picks value in the form's Grupo select.
function chooseGroup(element, value) {
  element("aic-group").value = value;
  element("aic-group").onchange();
}

test("IA: Contextos: choosing a group gives a new project the group's default folder and joins the group", async () => {
  const record = {
    registered: false, hasContext: false, name: "", models: [], agents: [],
    notesBase: "/notas", notes: "/notas/proj", group: "",
    notesDefaults: { "": "/notas/proj", Moodle: "/notas/edu/mdle/proj" },
  };
  const { element, calls } = await renderIn({ GetAIContextRecord: record, PickAIContextNotesFolder: "/notas/edu/mdle/outra" });
  assert.deepEqual(element("aic-group").children.map((o) => o.textContent), ["Nenhum", "Moodle"]);
  assert.equal(element("aic-group").value, "");
  assert.equal(element("aic-notes").value, "/notas/proj");
  chooseGroup(element, "Moodle");
  assert.equal(element("aic-notes").value, "/notas/edu/mdle/proj");
  assert.match(element("aic-notes-hint").textContent, /\/notas\/edu\/mdle/);
  element("btn-aic-notes-pick").listeners.click.forEach((fn) => fn({ preventDefault() {} }));
  await tick();
  assert.equal(calls.find((c) => c.name === "PickAIContextNotesFolder").args[0], "Moodle", "the picker opens on the group");
  assert.equal(element("aic-notes").value, "/notas/edu/mdle/outra");

  element("aic-name").value = "Proj";
  element("btn-aic-apply").onclick();
  await tick();
  const preview = calls.find((c) => c.name === "PreviewAIContext");
  assert.equal(preview.args[3], "/notas/edu/mdle/outra");
  assert.equal(preview.args[4], "Moodle");
  element("btn-aic-confirm-ok").listeners.click.forEach((fn) => fn({}));
  const apply = calls.find((c) => c.name === "ApplyAIContext");
  assert.equal(apply.args[5], "/notas/edu/mdle/outra");
  assert.equal(apply.args[6], "Moodle");
});

test("IA: Contextos: a registered project opens on its group and may leave it or change groups", async () => {
  const inGroup = {
    registered: true, hasContext: true, name: "Proj", models: ["Moodle"], agents: ["claude"], notesBase: "/notas",
    notes: "/notas/edu/mdle/proj", group: "Moodle", notesDefaults: { "": "/notas/proj", Moodle: "/notas/edu/mdle/proj" },
  };
  const { element, calls } = await renderIn({ GetAIContextRecord: inGroup });
  assert.equal(element("aic-group").value, "Moodle");
  assert.equal(element("aic-group").disabled, false);
  assert.equal(element("aic-notes").value, "/notas/edu/mdle/proj");
  chooseGroup(element, "");
  assert.equal(element("aic-notes").value, "/notas/proj", "leaving the group goes back to the default folder");
  element("btn-aic-apply").onclick();
  await tick();
  const preview = calls.find((c) => c.name === "PreviewAIContext");
  assert.equal(preview.args[3], "/notas/proj");
  assert.equal(preview.args[4], "");
  chooseGroup(element, "Moodle");
  assert.equal(element("aic-notes").value, "/notas/edu/mdle/proj", "back on its group, its own folder");
});
