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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oito2/perci82/internal/config"
)

// orphanTree creates, under ws/localhost, the folders of lojaApp, an
// orphan in each area, the Nginx logs, a service name, a hidden folder and
// a loose file.
func orphanTree(t *testing.T, ws string) {
	t.Helper()
	l := filepath.Join(ws, "localhost")
	writeFile(t, filepath.Join(l, "html", "loja", "index.php"), "<?php", 0o644)
	writeFile(t, filepath.Join(l, "html", "velho", "a.txt"), "12345", 0o644)
	writeFile(t, filepath.Join(l, "html", "velho", "sub", "b.txt"), "678", 0o644)
	writeFile(t, filepath.Join(l, "html", ".megaignore-dir", "x"), "", 0o644)
	writeFile(t, filepath.Join(l, "html", "solto.txt"), "", 0o644)
	writeFile(t, filepath.Join(l, "data", "antigo", "f"), "", 0o644)
	writeFile(t, filepath.Join(l, "logs", "nginx", "access.log"), "", 0o644)
	writeFile(t, filepath.Join(l, "logs", "mailpit", "x"), "", 0o644)
	writeFile(t, filepath.Join(l, "logs", "loja", "x"), "", 0o644)
	writeFile(t, filepath.Join(l, "logs", "velho", "x"), "", 0o644)
}

