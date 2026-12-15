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

// Loads an application's frontend classic scripts into a Node vm
// context, the way the page loads them into one global scope, with just
// enough of the browser stubbed for their top-level code to run: every
// DOM element, the Wails bindings (App/Events/Browser) and xterm are inert
// stand-ins, and fetch reads the application's files from disk. Tests
// then call the scripts' own functions from the returned context. No
// dependencies: node:vm + a tiny element implementation.

import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";
import { fileURLToPath } from "node:url";

// commonDir is the shared frontend (internal/gui/web); each application's
// own files (its dist/) are looked up first, then these.
const commonDir = path.join(path.dirname(fileURLToPath(import.meta.url)), "..");

// inert is a value any property access or call on returns itself — for
// the parts of the page a test doesn't look at (classList, style, ...).
function makeInert() {
  const target = function () {};
  const inert = new Proxy(target, {
    get(_, key) {
      if (typeof key === "symbol") return undefined;
      if (key === "then") return undefined; // never mistaken for a promise
      return inert;
    },
    set() { return true; },
    apply() { return inert; },
    construct() { return inert; },
  });
  return inert;
}

// FakeElement implements the DOM surface the list helpers actually use;
// anything else falls back to inert.
export class FakeElement {
  constructor(tag = "div") {
    this.tagName = tag.toUpperCase();
    this.children = [];
    this._html = "";
    this.parentNode = null;
    this.dataset = {};
    this.textContent = "";
    this.attributes = {};
    this.listeners = {};
    this.classList = { add() {}, remove() {}, toggle() {}, contains() { return false; } };
    this.style = {};
    return new Proxy(this, {
      get(t, key, receiver) {
        // Reflect.get with receiver: getters (firstChild, nextSibling)
        // must see the proxy, which is what lists hold.
        if (key in t || typeof key === "symbol") return Reflect.get(t, key, receiver);
        return makeInert();
      },
    });
  }
  // Setting innerHTML drops the children, like the DOM does.
  get innerHTML() { return this._html ?? ""; }
  set innerHTML(value) {
    this._html = String(value);
    this.children.forEach((c) => { c.parentNode = null; });
    this.children = [];
  }
  get firstChild() { return this.children[0] || null; }
  get nextSibling() {
    if (!this.parentNode) return null;
    const siblings = this.parentNode.children;
    return siblings[siblings.indexOf(this) + 1] || null;
  }
  appendChild(node) { return this.insertBefore(node, null); }
  insertBefore(node, ref) {
    if (node.parentNode) node.remove();
    const i = ref ? this.children.indexOf(ref) : -1;
    if (i < 0) this.children.push(node); else this.children.splice(i, 0, node);
    node.parentNode = this;
    return node;
  }
  remove() {
    if (!this.parentNode) return;
    const siblings = this.parentNode.children;
    siblings.splice(siblings.indexOf(this), 1);
    this.parentNode = null;
  }
  replaceWith(node) {
    const parent = this.parentNode;
    parent.insertBefore(node, this);
    this.remove();
  }
  setAttribute(k, v) { this.attributes[k] = String(v); }
  getAttribute(k) { return this.attributes[k] ?? null; }
  removeAttribute(k) { delete this.attributes[k]; }
  addEventListener(type, fn) { (this.listeners[type] ||= []).push(fn); }
  // querySelectorAll supports "tag", "tag[data-x]" and 'tag[data-x="v"]'
  // over the descendants, in document order; any other selector finds
  // nothing. querySelector returns the first match, or an inert value when
  // there is none (as for the parts of the page a test doesn't build).
  querySelectorAll(selector) {
    const m = /^([a-z]+)(?:\[data-([a-z-]+)(?:="([^"]*)")?\])?$/.exec(selector);
    if (!m) return [];
    const [, tag, attr, value] = m;
    const key = attr && attr.replace(/-([a-z])/g, (_, c) => c.toUpperCase());
    const found = [];
    const walk = (node) => node.children.forEach((c) => {
      const tagOK = c.tagName === tag.toUpperCase();
      const attrOK = !key || (key in c.dataset && (value === undefined || c.dataset[key] === value));
      if (tagOK && attrOK) found.push(c);
      walk(c);
    });
    walk(this);
    return found;
  }
  querySelector(selector) { return this.querySelectorAll(selector)[0] || makeInert(); }
}

// loadScripts runs files (relative to the scripts folder), in order, in one
// context. calls records every App.<method>(args); fixtures maps a method name to
// the value its promise resolves to — or, when it is a function, is called
// with the arguments and its result (a value or a promise) is used.
// Events.On stores the handlers: emit(name, data) delivers { data } to them,
// like the Wails runtime. query(selector, elements) sets what
// document.querySelectorAll(selector) returns.
function loadScriptsFrom(distDir, files, { fixtures = {} } = {}) {
  const calls = [];
  const byId = new Map();
  const element = (id) => {
    if (!byId.has(id)) byId.set(id, new FakeElement());
    return byId.get(id);
  };
  const inert = makeInert();
  const handlers = {};
  const queries = {};
  const App = new Proxy({}, {
    get(_, name) {
      return (...args) => {
        calls.push({ name, args });
        if (name in fixtures) {
          const fixture = fixtures[name];
          return Promise.resolve(typeof fixture === "function" ? fixture(...args) : fixture);
        }
        return Promise.resolve([]);
      };
    },
  });
  const context = {
    console, URLSearchParams, setTimeout, clearTimeout, Promise,
    App,
    fetch: (url) => fetchFile(distDir, url),
    Events: { On(name, fn) { (handlers[name] ||= []).push(fn); }, Emit() {} },
    Browser: { OpenURL() {} },
    Clipboard: { SetText: () => Promise.resolve() },
    Terminal: class { constructor() { return inert; } },
    FitAddon: { FitAddon: class { fit() {} } },
    ResizeObserver: class { observe() {} },
    LUCIDE: { svg: () => "<svg></svg>" },
    requestAnimationFrame: (fn) => setTimeout(fn, 0),
    location: { search: "" },
    localStorage: { getItem: () => null, setItem() {} },
    addEventListener() {},
    document: {
      getElementById: element,
      querySelector: () => new FakeElement(),
      querySelectorAll: (sel) => queries[sel] || [],
      createElement: (tag) => new FakeElement(tag),
      addEventListener() {},
      documentElement: new FakeElement("html"),
      body: new FakeElement("body"),
    },
  };
  context.window = context;
  vm.createContext(context);
  for (const f of files) {
    vm.runInContext(fs.readFileSync(resolveScript(distDir, f), "utf8"), context, { filename: f });
  }
  // The page loads its catalogs asynchronously; the tests start with the
  // pt-BR ones already in place, as the page shows once i18nReady resolves.
  if (files.includes("i18n.js")) {
    const messages = {};
    for (const dir of ["i18n/oito2", "i18n", "i18n/app"]) {
      const file = [path.join(distDir, dir, "pt-BR.json"), path.join(commonDir, dir, "pt-BR.json")].find((f) => fs.existsSync(f));
      if (file) Object.assign(messages, JSON.parse(fs.readFileSync(file, "utf8")));
    }
    context.__preloadedMessages = messages;
    vm.runInContext("i18nMessages = __preloadedMessages;", context);
  }
  const emit = (name, data) => (handlers[name] || []).forEach((fn) => fn({ data }));
  const query = (selector, elements) => { queries[selector] = elements; };
  return { ctx: context, calls, element, emit, query };
}

// fetchFile answers fetch(url) for a page-relative URL ("./i18n/en.json")
// from the application's own file when it has one, else the shared one,
// like the overlay the applications serve; a missing file is a 404.
function fetchFile(distDir, url) {
  const rel = String(url).replace(/^\.\//, "");
  const file = [path.join(distDir, rel), path.join(commonDir, rel)].find((f) => fs.existsSync(f));
  if (!file) return Promise.resolve({ ok: false, status: 404, json: () => Promise.reject(new Error("not found")) });
  const text = fs.readFileSync(file, "utf8");
  return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(JSON.parse(text)) });
}

