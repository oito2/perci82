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

package gui

// Bound methods for the "Docker" category — "Criar Container" and
// "Gerenciar Containers", a thin layer over internal/appstack and
// internal/manager/db (MariaDB Backup/Restore).

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/fsutil"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/manager/db"
	"github.com/oito2/perci82/internal/ui"
)

// DockerService binds the "Docker" category: Criar Container e Gerenciar
// Containers.
type DockerService struct {
	serviceBase
}

// ── Criar Container ──────────────────────────────────────────────────────

// DockerCreateCatalog is what "Docker :: Criar Container" needs to render
// the "Tipo de contêiner" select and the version pickers shared by the app
// types. NginxExists/MariaDBExists disable those two options in the select
// (both are singletons): appstack itself doesn't prevent creating a second
// container with the same name, that's enforced here in the GUI.
type DockerCreateCatalog struct {
	NginxExists    bool `json:"nginxExists"`
	MariaDBExists  bool `json:"mariadbExists"`
	SeleniumExists bool `json:"seleniumExists"`
	// Services lists the shared services that can be created, with
	// whether each container already exists.
	Services     []ServiceOption `json:"services"`
	MariaDBReady bool            `json:"mariadbReady"` // controls the "Habilitar acesso ao banco" checkbox
	MkcertReady  bool            `json:"mkcertReady"`  // false = creating the Nginx container now will call "mkcert -install" for the first time
	// LocalhostOff is true when <workspace>/localhost is turned off in
	// Configurações: no container can be created.
	LocalhostOff   bool     `json:"localhostOff"`
	PHPVersions    []string `json:"phpVersions"`
	NodeVersions   []string `json:"nodeVersions"`
	MoodleVersions []string `json:"moodleVersions"`
	// Tools maps each app type to the tools of its command's checklist
	// (appstack.AppTools).
	Tools map[string][]string `json:"tools"`
}

func (s *DockerService) GetDockerCreateCatalog() DockerCreateCatalog {
	cfg, err := config.Load()
	mariadbReady := err == nil && cfg.Docker.MariaDB.DBUser != ""
	return DockerCreateCatalog{
		NginxExists:    appstack.NginxExists(context.Background(), s.exe),
		MariaDBExists:  appstack.MariaDBExists(context.Background(), s.exe),
		SeleniumExists: appstack.SeleniumExists(context.Background(), s.exe),
		Services:       serviceOptions(s),
		MariaDBReady:   mariadbReady,
		MkcertReady:    appstack.WildcardCertReady(),
		LocalhostOff:   err == nil && cfg.LocalhostDisabled,
		PHPVersions:    appstack.SupportedPHPVersions,
		NodeVersions:   appstack.SupportedNodeVersions,
		MoodleVersions: appstack.MoodleVersions(),
		Tools:          appToolsByType(),
	}
}

// ServiceOption is one shared service of the "Tipo de contêiner" select.
type ServiceOption struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	WebHost string `json:"webHost"`
	Exists  bool   `json:"exists"`
}

// serviceOptions lists every shared service with whether its container
// exists.
func serviceOptions(s *DockerService) []ServiceOption {
	out := make([]ServiceOption, 0, len(appstack.SharedServices))
	for _, svc := range appstack.SharedServices {
		out = append(out, ServiceOption{
			Name: svc.Name, Label: svc.Label, WebHost: svc.WebHost,
			Exists: appstack.ServiceExists(context.Background(), s.exe, svc.Name),
		})
	}
	return out
}

// requireLocalhostEnabled refuses to create or import containers while
// <workspace>/localhost is turned off in Configurações.
func requireLocalhostEnabled() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.LocalhostDisabled {
		return errors.New(i18n.Tr("docker.localhostOff", nil))
	}
	return nil
}

// appToolsByType returns appstack.AppTools of every app type that has a
// checklist.
func appToolsByType() map[string][]string {
	tools := map[string][]string{}
	for _, t := range []string{config.AppTypeMoodle, config.AppTypePHP, config.AppTypeGeneric, config.AppTypeNode, config.AppTypePHPNode} {
		if list := appstack.AppTools(t); len(list) > 0 {
			tools[t] = list
		}
	}
	return tools
}

// GetPHPVersionsForMoodleVersion returns the PHP versions valid for a given
// Moodle version range (appstack.PHPVersionsForMoodleVersion) — the
// "Versão PHP" select re-fetches this every time "Versão do Moodle"
// changes.
func (s *DockerService) GetPHPVersionsForMoodleVersion(moodleVersion string) []string {
	return appstack.PHPVersionsForMoodleVersion(moodleVersion)
}

// GenMariaDBPassword returns a fresh random password (appstack.GenPassword)
// to pre-fill the "Criar Container MariaDB" form's "Senha" field with.
func (s *DockerService) GenMariaDBPassword() string {
	return appstack.GenPassword()
}

