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

// Perci82 System's page: every script loads, its screens resolve to their
// containers, and its own parts of Home and the Linux checklists work.

import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { commonDir, distDir, evalIn, loadScripts, scriptOrder, unhideableClasses } from "./harness.mjs";

const tick = () => new Promise((r) => setTimeout(r, 0));

function load(fixtures = {}) {
  return loadScripts(scriptOrder(), { fixtures });
}

test("all classic scripts load together", () => {
  const order = scriptOrder();
  assert.ok(order.includes("system-core.js") && order.includes("app.js"), "index.html script list: " + order.join(", "));
  const { ctx } = load();
  for (const fn of ["escHTML", "latestOnly", "beginRun", "renderPostinstallScreen", "updateExecutarButton", "renderMultiselectScreen"]) {
    assert.equal(typeof ctx[fn], "function", fn + " is defined");
  }
  // Perci82 Dev's scripts are not part of this page.
  for (const name of ["renderDockerListScreen", "createScopedTable", "activateCompactMode", "renderFileAppScreen"]) {
    assert.equal(evalIn(ctx, "typeof " + name), "undefined", name);
  }
});

test("screenFor resolves each System screen to its container", () => {
  const { ctx, element } = load();
  const el = (id) => ctx.screenFor({ actionId: id }).el;
  assert.equal(el("dashboard"), element("dashboard-container"));
  assert.equal(el("self-config"), element("selfconfig-container"));
  assert.equal(el("about"), element("about-container"));
  assert.equal(el("postinstall"), element("postinstall-container"));
  assert.equal(el("system-update"), element("simple-container"));
  for (const id of ["fonts", "templates", "flatpak-apps"]) assert.equal(el(id), element("multiselect-container"), id);
  for (const id of ["docker-manage", "terminals", "prereqs", "androidstudio"]) assert.equal(ctx.screenFor({ actionId: id }), null, id);
});

test("doneHandlerFor: postinstall re-renders, system-update re-evaluates Executar", () => {
  const { ctx } = load();
  assert.equal(typeof ctx.doneHandlerFor("postinstall"), "function");
  ctx.__selectedItem = { actionId: "system-update", title: "Atualizar Sistema", desc: "" };
  ctx.doneHandlerFor("system-update")({ buttons: [], actionId: "system-update" });
  const none = ctx.doneHandlerFor("unknown-screen");
  ctx.__selectedItem = { actionId: "fonts", title: "Fontes", desc: "" };
  assert.notEqual(ctx.doneHandlerFor("fonts"), none);
});

test("checklist: Executar runs the screen that is showing", async () => {
  const { ctx, element, calls } = load({
    GetFontsInfo: [{ id: "f1", label: "F1", installed: true }],
    GetTemplatesInfo: [{ id: "t1", label: "T1" }],
  });
  ctx.renderMultiselectScreen({ actionId: "fonts", title: "Fontes" });
  ctx.renderMultiselectScreen({ actionId: "templates", title: "Templates" });
  await tick();
  element("btn-executar-multiselect").onclick();
  assert.equal(calls.filter((c) => c.name === "RunFonts").length, 0);
  assert.equal(calls.filter((c) => c.name === "RunTemplates").length, 1);
});

test("getPostinstallProfile asks the backend once", async () => {
  const { ctx, calls } = load({ GetPostinstallProfile: { supported: true, label: "Ubuntu" } });
  const before = calls.filter((c) => c.name === "GetPostinstallProfile").length;
  const [a, b] = await Promise.all([ctx.getPostinstallProfile(), ctx.getPostinstallProfile()]);
  assert.equal(a.label, "Ubuntu");
  assert.equal(a, b);
  const after = calls.filter((c) => c.name === "GetPostinstallProfile").length;
  assert.ok(after - before <= 1, `called ${after - before} times`);
});

test("Visão Geral shows the detected system and desktop; Configurações the Flatpak scope", async () => {
  const { ctx, element } = load({
    GetSystemInfo: { system: "Fedora 43", desktop: "GNOME" },
    GetFlatpakScope: "user",
  });
  ctx.renderDashboardScreen();
  ctx.renderSelfConfigScreen();
  await tick();
  assert.equal(element("dashboard-system-label").textContent, "Fedora 43");
  assert.equal(element("dashboard-desktop-label").textContent, "GNOME");
  assert.equal(element("sc-flatpak").value, "user");
});