// resolveScript returns the path of a script (relative to js/): the
// application's own file when it has one, else the shared one.
export function resolveScript(distDir, file) {
  const own = path.join(distDir, "js", file);
  return fs.existsSync(own) ? own : path.join(commonDir, "js", file);
}

// makeHarness binds loadScripts and scriptOrder to one application's dist/
// folder: scriptOrder lists every classic script of its index.html, in page
// load order.
export function makeHarness(distDir) {
  return {
    loadScripts: (files, opts) => loadScriptsFrom(distDir, files, opts),
    scriptOrder: () => {
      const html = fs.readFileSync(path.join(distDir, "index.html"), "utf8");
      return [...html.matchAll(/<script defer src="\.\/js\/([^"]+)"/g)].map((m) => m[1]);
    },
    resolveScript: (file) => resolveScript(distDir, file),
    distDir,
    commonDir,
  };
}

// unhideableClasses lists the shell.css classes that set display and that
// an element of distDir's index.html combines with "hidden" without a
// ".class.hidden" rule in shell.css. shell.css is outside any cascade
// layer, so its display wins over Tailwind's layered .hidden and such an
// element would always show.
export function unhideableClasses(distDir) {
  const css = fs.readFileSync(path.join(commonDir, "css", "shell.css"), "utf8");
  const html = fs.readFileSync(path.join(distDir, "index.html"), "utf8");
  const display = new Set([...css.matchAll(/^\.([a-z0-9-]+)\s*\{[^}]*\bdisplay\s*:/gm)].map((m) => m[1]));
  const out = new Set();
  for (const m of html.matchAll(/class="([^"]*)"/g)) {
    const classes = m[1].split(/\s+/);
    if (!classes.includes("hidden")) continue;
    for (const c of classes) {
      if (display.has(c) && !css.includes("." + c + ".hidden")) out.add(c);
    }
  }
  return [...out];
}

// evalIn runs code in a loaded context — needed to read or set the
// scripts' top-level let/const bindings (e.g. `running`), which, as in a
// browser, aren't properties of the global object.
export function evalIn(ctx, code) {
  return vm.runInContext(code, ctx);
}