// ContainerFormRequest carries every field any of the 7 container kinds'
// create/edit form might send — unused fields for a given Kind are simply
// left zero/empty, mirroring config.AppContainer's own "one struct, unused
// fields stay empty per type" shape. Kind is "nginx"/"mariadb"/"selenium", or one of
// config.AppType* ("moodle"/"php"/"generic"/"node"/"php_node") for the 5
// Container Aplicativo variants.
type ContainerFormRequest struct {
	Kind string `json:"kind"`

	// MariaDB
	DBUser string `json:"dbUser"`
	DBPass string `json:"dbPass"`

	// Container Aplicativo (shared by all 5 types, fields unused by a
	// given type stay empty/zero)
	Name           string `json:"name"`
	Folder         string `json:"folder"`
	URL            string `json:"url"`
	PHPVersion     string `json:"phpVersion"`
	DBAccess       bool   `json:"dbAccess"`
	MoodleVersion  string `json:"moodleVersion"`
	NodeVersion    string `json:"nodeVersion"`
	DevCommand     string `json:"devCommand"`
	DevPort        int    `json:"devPort"`
	PHPMemoryLimit string `json:"phpMemoryLimit"`
	XdebugMode     string `json:"xdebugMode"`
	WorkerCommand  string `json:"workerCommand"`
	// DisabledTools are the tools of the app's command unchecked in the
	// form (config.AppContainer.DisabledTools).
	DisabledTools []string `json:"disabledTools"`
	// Behat turns on the Behat test site of a Moodle app
	// (config.AppContainer.Behat); ignored for every other kind.
	Behat bool `json:"behat"`
	// Cron runs the cron of a Moodle app every minute
	// (config.AppContainer.Cron); ignored for every other kind.
	Cron bool `json:"cron"`
}

func (r ContainerFormRequest) toAppContainer() config.AppContainer {
	return config.AppContainer{
		Name:           r.Name,
		Folder:         r.Folder,
		Type:           r.Kind,
		URL:            r.URL,
		PHPVersion:     r.PHPVersion,
		DBAccess:       r.DBAccess,
		MoodleVersion:  r.MoodleVersion,
		NodeVersion:    r.NodeVersion,
		DevCommand:     r.DevCommand,
		DevPort:        r.DevPort,
		PHPMemoryLimit: r.PHPMemoryLimit,
		XdebugMode:     r.XdebugMode,
		WorkerCommand:  r.WorkerCommand,
		DisabledTools:  r.DisabledTools,
		Behat:          r.Behat && r.Kind == config.AppTypeMoodle,
		Cron:           r.Cron && r.Kind == config.AppTypeMoodle,
	}
}

// kindNginx/kindMariaDB/kindSelenium/kindApp are the dispatch-family values used
// throughout this file (ContainerRow.Family, and the "kind"/"family"
// parameter of every Create/Update/Remove/Recreate/Edit method below) —
// named instead of repeating the literals, so a typo in a new `case` is a
// compile error instead of a silently-unmatched string.
const (
	kindNginx    = "nginx"
	kindMariaDB  = "mariadb"
	kindSelenium = "selenium"
	kindService  = "service"
	kindApp      = "app"
)

// isServiceKind reports whether kind names a shared service
// (appstack.SharedServices).
func isServiceKind(kind string) bool {
	_, ok := appstack.FindSharedService(kind)
	return ok
}

// isAppKind reports whether kind is one of the 5 Container Aplicativo
// variants (config.AppType*), as opposed to "nginx"/"mariadb".
func isAppKind(kind string) bool {
	switch kind {
	case config.AppTypeMoodle, config.AppTypePHP, config.AppTypeGeneric, config.AppTypeNode, config.AppTypePHPNode:
		return true
	}
	return false
}

// CreateDockerContainer dispatches req.Kind to the right appstack.Create*
// — shows the Execução tab (s.runAction) like every other "long-running
// command" screen in the GUI, since building a base image on first use of
// a PHP/Node version can take a while.
func (s *DockerService) CreateDockerContainer(req ContainerFormRequest) error {
	return s.runAction(func(stdout io.Writer) error {
		if err := requireLocalhostEnabled(); err != nil {
			return err
		}
		switch {
		case req.Kind == kindNginx:
			if appstack.NginxExists(context.Background(), s.exe) {
				return errors.New(i18n.Tr("docker.exists", i18n.Args{"name": "Nginx"}))
			}
			_, err := appstack.CreateNginx(context.Background(), s.exe, nil, stdout)
			return err
		case req.Kind == kindMariaDB:
			if appstack.MariaDBExists(context.Background(), s.exe) {
				return errors.New(i18n.Tr("docker.exists", i18n.Args{"name": "MariaDB"}))
			}
			return appstack.CreateMariaDB(context.Background(), s.exe, stdout, req.DBUser, req.DBPass)
		case req.Kind == kindSelenium:
			if appstack.SeleniumExists(context.Background(), s.exe) {
				return errors.New(i18n.Tr("docker.exists", i18n.Args{"name": "Selenium"}))
			}
			return appstack.CreateSelenium(context.Background(), s.exe, stdout)
		case isServiceKind(req.Kind):
			if appstack.ServiceExists(context.Background(), s.exe, req.Kind) {
				return errors.New(i18n.Tr("docker.exists", i18n.Args{"name": req.Kind}))
			}
			return appstack.CreateService(context.Background(), s.exe, stdout, req.Kind)
		case isAppKind(req.Kind):
			return appstack.CreateApp(context.Background(), s.exe, stdout, req.toAppContainer())
		default:
			return fmt.Errorf("unknown container type: %s", req.Kind)
		}
	})
}

// ── Gerenciar Containers — tabela ────────────────────────────────────────

