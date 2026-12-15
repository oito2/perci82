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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

var mdleApp = config.AppContainer{Name: "Mdle", Folder: "mdle", URL: "mdle.localhost", Type: config.AppTypeMoodle,
	MoodleVersion: MoodleVersion51Plus, PHPVersion: "8.3"}

// systemctlStub logs every systemctl call to the returned file.
func systemctlStub(t *testing.T) string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "systemctl.log")
	stubBin(t, map[string]string{"systemctl": `printf '%s\n' "$*" >> '` + log + `'`})
	return log
}

// The service runs cron.php as www-data at the version's path, only while
// the container runs, with the folder passed to the shell as a parameter;
// the timer fires every minute.
func TestCronUnits(t *testing.T) {
	svc := cronServiceUnit(mdleApp, "/usr/bin/docker")
	for _, want := range []string{
		"Type=oneshot\n",
		`ExecCondition=/bin/sh -c 'test "$$("$$1" inspect -f "{{.State.Running}}" -- "$$2" 2>/dev/null)" = true' sh /usr/bin/docker mdle` + "\n",
		"ExecStart=/usr/bin/docker exec -u www-data mdle php /var/www/html/public/admin/cli/cron.php\n",
	} {
		if !strings.Contains(svc, want) {
			t.Errorf("service lacks %q:\n%s", want, svc)
		}
	}
	old := mdleApp
	old.MoodleVersion = "4.5"
	if !strings.Contains(cronServiceUnit(old, "docker"), " php /var/www/html/admin/cli/cron.php\n") {
		t.Error("Moodle 4.5 uses the root admin/cli")
	}
	timer := cronTimerUnit(mdleApp)
	if !strings.Contains(timer, "OnCalendar=*-*-* *:*:00\n") || !strings.Contains(timer, "WantedBy=timers.target\n") {
		t.Errorf("timer:\n%s", timer)
	}
}

// Turning the cron on writes both units and enables the timer; turning it
// off disables it and removes them; with nothing installed, systemd is not
// called.
func TestSyncCron(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	log := systemctlStub(t)
	exe, _ := testExe()
	ctx := context.Background()
	service, timer, _ := cronFiles("mdle")

	app := mdleApp
	app.Cron = true
	syncCron(ctx, exe, &bytes.Buffer{}, app)
	if !CronInstalled("mdle") {
		t.Fatal("timer not written")
	}
	if _, err := os.Stat(service); err != nil {
		t.Fatal("service not written")
	}
	if got := calls(t, log); got != "--user daemon-reload\n--user enable --now perci-cron-mdle.timer\n" {
		t.Errorf("on: %q", got)
	}

	_ = os.Truncate(log, 0)
	app.Cron = false
	syncCron(ctx, exe, &bytes.Buffer{}, app)
	if got := calls(t, log); got != "--user disable --now perci-cron-mdle.timer\n--user daemon-reload\n" {
		t.Errorf("off: %q", got)
	}
	for _, path := range []string{service, timer} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s left behind", path)
		}
	}

	_ = os.Truncate(log, 0)
	syncCron(ctx, exe, &bytes.Buffer{}, app)
	if got := calls(t, log); got != "" {
		t.Errorf("nothing installed, still called: %q", got)
	}
}

// Turning only the cron on in an edit keeps the container: no build, no
// removal, no restart; deleting the app removes the cron.
func TestUpdateApp_CronOnlyKeepsContainer(t *testing.T) {
	stackHome(t, mdleApp)
	dockerLog := fakeStack(t, stackOpts{status: "running", buildFails: true})
	log := systemctlStub(t)
	exe, _ := testExe()

	next := mdleApp
	next.Cron = true
	if err := UpdateApp(context.Background(), exe, &bytes.Buffer{}, next); err != nil {
		t.Fatalf("UpdateApp: %v\n%s", err, calls(t, dockerLog))
	}
	got := calls(t, dockerLog)
	if strings.Contains(got, "build") || strings.Contains(got, "rm -f") || strings.Contains(got, "restart") {
		t.Errorf("docker calls:\n%s", got)
	}
	if !strings.Contains(calls(t, log), "enable --now perci-cron-mdle.timer") || !CronInstalled("mdle") {
		t.Errorf("cron not enabled: %q", calls(t, log))
	}
	cfg, _ := config.Load()
	if app, _ := FindAppByFolder(cfg.Docker.Apps, "mdle"); !app.Cron {
		t.Error("Cron not saved")
	}

	if err := DeleteApp(context.Background(), exe, &bytes.Buffer{}, "mdle"); err != nil {
		t.Fatal(err)
	}
	if CronInstalled("mdle") || !strings.Contains(calls(t, log), "disable --now perci-cron-mdle.timer") {
		t.Errorf("cron left after delete: %q", calls(t, log))
	}
}

// Only a Moodle app can have the cron on.
func TestValidateApp_CronMoodleOnly(t *testing.T) {
	app := lojaApp
	app.Cron = true
	if err := ValidateApp(app); err == nil {
		t.Error("a PHP app accepted the cron")
	}
	app = mdleApp
	app.Cron = true
	if err := ValidateApp(app); err != nil {
		t.Errorf("Moodle app: %v", err)
	}
}

// The state of each app comes from one systemctl show: the timer's
// activity and the service's last run; unknown units are left out.
func TestCronStates(t *testing.T) {
	stubBin(t, map[string]string{"systemctl": `cat <<'EOF'
Id=perci-cron-mdle.service
LoadState=loaded
ActiveState=inactive
ExecMainStartTimestamp=Tue 2026-12-15 10:01:00 -03
ExecMainStatus=255

Id=perci-cron-mdle.timer
LoadState=loaded
ActiveState=active
ExecMainStartTimestamp=
ExecMainStatus=0

Id=perci-cron-velho.service
LoadState=not-found
ActiveState=inactive
ExecMainStartTimestamp=
ExecMainStatus=0
EOF`})
	exe, _ := testExe()
	got := CronStates(context.Background(), exe, []string{"mdle", "velho"})
	want := CronState{TimerActive: true, LastRun: "Tue 2026-12-15 10:01:00 -03", ExitCode: 255}
	if len(got) != 1 || got["mdle"] != want {
		t.Errorf("states = %+v", got)
	}
}