test("Visão Geral names an unknown system and desktop as such", async () => {
  const { ctx, element } = load({ GetSystemInfo: { system: "", desktop: "" } });
  ctx.renderAppDashboardStats();
  await tick();
  assert.equal(element("dashboard-system-label").textContent, "Não identificado");
  assert.equal(element("dashboard-desktop-label").textContent, "Não identificado");
});

test("the update check shows the version badge, and the upgrade command only for a newer packaged release", async () => {
  let info = { currentVersion: "v1.0.0", latestVersion: "v1.1.0", updateAvailable: true };
  let pkg = { packaged: true, upgradeCommand: "sudo apt update && sudo apt install --only-upgrade perci82-system" };
  const { ctx, element } = load({ GetSelfUpdateInfo: () => info, GetPackageInfo: () => pkg });
  ctx.loadSelfUpdateStatus(true);
  await tick();
  assert.match(element("su-status").textContent, /v1\.1\.0/);
  assert.equal(element("dashboard-version-badge").textContent, "nova versão");
  assert.equal(element("su-upgrade-cmd").textContent, pkg.upgradeCommand);

  pkg = { packaged: false };
  ctx.loadSelfUpdateStatus(true);
  await tick();
  assert.equal(element("su-upgrade-cmd").textContent, "", "no command without the package");

  info = { currentVersion: "v1.1.0", latestVersion: "v1.1.0", updateAvailable: false };
  pkg = { packaged: true, upgradeCommand: "x" };
  ctx.loadSelfUpdateStatus(true);
  await tick();
  assert.equal(element("dashboard-version-badge").textContent, "em dia");
  assert.equal(element("su-upgrade-cmd").textContent, "");

  info = { currentVersion: "v1.1.0", error: "offline" };
  ctx.loadSelfUpdateStatus(true);
  await tick();
  assert.equal(element("dashboard-version-badge").textContent, "");
  assert.match(element("su-status").textContent, /offline/);
});

test("Desinstalar opens the confirmation window, which starts the uninstall with the config choice", async () => {
  const { element, calls } = load();
  element("su2-remove-config").checked = true;
  element("btn-su2-uninstall").listeners.click[0]();
  assert.equal(element("su2-remove-config").checked, false, "the option starts unchecked each time");
  assert.ok(!calls.some((c) => c.name === "RunSelfUninstall"), "nothing runs before confirming");
  element("su2-remove-config").checked = true;
  element("btn-uninstall-confirm").listeners.click[0]();
  await new Promise((r) => setTimeout(r, 0));
  const call = calls.find((c) => c.name === "RunSelfUninstall");
  assert.deepEqual(call && call.args, [true]);
});

test("every icon the page uses is in the vendored lucide set", () => {
  const icons = fs.readFileSync(path.join(commonDir, "vendor", "lucide", "icons.js"), "utf8");
  const used = new Set();
  for (const root of [distDir, commonDir]) {
    for (const dir of [path.join(root, "js"), path.join(root, "js", "screens")]) {
      for (const f of fs.readdirSync(dir).filter((n) => n.endsWith(".js"))) {
        const src = fs.readFileSync(path.join(dir, f), "utf8");
        for (const m of src.matchAll(/(?:iconButton|LUCIDE\.svg)\("([A-Za-z0-9]+)"/g)) used.add(m[1]);
        const cat = /const CATEGORY_ICONS = \{([^}]*)\}/.exec(src);
        if (cat) for (const m of cat[1].matchAll(/:\s*"([A-Za-z0-9]+)"/g)) used.add(m[1]);
      }
    }
  }
  const missing = [...used].filter((name) => !new RegExp("^\\s+" + name + ":\\s*'", "m").test(icons));
  assert.deepEqual(missing, []);
});

const THEME_OPTIONS = [
  { id: "system", label: "Definido pelo sistema", scheme: "" },
  { id: "nordDark", label: "Nord Dark", scheme: "nord-dark", dark: true },
];