// ContainerRow is one row of "Docker :: Gerenciar Containers".
type ContainerRow struct {
	// Family is the dispatch family ("nginx" | "mariadb" | "app") — which
	// Recriar/Remover/Editar function to call. Named distinctly from
	// ContainerFormRequest.Kind (the specific app subtype, e.g. "moodle"),
	// which is a different field with different values despite the two
	// structs sharing the same "create/edit a container" screens.
	Family string `json:"family"`
	Type   string `json:"type"`   // "nginx" | "mariadb" | "selenium" | config.AppType* — for the table's label/icon
	Name   string `json:"name"`   // display label ("Nginx", "MariaDB", "Selenium", or AppContainer.Name)
	Folder string `json:"folder"` // the real Docker container name
	Status string `json:"status"` // Docker's raw value: running/exited/created/paused/restarting/dead/"" (not found)
	// DockerError is set (and Status left "") when the Docker daemon could
	// not be queried, so the status is unknown rather than "not found".
	DockerError string `json:"dockerError,omitempty"`
	CanEdit     bool   `json:"canEdit"`
	// WebURL is the address of a shared service's web interface ("" when
	// it has none).
	WebURL string `json:"webUrl,omitempty"`
	HasDB  bool   `json:"hasDb"` // only true for "mariadb" — enables the extra Backup/Restore icons
	// LegacyCommands is true for an app that still has the older
	// <tool>-<app> wrappers instead of its command.
	LegacyCommands bool `json:"legacyCommands"`
	// Behat is true for a Moodle app with its Behat test site on: the
	// "Configuração do Moodle" action then also shows the Behat commands.
	Behat bool `json:"behat"`
	// Cron is the cron of a Moodle app with Cron on (nil otherwise).
	Cron *CronInfo `json:"cron,omitempty"`
	// CanInstallMoodle is true for a Moodle app whose project folder is
	// empty: the "Instalar Moodle" action can put the code there.
	CanInstallMoodle bool `json:"canInstallMoodle"`
}

// CronInfo is what the user's systemd reports of an app's cron: whether
// its timer is active, whether a run is going on, and the start time and
// exit code of the last run (lastRun "" before the first one).
type CronInfo struct {
	TimerActive bool   `json:"timerActive"`
	Running     bool   `json:"running"`
	LastRun     string `json:"lastRun"`
	ExitCode    int    `json:"exitCode"`
}

// GetContainerRows lists every container registered in config.yaml (the
// source of truth — never derived from `docker ps`), enriched with its
// live status via appstack.ContainerStatuses — one batched call for every
// container at once, not a `docker inspect` subprocess per container. When
// Docker can't be queried, every row carries the reason in DockerError.
func (s *DockerService) GetContainerRows() []ContainerRow {
	cfg, err := config.Load()
	if err != nil {
		return nil
	}
	ctx := context.Background()

	var rows []ContainerRow
	if cfg.Docker.NginxCreated {
		rows = append(rows, ContainerRow{
			Family: kindNginx, Type: "nginx", Name: "Nginx", Folder: appstack.NginxContainerName,
		})
	}
	if cfg.Docker.MariaDB.DBUser != "" {
		rows = append(rows, ContainerRow{
			Family: kindMariaDB, Type: "mariadb", Name: "MariaDB", Folder: appstack.MariaDBContainerName,
			CanEdit: true, HasDB: true,
		})
	}
	if cfg.Docker.SeleniumCreated {
		rows = append(rows, ContainerRow{
			Family: kindSelenium, Type: "selenium", Name: "Selenium", Folder: appstack.SeleniumContainerName,
		})
	}
	for _, svc := range appstack.SharedServices {
		if !cfg.Docker.HasService(svc.Name) {
			continue
		}
		row := ContainerRow{Family: kindService, Type: svc.Name, Name: svc.Label, Folder: svc.Name}
		if svc.WebHost != "" {
			row.WebURL = "https://" + svc.WebHost
		}
		rows = append(rows, row)
	}
	var cronApps []string
	for _, app := range cfg.Docker.Apps {
		if app.Cron && app.Type == config.AppTypeMoodle {
			cronApps = append(cronApps, app.Folder)
		}
	}
	crons := appstack.CronStates(ctx, s.exe, cronApps)
	for _, app := range cfg.Docker.Apps {
		_, behat := appstack.BehatHost(app)
		row := ContainerRow{
			Family: kindApp, Type: app.Type, Name: app.Name, Folder: app.Folder, CanEdit: true,
			LegacyCommands: appstack.HasLegacyWrappers(app.Folder), Behat: behat,
			CanInstallMoodle: app.Type == config.AppTypeMoodle && appstack.MoodleFolderEmpty(cfg, app.Folder),
		}
		if slices.Contains(cronApps, app.Folder) {
			st := crons[app.Folder]
			row.Cron = &CronInfo{TimerActive: st.TimerActive, Running: st.Running, LastRun: st.LastRun, ExitCode: st.ExitCode}
		}
		rows = append(rows, row)
	}

	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Folder
	}
	statuses, err := appstack.ContainerStatuses(ctx, s.exe, names)
	for i, row := range rows {
		if err != nil {
			rows[i].DockerError = err.Error()
			continue
		}
		rows[i].Status = statuses[row.Folder]
	}
	return rows
}

