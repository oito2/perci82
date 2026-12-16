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

package appstack

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

const lsRemote = `a1	refs/heads/MOODLE_39_STABLE
a2	refs/heads/MOODLE_310_STABLE
a3	refs/heads/MOODLE_311_STABLE
a4	refs/heads/MOODLE_400_STABLE
a5	refs/heads/MOODLE_401_STABLE
a6	refs/heads/MOODLE_402_STABLE
a7	refs/heads/MOODLE_403_STABLE
a8	refs/heads/MOODLE_404_STABLE
a9	refs/heads/MOODLE_405_STABLE
b1	refs/heads/MOODLE_500_STABLE
b2	refs/heads/MOODLE_501_STABLE
b3	refs/heads/MOODLE_503_STABLE
b4	refs/heads/MOODLE_502_STABLE
b5	refs/heads/main
`

// Each Moodle version range gets its own stable branches, newest first.
func TestFilterMoodleBranches(t *testing.T) {
	for version, want := range map[string]string{
		MoodleVersion3x:     "3.11 3.10 3.9",
		MoodleVersion4x:     "4.1 4.0",
		MoodleVersion41:     "4.1",
		MoodleVersion42to43: "4.3 4.2",
		MoodleVersion44to45: "4.5 4.4",
		MoodleVersion50:     "5.0",
		MoodleVersion51Plus: "5.3 5.2 5.1",
	} {
		var got []string
		for _, b := range filterMoodleBranches(lsRemote, version) {
			got = append(got, b.Version)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: %v, want %s", version, got, want)
		}
	}
	if b := filterMoodleBranches(lsRemote, MoodleVersion44to45); b[0].Name != "MOODLE_405_STABLE" {
		t.Errorf("name = %s", b[0].Name)
	}
}

