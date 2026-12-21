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

// Perci82 System "Modelagem 3D" screen: the Programas tab (Blender and
// CrealityPrint) and the Agentes de IA tab (agents, MCP servers, skills).
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

const modelingContainer = document.getElementById("modeling-container");
const modelingIntro = document.getElementById("modeling-intro");
const mdPrograms = document.getElementById("md-programs");
const tabLabelModelingAI = document.getElementById("tab-label-modeling-ai");
const panelModelingAI = document.getElementById("panel-modeling-ai");
const mdAgents = document.getElementById("md-agents");
const mdNoAgent = document.getElementById("md-no-agent");
const mdMcpOptions = document.getElementById("md-mcp-options");
const mdMcpNeedsBlender = document.getElementById("md-mcp-needs-blender");
const btnMdMcp = document.getElementById("btn-md-mcp");
const mdToolkitStatus = document.getElementById("md-toolkit-status");
const btnMdToolkit = document.getElementById("btn-md-toolkit");
const mdSkills = document.getElementById("md-skills");

// MODELING_MCP_OPTIONS are the Blender MCP choices, in display order: id
// as SetBlenderMCP takes it, and the message keys of name and description.
const MODELING_MCP_OPTIONS = [
  { id: "", name: "modeling.mcp.none", desc: "modeling.mcp.noneDesc" },
  { id: "mcp-for-blender", name: "modeling.mcp.community", desc: "modeling.mcp.communityDesc", url: "https://github.com/ahujasid/mcp-for-blender" },
  { id: "blender-lab", name: "modeling.mcp.official", desc: "modeling.mcp.officialDesc", url: "https://projects.blender.org/lab/blender_mcp" },
];

// MODELING_DESC, MODELING_CONFIRM and MODELING_SKILL_DESC are the message
// keys of each program's description and uninstall confirmation and of
// each skill set's description.
const MODELING_DESC = {
  blender: "modeling.desc.blender",
  crealityprint: "modeling.desc.crealityprint",
  claude: "modeling.desc.claude",
  gemini: "modeling.desc.gemini",
};
const MODELING_CONFIRM = {
  blender: "modeling.confirmUninstall.blender",
  crealityprint: "modeling.confirmUninstall.crealityprint",
  claude: "modeling.confirmUninstall.claude",
  gemini: "modeling.confirmUninstall.gemini",
};
const MODELING_SKILL_DESC = {
  "oito2-3d-printing": "modeling.skill.oito2-3d-printing",
  "ai-toolkit": "modeling.skill.ai-toolkit",
  "pixel-print-kit": "modeling.skill.pixel-print-kit",
};

// mdInfo is the last GetModelingInfo result; mdButtons are the screen's
// buttons that change something, disabled while an action runs.
let mdInfo = null;
let mdButtons = [];
// mdMcpInputs are the radio buttons of the Blender MCP choices.
let mdMcpInputs = [];

// pickedMcp returns the Blender MCP choice whose radio button is checked,
// or null when none is.
function pickedMcp() {
  const input = mdMcpInputs.find(function (i) { return i.checked; });
  return input ? input.value : null;
}

function modelingButtons() {
  return mdButtons.concat([btnMdMcp, btnMdToolkit]);
}

function runModeling(label, fn) {
  if (running) return;
  beginRun(label, fn, { buttons: modelingButtons() });
}

// mdButton builds a small button that runs fn as an action labeled label,
// after a confirmation when confirmText is set.
function mdButton(text, cls, label, fn, confirmText) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-sm " + cls;
  btn.textContent = text;
  btn.disabled = running;
  btn.addEventListener("click", function () {
    if (running) return;
    if (confirmText) {
      openConfirm(t("modeling.confirm"), confirmText, function () { runModeling(label, fn); });
      return;
    }
    runModeling(label, fn);
  });
  mdButtons.push(btn);
  return btn;
}

// mdText builds an element of tag with class cls and text.
function mdText(tag, cls, text) {
  const el = document.createElement(tag);
  el.className = cls;
  el.textContent = text;
  return el;
}

