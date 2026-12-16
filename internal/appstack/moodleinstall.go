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
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// MoodleRepoURL is the official Moodle Git repository the code is cloned
// from.
const MoodleRepoURL = "https://github.com/moodle/moodle.git"

// moodleBranchRe matches a stable branch name and captures its version
// code: 39 for 3.9, 311 for 3.11, 405 for 4.5, 503 for 5.3.
var moodleBranchRe = regexp.MustCompile(`^MOODLE_([0-9]{2,3})_STABLE$`)

// MoodleBranch is one stable branch of Moodle: its Git name and its
// version ("4.5").
type MoodleBranch struct {
	Name    string
	Version string
}

// branchVersion returns the major and minor version of a stable branch
// name.
func branchVersion(name string) (major, minor int, ok bool) {
	m := moodleBranchRe.FindStringSubmatch(name)
	if m == nil {
		return 0, 0, false
	}
	n, _ := strconv.Atoi(m[1])
	if n < 100 {
		return n / 10, n % 10, true
	}
	return n / 100, n % 100, true
}

// branchInRange reports whether the branch major.minor belongs to the
// Moodle version range of an app (MoodleVersions, plus the older "4.x").
func branchInRange(moodleVersion string, major, minor int) bool {
	switch moodleVersion {
	case MoodleVersion3x:
		return major == 3 && minor >= 8
	case MoodleVersion4x:
		return major == 4 && minor <= 1
	case MoodleVersion41:
		return major == 4 && minor == 1
	case MoodleVersion42to43:
		return major == 4 && (minor == 2 || minor == 3)
	case MoodleVersion44to45:
		return major == 4 && (minor == 4 || minor == 5)
	case MoodleVersion50:
		return major == 5 && minor == 0
	case MoodleVersion51Plus, "":
		return (major == 5 && minor >= 1) || major > 5
	}
	return false
}

// MoodleBranches lists, newest first, the stable branches of the Moodle
// repository that fit the app's Moodle version (one `git ls-remote`).
func MoodleBranches(ctx context.Context, exe *executor.Executor, moodleVersion string) ([]MoodleBranch, error) {
	if !exe.CommandAvailable(ctx, "git") {
		return nil, i18n.NewError("docker.install.noGit")
	}
	out, err := exe.Output(ctx, executor.Options{}, "git", "ls-remote", "--heads", "--", MoodleRepoURL, "MOODLE_*_STABLE")
	if err != nil {
		return nil, errors.New(i18n.Tr("docker.install.branchesFailed", i18n.Args{"error": err.Error()}))
	}
	return filterMoodleBranches(out, moodleVersion), nil
}

// filterMoodleBranches picks from `git ls-remote --heads` output the
// stable branches in the range of moodleVersion, newest first.
func filterMoodleBranches(lsRemote, moodleVersion string) []MoodleBranch {
	type ranked struct {
		b            MoodleBranch
		major, minor int
	}
	var list []ranked
	for _, line := range strings.Split(lsRemote, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "refs/heads/")
		major, minor, ok := branchVersion(name)
		if !ok || !branchInRange(moodleVersion, major, minor) {
			continue
		}
		list = append(list, ranked{MoodleBranch{Name: name, Version: fmt.Sprintf("%d.%d", major, minor)}, major, minor})
	}
	slices.SortFunc(list, func(a, b ranked) int {
		if a.major != b.major {
			return b.major - a.major
		}
		return b.minor - a.minor
	})
	out := make([]MoodleBranch, len(list))
	for i, r := range list {
		out[i] = r.b
	}
	return out
}

// MoodleFolderEmpty reports whether the project folder of the app in
// folder is missing or holds nothing at all, so Moodle can be cloned into
// it.
func MoodleFolderEmpty(cfg *config.Config, folder string) bool {
	workspace, err := resolveWorkspace(cfg)
	if err != nil {
		return false
	}
	entries, err := os.ReadDir(AppHTMLDir(workspace, folder))
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	return err == nil && len(entries) == 0
}

// phpString quotes s as a PHP single-quoted string literal.
func phpString(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `'`, `\'`) + "'"
}

