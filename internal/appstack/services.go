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
	"slices"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// Names of the shared service containers, which are also their host names
// on NetworkName and their keys in config.DockerConfig.Services.
const (
	MailpitContainerName = "mailpit"
	RedisContainerName   = "redis"
	AdminerContainerName = "adminer"
)

// Images of the shared services. Each tag names one upstream release, so a
// newer version never arrives without a Perci82 Dev update; "Atualizar
// imagens" only picks up rebuilds of the same tag.
const (
	MailpitImage = "axllent/mailpit:v1.34.1"
	RedisImage   = "redis:8.12.2-alpine"
	AdminerImage = "adminer:6.3.1"
)

// MailpitSMTPHost is the SMTP endpoint of Mailpit as seen from the stack's
// other containers.
const MailpitSMTPHost = MailpitContainerName + ":1025"

// RedisHost is the host name of Redis as seen from the stack's other
// containers; it listens on the default port 6379.
const RedisHost = RedisContainerName

// SharedService describes one shared service container.
type SharedService struct {
	// Name is the container name and config key.
	Name string
	// Label is the display name.
	Label string
	// Image is the image the container is created from.
	Image string
	// WebHost is the host name Nginx serves the service's web interface
	// on ("" when it has none), and WebPort the port inside the container.
	WebHost string
	WebPort int
	// env are the container's environment variables.
	env []string
	// cmd replaces the image's command when not empty.
	cmd []string
}

// SharedServices lists the shared services Perci82 Dev can create, in
// display order.
var SharedServices = []SharedService{
	{
		Name: MailpitContainerName, Label: "Mailpit", Image: MailpitImage,
		WebHost: "mailpit.localhost", WebPort: 8025,
		// Moodle may send SMTP credentials; Mailpit accepts any over plain
		// SMTP, since it only ever runs on the local network.
		env: []string{"MP_SMTP_AUTH_ACCEPT_ANY=1", "MP_SMTP_AUTH_ALLOW_INSECURE=1"},
	},
	{
		Name: RedisContainerName, Label: "Redis", Image: RedisImage,
		// A cache and session store: nothing is written to disk.
		cmd: []string{"redis-server", "--save", "", "--appendonly", "no"},
	},
	{
		Name: AdminerContainerName, Label: "Adminer", Image: AdminerImage,
		WebHost: "adminer.localhost", WebPort: 8080,
		env: []string{"ADMINER_DEFAULT_SERVER=" + MariaDBContainerName},
	},
}

// FindSharedService returns the shared service called name.
func FindSharedService(name string) (SharedService, bool) {
	for _, s := range SharedServices {
		if s.Name == name {
			return s, true
		}
	}
	return SharedService{}, false
}

// mailpitWebHost returns the host name of Mailpit's web interface.
func mailpitWebHost() string {
	s, _ := FindSharedService(MailpitContainerName)
	return s.WebHost
}

// sharedServiceHosts returns the WebHost of every shared service that has
// one.
func sharedServiceHosts() []string {
	var hosts []string
	for _, s := range SharedServices {
		if s.WebHost != "" {
			hosts = append(hosts, s.WebHost)
		}
	}
	return hosts
}

// runArgs builds the "docker run" argument list of the service's
// container. It restarts with Docker unless stopped by hand and publishes
// no port on the host.
func (s SharedService) runArgs() []string {
	args := []string{
		"run", "-d",
		"--name", s.Name,
		"--network", NetworkName,
		"--restart", "unless-stopped",
	}
	for _, e := range s.env {
		args = append(args, "-e", e)
	}
	args = append(args, "--", s.Image)
	return append(args, s.cmd...)
}

// sharedService returns the shared service called name, or an error.
func sharedService(name string) (SharedService, error) {
	s, ok := FindSharedService(name)
	if !ok {
		return SharedService{}, errors.New(i18n.Tr("docker.unknownService", i18n.Args{"name": name}))
	}
	return s, nil
}

// ServiceExists reports whether the container of the shared service name
// exists in any state.
func ServiceExists(ctx context.Context, exe *executor.Executor, name string) bool {
	return ContainerStatus(ctx, exe, name) != ""
}

// CreateService creates the container of the shared service name, records
// it in config.yaml and, for a service with a web interface, reloads
// Nginx's routing (refreshNginxForService). Assumes no container of that
// name exists yet.
func CreateService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	if err := createService(ctx, exe, stdout, name); err != nil {
		return err
	}
	return refreshNginxForService(ctx, exe, stdout, name)
}

// refreshNginxForService reloads Nginx's routing from config.yaml, holding
// stackMu, when the service name has a web interface and Nginx is
// registered: the routing then serves its host name and the certificate
// covers it.
func refreshNginxForService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	if s, ok := FindSharedService(name); !ok || s.WebHost == "" {
		return nil
	}
	stackMu.Lock()
	defer stackMu.Unlock()
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if !cfg.Docker.NginxCreated {
		return nil
	}
	return ReloadNginxConfig(ctx, exe, stdout, cfg.Docker.Apps)
}

// createService is CreateService without the Nginx reload, for callers
// that hold stackMu and reload Nginx themselves.
func createService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	s, err := sharedService(name)
	if err != nil {
		return err
	}
	if !isDockerInstalled(ctx, exe) {
		return i18n.NewError("docker.notInstalled")
	}
	if err := EnsureNetwork(ctx, exe, stdout); err != nil {
		return err
	}
	ui.Info(stdout, i18n.Tr("docker.run.creating", i18n.Args{"name": s.Name}))
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "docker", s.runArgs()...); err != nil {
		return fmt.Errorf("create the %s container: %w", s.Name, err)
	}
	if err := config.Update(func(cfg *config.Config) error {
		if !cfg.Docker.HasService(s.Name) {
			cfg.Docker.Services = append(cfg.Docker.Services, s.Name)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("%s: %w", i18n.Tr("docker.createdNotSaved", i18n.Args{"name": s.Name}), err)
	}
	return nil
}

// RecreateService removes the container of the shared service name, if
// any, and creates it again (CreateService), with no confirmation of its
// own.
func RecreateService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	if err := recreateService(ctx, exe, stdout, name); err != nil {
		return err
	}
	return refreshNginxForService(ctx, exe, stdout, name)
}

// recreateService is RecreateService without the Nginx reload.
func recreateService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	if _, err := sharedService(name); err != nil {
		return err
	}
	if ServiceExists(ctx, exe, name) {
		if err := removeContainer(ctx, exe, stdout, name, name+" container"); err != nil {
			return err
		}
	}
	return createService(ctx, exe, stdout, name)
}

// DeleteService removes the container of the shared service name (if any)
// and its entry in config.yaml. The caller is responsible for confirming
// with the user first.
func DeleteService(ctx context.Context, exe *executor.Executor, stdout io.Writer, name string) error {
	if _, err := sharedService(name); err != nil {
		return err
	}
	present, err := containerPresent(ctx, exe, name)
	if err != nil {
		return err
	}
	if present {
		if err := removeContainer(ctx, exe, stdout, name, name+" container"); err != nil {
			return err
		}
	}
	if err := config.Update(func(cfg *config.Config) error {
		cfg.Docker.Services = slices.DeleteFunc(cfg.Docker.Services, func(s string) bool { return s == name })
		return nil
	}); err != nil {
		return fmt.Errorf("%s: %w", i18n.Tr("docker.removedNotSaved", i18n.Args{"name": name}), err)
	}
	return nil
}
