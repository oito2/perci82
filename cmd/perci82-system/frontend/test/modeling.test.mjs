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

// Perci82 System "Modelagem 3D" screen: the Programas tab and the Agentes
// de IA tab (agents, Blender MCP choice, AI-Toolkit MCP, skills).

import { test } from "node:test";
import assert from "node:assert/strict";
import { loadScripts, scriptOrder } from "./harness.mjs";

const tick = () => new Promise((r) => setTimeout(r, 0));
const settle = async () => { for (let i = 0; i < 4; i++) await tick(); };
const callsOf = (calls, name) => calls.filter((c) => c.name === name);
const confirm = (element) => element("btn-confirm-ok").listeners.click[0]();

// info builds a GetModelingInfo result; over replaces its fields.
function info(over = {}) {
  return Object.assign({
    programs: [
      { id: "blender", name: "Blender", installed: true, version: "5.3.1", canUpdate: true },
      { id: "crealityprint", name: "CrealityPrint", installed: false, version: "", canUpdate: true },
    ],
    agents: [
      { id: "claude", name: "Claude Code", installed: true, version: "", canUpdate: false },
      { id: "gemini", name: "Gemini CLI", installed: false, version: "", canUpdate: false },
    ],
    blenderMcp: "mcp-for-blender",
    officialMcpReady: true,
    aiToolkitMcp: false,
    skillSets: [
      { id: "oito2-3d-printing", name: "oito2: 3D printing", url: "", skills: ["oito2-3d-printing"], installed: true },
      { id: "pixel-print-kit", name: "Pixel Print Kit", url: "https://github.com/barissinall/pixel-print-kit", skills: ["pixel-print-kit"], installed: false },
    ],
  }, over);
}

async function open(fixtures) {
  const loaded = loadScripts(scriptOrder(), { fixtures });
  const screen = loaded.ctx.screenFor({ actionId: "modeling" });
  screen.render({ actionId: "modeling", title: "Modelagem 3D", desc: "Intro" });
  await settle();
  return Object.assign(loaded, { screen });
}

// buttonsOf returns the buttons of a program card, the last child.
const buttonsOf = (card) => card.children[card.children.length - 1].children;

test("Modelagem 3D: its container, the Agentes de IA tab and the intro", async () => {
  const { screen, element } = await open({ GetModelingInfo: info() });
  assert.equal(screen.el, element("modeling-container"));
  assert.equal(screen.alsoShow.length, 1);
  assert.equal(screen.alsoShow[0], element("tab-label-modeling-ai"));
  assert.equal(element("modeling-intro").textContent, "Intro");
});

test("Programas: an installed program has Atualizar and Desinstalar, a missing one only Instalar", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  const cards = element("md-programs").children;
  assert.equal(cards.length, 2);
  assert.equal(cards[0].children[0].children[2].textContent, "Versão 5.3.1");
  const blender = buttonsOf(cards[0]);
  assert.deepEqual(blender.map((b) => b.textContent), ["Atualizar", "Desinstalar"]);
  const creality = buttonsOf(cards[1]);
  assert.deepEqual(creality.map((b) => b.textContent), ["Instalar"]);

  creality[0].listeners.click[0]();
  assert.deepEqual(callsOf(calls, "RunModelingProgram").map((c) => c.args), [["crealityprint", "install"]]);
  assert.equal(blender[0].disabled, true, "the other buttons are disabled during the run");
});

test("Programas: Desinstalar asks first", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  buttonsOf(element("md-programs").children[0])[1].listeners.click[0]();
  assert.equal(callsOf(calls, "RunModelingProgram").length, 0, "nothing runs before the confirmation");
  confirm(element);
  assert.deepEqual(callsOf(calls, "RunModelingProgram").map((c) => c.args), [["blender", "uninstall"]]);
});

