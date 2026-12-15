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

const catalog = {
  phpVersions: ["8.3"], nodeVersions: ["24"], moodleVersions: ["5.1+"], tools: {},
  mariadbReady: true, mkcertReady: true,
};

test("a shared service has no fields and creates by kind alone", () => {
  const { ctx } = loadScripts(scriptOrder(), {});
  for (const kind of ["mailpit", "redis", "adminer"]) {
    const html = ctx.buildContainerFieldsHTML("dc", kind, catalog, {});
    assert.doesNotMatch(html, /<input|<select/, kind + " has no fields");
    assert.equal(JSON.stringify(ctx.readContainerFieldsValues("dc", kind, catalog)), JSON.stringify({ kind }));
  }
  assert.match(ctx.buildContainerFieldsHTML("dc", "mailpit", catalog, {}), /mailpit:1025/);
  assert.match(ctx.buildContainerFieldsHTML("dc", "adminer", catalog, {}), /https:\/\/adminer\.localhost/);
});

test("a PHP app has the Xdebug select with its saved mode; a Node app has none", () => {
  const { ctx } = loadScripts(scriptOrder(), {});
  const html = ctx.buildContainerFieldsHTML("edit", "php", catalog, { xdebugMode: "develop,debug" });
  assert.match(html, /id="edit-xdebugMode"/);
  assert.match(html, /<option value="develop,debug" selected>/);
  assert.match(html, /<option value="">Desligado<\/option>/);
  assert.doesNotMatch(ctx.buildContainerFieldsHTML("edit", "node", catalog, {}), /xdebugMode/);
});

test("a service row with a web interface opens it in the browser", () => {
  const { ctx } = loadScripts(scriptOrder(), {});
  let opened = "";
  ctx.Browser.OpenURL = (url) => { opened = url; };
  const tr = ctx.buildDockerRow({ family: "service", type: "mailpit", name: "Mailpit", folder: "mailpit", status: "running", webUrl: "https://mailpit.localhost" });
  const buttons = tr.children[2].children[0].children;
  const open = buttons.find((b) => b.title === "Abrir no navegador");
  assert.ok(open, "no open button");
  open.listeners.click[0]();
  assert.equal(opened, "https://mailpit.localhost");
  assert.match(ctx.updateImageMessage({ family: "service", name: "Mailpit" }), /imagem do Mailpit/);
});

test("a Moodle app has the cron checkbox; its row shows the last run or the failure", () => {
  const { ctx, element } = loadScripts(scriptOrder(), {});
  const html = ctx.buildContainerFieldsHTML("edit", "moodle", catalog, { cron: true });
  assert.match(html, /id="edit-cron" type="checkbox" class="checkbox mt-0.5" checked/);
  assert.doesNotMatch(ctx.buildContainerFieldsHTML("edit", "php", catalog, {}), /-cron/);
  element("edit-cron").checked = true;
  assert.equal(ctx.readContainerFieldsValues("edit", "moodle", catalog).cron, true);

  const base = { family: "app", type: "moodle", name: "Mdle", folder: "mdle", status: "running" };
  const ok = ctx.buildDockerRow({ ...base, cron: { timerActive: true, running: false, lastRun: "Tue 2026-12-15 10:01:00 -03", exitCode: 0 } });
  const okLine = ok.children[0].children[0];
  assert.equal(okLine.textContent, "Cron: última execução Tue 2026-12-15 10:01:00 -03");
  assert.match(okLine.className, /opacity-60/);
  const bad = ctx.buildDockerRow({ ...base, cron: { timerActive: true, running: false, lastRun: "x", exitCode: 1 } });
  assert.match(bad.children[0].children[0].className, /text-error/);
  assert.match(bad.children[0].children[0].textContent, /journalctl --user -u perci-cron-mdle/);
  const off = ctx.buildDockerRow({ ...base, cron: { timerActive: false, running: false, lastRun: "", exitCode: 0 } });
  assert.match(off.children[0].children[0].textContent, /timer não está ativo/);
  assert.equal(ctx.buildDockerRow(base).children[0].children.length, 0, "no cron, no line");
});

test("Instalar Moodle: only on an empty Moodle app, newest branch selected, installs the chosen one", async () => {
  const branches = [{ name: "MOODLE_503_STABLE", version: "5.3" }, { name: "MOODLE_502_STABLE", version: "5.2" }];
  const { ctx, element, calls } = loadScripts(scriptOrder(), { fixtures: { GetMoodleBranches: branches, InstallMoodle: null } });
  const base = { family: "app", type: "moodle", name: "Mdle", folder: "mdle", status: "running" };
  const titles = (tr) => tr.children[2].children[0].children.map((b) => b.title);
  assert.ok(!titles(ctx.buildDockerRow(base)).includes("Instalar Moodle"));
  const tr = ctx.buildDockerRow({ ...base, canInstallMoodle: true });
  const btn = tr.children[2].children[0].children.find((b) => b.title === "Instalar Moodle");
  assert.ok(btn, "no install button");

  btn.listeners.click[0]();
  await new Promise((r) => setTimeout(r, 0));
  const select = element("mi-branch");
  assert.equal(JSON.stringify(select.children.map((o) => o.textContent)), JSON.stringify(["5.3 (MOODLE_503_STABLE)", "5.2 (MOODLE_502_STABLE)"]));
  assert.equal(select.value, "MOODLE_503_STABLE");
  assert.equal(element("btn-mi-install").disabled, false);

  select.value = "MOODLE_502_STABLE";
  element("btn-mi-install").onclick();
  const call = calls.find((c) => c.name === "InstallMoodle");
  assert.equal(JSON.stringify(call && call.args), JSON.stringify(["mdle", "MOODLE_502_STABLE"]));
});