// mdLink builds a link that opens url in the system's browser.
function mdLink(text, url) {
  const a = document.createElement("a");
  a.href = "#";
  a.className = "link text-sm";
  a.dataset.url = url;
  a.textContent = text;
  return a;
}

// programCard builds the card of a program or agent: name, description,
// state and its Instalar / Atualizar / Desinstalar buttons.
function programCard(p, descKey) {
  const card = document.createElement("div");
  card.className = "o2-card flex items-center gap-3 flex-wrap";
  const text = document.createElement("div");
  text.className = "flex-1 min-w-64";
  text.appendChild(mdText("p", "font-medium", p.name));
  if (descKey) text.appendChild(mdText("p", "text-sm opacity-80", t(descKey)));
  let state = t("modeling.notInstalled");
  if (p.installed) state = p.version ? t("modeling.version", { version: p.version }) : t("modeling.installed");
  text.appendChild(mdText("p", "text-sm opacity-70", state));
  card.appendChild(text);

  const actions = document.createElement("div");
  actions.className = "flex gap-2";
  const call = function (op) { return function () { return App.RunModelingProgram(p.id, op); }; };
  if (!p.installed) {
    actions.appendChild(mdButton(t("modeling.install"), "btn-primary", t("modeling.run.install", { name: p.name }), call("install")));
  } else {
    if (p.canUpdate) {
      actions.appendChild(mdButton(t("modeling.update"), "btn-outline", t("modeling.run.update", { name: p.name }), call("update")));
    }
    actions.appendChild(mdButton(t("modeling.uninstall"), "btn-outline btn-error", t("modeling.run.uninstall", { name: p.name }),
      call("uninstall"), t(MODELING_CONFIRM[p.id], { name: p.name })));
  }
  card.appendChild(actions);
  return card;
}

function renderPrograms(info) {
  mdPrograms.innerHTML = "";
  info.programs.forEach(function (p) { mdPrograms.appendChild(programCard(p, MODELING_DESC[p.id])); });
}

function renderAgents(info) {
  mdAgents.innerHTML = "";
  info.agents.forEach(function (p) { mdAgents.appendChild(programCard(p, MODELING_DESC[p.id])); });
  mdNoAgent.classList.toggle("hidden", info.agents.some(function (a) { return a.installed; }));
}

// renderMcp lists the Blender MCP choices as radio buttons, the active one
// checked. The Blender Lab option needs a recent Blender.
function renderMcp(info) {
  const picked = pickedMcp();
  const keep = picked !== null && mdInfo && picked !== mdInfo.blenderMcp ? picked : null;
  mdMcpOptions.innerHTML = "";
  mdMcpInputs = [];
  const blender = info.programs.find(function (p) { return p.id === "blender"; });
  MODELING_MCP_OPTIONS.forEach(function (o) {
    const label = document.createElement("label");
    label.className = "o2-card flex items-start gap-3 cursor-pointer";
    const input = document.createElement("input");
    input.type = "radio";
    input.name = "md-mcp";
    input.className = "radio radio-sm mt-1";
    input.value = o.id;
    input.checked = (keep !== null ? keep : info.blenderMcp) === o.id;
    if (o.id === "blender-lab" && blender.installed && !info.officialMcpReady) input.disabled = true;
    input.addEventListener("change", updateModelingButtons);
    mdMcpInputs.push(input);
    const text = document.createElement("div");
    text.className = "flex-1";
    const title = mdText("p", "font-medium", t(o.name));
    if (o.id === info.blenderMcp) {
      title.appendChild(mdText("span", "badge badge-success badge-sm ml-2", t("modeling.active")));
    }
    text.appendChild(title);
    text.appendChild(mdText("p", "text-sm opacity-80", t(o.desc)));
    if (o.url) text.appendChild(mdLink(t("modeling.project"), o.url));
    if (input.disabled) text.appendChild(mdText("p", "text-sm text-warning", t("modeling.mcp.officialOld")));
    label.appendChild(input);
    label.appendChild(text);
    mdMcpOptions.appendChild(label);
  });
  mdMcpNeedsBlender.classList.toggle("hidden", blender.installed);
}