// GetContainerForEdit returns the current field values for the "Editar"
// modal, pre-filling it. kind must be "mariadb" or "app" (Nginx has no
// Editar).
func (s *DockerService) GetContainerForEdit(kind, folder string) (ContainerFormRequest, error) {
	cfg, err := config.Load()
	if err != nil {
		return ContainerFormRequest{}, err
	}
	switch kind {
	case kindMariaDB:
		return ContainerFormRequest{
			Kind: kindMariaDB, DBUser: cfg.Docker.MariaDB.DBUser, DBPass: cfg.Docker.MariaDB.DBPass,
		}, nil
	case kindApp:
		app, found := appstack.FindAppByFolder(cfg.Docker.Apps, folder)
		if !found {
			return ContainerFormRequest{}, errors.New(i18n.Tr("docker.appNotRegistered", i18n.Args{"app": folder}))
		}
		return ContainerFormRequest{
			Kind: app.Type, Name: app.Name, Folder: app.Folder, URL: app.URL,
			PHPVersion: app.PHPVersion, DBAccess: app.DBAccess, MoodleVersion: app.MoodleVersion,
			NodeVersion: app.NodeVersion, DevCommand: app.DevCommand, DevPort: app.DevPort,
			PHPMemoryLimit: app.PHPMemoryLimit, XdebugMode: app.XdebugMode, WorkerCommand: app.WorkerCommand,
			DisabledTools: app.DisabledTools, Behat: app.Behat, Cron: app.Cron,
		}, nil
	}
	return ContainerFormRequest{}, fmt.Errorf("type without editing: %s", kind)
}

// UpdateDockerContainer applies an edit by removing and recreating the
// container with the new parameters. Treated as a long-running operation
// (it may rebuild the base image) — same handling as Recriar, shows the
// Execução tab.
func (s *DockerService) UpdateDockerContainer(req ContainerFormRequest) error {
	return s.runAction(func(stdout io.Writer) error {
		ctx := context.Background()
		switch {
		case req.Kind == kindMariaDB:
			// Checked before removing anything: a refusal must leave the
			// running database untouched.
			if err := appstack.CheckMariaDBCredentials(stdout, req.DBUser, req.DBPass); err != nil {
				return err
			}
			if appstack.MariaDBExists(ctx, s.exe) {
				if err := appstack.RemoveMariaDB(ctx, s.exe, stdout); err != nil {
					return err
				}
			}
			return appstack.CreateMariaDB(ctx, s.exe, stdout, req.DBUser, req.DBPass)
		case isAppKind(req.Kind):
			// Validated and built before the running container is removed:
			// invalid input or a failed build must not leave the app down.
			return appstack.UpdateApp(ctx, s.exe, stdout, req.toAppContainer())
		default:
			return fmt.Errorf("type without editing: %s", req.Kind)
		}
	})
}

// ── Ações rápidas (sem terminal — spinner na própria linha) ──────────────
//
// Iniciar/Parar/Reiniciar/Remover don't open the Execução tab — they run
// synchronously from the JS side (await), which shows a loading spinner in
// the Status column while it waits and, on error, a modal — none of these
// go through the log-line/step/action-done event mechanism the rest of the
// GUI uses.

// ansiEscape matches the terminal colour sequences of the ui package.
var ansiEscape = regexp.MustCompile("\x1b\\[[0-9;]*m")

// quickDocker runs one quick container operation under the action lock,
// with what it printed (docker's own messages, such as "port is already
// allocated") added to its error so the modal shows the cause.
func quickDocker(op func(w io.Writer) error) error {
	return runExclusive(func() error {
		var out strings.Builder
		err := op(&out)
		if err == nil {
			return nil
		}
		if msg := strings.TrimSpace(ansiEscape.ReplaceAllString(out.String(), "")); msg != "" {
			return fmt.Errorf("%w\n%s", err, msg)
		}
		return err
	})
}

func (s *DockerService) StartDockerContainer(folder string) error {
	return quickDocker(func(w io.Writer) error {
		return appstack.StartContainer(context.Background(), s.exe, w, folder)
	})
}

func (s *DockerService) StopDockerContainer(folder string) error {
	return quickDocker(func(w io.Writer) error {
		return appstack.StopContainer(context.Background(), s.exe, w, folder)
	})
}

func (s *DockerService) RestartDockerContainer(folder string) error {
	return quickDocker(func(w io.Writer) error {
		return appstack.RestartContainer(context.Background(), s.exe, w, folder)
	})
}

// RemoveDockerContainer deletes the container (if running/stopped) and its
// entry in config.yaml — appstack.Delete{Nginx,MariaDB,App}, called only
// after the frontend's confirmation modal.
func (s *DockerService) RemoveDockerContainer(kind, folder string) error {
	return quickDocker(func(w io.Writer) error {
		ctx := context.Background()
		switch kind {
		case kindNginx:
			return appstack.DeleteNginx(ctx, s.exe, w)
		case kindMariaDB:
			return appstack.DeleteMariaDB(ctx, s.exe, w)
		case kindSelenium:
			return appstack.DeleteSelenium(ctx, s.exe, w)
		case kindService:
			return appstack.DeleteService(ctx, s.exe, w, folder)
		case kindApp:
			return appstack.DeleteApp(ctx, s.exe, w, folder)
		}
		return fmt.Errorf("unknown type: %s", kind)
	})
}

// RecreateDockerContainer dispatches to RecreateNginx/RecreateMariaDB/
// RecreateSelenium/RecreateApp — shows the Execução tab, called only after the frontend's
// confirmation modal.
func (s *DockerService) RecreateDockerContainer(kind, folder string) error {
	return s.runAction(func(stdout io.Writer) error {
		ctx := context.Background()
		switch kind {
		case kindNginx:
			_, err := appstack.RecreateNginx(ctx, s.exe, nil, stdout)
			return err
		case kindMariaDB:
			return appstack.RecreateMariaDB(ctx, s.exe, stdout)
		case kindSelenium:
			return appstack.RecreateSelenium(ctx, s.exe, stdout)
		case kindService:
			return appstack.RecreateService(ctx, s.exe, stdout, folder)
		case kindApp:
			return appstack.RecreateApp(ctx, s.exe, stdout, folder)
		}
		return fmt.Errorf("unknown type: %s", kind)
	})
}