// The config.php points at the MariaDB database named after the folder,
// with the password quoted for PHP, the moodledata mount and the lines of
// the Moodle setup.
func TestMoodleConfigPHP(t *testing.T) {
	cfg := &config.Config{}
	cfg.Docker.MariaDB = config.MariaDBConfig{DBUser: "dev_user", DBPass: `p'a\ss`}
	cfg.Docker.Services = []string{RedisContainerName}
	got := moodleConfigPHP(cfg, mdleApp)
	for _, want := range []string{
		"$CFG->dbtype    = 'mariadb';",
		"$CFG->dbhost    = 'mariadb';",
		"$CFG->dbname    = 'mdle';",
		"$CFG->dbuser    = 'dev_user';",
		`$CFG->dbpass    = 'p\'a\\ss';`,
		"$CFG->dataroot  = '/var/www/data';",
		"$CFG->wwwroot = 'https://mdle.localhost';",
		"$CFG->routerconfigured = true;",
		"$CFG->session_redis_host = 'redis';",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
	if !strings.HasPrefix(got, "<?php") || !strings.HasSuffix(got, "require_once(__DIR__ . '/lib/setup.php');\n") {
		t.Errorf("not a config.php:\n%s", got)
	}
}

// An existing file is never replaced.
func TestWriteNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.php")
	writeFile(t, path, "mine", 0o600)
	if err := writeNewFile(path, []byte("new"), 0o600); !errors.Is(err, fs.ErrExist) {
		t.Errorf("err = %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "mine" {
		t.Errorf("file replaced: %q", b)
	}
}

// installStack registers mdleApp and MariaDB, fakes a running stack and a
// git whose clone leaves a composer.json, and returns the workspace and
// the git and docker call logs.
func installStack(t *testing.T) (ws, gitLog, dockerLog string) {
	t.Helper()
	ws = stackHome(t, mdleApp)
	seedConfig(t, func(c *config.Config) {
		c.Docker.MariaDB = config.MariaDBConfig{DBUser: "dev_user", DBPass: "s3cret"}
	})
	dockerLog = fakeStack(t, stackOpts{status: "running"})
	gitLog = filepath.Join(t.TempDir(), "git.log")
	stubBin(t, map[string]string{"git": `printf '%s\n' "$*" >> '` + gitLog + `'
for last; do :; done
mkdir -p "$last" && : > "$last/composer.json"`})
	return ws, gitLog, dockerLog
}

// The branch is cloned into the empty folder, the database created, a
// private config.php written and composer install run in the container.
func TestInstallMoodle(t *testing.T) {
	ws, gitLog, dockerLog := installStack(t)
	exe, _ := testExe()
	dir := AppHTMLDir(ws, "mdle")
	var created []string
	err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "MOODLE_503_STABLE", func(name string) error {
		created = append(created, name)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := calls(t, gitLog); got != "clone --depth 1 --single-branch --branch MOODLE_503_STABLE -- "+MoodleRepoURL+" "+dir+"\n" {
		t.Errorf("git = %q", got)
	}
	if strings.Join(created, " ") != "mdle" {
		t.Errorf("databases = %v", created)
	}
	info, err := os.Stat(filepath.Join(dir, "config.php"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config.php: %v %v", info, err)
	}
	if !strings.Contains(calls(t, dockerLog), "composer install") {
		t.Errorf("no composer install:\n%s", calls(t, dockerLog))
	}
}

// A folder with anything in it, a branch outside the app's range or a
// failed database stop the installation; nothing is cloned for the first
// two.
func TestInstallMoodle_Refused(t *testing.T) {
	ws, gitLog, _ := installStack(t)
	exe, _ := testExe()
	ok := func(string) error { return nil }

	if err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "MOODLE_405_STABLE", ok); err == nil {
		t.Error("a 4.5 branch was cloned into a 5.1+ app")
	}
	if err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "main", ok); err == nil {
		t.Error("a non-stable branch was accepted")
	}
	writeFile(t, filepath.Join(AppHTMLDir(ws, "mdle"), ".keep"), "", 0o644)
	if err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "MOODLE_503_STABLE", ok); err == nil {
		t.Error("a non-empty folder was accepted")
	}
	if _, err := os.Stat(gitLog); err == nil {
		t.Errorf("git ran: %q", calls(t, gitLog))
	}

	_ = os.Remove(filepath.Join(AppHTMLDir(ws, "mdle"), ".keep"))
	failed := func(string) error { return errors.New("no db") }
	if err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "MOODLE_503_STABLE", failed); err == nil {
		t.Error("the database failure was ignored")
	}
	if _, err := os.Stat(filepath.Join(AppHTMLDir(ws, "mdle"), "config.php")); err == nil {
		t.Error("config.php written without a database")
	}
	// The database comes before the clone: its failure leaves the folder
	// empty, so the installation can be retried.
	if !MoodleFolderEmpty(mustLoad(t), "mdle") {
		t.Error("a failed database left the folder full")
	}
	if err := InstallMoodle(context.Background(), exe, &bytes.Buffer{}, "mdle", "MOODLE_503_STABLE", ok); err != nil {
		t.Errorf("retry after a failed database: %v", err)
	}
}

// removeContents empties a folder and keeps it.
func TestRemoveContents(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a", "b.php"), "x", 0o644)
	writeFile(t, filepath.Join(dir, ".git", "HEAD"), "x", 0o644)
	if err := removeContents(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("entries = %v, %v", entries, err)
	}
}

func mustLoad(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// Only an empty or missing project folder can take Moodle.
func TestMoodleFolderEmpty(t *testing.T) {
	ws := stackHome(t, mdleApp)
	cfg, _ := config.Load()
	if !MoodleFolderEmpty(cfg, "mdle") {
		t.Error("missing folder")
	}
	if err := os.MkdirAll(AppHTMLDir(ws, "mdle"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !MoodleFolderEmpty(cfg, "mdle") {
		t.Error("empty folder")
	}
	writeFile(t, filepath.Join(AppHTMLDir(ws, "mdle"), "index.php"), "", 0o644)
	if MoodleFolderEmpty(cfg, "mdle") {
		t.Error("folder with a file")
	}
}