function renderToolkit(info) {
  mdToolkitStatus.textContent = info.aiToolkitMcp ? t("modeling.toolkitOn") : t("modeling.toolkitOff");
  btnMdToolkit.textContent = info.aiToolkitMcp ? t("modeling.disable") : t("modeling.enable");
}

function renderSkills(info, hasAgent) {
  mdSkills.innerHTML = "";
  info.skillSets.forEach(function (s) {
    const card = document.createElement("div");
    card.className = "o2-card flex items-center gap-3 flex-wrap";
    const text = document.createElement("div");
    text.className = "flex-1 min-w-64";
    const title = mdText("p", "font-medium", s.name);
    if (s.installed) {
      title.appendChild(mdText("span", "badge badge-success badge-sm ml-2", t("modeling.installed")));
    }
    text.appendChild(title);
    if (MODELING_SKILL_DESC[s.id]) text.appendChild(mdText("p", "text-sm opacity-80", t(MODELING_SKILL_DESC[s.id])));
    if (s.skills.length > 1) text.appendChild(mdText("p", "text-xs opacity-60", s.skills.join(", ")));
    if (s.url) text.appendChild(mdLink(t("modeling.project"), s.url));
    card.appendChild(text);
    const btn = s.installed
      ? mdButton(t("modeling.remove"), "btn-outline btn-error", t("modeling.run.uninstall", { name: s.name }),
        function () { return App.RunSkillSet(s.id, false); })
      : mdButton(t("modeling.install"), "btn-primary", t("modeling.run.install", { name: s.name }),
        function () { return App.RunSkillSet(s.id, true); });
    if (!s.installed && !hasAgent) btn.disabled = true;
    card.appendChild(btn);
    mdSkills.appendChild(card);
  });
}

// updateModelingButtons enables the MCP buttons only when they can work.
function updateModelingButtons() {
  const info = mdInfo;
  if (!info) return;
  const hasAgent = info.agents.some(function (a) { return a.installed; });
  const blender = info.programs.find(function (p) { return p.id === "blender"; });
  const picked = pickedMcp();
  const choice = picked !== null ? picked : info.blenderMcp;
  btnMdMcp.disabled = running || choice === info.blenderMcp || (choice !== "" && (!hasAgent || !blender.installed));
  btnMdToolkit.disabled = running || (!info.aiToolkitMcp && !hasAgent);
}

function showModelingInfo(info) {
  mdButtons = [];
  renderPrograms(info);
  renderAgents(info);
  renderMcp(info);
  mdInfo = info;
  renderToolkit(info);
  renderSkills(info, info.agents.some(function (a) { return a.installed; }));
  updateModelingButtons();
}

// renderModelingScreen shows the screen's intro and re-reads its state.
function renderModelingScreen(item) {
  modelingIntro.textContent = item.desc || "";
  refreshModelingScreen();
}

function refreshModelingScreen() {
  App.GetModelingInfo().then(latestOnly("modeling", showModelingInfo));
}

btnMdMcp.addEventListener("click", function () {
  const picked = pickedMcp();
  const id = picked !== null ? picked : "";
  const option = MODELING_MCP_OPTIONS.find(function (o) { return o.id === id; });
  runModeling(t("modeling.run.mcp", { name: t(option.name) }), function () { return App.SetBlenderMCP(id); });
});

btnMdToolkit.addEventListener("click", function () {
  const enable = !(mdInfo && mdInfo.aiToolkitMcp);
  runModeling(t(enable ? "modeling.run.toolkitEnable" : "modeling.run.toolkitDisable"), function () { return App.SetAIToolkitMCP(enable); });
});

// Links of both tabs open in the system's browser, not in the app window.
[modelingContainer, panelModelingAI].forEach(function (el) {
  el.addEventListener("click", function (ev) {
    const a = ev.target.closest("a[data-url]");
    if (!a) return;
    ev.preventDefault();
    Browser.OpenURL(a.dataset.url);
  });
});
