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
import { FakeElement, evalIn, loadScripts, scriptOrder } from "./harness.mjs";

const { ctx, calls, element } = loadScripts(scriptOrder(), {
  fixtures: {
  },
});
const tick = () => new Promise((r) => setTimeout(r, 0));

test("escHTML/escAttr escape every special character", () => {
  assert.equal(ctx.escHTML(`<a href="x">&</a>`), `&lt;a href="x"&gt;&amp;&lt;/a&gt;`);
  assert.equal(ctx.escAttr(`a&b "c" 'd' <e>`), "a&amp;b &quot;c&quot; &#39;d&#39; &lt;e&gt;");
  assert.equal(ctx.escHTML(42), "42");
});

test("linkifyDesc escapes text and URLs exactly once", () => {
  const html = ctx.linkifyDesc(`Baixe em https://x.io/a?b=1&c=2 e <b>leia</b>.`);
  assert.equal(
    html,
    `Baixe em <a href="#" class="link link-primary" data-url="https://x.io/a?b=1&amp;c=2">https://x.io/a?b=1&amp;c=2</a> e &lt;b&gt;leia&lt;/b&gt;.`,
  );
  assert.equal(ctx.linkifyDesc(`no link & "quotes"`), `no link &amp; "quotes"`);
  // A quote ends the URL: it can't reach, and break out of, data-url.
  assert.ok(ctx.linkifyDesc(`https://x.io/"onclick="alert(1)`).startsWith(`<a href="#" class="link link-primary" data-url="https://x.io/">`));
});

test("statusBadgeHTML escapes an unknown Docker status", () => {
  assert.ok(ctx.statusBadgeHTML("running").includes("rodando"));
  const html = ctx.statusBadgeHTML("<img src=x>");
  assert.ok(html.includes("&lt;img src=x&gt;") && !html.includes("<img"));
});

test("statusBadgeHTML tells an unreachable Docker apart from a missing container", () => {
  assert.ok(ctx.statusBadgeHTML("").includes("não encontrado"));
  const html = ctx.statusBadgeHTML("", `docker: exit status 1: permission denied "/var/run/docker.sock"`);
  assert.ok(html.includes("Docker inacessível") && !html.includes("não encontrado"), html);
  assert.ok(html.includes(`title="docker: exit status 1: permission denied &quot;/var/run/docker.sock&quot;"`), html);
});

test("textFieldHTML keeps values intact and hides secrets", () => {
  const plain = ctx.textFieldHTML("f", "Campo", { value: `a&amp;b"` });
  assert.ok(plain.includes(`value="a&amp;amp;b&quot;"`), plain);
  const secret = ctx.textFieldHTML("p", "Senha", { value: "x", secret: true });
  assert.ok(secret.includes(`type="password"`) && secret.includes(`data-reveal="p"`), secret);
});

test("selectFieldHTML escapes option labels and marks the selected one", () => {
  const html = ctx.selectFieldHTML("s", "Versão", ["8.3", "<9>"], "8.3");
  assert.ok(html.includes(`<option value="8.3" selected>8.3</option>`), html);
  assert.ok(html.includes(`>&lt;9&gt;</option>`), html);
});

test("latestOnly drops every response but the newest", () => {
  const seen = [];
  const first = ctx.latestOnly("k", (v) => seen.push(v));
  const second = ctx.latestOnly("k", (v) => seen.push(v));
  first("old");
  second("new");
  assert.deepEqual(seen, ["new"]);
});

// reconcileKeyedList keeps unchanged rows, rebuilds changed ones, follows
// the new order and drops the missing.
test("reconcileKeyedList", () => {
  const container = new FakeElement("tbody");
  let builds = 0;
  const build = (item) => {
    builds++;
    const el = new FakeElement("tr");
    el.textContent = item.label;
    return el;
  };
  const run = (items) => ctx.reconcileKeyedList(container, items, (i) => i.id, (i) => i.label, build);
  const labels = () => container.children.map((c) => c.textContent);

  run([{ id: 1, label: "a" }, { id: 2, label: "b" }, { id: 3, label: "c" }]);
  assert.deepEqual(labels(), ["a", "b", "c"]);
  const keptNode = container.children[0];
  builds = 0;

  run([{ id: 3, label: "c" }, { id: 1, label: "a" }, { id: 2, label: "B" }]);
  assert.deepEqual(labels(), ["c", "a", "B"]);
  assert.equal(builds, 1, "only the changed row is rebuilt");
  assert.equal(container.children[1], keptNode, "an unchanged row is the same node");

  run([{ id: 1, label: "a" }]);
  assert.deepEqual(labels(), ["a"]);
});

