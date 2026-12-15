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
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/config"
)

// Each service runs on the stack's network, with no port on the host and
// the image last; Redis writes nothing to disk.
func TestSharedServiceRunArgs(t *testing.T) {
	for _, s := range SharedServices {
		args := strings.Join(s.runArgs(), " ")
		if !strings.Contains(args, "--name "+s.Name+" --network "+NetworkName) || strings.Contains(args, " -p ") {
			t.Errorf("%s: %s", s.Name, args)
		}
		if !strings.Contains(args, "-- "+s.Image) {
			t.Errorf("%s: image missing: %s", s.Name, args)
		}
	}
	redis, _ := FindSharedService(RedisContainerName)
	if args := redis.runArgs(); !slices.Equal(args[len(args)-5:], []string{"redis-server", "--save", "", "--appendonly", "no"}) {
		t.Errorf("redis command = %v", args)
	}
}

// Creating records the service, deleting removes the container and the
// record; an unknown name is refused before docker runs.
func TestCreateAndDeleteService(t *testing.T) {
	stackHome(t)
	log := fakeStack(t, stackOpts{status: "running"})
	exe, _ := testExe()
	ctx := context.Background()

	if err := CreateService(ctx, exe, &bytes.Buffer{}, MailpitContainerName); err != nil {
		t.Fatal(err)
	}
	cfg, _ := config.Load()
	if !cfg.Docker.HasService(MailpitContainerName) || !cfg.StackInUse() {
		t.Fatalf("services = %v", cfg.Docker.Services)
	}
	if !strings.Contains(calls(t, log), "run -d --name mailpit") {
		t.Errorf("no docker run:\n%s", calls(t, log))
	}

	if err := DeleteService(ctx, exe, &bytes.Buffer{}, MailpitContainerName); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load()
	if cfg.Docker.HasService(MailpitContainerName) || !strings.Contains(calls(t, log), "rm -f -- mailpit") {
		t.Errorf("not deleted: %v\n%s", cfg.Docker.Services, calls(t, log))
	}

	_ = os.Remove(log)
	if err := CreateService(ctx, exe, &bytes.Buffer{}, "postgres"); err == nil {
		t.Error("an unknown service was created")
	}
	if strings.Contains(calls(t, log), "run") {
		t.Error("docker ran for an unknown service")
	}
}

// The web services get their own server{} proxied through a variable, and
// the routing has none for Redis.
func TestBuildNginxConf_SharedServices(t *testing.T) {
	conf := BuildNginxConf(nil)
	for _, want := range []string{"server_name mailpit.localhost;", "set $backend mailpit:8025;", "server_name adminer.localhost;", "set $backend adminer:8080;"} {
		if !strings.Contains(conf, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(conf, "redis") {
		t.Error("redis has no web interface")
	}
}

// App folders and URLs can't take the services' names.
func TestValidateApp_ReservedForServices(t *testing.T) {
	app := lojaApp
	app.Folder = "redis"
	if err := ValidateApp(app); err == nil {
		t.Error("the folder redis was accepted")
	}
	app = lojaApp
	app.URL = "mailpit.localhost"
	if err := ValidateApp(app); err == nil {
		t.Error("the URL mailpit.localhost was accepted")
	}
}

// Only the listed Xdebug modes are valid, and a Node app has none.
func TestValidateApp_XdebugMode(t *testing.T) {
	for mode, ok := range map[string]bool{"": true, "debug": true, "develop,debug": true, "coverage": true, "trace": false, "debug\n": false} {
		app := lojaApp
		app.XdebugMode = mode
		if err := ValidateApp(app); (err == nil) != ok {
			t.Errorf("mode %q: err = %v", mode, err)
		}
	}
	node := config.AppContainer{Name: "N", Folder: "n", URL: "n.localhost", Type: config.AppTypeNode, NodeVersion: "24", DevCommand: "npm run dev", DevPort: 5173, XdebugMode: "debug"}
	if err := ValidateApp(node); err == nil {
		t.Error("a Node app accepted an Xdebug mode")
	}
}

// Changing only Xdebug or the memory limit restarts the running container
// with the new override file; nothing is built, removed or created.
func TestUpdateApp_OnlyPHPOverridesRestarts(t *testing.T) {
	stackHome(t, lojaApp)
	log := fakeStack(t, stackOpts{status: "running", buildFails: true})
	exe, _ := testExe()

	next := lojaApp
	next.XdebugMode = "debug"
	if err := UpdateApp(context.Background(), exe, &bytes.Buffer{}, next); err != nil {
		t.Fatalf("UpdateApp: %v\n%s", err, calls(t, log))
	}
	got := calls(t, log)
	if !strings.Contains(got, "restart -- loja") || strings.Contains(got, "build") || strings.Contains(got, "rm -f") {
		t.Errorf("calls:\n%s", got)
	}
	dir, _ := PHPConfDir("loja")
	if b, _ := os.ReadFile(dir + "/" + phpMemoryLimitOverrideFile); !strings.Contains(string(b), "xdebug.mode = debug") {
		t.Errorf("override = %q", b)
	}
	cfg, _ := config.Load()
	if app, _ := FindAppByFolder(cfg.Docker.Apps, "loja"); app.XdebugMode != "debug" {
		t.Errorf("saved mode = %q", app.XdebugMode)
	}
}

// The Moodle lines point e-mail to Mailpit and sessions to Redis, with the
// app's own prefix, only when those services exist.
func TestMoodleSetupFor_Services(t *testing.T) {
	app := config.AppContainer{Folder: "mdle", URL: "mdle.localhost", Type: config.AppTypeMoodle, MoodleVersion: MoodleVersion51Plus}
	cfg := &config.Config{}
	s, _ := MoodleSetupFor(cfg, app)
	if strings.Contains(s.ConfigPHP, "smtphosts") || strings.Contains(s.ConfigPHP, "redis") {
		t.Errorf("lines without services:\n%s", s.ConfigPHP)
	}
	cfg.Docker.Services = []string{MailpitContainerName, RedisContainerName}
	s, _ = MoodleSetupFor(cfg, app)
	for _, want := range []string{"$CFG->smtphosts = 'mailpit:1025';", `$CFG->session_handler_class = '\core\session\redis';`, "$CFG->session_redis_host = 'redis';", "$CFG->session_redis_prefix = 'mdle_sess_';"} {
		if !strings.Contains(s.ConfigPHP, want) {
			t.Errorf("missing %s in:\n%s", want, s.ConfigPHP)
		}
	}
}

// A selection carries the services it names; a name that is not in the
// file is refused, and an unknown service makes the file invalid.
func TestExportedConfig_Services(t *testing.T) {
	e := ExportedConfig{Docker: config.DockerConfig{Services: []string{MailpitContainerName, AdminerContainerName}}}
	if sel := SelectAll(e); !slices.Equal(sel.Services, e.Docker.Services) {
		t.Errorf("SelectAll = %v", sel.Services)
	}
	part, err := e.Filter(TransferSelection{Services: []string{AdminerContainerName}})
	if err != nil || !slices.Equal(part.Docker.Services, []string{AdminerContainerName}) {
		t.Errorf("Filter = %v, %v", part.Docker.Services, err)
	}
	if _, err := e.Filter(TransferSelection{Services: []string{RedisContainerName}}); err == nil {
		t.Error("a service not in the file was selected")
	}
	if err := validateExported(ExportedConfig{Docker: config.DockerConfig{Services: []string{"postgres"}}}); err == nil {
		t.Error("an unknown service was accepted")
	}
}