// Only the folders no app owns are listed, with the size of their files;
// the Nginx logs, service names, hidden folders and files never are.
func TestOrphanFolders(t *testing.T) {
	ws := stackHome(t, lojaApp)
	orphanTree(t, ws)
	cfg, _ := config.Load()
	got, err := OrphanFolders(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, o := range got {
		names = append(names, o.Area+"/"+o.Name)
	}
	if strings.Join(names, " ") != "html/velho data/antigo logs/velho" {
		t.Fatalf("orphans = %v", names)
	}
	if got[0].Size != 8 || got[0].Path != filepath.Join(ws, "localhost", "html", "velho") {
		t.Errorf("html/velho = %+v", got[0])
	}
	// The trash and the diagnostics list the folders without their size.
	bare, err := orphanFolders(cfg, false)
	if err != nil || len(bare) != len(got) || bare[0].Size != 0 {
		t.Errorf("orphanFolders without size = %+v, %v", bare, err)
	}
	if c := diagOrphans(cfg); !strings.Contains(c.Detail, "3") || c.Level != DiagWarning {
		t.Errorf("diagOrphans = %+v", c)
	}
}

// An orphan goes to the trash through gio; an owned folder, one holding a
// development folder mount or a missing gio is refused without touching
// anything.
func TestTrashOrphanFolder(t *testing.T) {
	ws := stackHome(t, lojaApp)
	orphanTree(t, ws)
	log := filepath.Join(t.TempDir(), "gio.log")
	stubBin(t, map[string]string{"gio": `printf '%s\n' "$*" >> '` + log + `'`})
	exe, _ := testExe()
	ctx := context.Background()

	if err := TrashOrphanFolder(ctx, exe, "html", "velho"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(log); string(b) != "trash -- "+filepath.Join(ws, "localhost", "html", "velho")+"\n" {
		t.Errorf("gio calls = %q", b)
	}

	_ = os.Remove(log)
	for _, c := range [][2]string{{"html", "loja"}, {"logs", "nginx"}, {"html", "../velho"}, {"etc", "velho"}} {
		if err := TrashOrphanFolder(ctx, exe, c[0], c[1]); err == nil {
			t.Errorf("%s/%s was trashed", c[0], c[1])
		}
	}

	seedConfig(t, func(c *config.Config) {
		c.MoodlePlugins = []config.MoodlePluginMount{{App: "antigo", RelPath: "local/x"}}
	})
	writeFile(t, filepath.Join(ws, "localhost", "html", "antigo", "local", "x", "f"), "", 0o644)
	if err := TrashOrphanFolder(ctx, exe, "html", "antigo"); err == nil {
		t.Error("a folder holding a mount was trashed")
	}

	exe.LookPath = func(string) (string, error) { return "", os.ErrNotExist }
	if err := TrashOrphanFolder(ctx, exe, "data", "antigo"); err == nil {
		t.Error("trashed without gio")
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("gio ran for a refused folder")
	}
}

// A container is outdated when it runs another image than its
// reference's, or its Perci82-built image came from other content.
func TestOutdatedContainers(t *testing.T) {
	stackHome(t, lojaApp)
	seedConfig(t, func(c *config.Config) {
		c.Docker.NginxCreated = true
		c.Docker.Services = []string{RedisContainerName}
		c.Docker.Apps = append(c.Docker.Apps, config.AppContainer{Name: "B", Folder: "blog", URL: "blog.localhost", Type: config.AppTypePHP, PHPVersion: "8.3"})
	})
	hash := appImageBuild(lojaApp).hash()
	img := appImageBuild(lojaApp).name
	stubBin(t, map[string]string{"docker": `case "$*" in
*"{{.Name}}|{{.Config.Image}}|{{.Image}} -- "*)
	echo '/nginx|` + NginxImage + `|sha256:old'
	echo '/redis|` + RedisImage + `|sha256:redis'
	echo '/loja|` + img + `|sha256:php'
	echo '/blog|` + img + `|sha256:php'
	echo 'Error: No such object: gone' >&2; exit 1 ;;
*"{{.Id}} -- ` + NginxImage + `") echo sha256:new ;;
*"{{.Id}} -- ` + RedisImage + `") echo sha256:redis ;;
*"{{.Id}} -- ` + img + `") echo sha256:php ;;
*perci.hash*) echo '` + hash + `' ;;
*) exit 1 ;;
esac`})
	exe, _ := testExe()
	cfg, _ := config.Load()
	if got := strings.Join(outdatedContainers(context.Background(), exe, cfg), " "); got != "nginx" {
		t.Errorf("outdated = %q", got)
	}
}

// A Docker query that does not answer gives up after queryTimeout.
func TestContainerStatus_Timeout(t *testing.T) {
	stubBin(t, map[string]string{"docker": "sleep 5"})
	old := queryTimeout
	queryTimeout = 100 * time.Millisecond
	t.Cleanup(func() { queryTimeout = old })
	exe, _ := testExe()
	start := time.Now()
	if got := ContainerStatus(context.Background(), exe, "nginx"); got != "" {
		t.Errorf("status = %q", got)
	}
	if _, err := ContainerStatuses(context.Background(), exe, []string{"nginx"}); err == nil {
		t.Error("ContainerStatuses: no error from a daemon that does not answer")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("the queries took %v", d)
	}
}

// With the ports held by another program and Nginx not created, the
// ports check fails, the certificate waits for Nginx, and the orphans
// are counted; every problem names the screen that fixes it.
func TestDiagnose(t *testing.T) {
	ws := stackHome(t, lojaApp)
	orphanTree(t, ws)
	stubBin(t, map[string]string{"docker": `case "$1" in info) echo 27.3.1 ;; *) exit 1 ;; esac`})
	old := portBusy
	portBusy = func(port int) bool { return port == 443 }
	t.Cleanup(func() { portBusy = old })
	exe, _ := testExe()

	checks, err := Diagnose(context.Background(), exe)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]DiagnosticCheck{}
	var ids []string
	for _, c := range checks {
		byID[c.ID] = c
		ids = append(ids, c.ID)
	}
	if strings.Join(ids, " ") != "workspace docker ports cert devfolders images orphans" {
		t.Fatalf("checks = %v", ids)
	}
	want := map[string]string{"workspace": DiagOK, "docker": DiagOK, "ports": DiagError, "cert": DiagOK, "devfolders": DiagOK, "images": DiagOK, "orphans": DiagWarning}
	for id, level := range want {
		if byID[id].Level != level {
			t.Errorf("%s: level %s, want %s (%s)", id, byID[id].Level, level, byID[id].Detail)
		}
	}
	if !strings.Contains(byID["ports"].Detail, "443") || strings.Contains(byID["ports"].Detail, "80,") {
		t.Errorf("ports detail = %q", byID["ports"].Detail)
	}
	if byID["orphans"].Action != DiagActionOrphans || !strings.Contains(byID["orphans"].Detail, "3") {
		t.Errorf("orphans = %+v", byID["orphans"])
	}
	if ProblemCount(checks) != 2 {
		t.Errorf("problems = %d", ProblemCount(checks))
	}

	// Without Docker the checks that need it are skipped, and a missing
	// workspace drops the orphans check.
	stubBin(t, map[string]string{"docker": "exit 1"})
	seedConfig(t, func(c *config.Config) { c.WorkspacePath = filepath.Join(ws, "nada") })
	checks, _ = Diagnose(context.Background(), exe)
	if len(checks) != 6 || checks[0].Level != DiagError || checks[1].Level != DiagError || checks[5].ID != "images" || checks[5].Level != DiagWarning {
		t.Errorf("checks = %+v", checks)
	}
}

// The certificate check reports an expiring or incomplete certificate,
// and a valid one with its date.
func TestDiagCert(t *testing.T) {
	stackHome(t, lojaApp)
	seedConfig(t, func(c *config.Config) { c.Docker.NginxCreated = true })
	caroot := t.TempDir()
	writeFile(t, filepath.Join(caroot, "rootCA.pem"), "", 0o644)
	stubBin(t, map[string]string{"mkcert": "echo '" + caroot + "'"})
	dir, _ := CertsDir()
	exe, _ := testExe()
	cfg, _ := config.Load()

	writeCert(t, filepath.Join(dir, wildcardCertFile), certNames(cfg.Docker.Apps)...)
	writeFile(t, filepath.Join(dir, wildcardKeyFile), "", 0o600)
	if c := diagCert(context.Background(), exe, cfg); c.Level != DiagOK {
		t.Errorf("valid cert: %+v", c)
	}

	writeCert(t, filepath.Join(dir, wildcardCertFile), "*.localhost", "localhost")
	if c := diagCert(context.Background(), exe, cfg); c.Level != DiagWarning || !strings.Contains(c.Detail, "loja.localhost") || c.Action != DiagActionManage {
		t.Errorf("missing names: %+v", c)
	}

	_ = os.Remove(filepath.Join(caroot, "rootCA.pem"))
	if c := diagCert(context.Background(), exe, cfg); c.Level != DiagError {
		t.Errorf("no CA: %+v", c)
	}
}

func TestHumanSize(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1024: "1.0 KiB", 1536: "1.5 KiB", 5 << 30: "5.0 GiB"} {
		if got := HumanSize(n); got != want {
			t.Errorf("HumanSize(%d) = %q, want %q", n, got, want)
		}
	}
}
