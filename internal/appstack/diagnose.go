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
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
)

// Levels of a DiagnosticCheck.
const (
	DiagOK      = "ok"
	DiagWarning = "warning"
	DiagError   = "error"
)

// Actions a DiagnosticCheck can offer: each names the screen that fixes
// the problem.
const (
	DiagActionSettings   = "settings"
	DiagActionPrereqs    = "prereqs"
	DiagActionManage     = "docker-manage"
	DiagActionDevFolders = "devfolders"
	DiagActionOrphans    = "orphans"
)

// DiagnosticCheck is the result of one check of the environment: its
// level, a translated title and detail (what was found and, for a
// problem, what to do), and the action that fixes it, if any.
type DiagnosticCheck struct {
	ID     string
	Level  string
	Title  string
	Detail string
	Action string
}

// portBusy reports whether something accepts connections on
// 127.0.0.1:port. It is a variable so tests can answer without the
// network.
var portBusy = func(port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// Diagnose checks the workspace, Docker, the ports of Nginx and MariaDB,
// the mkcert CA and certificate, the development folders, the images of
// the containers and the orphan folders, in that order. Nothing is
// changed, pulled or built. The checks that need Docker are reported as
// skipped while Docker is unreachable.
func Diagnose(ctx context.Context, exe *executor.Executor) ([]DiagnosticCheck, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	wsOK, wsCheck := diagWorkspace(cfg)
	dockerOK, dockerCheck := diagDocker(ctx, exe)
	checks := []DiagnosticCheck{wsCheck, dockerCheck, diagPorts(ctx, exe, dockerOK), diagCert(ctx, exe, cfg)}
	if dockerOK {
		checks = append(checks, diagDevFolders(ctx, exe, cfg), diagImages(ctx, exe, cfg))
	} else {
		skipped := i18n.Tr("docker.diag.needsDocker", nil)
		checks = append(checks,
			DiagnosticCheck{ID: "devfolders", Level: DiagWarning, Title: i18n.Tr("docker.diag.devFolders", nil), Detail: skipped},
			DiagnosticCheck{ID: "images", Level: DiagWarning, Title: i18n.Tr("docker.diag.images", nil), Detail: skipped})
	}
	if wsOK {
		checks = append(checks, diagOrphans(cfg))
	}
	return checks, nil
}

// ProblemCount is the number of checks that are not DiagOK.
func ProblemCount(checks []DiagnosticCheck) int {
	n := 0
	for _, c := range checks {
		if c.Level != DiagOK {
			n++
		}
	}
	return n
}

// diagWorkspace checks that the workspace exists and, unless it is turned
// off, its localhost folder; ok is false when the workspace is missing.
func diagWorkspace(cfg *config.Config) (ok bool, c DiagnosticCheck) {
	c = DiagnosticCheck{ID: "workspace", Title: i18n.Tr("docker.diag.workspace", nil), Action: DiagActionSettings}
	ws, err := resolveWorkspace(cfg)
	if err != nil {
		c.Level, c.Detail = DiagError, err.Error()
		return false, c
	}
	if !isDir(ws) {
		c.Level, c.Detail = DiagError, i18n.Tr("docker.diag.workspaceMissing", i18n.Args{"path": ws})
		return false, c
	}
	localhost := filepath.Join(ws, "localhost")
	if !cfg.LocalhostDisabled && !isDir(localhost) {
		c.Level, c.Detail = DiagWarning, i18n.Tr("docker.diag.localhostMissing", i18n.Args{"path": localhost})
		return true, c
	}
	c.Level, c.Detail, c.Action = DiagOK, ws, ""
	return true, c
}

// isDir reports whether path is an existing folder.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// diagDocker checks that the docker command exists and its daemon
// answers; ok is false otherwise.
func diagDocker(ctx context.Context, exe *executor.Executor) (ok bool, c DiagnosticCheck) {
	c = DiagnosticCheck{ID: "docker", Title: "Docker"}
	if !exe.CommandAvailable(ctx, "docker") {
		c.Level, c.Detail, c.Action = DiagError, i18n.Tr("docker.diag.dockerMissing", nil), DiagActionPrereqs
		return false, c
	}
	out, err := exe.Output(ctx, executor.Options{}, "docker", "info", "--format", "{{.ServerVersion}}")
	if err != nil {
		c.Level, c.Detail = DiagError, i18n.Tr("docker.diag.dockerUnreachable", nil)
		return false, c
	}
	c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.dockerVersion", i18n.Args{"version": strings.TrimSpace(out)})
	return true, c
}

// diagPorts checks that no other program holds the host ports of Nginx
// (80, 443) and MariaDB (3306) while their container is not running.
func diagPorts(ctx context.Context, exe *executor.Executor, dockerOK bool) DiagnosticCheck {
	c := DiagnosticCheck{ID: "ports", Title: i18n.Tr("docker.diag.ports", nil)}
	running := func(name string) bool {
		return dockerOK && ContainerStatus(ctx, exe, name) == "running"
	}
	var busy []string
	if !running(NginxContainerName) {
		for _, p := range []int{80, 443} {
			if portBusy(p) {
				busy = append(busy, strconv.Itoa(p))
			}
		}
	}
	if !running(MariaDBContainerName) && portBusy(3306) {
		busy = append(busy, "3306")
	}
	if len(busy) > 0 {
		c.Level, c.Detail = DiagError, i18n.Tr("docker.diag.portsBusy", i18n.Args{"ports": strings.Join(busy, ", ")})
		return c
	}
	c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.portsFree", nil)
	return c
}

// diagCert checks the mkcert CA and the wildcard certificate: its expiry
// and the names it must cover. Before Nginx exists there is nothing to
// check.
func diagCert(ctx context.Context, exe *executor.Executor, cfg *config.Config) DiagnosticCheck {
	c := DiagnosticCheck{ID: "cert", Title: i18n.Tr("docker.diag.cert", nil)}
	if !cfg.Docker.NginxCreated && !WildcardCertReady() {
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.certLater", nil)
		return c
	}
	if !exe.CommandAvailable(ctx, "mkcert") {
		c.Level, c.Detail, c.Action = DiagError, i18n.Tr("docker.diag.mkcertMissing", nil), DiagActionPrereqs
		return c
	}
	out, err := exe.Output(ctx, executor.Options{}, "mkcert", "-CAROOT")
	if err != nil || !fileExists(filepath.Join(strings.TrimSpace(out), "rootCA.pem")) {
		c.Level, c.Detail = DiagError, i18n.Tr("docker.diag.caMissing", nil)
		return c
	}
	dir, err := CertsDir()
	if err != nil {
		c.Level, c.Detail = DiagError, err.Error()
		return c
	}
	cert, err := readCert(filepath.Join(dir, wildcardCertFile))
	if err != nil {
		c.Level, c.Detail, c.Action = DiagError, i18n.Tr("docker.diag.certMissing", nil), DiagActionManage
		return c
	}
	until := cert.NotAfter.Local().Format("2006-01-02")
	now := time.Now()
	switch {
	case now.After(cert.NotAfter):
		c.Level, c.Detail, c.Action = DiagError, i18n.Tr("docker.diag.certExpired", i18n.Args{"date": until}), DiagActionManage
	case now.Add(certRenewWindow).After(cert.NotAfter):
		c.Level, c.Detail, c.Action = DiagWarning, i18n.Tr("docker.diag.certExpiring", i18n.Args{"date": until}), DiagActionManage
	default:
		var missing []string
		for _, name := range certNames(cfg.Docker.Apps) {
			if !slices.Contains(cert.DNSNames, name) {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			c.Level, c.Detail, c.Action = DiagWarning, i18n.Tr("docker.diag.certNames", i18n.Args{"names": strings.Join(missing, ", ")}), DiagActionManage
			return c
		}
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.certValid", i18n.Args{"date": until})
	}
	return c
}

// fileExists reports whether path exists.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// diagDevFolders checks that every recorded development folder is mounted
// where it should be and that no mount unit is outdated.
func diagDevFolders(ctx context.Context, exe *executor.Executor, cfg *config.Config) DiagnosticCheck {
	c := DiagnosticCheck{ID: "devfolders", Title: i18n.Tr("docker.diag.devFolders", nil)}
	if len(cfg.MoodlePlugins) == 0 {
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.devFoldersNone", nil)
		return c
	}
	bad := 0
	for _, st := range MoodlePluginStatuses(ctx, exe, cfg) {
		if st.Status == PluginInactive || st.Status == PluginNoApp || st.Status == PluginPending {
			bad++
		}
	}
	outdated := OutdatedMountUnits(cfg)
	if bad == 0 && outdated == 0 {
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.devFoldersOK", i18n.Args{"count": len(cfg.MoodlePlugins)})
		return c
	}
	var parts []string
	if bad > 0 {
		parts = append(parts, i18n.Tr("docker.diag.devFoldersBad", i18n.Args{"count": bad}))
	}
	if outdated > 0 {
		parts = append(parts, i18n.Tr("docker.diag.devFoldersOutdated", i18n.Args{"count": outdated}))
	}
	c.Level, c.Detail, c.Action = DiagWarning, strings.Join(parts, " "), DiagActionDevFolders
	return c
}

// diagImages lists the containers whose image is not the current one:
// the container runs another image than the local one of its reference,
// or a Perci82-built image was built from other content. Nothing is
// pulled or built, so a newer upstream build is not detected.
func diagImages(ctx context.Context, exe *executor.Executor, cfg *config.Config) DiagnosticCheck {
	c := DiagnosticCheck{ID: "images", Title: i18n.Tr("docker.diag.images", nil)}
	outdated := outdatedContainers(ctx, exe, cfg)
	if len(outdated) == 0 {
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.imagesOK", nil)
		return c
	}
	c.Level, c.Detail, c.Action = DiagWarning, i18n.Tr("docker.diag.imagesOutdated", i18n.Args{"names": strings.Join(outdated, ", ")}), DiagActionManage
	return c
}

// outdatedContainers returns the existing containers of the stack whose
// image is outdated (see diagImages), in the order Nginx, MariaDB,
// Selenium, shared services, apps.
func outdatedContainers(ctx context.Context, exe *executor.Executor, cfg *config.Config) []string {
	type target struct {
		name, ref string
		build     *imageBuild
	}
	var targets []target
	if cfg.Docker.NginxCreated {
		targets = append(targets, target{name: NginxContainerName, ref: NginxImage})
	}
	if cfg.Docker.MariaDB.DBUser != "" {
		targets = append(targets, target{name: MariaDBContainerName, ref: MariaDBImage})
	}
	if cfg.Docker.SeleniumCreated {
		targets = append(targets, target{name: SeleniumContainerName, ref: SeleniumImage})
	}
	for _, name := range cfg.Docker.Services {
		if s, ok := FindSharedService(name); ok {
			targets = append(targets, target{name: s.Name, ref: s.Image})
		}
	}
	for _, app := range cfg.Docker.Apps {
		b := appImageBuild(app)
		targets = append(targets, target{name: app.Folder, ref: b.name, build: &b})
	}

	if len(targets) == 0 {
		return nil
	}
	names := make([]string, 0, len(targets))
	for _, t := range targets {
		names = append(names, t.name)
	}
	running := containerImages(ctx, exe, names)

	ids := map[string]string{}
	labels := map[string]string{}
	var out []string
	for _, t := range targets {
		got, ok := running[t.name]
		if !ok {
			continue
		}
		ref, id, _ := strings.Cut(got, "|")
		if _, ok := ids[t.ref]; !ok {
			ids[t.ref] = imageID(ctx, exe, t.ref)
		}
		stale := ref != t.ref || id != ids[t.ref]
		if !stale && t.build != nil {
			if _, ok := labels[t.ref]; !ok {
				qctx, cancel := context.WithTimeout(ctx, queryTimeout)
				l, err := exe.Output(qctx, executor.Options{}, "docker", "image", "inspect",
					"-f", `{{index .Config.Labels "`+imageLabel+`"}}`, "--", t.ref)
				cancel()
				if err != nil {
					l = ""
				}
				labels[t.ref] = strings.TrimSpace(l)
			}
			stale = labels[t.ref] != t.build.hash()
		}
		if stale {
			out = append(out, t.name)
		}
	}
	return out
}

// diagOrphans counts the orphan folders, without walking them for their
// size.
func diagOrphans(cfg *config.Config) DiagnosticCheck {
	c := DiagnosticCheck{ID: "orphans", Title: i18n.Tr("docker.diag.orphans", nil)}
	orphans, err := orphanFolders(cfg, false)
	if err != nil {
		c.Level, c.Detail = DiagWarning, err.Error()
		return c
	}
	if len(orphans) == 0 {
		c.Level, c.Detail = DiagOK, i18n.Tr("docker.diag.orphansNone", nil)
		return c
	}
	c.Level, c.Detail, c.Action = DiagWarning, i18n.Tr("docker.diag.orphansFound", i18n.Args{"count": len(orphans)}), DiagActionOrphans
	return c
}

// containerImages returns, for each existing container of names, its
// "image reference|image ID", from one `docker inspect`. A missing
// container makes docker exit non-zero but still print the others, so its
// output is read whatever the exit status.
func containerImages(ctx context.Context, exe *executor.Executor, names []string) map[string]string {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	var buf bytes.Buffer
	args := append([]string{"inspect", "-f", "{{.Name}}|{{.Config.Image}}|{{.Image}}", "--"}, names...)
	_ = exe.Run(ctx, executor.Options{Stdout: &buf, Stderr: io.Discard}, "docker", args...)
	out := map[string]string{}
	for _, line := range strings.Split(buf.String(), "\n") {
		name, rest, ok := strings.Cut(strings.TrimSpace(line), "|")
		if ok {
			out[strings.TrimPrefix(name, "/")] = rest
		}
	}
	return out
}

// HumanSize formats bytes with a binary unit (B, KiB, MiB, GiB, TiB) and
// one decimal above bytes.
func HumanSize(n int64) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	v := float64(n) / 1024
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	return strconv.FormatFloat(v, 'f', 1, 64) + " " + units[i]
}