// moodleConfigPHP is the config.php of a new Moodle site of app: the
// MariaDB database named after the folder, the moodledata mounted at
// /var/www/data, and the lines of MoodleSetupFor (wwwroot, router,
// Mailpit, Redis, Behat).
func moodleConfigPHP(cfg *config.Config, app config.AppContainer) string {
	setup, _ := MoodleSetupFor(cfg, app)
	m := cfg.Docker.MariaDB
	return "<?php  // Moodle configuration file, written by Perci82 Dev.\n\n" +
		"unset($CFG);\n" +
		"global $CFG;\n" +
		"$CFG = new stdClass();\n\n" +
		"$CFG->dbtype    = 'mariadb';\n" +
		"$CFG->dblibrary = 'native';\n" +
		"$CFG->dbhost    = " + phpString(MariaDBContainerName) + ";\n" +
		"$CFG->dbname    = " + phpString(app.Folder) + ";\n" +
		"$CFG->dbuser    = " + phpString(m.DBUser) + ";\n" +
		"$CFG->dbpass    = " + phpString(m.DBPass) + ";\n" +
		"$CFG->prefix    = 'mdl_';\n" +
		"$CFG->dboptions = [\n" +
		"    'dbpersist' => 0,\n" +
		"    'dbport' => '',\n" +
		"    'dbsocket' => '',\n" +
		"    'dbcollation' => 'utf8mb4_unicode_ci',\n" +
		"];\n\n" +
		"$CFG->dataroot  = '/var/www/data';\n" +
		"$CFG->admin     = 'admin';\n" +
		"$CFG->directorypermissions = 02777;\n\n" +
		setup.ConfigPHP + "\n" +
		"require_once(__DIR__ . '/lib/setup.php');\n"
}

// writeNewFile creates path with data and mode perm, refusing a path that
// already exists (O_EXCL): an existing file is never opened, read or
// replaced.
func writeNewFile(path string, data []byte, perm fs.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// removeContents removes everything inside dir and keeps dir itself, which
// may be a bind mount of a container.
func removeContents(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
	}
	return errors.Join(errs...)
}

// InstallMoodle puts Moodle's code and a config.php in the empty project
// folder of the Moodle app in folder: it clones branch (a stable branch in
// the app's version range) from MoodleRepoURL as the user after creating
// the database named after the folder with createDB, writes config.php
// (never over an existing one; the folder is emptied again when that
// fails) and runs `composer install` in the
// container. MariaDB and the app's container must be running. The site
// itself is installed afterwards in the web installer.
func InstallMoodle(ctx context.Context, exe *executor.Executor, stdout io.Writer, folder, branch string, createDB func(database string) error) error {
	app, err := registeredApp(folder)
	if err != nil {
		return err
	}
	if app.Type != config.AppTypeMoodle {
		return errors.New(i18n.Tr("docker.notMoodle", i18n.Args{"app": folder}))
	}
	major, minor, ok := branchVersion(branch)
	if !ok || !branchInRange(app.MoodleVersion, major, minor) {
		return errors.New(i18n.Tr("docker.install.badBranch", i18n.Args{"branch": branch, "version": app.MoodleVersion}))
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	workspace, err := resolveWorkspace(cfg)
	if err != nil {
		return err
	}
	dir := AppHTMLDir(workspace, folder)
	if !MoodleFolderEmpty(cfg, folder) {
		return errors.New(i18n.Tr("docker.install.notEmpty", i18n.Args{"path": dir}))
	}
	if cfg.Docker.MariaDB.DBUser == "" || ContainerStatus(ctx, exe, MariaDBContainerName) != "running" {
		return i18n.NewError("docker.install.noMariaDB")
	}
	if ContainerStatus(ctx, exe, folder) != "running" {
		return errors.New(i18n.Tr("docker.install.notRunning", i18n.Args{"app": folder}))
	}
	if !exe.CommandAvailable(ctx, "git") {
		return i18n.NewError("docker.install.noGit")
	}

	// The database comes first: a failure after the clone would leave the
	// folder full and refuse the next attempt.
	if err := createDB(app.Folder); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("docker.run.cloningMoodle", i18n.Args{"branch": branch, "path": dir}))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
		"git", "clone", "--depth", "1", "--single-branch", "--branch", branch, "--", MoodleRepoURL, dir); err != nil {
		return fmt.Errorf("git clone %s: %w", branch, err)
	}
	configPath := filepath.Join(dir, "config.php")
	if err := writeNewFile(configPath, []byte(moodleConfigPHP(cfg, app)), 0o600); err != nil {
		// The folder was empty before the clone: emptying it again lets
		// the installation be retried.
		if rmErr := removeContents(dir); rmErr != nil {
			ui.Warning(stdout, rmErr.Error())
		}
		if errors.Is(err, fs.ErrExist) {
			return errors.New(i18n.Tr("docker.install.configExists", i18n.Args{"path": configPath}))
		}
		return fmt.Errorf("write %s: %w", configPath, err)
	}
	ui.Info(stdout, i18n.Tr("docker.run.configWritten", i18n.Args{"path": configPath}))
	installMoodleDependencies(ctx, exe, stdout, app, workspace)
	ui.Success(stdout, i18n.Tr("docker.run.moodleReady", i18n.Args{"url": "https://" + app.URL + "/"}))
	return nil
}
