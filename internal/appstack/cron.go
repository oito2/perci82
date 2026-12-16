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
	"strconv"
	"strings"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// cronUnit is the name, without suffix, of the systemd user units that
// run the Moodle cron of the app in folder.
func cronUnit(folder string) string { return "perci-cron-" + folder }

// cronUnitDir returns the user's systemd unit folder,
// <config dir>/systemd/user (~/.config/systemd/user by default).
func cronUnitDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get config folder: %w", err)
	}
	return filepath.Join(dir, "systemd", "user"), nil
}

// cronScript is the path of Moodle's cron script inside the app container:
// under public/ for Moodle 5.1+ (and an empty version), at the root
// before.
func cronScript(app config.AppContainer) string {
	if app.MoodleVersion == MoodleVersion51Plus || app.MoodleVersion == "" {
		return "/var/www/html/public/admin/cli/cron.php"
	}
	return "/var/www/html/admin/cli/cron.php"
}

// cronDocker returns the docker path to write in the units: the resolved
// one when it has no space, quote or "%" (which systemd would split or
// expand), else "docker", which systemd looks up itself.
func cronDocker(exe *executor.Executor) string {
	if path, ok := exe.Which("docker"); ok && !strings.ContainsAny(path, " \t\"'%\\$") {
		return path
	}
	return "docker"
}

// cronServiceUnit is the oneshot service that runs the cron once as
// www-data, skipped (not failed) while the container isn't running. The
// shell gets docker and the folder as positional parameters; "$$" is
// systemd's escape for a literal "$".
func cronServiceUnit(app config.AppContainer, docker string) string {
	return "[Unit]\n" +
		"Description=Moodle cron of " + app.Folder + " (Perci82 Dev)\n\n" +
		"[Service]\n" +
		"Type=oneshot\n" +
		"Nice=10\n" +
		`ExecCondition=/bin/sh -c 'test "$$("$$1" inspect -f "{{.State.Running}}" -- "$$2" 2>/dev/null)" = true' sh ` + docker + " " + app.Folder + "\n" +
		"ExecStart=" + docker + " exec -u www-data " + app.Folder + " php " + cronScript(app) + "\n"
}

// cronTimerUnit starts the service at the start of every minute; a run
// still going when the next minute comes is not started twice.
func cronTimerUnit(app config.AppContainer) string {
	return "[Unit]\n" +
		"Description=Run the Moodle cron of " + app.Folder + " every minute (Perci82 Dev)\n\n" +
		"[Timer]\n" +
		"OnCalendar=*-*-* *:*:00\n" +
		"AccuracySec=5s\n\n" +
		"[Install]\n" +
		"WantedBy=timers.target\n"
}

// cronFiles returns the paths of the service and timer units of folder.
func cronFiles(folder string) (service, timer string, err error) {
	dir, err := cronUnitDir()
	if err != nil {
		return "", "", err
	}
	return filepath.Join(dir, cronUnit(folder)+".service"), filepath.Join(dir, cronUnit(folder)+".timer"), nil
}

// CronInstalled reports whether folder has a cron timer unit.
func CronInstalled(folder string) bool {
	_, timer, err := cronFiles(folder)
	if err != nil {
		return false
	}
	_, err = os.Stat(timer)
	return err == nil
}

// syncCron makes the cron units of app match its settings: written and
// started for a Moodle app with Cron on, stopped and removed otherwise
// (systemd is not called when there is nothing to remove). A failure is
// reported as a warning: the container itself is fine.
func syncCron(ctx context.Context, exe *executor.Executor, stdout io.Writer, app config.AppContainer) {
	var err error
	if app.Type == config.AppTypeMoodle && app.Cron {
		err = enableCron(ctx, exe, stdout, app)
	} else if CronInstalled(app.Folder) {
		err = removeCron(ctx, exe, stdout, app.Folder)
	}
	if err != nil {
		ui.Warning(stdout, i18n.Tr("docker.run.cronFailed", i18n.Args{"app": app.Folder, "error": err.Error()}))
	}
}

