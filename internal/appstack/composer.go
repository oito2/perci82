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
	"io"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// needsComposerInstall reports whether app is a Moodle app with its
// composer tool on whose project folder (projectDir) has a composer.json
// and no vendor/ folder yet.
func needsComposerInstall(app config.AppContainer, projectDir string) bool {
	if app.Type != config.AppTypeMoodle || !ToolEnabled(app, ToolComposer) {
		return false
	}
	if _, err := os.Stat(filepath.Join(projectDir, "composer.json")); err != nil {
		return false
	}
	_, err := os.Stat(filepath.Join(projectDir, "vendor"))
	return os.IsNotExist(err)
}

// installMoodleDependencies runs `composer install` (development packages
// included, used by PHPUnit and Behat) as www-data in the project folder of
// a Moodle app's container when needsComposerInstall holds. A failure is
// only reported as a warning on stdout: the container stays as created.
func installMoodleDependencies(ctx context.Context, exe *executor.Executor, stdout io.Writer, app config.AppContainer, workspace string) {
	if !needsComposerInstall(app, AppHTMLDir(workspace, app.Folder)) {
		return
	}
	ui.Info(stdout, i18n.Tr("docker.run.composerInstall", i18n.Args{"name": app.Folder}))
	err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "docker", "exec",
		"-u", wrapperUser, "-e", "HOME=/tmp", "-w", "/var/www/html", app.Folder,
		"composer", "install", "--no-interaction", "--no-progress")
	if err != nil {
		ui.Warning(stdout, i18n.Tr("docker.run.composerInstallFailed", i18n.Args{"name": app.Folder, "error": err.Error()}))
		return
	}
	ui.Success(stdout, i18n.Tr("docker.run.composerInstalled", i18n.Args{"name": app.Folder}))
}