test("theme: the saved choice sets data-oito2-scheme, following the system scheme and contrast", async () => {
  const { ctx, emit } = load({
    GetThemeOptions: THEME_OPTIONS,
    GetSystemScheme: { scheme: "dark-cyan", highContrast: false },
    GetTheme: "system",
  });
  const scheme = () => evalIn(ctx, "document.documentElement").attributes["data-oito2-scheme"];
  await tick();
  await tick();
  assert.equal(scheme(), "dark-cyan");

  ctx.applyTheme("nordDark");
  assert.equal(scheme(), "nord-dark");

  // The desktop switches to high contrast: the preset follows.
  emit("system-scheme-changed", { scheme: "light-blue-hc", highContrast: true });
  assert.equal(scheme(), "nord-dark-hc");

  ctx.applyTheme("system");
  assert.equal(scheme(), "light-blue-hc");

  // A choice this version doesn't know shows the system scheme.
  ctx.applyTheme("garden");
  assert.equal(scheme(), "light-blue-hc");
});

test("theme: a choice that can't be saved goes back to the previous theme", async () => {
  const { ctx, element } = load({
    GetThemeOptions: THEME_OPTIONS,
    GetSystemScheme: { scheme: "dark-cyan", highContrast: false },
    GetTheme: "system",
    SetTheme: () => Promise.reject(new Error("disk full")),
  });
  const scheme = () => evalIn(ctx, "document.documentElement").attributes["data-oito2-scheme"];
  ctx.renderSelfConfigScreen();
  await tick();
  await tick();
  const nord = element("cfg-theme-grid").children.find((b) => b.textContent === "Nord Dark");
  nord.listeners.click[0]();
  await tick();
  await tick();
  assert.equal(evalIn(ctx, "themeChoice"), "system");
  assert.equal(scheme(), "dark-cyan");
  const active = element("cfg-theme-grid").children.filter((b) => b.className.includes("btn-active"));
  assert.equal(active.length, 1);
  assert.equal(active[0].getAttribute("data-i18n"), "settings.system");
  assert.match(element("error-modal-message").textContent, /disk full/);
});

test("Configurações: a Flatpak scope that can't be saved goes back to the saved one", async () => {
  let fail = true;
  const { ctx, element } = load({
    GetFlatpakScope: "system",
    SetFlatpakScope: () => (fail ? Promise.reject(new Error("read-only")) : Promise.resolve()),
  });
  ctx.renderSelfConfigScreen();
  await tick();
  const select = element("sc-flatpak");
  select.value = "user";
  select.listeners.change[0]();
  await tick();
  await tick();
  assert.equal(select.value, "system");
  assert.match(element("error-modal-message").textContent, /read-only/);

  fail = false;
  select.value = "user";
  select.listeners.change[0]();
  await tick();
  fail = true;
  select.value = "system";
  select.listeners.change[0]();
  await tick();
  await tick();
  assert.equal(select.value, "user", "goes back to the last saved scope");
});

test("theme: the stylesheet with the OITO2 schemes is loaded, and daisyUI's theme file is not", () => {
  const html = fs.readFileSync(path.join(distDir, "index.html"), "utf8");
  assert.ok(html.includes('href="./css/oito2.css"'));
  assert.ok(!html.includes("themes.css"));
  assert.ok(html.indexOf("daisyui.css") < html.indexOf("css/oito2.css"), "oito2.css comes after daisyui.css");
  assert.ok(fs.existsSync(path.join(commonDir, "css", "oito2.css")));
});

test("shell: System's sections show no side list", async () => {
  const sections = [
    { id: "overview", label: "Visão Geral", icon: "house", items: [{ title: "Visão Geral", actionId: "dashboard", desc: "" }] },
    { id: "fonts", label: "Fontes", icon: "type", items: [{ title: "Gerenciar Fontes", actionId: "fonts", tab: "Itens", desc: "" }] },
  ];
  const { element } = load({ GetSections: sections });
  await tick();
  await tick();
  const tabs = element("section-tabs").children;
  assert.equal(tabs.length, 2);
  tabs[1].listeners.click.forEach((fn) => fn());
  assert.equal(element("side-list").children.length, 0);
  assert.equal(element("screen-title").textContent, "Gerenciar Fontes");
  assert.equal(element("tab-desc-label").textContent, "Itens");
  assert.equal(tabs[1].getAttribute("aria-selected"), "true");
});

