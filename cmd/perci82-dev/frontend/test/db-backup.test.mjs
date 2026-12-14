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

const fixtures = {
  ListMariaDBDatabases: ["mdle_401", "mdle-503"],
  PickBackupPath: "/srv/ws/Backups/mariadb/mdle-503.sql",
};

test("Backup: lists every database after All, and saves the chosen one", async () => {
  const { ctx, element, calls } = loadScripts(scriptOrder(), { fixtures });
  ctx.openBackupModal();
  await tick();
  const options = element("dbb-database").children.map((o) => o.textContent);
  assert.deepEqual(options, ["Todos os bancos", "mdle_401", "mdle-503"]);

  element("dbb-database").value = "mdle-503";
  element("btn-dbb-continue").onclick();
  await tick();
  await tick();
  assert.deepEqual(calls.find((c) => c.name === "PickBackupPath").args, ["mdle-503"]);
  const run = calls.find((c) => c.name === "BackupMariaDBContainer");
  assert.deepEqual(run && run.args, ["mdle-503", "/srv/ws/Backups/mariadb/mdle-503.sql"]);
});

test("Restore: as it is by default; a new database needs a valid name", async () => {
  const { ctx, element } = loadScripts(scriptOrder(), { fixtures });
  ctx.openRestoreModal("/srv/ws/Backups/mariadb/x.sql");
  await tick();
  const select = element("dbr-target");
  assert.deepEqual(select.children.map((o) => o.textContent), ["Como está no arquivo", "mdle_401", "mdle-503", "Novo banco…"]);
  assert.equal(ctx.restoreTarget(), "");
  assert.equal(element("btn-dbr-restore").disabled, false);
  assert.ok(element("dbr-warning").textContent.includes("como está no arquivo"));

  select.value = select.children[3].value;
  element("dbr-new").value = "-bad";
  ctx.updateRestoreModal();
  assert.equal(element("btn-dbr-restore").disabled, true);

  element("dbr-new").value = "mdle_copia";
  ctx.updateRestoreModal();
  assert.equal(ctx.restoreTarget(), "mdle_copia");
  assert.equal(element("btn-dbr-restore").disabled, false);
  assert.ok(element("dbr-warning").textContent.includes("no banco mdle_copia"));
});

test("Restore: a database that can't be listed still allows the full restore", async () => {
  const { ctx, element } = loadScripts(scriptOrder(), { fixtures: { ListMariaDBDatabases: () => Promise.reject(new Error("parado")) } });
  ctx.openRestoreModal("/x.sql");
  await tick();
  await tick();
  assert.ok(element("dbr-hint").textContent.includes("Não foi possível listar"));
  assert.equal(element("btn-dbr-restore").disabled, false);
});