// removeCronOf removes the cron units of folder, if any, with a warning
// on failure.
func removeCronOf(ctx context.Context, exe *executor.Executor, stdout io.Writer, folder string) {
	if !CronInstalled(folder) {
		return
	}
	if err := removeCron(ctx, exe, stdout, folder); err != nil {
		ui.Warning(stdout, i18n.Tr("docker.run.cronFailed", i18n.Args{"app": folder, "error": err.Error()}))
	}
}

// enableCron writes the cron units of app and enables and starts its
// timer in the user's systemd instance, without root.
func enableCron(ctx context.Context, exe *executor.Executor, stdout io.Writer, app config.AppContainer) error {
	service, timer, err := cronFiles(app.Folder)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(service), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(service), err)
	}
	if err := os.WriteFile(service, []byte(cronServiceUnit(app, cronDocker(exe))), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", service, err)
	}
	if err := os.WriteFile(timer, []byte(cronTimerUnit(app)), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", timer, err)
	}
	if err := systemctlUser(ctx, exe, "daemon-reload"); err != nil {
		return err
	}
	if err := systemctlUser(ctx, exe, "enable", "--now", cronUnit(app.Folder)+".timer"); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("docker.run.cronOn", i18n.Args{"app": app.Folder}))
	return nil
}

// removeCron disables and stops the cron timer of folder and deletes its
// two unit files; a cron run already going is left to finish.
func removeCron(ctx context.Context, exe *executor.Executor, stdout io.Writer, folder string) error {
	service, timer, err := cronFiles(folder)
	if err != nil {
		return err
	}
	disableErr := systemctlUser(ctx, exe, "disable", "--now", cronUnit(folder)+".timer")
	for _, path := range []string{timer, service} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", path, err)
		}
	}
	if err := systemctlUser(ctx, exe, "daemon-reload"); err != nil {
		return err
	}
	if disableErr != nil {
		ui.Warning(stdout, disableErr.Error())
	}
	ui.Info(stdout, i18n.Tr("docker.run.cronOff", i18n.Args{"app": folder}))
	return nil
}

// systemctlUser runs `systemctl --user args...`, with its output in the
// error when it fails.
func systemctlUser(ctx context.Context, exe *executor.Executor, args ...string) error {
	var buf strings.Builder
	full := append([]string{"--user"}, args...)
	if err := exe.Run(ctx, executor.Options{Stdout: &buf, Stderr: &buf}, "systemctl", full...); err != nil {
		return fmt.Errorf("systemctl --user %s: %s: %w", strings.Join(args, " "), strings.TrimSpace(buf.String()), err)
	}
	return nil
}

// CronState is what the user's systemd knows of an app's cron: whether
// its timer is active, whether a run is going on now, and the start time
// and exit code of the last run ("" and 0 before the first one).
type CronState struct {
	TimerActive bool
	Running     bool
	LastRun     string
	ExitCode    int
}

// CronStates asks systemd, in one call, for the cron state of each of
// folders; a folder whose units systemd doesn't know is left out.
func CronStates(ctx context.Context, exe *executor.Executor, folders []string) map[string]CronState {
	out := map[string]CronState{}
	if len(folders) == 0 {
		return out
	}
	args := []string{"--user", "show", "-p", "Id,LoadState,ActiveState,ExecMainStartTimestamp,ExecMainStatus"}
	for _, f := range folders {
		args = append(args, cronUnit(f)+".service", cronUnit(f)+".timer")
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	text, err := exe.Output(ctx, executor.Options{}, "systemctl", args...)
	if err != nil {
		return out
	}
	for _, block := range strings.Split(text, "\n\n") {
		props := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				props[k] = v
			}
		}
		id, ok := strings.CutPrefix(props["Id"], "perci-cron-")
		if !ok || props["LoadState"] != "loaded" {
			continue
		}
		folder, kind, ok := strings.Cut(id, ".")
		if !ok {
			continue
		}
		st := out[folder]
		switch kind {
		case "timer":
			st.TimerActive = props["ActiveState"] == "active"
		case "service":
			st.Running = props["ActiveState"] == "activating"
			st.LastRun = props["ExecMainStartTimestamp"]
			st.ExitCode, _ = strconv.Atoi(props["ExecMainStatus"])
		}
		out[folder] = st
	}
	return out
}