test("Agentes: installed agents have only Desinstalar, missing ones Instalar", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  const cards = element("md-agents").children;
  assert.deepEqual(buttonsOf(cards[0]).map((b) => b.textContent), ["Desinstalar"]);
  const gemini = buttonsOf(cards[1]);
  assert.deepEqual(gemini.map((b) => b.textContent), ["Instalar"]);
  gemini[0].listeners.click[0]();
  assert.deepEqual(callsOf(calls, "RunModelingProgram").map((c) => c.args), [["gemini", "install"]]);
});

test("MCP do Blender: the active server is checked, Aplicar runs only after another choice", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  const options = element("md-mcp-options").children;
  assert.equal(options.length, 3);
  const radios = options.map((o) => o.children[0]);
  assert.deepEqual(radios.map((r) => r.checked), [false, true, false]);
  assert.equal(element("btn-md-mcp").disabled, true, "the active choice needs no Aplicar");

  radios[1].checked = false;
  radios[2].checked = true;
  radios[2].listeners.change[0]();
  assert.equal(element("btn-md-mcp").disabled, false);
  element("btn-md-mcp").listeners.click[0]();
  assert.deepEqual(callsOf(calls, "SetBlenderMCP").map((c) => c.args), [["blender-lab"]]);
});

test("MCP do Blender: the official server is off for an old Blender", async () => {
  const { element } = await open({ GetModelingInfo: info({ officialMcpReady: false }) });
  const official = element("md-mcp-options").children[2];
  assert.equal(official.children[0].disabled, true);
  const texts = official.children[1].children.map((c) => c.textContent);
  assert.ok(texts.includes("Atualize o Blender para o 5.1 ou mais recente para usar este servidor."));
});

test("MCP do Blender: without an agent only Nenhum can be applied", async () => {
  const noAgent = info({ agents: info().agents.map((a) => Object.assign({}, a, { installed: false })) });
  const { element } = await open({ GetModelingInfo: noAgent });
  const radios = element("md-mcp-options").children.map((o) => o.children[0]);
  radios[1].checked = false;
  radios[2].checked = true;
  radios[2].listeners.change[0]();
  assert.equal(element("btn-md-mcp").disabled, true);
  radios[2].checked = false;
  radios[0].checked = true;
  radios[0].listeners.change[0]();
  assert.equal(element("btn-md-mcp").disabled, false, "turning the server off needs no agent");
});

test("MCP do AI-Toolkit: the button toggles the server", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  assert.equal(element("btn-md-toolkit").textContent, "Ativar");
  assert.equal(element("md-toolkit-status").textContent, "Não registrado.");
  element("btn-md-toolkit").listeners.click[0]();
  assert.deepEqual(callsOf(calls, "SetAIToolkitMCP").map((c) => c.args), [[true]]);
});

test("Skills: Remover for an installed set, Instalar for the others, off without an agent", async () => {
  const { element, calls } = await open({ GetModelingInfo: info() });
  const cards = element("md-skills").children;
  const remove = cards[0].children[1];
  const install = cards[1].children[1];
  assert.equal(remove.textContent, "Remover");
  assert.equal(install.textContent, "Instalar");
  install.listeners.click[0]();
  assert.deepEqual(callsOf(calls, "RunSkillSet").map((c) => c.args), [["pixel-print-kit", true]]);

  const noAgent = info({ agents: info().agents.map((a) => Object.assign({}, a, { installed: false })) });
  const second = await open({ GetModelingInfo: noAgent });
  const [own, kit] = second.element("md-skills").children;
  assert.equal(own.children[1].disabled, false, "an installed set can still be removed");
  assert.equal(kit.children[1].disabled, true);
});

test("Modelagem 3D: an action's end re-reads the screen", async () => {
  const { ctx, calls } = await open({ GetModelingInfo: info() });
  ctx.doneHandlerFor("modeling")({ buttons: [], actionId: "modeling" });
  await settle();
  assert.equal(callsOf(calls, "GetModelingInfo").length, 2);
});