test("runScreenAction does nothing while another action runs", async () => {
  let ran = 0;
  evalIn(ctx, "running = true");
  ctx.runScreenAction({ title: "X" }, "instalar", [], () => { ran++; return Promise.resolve(); });
  assert.equal(ran, 0);
  evalIn(ctx, "running = false; activeRun = null");
  ctx.runScreenAction({ title: "X" }, "instalar", [], () => { ran++; return Promise.resolve(); });
  assert.equal(ran, 1);
  assert.equal(evalIn(ctx, "running"), true);
  evalIn(ctx, "running = false; activeRun = null");
  await tick();
});

// createScopedTable fetches nothing for Local until a folder is picked,
// then fetches for that folder; reset goes back to Global.
test("createScopedTable", async () => {
  const els = {
    select: new FakeElement("select"), alertTitle: new FakeElement(), alertDesc: new FakeElement(),
    pickButton: new FakeElement("button"), rows: new FakeElement("tbody"),
  };
  const fetched = [];
  const table = ctx.createScopedTable({
    els, noun: "das SKILLs", latestKey: "scoped-test",
    pickFolder: () => Promise.resolve("/proj/a&b"),
    fetchRows: (global, folder) => { fetched.push([global, folder]); return Promise.resolve([{ slug: "s", name: "S" }]); },
    keyOf: (r) => r.slug, sigOf: (r) => r.name,
    buildRow: () => new FakeElement("tr"),
  });

  table.reset();
  await tick();
  assert.deepEqual(fetched, [[true, ""]]);
  assert.equal(els.rows.children.length, 1);

  els.select.value = "local";
  els.select.listeners.change[0]();
  await tick();
  assert.equal(fetched.length, 1, "Local without a folder fetches nothing");
  assert.equal(els.rows.innerHTML, "");

  els.pickButton.listeners.click[0]();
  await tick();
  await tick();
  assert.deepEqual(fetched.at(-1), [false, "/proj/a&b"]);
  assert.ok(els.alertDesc.innerHTML.includes("/proj/a&amp;b"), els.alertDesc.innerHTML);

  table.reset();
  assert.equal(table.scope, "global");
  assert.equal(table.folder, "");
});

// The Starship tab: one row per preset with its page link, "Aplicado" for
// the theme the config holds, the applied oito2 flavor preselected, each
// button running its own call, and Desinstalar asking first.
test("Starship tab", async () => {
  const info = {
    installed: true,
    version: "1.26.0",
    flavors: [{ id: "latte", label: "Latte" }, { id: "mocha", label: "Mocha" }],
    defaultFlavor: "mocha",
    presets: ["pure-preset", "tokyo-night"],
    appliedTheme: "tokyo-night",
  };
  element("ss-flavor").value = ""; // an empty <select>, as on load
  ctx.showStarshipInfo(info);
  const rows = element("ss-presets").children;
  assert.equal(rows.length, 2);
  assert.deepEqual(rows[0].children.map((c) => c.textContent), ["pure-preset", "Ver", "Aplicar"]);
  assert.equal(rows[0].children[1].dataset.url, "https://starship.rs/presets/pure-preset");
  assert.deepEqual(rows[1].children.map((c) => c.textContent), ["tokyo-night", "Ver", "Aplicado"]);
  assert.equal(element("ss-status").textContent, "Versão 1.26.0");
  assert.equal(element("ss-flavor").value, "mocha", "default flavor when oito2 isn't applied");
  assert.equal(element("btn-ss-install").disabled, true);

  rows[0].children[2].listeners.click[0]();
  assert.deepEqual(calls.filter((c) => c.name === "ApplyStarshipTheme").map((c) => c.args), [["pure-preset", ""]]);
  evalIn(ctx, "running = false; activeRun = null");

  element("ss-flavor").value = "latte";
  element("btn-ss-oito2").listeners.click[0]();
  assert.deepEqual(calls.filter((c) => c.name === "ApplyStarshipTheme").at(-1).args, ["oito2-catppuccin", "latte"]);
  evalIn(ctx, "running = false; activeRun = null");

  element("btn-ss-uninstall").listeners.click[0]();
  assert.equal(calls.filter((c) => c.name === "RunStarshipAction").length, 0, "nothing runs before confirming");
  evalIn(ctx, "__confirmCallback()");
  assert.deepEqual(calls.filter((c) => c.name === "RunStarshipAction").map((c) => c.args), [["uninstall"]]);
  evalIn(ctx, "running = false; activeRun = null");

  // Not installed: no presets, nothing can be applied, the picked flavor
  // stays selected.
  ctx.showStarshipInfo({ installed: false, flavors: info.flavors, defaultFlavor: "mocha", presets: [] });
  assert.equal(element("ss-presets").children.length, 0);
  assert.equal(element("btn-ss-oito2").disabled, true);
  assert.equal(element("btn-ss-install").disabled, false);
  assert.equal(element("ss-flavor").value, "latte");
  await tick();
});

