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
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { distDir, loadScripts, scriptOrder, unhideableClasses } from "./harness.mjs";

// Every script the page loads runs its top-level code without throwing,
// in order, in one shared scope — a missing global or a const declared
// twice across files fails here.
test("all classic scripts load together", () => {
  const order = scriptOrder();
  assert.ok(order.length >= 10, "index.html script list: " + order.join(", "));
  const { ctx } = loadScripts(order);
  for (const fn of ["escHTML", "escAttr", "reconcileKeyedList", "latestOnly", "linkifyDesc", "createScopedTable", "runScreenAction"]) {
    assert.equal(typeof ctx[fn], "function", fn + " is defined");
  }
});

// An element hidden at load stays hidden: no shell.css display rule beats
// its "hidden" class.
test("every hidden element can be hidden", () => {
  assert.deepEqual(unhideableClasses(distDir), []);
});

test("every scrolling panel keeps its content off the scrollbar", () => {
  const html = readFileSync(join(distDir, "index.html"), "utf8");
  const panels = [...html.matchAll(/<div id="([^"]+)" class="([^"]*\bo2-panel\b[^"]*\boverflow-y-auto\b[^"]*)"/g)];
  assert.ok(panels.length > 0);
  const bare = panels.filter(([, , cls]) => !cls.split(/\s+/).includes("pr-4")).map(([, id]) => id);
  assert.deepEqual(bare, []);
});

// window.App merges every service (Object.assign): a method name exported
// by two services would silently call only the last one.
test("bindings: no two services export the same method", () => {
  const dir = join(distDir, "bindings/github.com/oito2/perci82/internal/gui");
  const seen = new Map();
  const files = readdirSync(dir).filter((f) => f.endsWith("service.js"));
  assert.ok(files.length > 1, "service bindings: " + files.join(", "));
  for (const f of files) {
    for (const [, name] of readFileSync(join(dir, f), "utf8").matchAll(/^export function (\w+)/gm)) {
      assert.ok(!seen.has(name), name + " is exported by " + f + " and " + seen.get(name));
      seen.set(name, f);
    }
  }
});