test("a successful uninstall shows the command that removes the package, and Fechar quits", async () => {
  const removeCommand = "sudo apt remove perci82-system";
  const { ctx, element, calls } = load({ GetPackageInfo: { packaged: true, removeCommand } });
  ctx.__selectedItem = { actionId: "dashboard" };
  element("btn-su2-uninstall").listeners.click[0]();
  element("btn-uninstall-confirm").listeners.click[0]();
  await tick();
  ctx.finishRun({ ok: true });
  await tick();
  assert.equal(element("uninstall-done-cmd").textContent, removeCommand);
  assert.match(element("uninstall-done-text").textContent, /remova o pacote/);
  element("btn-uninstall-done-quit").listeners.click[0]();
  assert.ok(calls.some((c) => c.name === "QuitApp"));
});

test("a failed uninstall shows no package command", async () => {
  const { ctx, element } = load({ GetPackageInfo: { packaged: true, removeCommand: "sudo apt remove perci82-system" } });
  ctx.__selectedItem = { actionId: "dashboard" };
  element("btn-su2-uninstall").listeners.click[0]();
  element("btn-uninstall-confirm").listeners.click[0]();
  await tick();
  ctx.finishRun({ ok: false, error: "x" });
  await tick();
  assert.equal(element("uninstall-done-cmd").textContent, "");
});

test("Sobre: name, version, license and the project links and credits, opened in the browser", async () => {
  const info = {
    name: "Perci82 System", version: "1.3.0", description: "Gerencia o sistema.", copyright: "© 2026 OITO2",
    license: "GPL-3.0", licenseUrl: "https://github.com/oito2/perci82/blob/main/LICENSE",
    links: [{ id: "repository", url: "https://github.com/oito2/perci82" }, { id: "docs", url: "https://github.com/oito2/perci82/blob/main/docs/pt-br/index.md" }],
    credits: [{ name: "Wails", version: "v3.0.0-beta.28", license: "MIT", url: "https://wails.io" }, { name: "xterm.js", version: "", license: "MIT", url: "https://xtermjs.org" }],
  };
  const { ctx, element } = load({ GetAboutInfo: info });
  const opened = [];
  ctx.Browser.OpenURL = (url) => opened.push(url);
  ctx.renderAboutScreen();
  await tick();
  assert.equal(element("about-name").textContent, "Perci82 System");
  assert.equal(element("about-version").textContent, "Versão 1.3.0");
  assert.equal(element("about-license").textContent, "GPL-3.0");
  const links = element("about-links").children;
  assert.deepEqual(links.map((b) => b.textContent), ["Repositório", "Documentação"]);
  links[1].listeners.click.forEach((fn) => fn());
  element("about-license").listeners.click.forEach((fn) => fn({ preventDefault() {} }));
  const rows = element("about-credits").children;
  assert.deepEqual(rows.map((r) => r.children[1].textContent), ["v3.0.0-beta.28", "—"]);
  rows[0].children[0].children[0].listeners.click.forEach((fn) => fn({ preventDefault() {} }));
  assert.deepEqual(opened, [info.links[1].url, info.licenseUrl, "https://wails.io"]);
});

// An element hidden at load stays hidden: no shell.css display rule beats
// its "hidden" class.
test("every hidden element can be hidden", () => {
  assert.deepEqual(unhideableClasses(distDir), []);
});

// window.App merges every service (Object.assign): a method name exported
// by two services would silently call only the last one.
test("bindings: no two services export the same method", () => {
  const dir = path.join(distDir, "bindings/github.com/oito2/perci82/internal/gui");
  const seen = new Map();
  const files = fs.readdirSync(dir).filter((f) => f.endsWith("service.js"));
  assert.ok(files.length > 1, "service bindings: " + files.join(", "));
  for (const f of files) {
    for (const [, name] of fs.readFileSync(path.join(dir, f), "utf8").matchAll(/^export function (\w+)/gm)) {
      assert.ok(!seen.has(name), name + " is exported by " + f + " and " + seen.get(name));
      seen.set(name, f);
    }
  }
});