// ── Atualizar imagem ──────────────────────────────────────────────────────

// UpdateDockerContainerImage updates the image of one container: Nginx,
// MariaDB, Selenium, or an app together with every app sharing its Perci image (see
// updateImages).
func (s *DockerService) UpdateDockerContainerImage(kind, folder string) error {
	return s.runCancellable(func(ctx context.Context, stdout io.Writer) error {
		var target appstack.ImageUpdateTarget
		switch kind {
		case kindNginx:
			target.Nginx = true
		case kindMariaDB:
			target.MariaDB = true
		case kindSelenium:
			target.Selenium = true
		case kindService:
			target.Services = []string{folder}
		case kindApp:
			t, err := appstack.AppImageTarget(folder)
			if err != nil {
				return err
			}
			target = t
		default:
			return fmt.Errorf("unknown type: %s", kind)
		}
		return s.updateImages(ctx, stdout, target)
	})
}

// UpdateAllDockerImages updates the images of every registered container
// (see updateImages).
func (s *DockerService) UpdateAllDockerImages() error {
	return s.runCancellable(func(ctx context.Context, stdout io.Writer) error {
		target, err := appstack.AllImagesTarget()
		if err != nil {
			return err
		}
		return s.updateImages(ctx, stdout, target)
	})
}

// updateImages pulls and rebuilds the images of target, then recreates the
// containers whose image changed. Before MariaDB is recreated, all its
// databases are dumped to appstack.MariaDBBackupDir; MariaDB must be
// running for that, otherwise nothing is recreated. The pulls and builds
// can be cancelled; from the backup on, the action can't.
func (s *DockerService) updateImages(ctx context.Context, stdout io.Writer, target appstack.ImageUpdateTarget) error {
	plan, err := appstack.PrepareImageUpdate(ctx, s.exe, stdout, target)
	if err != nil {
		return err
	}
	if err := s.commitAction(ctx); err != nil {
		return err
	}
	if plan.Empty() {
		ui.Success(stdout, i18n.Tr("docker.run.allCurrent", nil))
		return nil
	}
	if plan.MariaDB {
		if appstack.ContainerStatus(ctx, s.exe, appstack.MariaDBContainerName) != "running" {
			return i18n.NewError("docker.mariadbMustRun")
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		dir, err := appstack.MariaDBBackupDir()
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, "mariadb-antes-da-atualizacao-"+time.Now().Format("2006-01-02-150405")+".sql")
		if err := db.Backup(ctx, s.exe, stdout, appstack.MariaDBContainerName, cfg.Docker.MariaDB.DBUser, cfg.Docker.MariaDB.DBPass, dest); err != nil {
			return fmt.Errorf("backup before the update: %w", err)
		}
	}
	if err := appstack.ApplyImageUpdate(ctx, s.exe, stdout, plan); err != nil {
		return err
	}
	ui.Success(stdout, i18n.Tr("docker.run.imagesUpdated", nil))
	return nil
}

// ── Configuração do Moodle ────────────────────────────────────────────────

// GetMoodleSetup returns what the registered Moodle app folder needs in its
// config.php (appstack.MoodleSetupFor), with the Behat commands when its
// Behat test site is on. An app that is not a Moodle app is an error.
func (s *DockerService) GetMoodleSetup(folder string) (appstack.MoodleSetup, error) {
	cfg, err := config.Load()
	if err != nil {
		return appstack.MoodleSetup{}, err
	}
	app, found := appstack.FindAppByFolder(cfg.Docker.Apps, folder)
	if !found {
		return appstack.MoodleSetup{}, errors.New(i18n.Tr("docker.appNotRegistered", i18n.Args{"app": folder}))
	}
	setup, ok := appstack.MoodleSetupFor(cfg, app)
	if !ok {
		return appstack.MoodleSetup{}, errors.New(i18n.Tr("docker.notMoodle", i18n.Args{"app": folder}))
	}
	return setup, nil
}

// ── Ver Logs ──────────────────────────────────────────────────────────────

// GetContainerLogsSnapshot fetches the last 200 lines once (docker logs
// --tail 200, no -f) — an instant modal, not a live stream. Only the logs of
// Nginx, MariaDB or a registered Container Aplicativo are returned. The
// modal's "Atualizar" button just calls this method again.
func (s *DockerService) GetContainerLogsSnapshot(folder string) (string, error) {
	return appstack.ContainerLogs(context.Background(), s.exe, folder, 200)
}

// PickLogsExportPath opens the native "Salvar Como" dialog for exporting a
// container's logs to a .txt file.
func (s *DockerService) PickLogsExportPath(defaultName string) (string, error) {
	return approveSavePath(s.wailsApp.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     i18n.Tr("docker.dialog.exportLogs", nil),
		Filename:  defaultName,
		Directory: backupsDir(backupsSubExports),
		Filters:   []application.FileFilter{{DisplayName: i18n.Tr("docker.dialog.textFilter", nil), Pattern: "*.txt"}},
	}).PromptForSingleSelection())
}

// SaveTextFile writes content to path — reused by the logs export button.
// Only to a path chosen in PickLogsExportPath (requireSavePath). 0o600,
// even over an existing file: content is a container log, which can carry
// secrets (env vars, connection strings) — same permission policy
// appstack.ExportConfig uses for its own backup export.
func (s *DockerService) SaveTextFile(path, content string) error {
	if err := requireSavePath(path); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, []byte(content), 0o600)
}