test("Moodle version select keeps a saved value that is no longer offered", () => {
  const catalog = { moodleVersions: ["3.x", "4.1", "5.1+"], phpVersions: ["8.1"], nodeVersions: [], mariadbReady: true };
  const legacy = ctx.buildContainerFieldsHTML("edit", "moodle", catalog, { moodleVersion: "4.x" });
  assert.match(legacy, /<option value="4\.x" selected>4\.x<\/option>/);

  const current = ctx.buildContainerFieldsHTML("dc", "moodle", catalog, { moodleVersion: "4.1" });
  assert.match(current, /<option value="4\.1" selected>/);
  assert.doesNotMatch(current, /value="4\.x"/);
});


test("Criar Container: the mkcert warning sits above the form only until Nginx exists", () => {
  const alert = ctx.document.getElementById("dc-mkcert-alert");
  ctx.renderMkcertAlert({ mkcertReady: false, nginxExists: false });
  assert.match(alert.innerHTML, /mkcert -install/);
  ctx.renderMkcertAlert({ mkcertReady: true, nginxExists: false });
  assert.equal(alert.innerHTML, "");
  ctx.renderMkcertAlert({ mkcertReady: false, nginxExists: true });
  assert.equal(alert.innerHTML, "");
  assert.doesNotMatch(ctx.buildContainerFieldsHTML("dc", "nginx", { mkcertReady: false }), /mkcert/);
});

test("Criar/Editar: the app's command checklist follows the type and the saved choice", () => {
  const catalog = {
    moodleVersions: ["5.1+"], phpVersions: ["8.3"], nodeVersions: ["24"], mariadbReady: true,
    tools: { moodle: ["composer", "phpunit", "phpcs", "moodle-cs"], php: ["composer", "phpunit", "phpcs"] },
  };
  const html = ctx.buildContainerFieldsHTML("edit", "moodle", catalog, { moodleVersion: "5.1+", disabledTools: ["moodle-cs"] });
  assert.match(html, /id="edit-tool-composer" type="checkbox" class="checkbox mt-0.5" checked/);
  assert.match(html, /id="edit-tool-moodle-cs" type="checkbox" class="checkbox mt-0.5" \/>/);
  assert.match(html, /moodle-cs \(padrão de código do Moodle no phpcs\)/);
  assert.doesNotMatch(ctx.buildContainerFieldsHTML("dc", "node", catalog, {}), /-tool-/);

  element("t1-tool-composer").checked = true;
  element("t1-tool-phpunit").checked = false;
  element("t1-tool-phpcs").checked = true;
  assert.deepEqual(Array.from(ctx.readDisabledTools("t1", "php", catalog)), ["phpunit"]);
  assert.deepEqual(Array.from(ctx.readDisabledTools("t1", "node", catalog)), []);
});

test("Gerenciar: an app with the old wrappers offers to create its command", async () => {
  const row = { family: "app", type: "php", name: "Loja", folder: "loja", status: "running", canEdit: true, legacyCommands: true };
  const tr = ctx.buildDockerRow(row);
  const all = [];
  (function walk(el) { (el.children || []).forEach((c) => { all.push(c); walk(c); }); })(tr);
  const migrate = all.find((el) => el.getAttribute && el.getAttribute("aria-label") === "Criar o comando do app");
  assert.ok(migrate, "no migrate button");
  migrate.listeners.click.forEach((fn) => fn());
  assert.match(element("confirm-modal-message").textContent, /php-loja, composer-loja/);
  element("btn-confirm-ok").listeners.click.forEach((fn) => fn());
  await tick();
  assert.equal(calls.filter((c) => c.name === "MigrateAppCommand" && c.args[0] === "loja").length, 1);
  evalIn(ctx, "running = false; activeRun = null");

  const plain = ctx.buildDockerRow(Object.assign({}, row, { legacyCommands: false }));
  const labels = [];
  (function walk(el) { (el.children || []).forEach((c) => { if (c.getAttribute) labels.push(c.getAttribute("aria-label")); walk(c); }); })(plain);
  assert.ok(!labels.includes("Criar o comando do app"));
});
