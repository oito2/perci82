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

package db

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// The names a database can have here: quotable with backticks and never
// read as an option.
func TestValidateDatabaseName(t *testing.T) {
	for _, ok := range []string{"moodle", "mdle-503", "mdle_401", "a$b", strings.Repeat("a", 64)} {
		if err := ValidateDatabaseName(ok); err != nil {
			t.Errorf("%q refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "-x", "a b", "a`b", "a;b", "a.b", strings.Repeat("a", 65)} {
		if err := ValidateDatabaseName(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// One database is dumped without --all-databases, so the file has no
// statement that selects a database.
func TestBackupDatabase(t *testing.T) {
	rec := fakeDocker(t, "running", 0)
	dest := filepath.Join(t.TempDir(), "one.sql")
	var buf bytes.Buffer
	if err := BackupDatabase(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "mdle-503", dest); err != nil {
		t.Fatalf("BackupDatabase: %v\n%s", err, buf.String())
	}
	args, _ := os.ReadFile(filepath.Join(rec, "args"))
	if !strings.HasSuffix(strings.TrimSpace(string(args)), " mdle-503") || strings.Contains(string(args), "--all-databases") {
		t.Errorf("args = %s", args)
	}
	if err := BackupDatabase(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "--all-databases", dest); err == nil {
		t.Error("an option was accepted as the database")
	}
}

// fakeDockerList is a `docker` that reports the container running and
// prints SHOW DATABASES's output.
func fakeDockerList(t *testing.T, out string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = inspect ]; then echo running; exit 0; fi\nprintf '" + out + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// The list is sorted and leaves MariaDB's own databases out.
func TestListDatabases(t *testing.T) {
	fakeDockerList(t, `mysql\nmdle_401\ninformation_schema\nmdle-503\nperformance_schema\nsys\n`)
	var buf bytes.Buffer
	got, err := ListDatabases(context.Background(), executor.New(&buf, &buf), "mariadb", "dev", "x")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "mdle-503,mdle_401" {
		t.Errorf("databases = %v", got)
	}
}

// Restoring into a database creates it and feeds the file to that
// database; a dump of all databases is refused before anything runs.
// The database is created in utf8mb4 only when missing; a bad name never
// reaches docker.
func TestCreateDatabase(t *testing.T) {
	rec := fakeDocker(t, "running", 0)
	var buf bytes.Buffer
	if err := CreateDatabase(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "mdle-503"); err != nil {
		t.Fatalf("CreateDatabase: %v\n%s", err, buf.String())
	}
	args, _ := os.ReadFile(filepath.Join(rec, "args"))
	if !strings.Contains(string(args), "CREATE DATABASE IF NOT EXISTS `mdle-503` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci") {
		t.Errorf("args = %s", args)
	}
	_ = os.Remove(filepath.Join(rec, "args"))
	if err := CreateDatabase(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "a`b"); err == nil {
		t.Error("a name with a backtick was accepted")
	}
	if _, err := os.Stat(filepath.Join(rec, "args")); !os.IsNotExist(err) {
		t.Error("docker ran for a bad name")
	}
}

func TestRestoreInto(t *testing.T) {
	rec := fakeDocker(t, "running", 0)
	src := filepath.Join(t.TempDir(), "one.sql")
	if err := os.WriteFile(src, []byte("CREATE TABLE t (id int);\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := RestoreInto(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "copia", src); err != nil {
		t.Fatalf("RestoreInto: %v\n%s", err, buf.String())
	}
	args, _ := os.ReadFile(filepath.Join(rec, "args"))
	if !strings.HasSuffix(strings.TrimSpace(string(args)), "mariadb -u dev --one-database copia") {
		t.Errorf("last command = %s", args)
	}
	if in, _ := os.ReadFile(filepath.Join(rec, "stdin")); string(in) != "CREATE TABLE t (id int);\n" {
		t.Errorf("stdin = %q", in)
	}

	all := filepath.Join(t.TempDir(), "all.sql")
	if err := os.WriteFile(all, []byte("-- dump\nCREATE DATABASE `a`;\nUSE `a`;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(rec, "args"))
	if err := RestoreInto(context.Background(), executor.New(&buf, &buf), &buf, "mariadb", "dev", "x", "copia", all); err == nil {
		t.Error("a dump of all databases was restored into one database")
	}
	if _, err := os.Stat(filepath.Join(rec, "args")); !os.IsNotExist(err) {
		t.Error("docker ran for a refused restore")
	}
}

// USE and CREATE DATABASE count only at the start of a line, also after
// a line longer than the read buffer.
func TestSelectsDatabases(t *testing.T) {
	long := "INSERT INTO t VALUES ('" + strings.Repeat("x", 200*1024) + " USE `a`;');\n"
	cases := map[string]bool{
		"CREATE TABLE t (id int);\n":         false,
		long:                                 false,
		long + "USE `a`;\n":                  true,
		"  create database if not exists a;": true,
		"-- USE `a`\n":                       false,
		"CREATE SCHEMA a;\n":                 true,
		"create or replace database a;\n":    true,
		"USE\t`a`;\n":                        true,
		"use\n":                              true,
		"\\u a\n":                            true,
		"\\r a\n":                            true,
		"connect a;\n":                       true,
		"CONNECT\ta;\n":                      true,
		"/* x */ use a;\n":                   true,
		"/* a */ /* b */USE`a`;\n":           true,
		"/*!40000 USE a */;\n":               true,
		"/*M!100101 CREATE SCHEMA a */;\n":   true,
		"/*!40101 SET NAMES utf8mb4 */;\n":   false,
		"/* USE a */ SELECT 1;\n":            false,
		"USER_ID int,\n":                     false,
		"user varchar(10)\n":                 false,
	}
	for content, want := range cases {
		p := filepath.Join(t.TempDir(), "d.sql")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := selectsDatabases(p)
		if err != nil || got != want {
			t.Errorf("selectsDatabases(%.40q) = %v, %v; want %v", content, got, err, want)
		}
	}
}