// ── Exportar/Importar ─────────────────────────────────────────────────────

// TransferSelection is the frontend's choice of items on Docker →
// Exportar/Importar: the Nginx, MariaDB and Selenium containers, apps by
// folder and plugin mounts by key ("<app>/<rel_path>").
type TransferSelection struct {
	Nginx    bool     `json:"nginx"`
	MariaDB  bool     `json:"mariadb"`
	Selenium bool     `json:"selenium"`
	Services []string `json:"services"`
	Apps     []string `json:"apps"`
	Plugins  []string `json:"plugins"`
}

// domain converts s to the appstack selection.
func (s TransferSelection) domain() appstack.TransferSelection {
	return appstack.TransferSelection{Nginx: s.Nginx, MariaDB: s.MariaDB, Selenium: s.Selenium, Services: s.Services, Apps: s.Apps, Plugins: s.Plugins}
}

// TransferApp is one Container Aplicativo listed on Exportar/Importar.
// Exists (import only) means an app with the same folder is already
// registered here and would be replaced.
type TransferApp struct {
	Folder   string `json:"folder"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	URL      string `json:"url"`
	DBAccess bool   `json:"dbAccess"`
	Exists   bool   `json:"exists"`
}

// TransferPlugin is one plugin mount listed on Exportar/Importar. On
// import, Mounted means the same mount already exists here and Reason
// says why it can't be mounted on this machine (empty when it can).
type TransferPlugin struct {
	Key       string `json:"key"`
	Component string `json:"component"`
	App       string `json:"app"`
	DevPath   string `json:"devPath"`
	Mounted   bool   `json:"mounted"`
	Reason    string `json:"reason"`
}

// TransferItems lists the items of the local config (Exportar) or of an
// export file (Importar). Nginx, MariaDB and Selenium tell whether each is
// present; LocalNginx, LocalMariaDB, LocalSelenium and Commands are filled
// for an import only:
// what already exists here, and one "<pasta>: <comando>" entry per start
// command and "<pasta> (worker): <comando>" per worker command the
// file's apps run.
type TransferItems struct {
	WorkspacePath string           `json:"workspacePath"`
	Nginx         bool             `json:"nginx"`
	MariaDB       bool             `json:"mariadb"`
	Selenium      bool             `json:"selenium"`
	Services      []string         `json:"services"`
	Apps          []TransferApp    `json:"apps"`
	Plugins       []TransferPlugin `json:"plugins"`
	LocalNginx    bool             `json:"localNginx"`
	LocalMariaDB  bool             `json:"localMariaDb"`
	LocalSelenium bool             `json:"localSelenium"`
	// LocalServices lists the shared services of the file already
	// registered here (import only).
	LocalServices []string `json:"localServices"`
	Commands      []string `json:"commands"`
}

// transferItems lists the items of e; local, when not nil, marks the apps
// that already exist in it.
func transferItems(e appstack.ExportedConfig, local *config.Config) TransferItems {
	items := TransferItems{
		WorkspacePath: e.WorkspacePath,
		Nginx:         e.Docker.NginxCreated,
		MariaDB:       e.Docker.MariaDB.DBUser != "",
		Selenium:      e.Docker.SeleniumCreated,
		Services:      append([]string{}, e.Docker.Services...),
		LocalServices: []string{},
		Apps:          []TransferApp{},
		Plugins:       []TransferPlugin{},
		Commands:      importCommands(e),
	}
	for _, app := range e.Docker.Apps {
		row := TransferApp{Folder: app.Folder, Name: app.Name, Type: app.Type, URL: app.URL, DBAccess: app.DBAccess}
		if local != nil {
			_, row.Exists = appstack.FindAppByFolder(local.Docker.Apps, app.Folder)
		}
		items.Apps = append(items.Apps, row)
	}
	for _, m := range e.MoodlePlugins {
		items.Plugins = append(items.Plugins, TransferPlugin{Key: appstack.PluginKey(m), Component: m.Component, App: m.App, DevPath: m.DevPath})
	}
	return items
}

// importCommands lists the commands the apps in exported would run inside
// their containers, labelled by app folder.
func importCommands(exported appstack.ExportedConfig) []string {
	commands := []string{}
	for _, app := range exported.Docker.Apps {
		if app.DevCommand != "" {
			commands = append(commands, app.Folder+": "+app.DevCommand)
		}
		if app.WorkerCommand != "" {
			commands = append(commands, app.Folder+" (worker): "+app.WorkerCommand)
		}
	}
	return commands
}

// GetExportItems lists everything the local config can export (the
// Exportar tab's checklist).
func (s *DockerService) GetExportItems() (TransferItems, error) {
	cfg, err := config.Load()
	if err != nil {
		return TransferItems{}, err
	}
	items := transferItems(appstack.Exportable(cfg), nil)
	items.Commands = []string{}
	return items, nil
}

// PickExportConfigPath opens the native "Salvar Como" dialog for
// "Exportar" — folder AND filename in a single window.
func (s *DockerService) PickExportConfigPath() (string, error) {
	return approveSavePath(withYAMLExt(s.wailsApp.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     i18n.Tr("docker.dialog.exportConfig", nil),
		Filename:  "perci-export.yaml",
		Directory: backupsDir(backupsSubExports),
		Filters:   []application.FileFilter{{DisplayName: "YAML (*.yaml)", Pattern: "*.yaml;*.yml"}},
	}).PromptForSingleSelection()))
}

// ExportDockerConfig writes the selected items to path (only a path chosen
// in PickExportConfigPath) — a quick operation (just writes a YAML file),
// run synchronously without the Execução tab.
func (s *DockerService) ExportDockerConfig(path string, sel TransferSelection) error {
	if err := requireSavePath(path); err != nil {
		return err
	}
	return appstack.ExportSelected(path, sel.domain())
}

// PickImportConfigPath opens the native "Selecionar arquivo" dialog for
// "Importar".
func (s *DockerService) PickImportConfigPath() (string, error) {
	return approvePath(s.wailsApp.Dialog.OpenFile().
		SetTitle(i18n.Tr("docker.dialog.importConfig", nil)).
		SetDirectory(backupsDir(backupsSubExports)).
		AddFilter("YAML (*.yaml)", "*.yaml;*.yml").
		PromptForSingleSelection())
}

// PreviewImportConfig reads, validates and lists the items of the export
// file at path (only a path chosen in PickImportConfigPath) against this
// machine, without applying anything: the Importar tab's checklist.
func (s *DockerService) PreviewImportConfig(path string) (TransferItems, error) {
	if err := requireApprovedPath(path); err != nil {
		return TransferItems{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return TransferItems{}, fmt.Errorf("read %s: %w", path, err)
	}
	exported, err := appstack.ParseExportedConfig(data)
	if err != nil {
		return TransferItems{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := exported.Validate(); err != nil {
		return TransferItems{}, fmt.Errorf("%s: %w", i18n.Tr("transfer.invalidFile", nil), err)
	}
	previewedImports.remember(path, data)
	cfg, err := config.Load()
	if err != nil {
		return TransferItems{}, err
	}
	states, err := appstack.PluginImportStates(exported)
	if err != nil {
		return TransferItems{}, err
	}
	items := transferItems(exported, cfg)
	items.LocalNginx = cfg.Docker.NginxCreated
	items.LocalMariaDB = cfg.Docker.MariaDB.DBUser != ""
	items.LocalSelenium = cfg.Docker.SeleniumCreated
	for _, name := range items.Services {
		if cfg.Docker.HasService(name) {
			items.LocalServices = append(items.LocalServices, name)
		}
	}
	for i, st := range states {
		items.Plugins[i].Mounted = st.Mounted
		items.Plugins[i].Reason = st.Reason
	}
	return items, nil
}

// ImportDockerContainerConfig imports the selected items of the export
// file at path (appstack.ImportConfig): merges them into the local config,
// mounts the selected plugins (one password) and recreates the selected
// containers. Shows the Execução tab — it's effectively a sequence of
// Recriar calls.
func (s *DockerService) ImportDockerContainerConfig(path string, sel TransferSelection) error {
	return s.runAction(func(stdout io.Writer) error {
		if err := requireApprovedPath(path); err != nil {
			return err
		}
		if err := requireLocalhostEnabled(); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		// The commands and folders the user confirmed are the previewed
		// ones: a file changed since then is refused.
		if !previewedImports.matches(path, data) {
			return i18n.NewError("transfer.fileChanged")
		}
		exported, err := appstack.ParseExportedConfig(data)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		return appstack.ImportConfig(context.Background(), s.exe, nil, stdout, exported, sel.domain())
	})
}

// previewedImports holds the SHA-256 of each export file as
// PreviewImportConfig read it.
var previewedImports = importSums{sums: map[string][32]byte{}}

// importSums maps file paths to the SHA-256 of their previewed content.
type importSums struct {
	mu   sync.Mutex
	sums map[string][32]byte
}

func (s *importSums) remember(path string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sums[filepath.Clean(path)] = sha256.Sum256(data)
}

// matches reports whether data is the content previewed at path.
func (s *importSums) matches(path string, data []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum, ok := s.sums[filepath.Clean(path)]
	return ok && sum == sha256.Sum256(data)
}

// ── Backup/Restore (só MariaDB) ───────────────────────────────────────────

// PickBackupPath opens the native "Salvar Como" dialog for a MariaDB dump
// of database ("" for all databases), in the backups folder when one is
// set, with a timestamped default filename so successive backups don't
// collide.
func (s *DockerService) PickBackupPath(database string) (string, error) {
	prefix := "mariadb"
	if database != "" {
		if err := db.ValidateDatabaseName(database); err != nil {
			return "", err
		}
		prefix = database
	}
	defaultName := prefix + "-backup-" + time.Now().Format("2006-01-02-150405") + ".sql"
	return approveSavePath(s.wailsApp.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     i18n.Tr("docker.dialog.backup", nil),
		Filename:  defaultName,
		Directory: backupsDir(backupsSubMariaDB),
		Filters:   []application.FileFilter{{DisplayName: "SQL (*.sql)", Pattern: "*.sql"}},
	}).PromptForSingleSelection())
}

// BackupMariaDBContainer dumps database ("" for all databases) to path
// (db.Backup / db.BackupDatabase) — shows the Execução tab (mysqldump can
// take a while on large databases, same treatment as Recriar).
func (s *DockerService) BackupMariaDBContainer(database, path string) error {
	return s.runAction(func(stdout io.Writer) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := requireSavePath(path); err != nil {
			return err
		}
		m := cfg.Docker.MariaDB
		if database == "" {
			return db.Backup(context.Background(), s.exe, stdout, appstack.MariaDBContainerName, m.DBUser, m.DBPass, path)
		}
		return db.BackupDatabase(context.Background(), s.exe, stdout, appstack.MariaDBContainerName, m.DBUser, m.DBPass, database, path)
	})
}

// ListMariaDBDatabases returns the databases of the MariaDB container,
// without MariaDB's own ones (db.ListDatabases). The container must be
// running.
func (s *DockerService) ListMariaDBDatabases() ([]string, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	m := cfg.Docker.MariaDB
	return db.ListDatabases(context.Background(), s.exe, appstack.MariaDBContainerName, m.DBUser, m.DBPass)
}

// PickRestorePath opens the native "Selecionar arquivo" dialog for
// restoring a MariaDB dump.
func (s *DockerService) PickRestorePath() (string, error) {
	return approvePath(s.wailsApp.Dialog.OpenFile().
		SetTitle(i18n.Tr("docker.dialog.restore", nil)).
		SetDirectory(backupsDir(backupsSubMariaDB)).
		AddFilter("SQL (*.sql)", "*.sql").
		PromptForSingleSelection())
}

// RestoreMariaDBContainer imports the dump at path into database, created
// when missing, or as the file is when database is "" (db.RestoreInto) —
// shows the Execução tab, same reason as BackupMariaDBContainer.
func (s *DockerService) RestoreMariaDBContainer(database, path string) error {
	return s.runAction(func(stdout io.Writer) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := requireApprovedPath(path); err != nil {
			return err
		}
		return db.RestoreInto(context.Background(), s.exe, stdout, appstack.MariaDBContainerName, cfg.Docker.MariaDB.DBUser, cfg.Docker.MariaDB.DBPass, database, path)
	})
}

// MoodleBranchOption is one stable branch offered by "Instalar Moodle".
type MoodleBranchOption struct {
	Name    string `json:"name"`    // e.g. "MOODLE_405_STABLE"
	Version string `json:"version"` // e.g. "4.5"
}

// GetMoodleBranches lists, newest first, the stable Moodle branches that
// fit the Moodle version of the app in folder.
func (s *DockerService) GetMoodleBranches(ctx context.Context, folder string) ([]MoodleBranchOption, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	app, ok := appstack.FindAppByFolder(cfg.Docker.Apps, folder)
	if !ok || app.Type != config.AppTypeMoodle {
		return nil, errors.New(i18n.Tr("docker.notMoodle", i18n.Args{"app": folder}))
	}
	branches, err := appstack.MoodleBranches(ctx, s.exe, app.MoodleVersion)
	if err != nil {
		return nil, err
	}
	out := make([]MoodleBranchOption, len(branches))
	for i, b := range branches {
		out[i] = MoodleBranchOption{Name: b.Name, Version: b.Version}
	}
	return out, nil
}

// InstallMoodle clones branch into the empty folder of the Moodle app in
// folder, creates its database and writes its config.php
// (appstack.InstallMoodle), streaming the progress to the run log.
func (s *DockerService) InstallMoodle(folder, branch string) error {
	return s.runAction(func(stdout io.Writer) error {
		ctx := context.Background()
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		m := cfg.Docker.MariaDB
		return appstack.InstallMoodle(ctx, s.exe, stdout, folder, branch, func(database string) error {
			return db.CreateDatabase(ctx, s.exe, stdout, appstack.MariaDBContainerName, m.DBUser, m.DBPass, database)
		})
	})
}

// MigrateAppCommand replaces the older <tool>-<app> wrappers of the app in
// folder with its command, without recreating the container.
func (s *DockerService) MigrateAppCommand(folder string) error {
	return s.runAction(func(stdout io.Writer) error {
		return appstack.MigrateAppCommand(stdout, folder)
	})
}

// DiagnosticRow is one check of Docker → Diagnóstico: level "ok",
// "warning" or "error", translated title and detail, and the screen that
// fixes it ("" when none): "settings", "prereqs", "docker-manage",
// "devfolders" or "orphans".
type DiagnosticRow struct {
	ID     string `json:"id"`
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Action string `json:"action"`
}

// GetDiagnostics runs every check of the environment (appstack.Diagnose)
// without changing anything.
func (s *DockerService) GetDiagnostics() ([]DiagnosticRow, error) {
	checks, err := appstack.Diagnose(context.Background(), s.exe)
	if err != nil {
		return nil, err
	}
	rows := make([]DiagnosticRow, 0, len(checks))
	for _, c := range checks {
		rows = append(rows, DiagnosticRow{ID: c.ID, Level: c.Level, Title: c.Title, Detail: c.Detail, Action: c.Action})
	}
	return rows, nil
}

// OrphanRow is one folder of Docker → Pastas Órfãs.
type OrphanRow struct {
	Area     string `json:"area"` // "html", "data" or "logs"
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	SizeText string `json:"sizeText"`
}

// GetOrphanFolders lists the folders of localhost/html, localhost/data
// and localhost/logs that no registered app owns, with their sizes.
func (s *DockerService) GetOrphanFolders() ([]OrphanRow, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	orphans, err := appstack.OrphanFolders(cfg)
	if err != nil {
		return nil, err
	}
	rows := make([]OrphanRow, 0, len(orphans))
	for _, o := range orphans {
		rows = append(rows, OrphanRow{Area: o.Area, Name: o.Name, Path: o.Path, Size: o.Size, SizeText: appstack.HumanSize(o.Size)})
	}
	return rows, nil
}

// TrashOrphanFolder moves the orphan folder name of area ("html", "data"
// or "logs") to the trash; it is refused when the folder is no longer an
// orphan or no trash is available.
func (s *DockerService) TrashOrphanFolder(area, name string) error {
	return runExclusive(func() error {
		return appstack.TrashOrphanFolder(context.Background(), s.exe, area, name)
	})
}
