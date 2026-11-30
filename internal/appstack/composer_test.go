// Copyright (C) 2026  oito2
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

	"github.com/oito2/perci82/internal/config"
)

func TestNeedsComposerInstall(t *testing.T) {
	moodle := config.AppContainer{Folder: "mdle", Type: config.AppTypeMoodle}
	noComposer := moodle
	noComposer.DisabledTools = []string{ToolComposer}
	php := config.AppContainer{Folder: "loja", Type: config.AppTypePHP}

	withJSON := t.TempDir()
	writeFile(t, filepath.Join(withJSON, "composer.json"), "{}", 0o644)
	withVendor := t.TempDir()
	writeFile(t, filepath.Join(withVendor, "composer.json"), "{}", 0o644)
	if err := os.Mkdir(filepath.Join(withVendor, "vendor"), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		app  config.AppContainer
		dir  string
		want bool
	}{
		{"Moodle without vendor", moodle, withJSON, true},
		{"Moodle with vendor", moodle, withVendor, false},
		{"Moodle without composer.json", moodle, t.TempDir(), false},
		{"composer turned off", noComposer, withJSON, false},
		{"PHP app", php, withJSON, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsComposerInstall(tc.app, tc.dir); got != tc.want {
				t.Errorf("needsComposerInstall = %v, want %v", got, tc.want)
			}
		})
	}
}

// Recreating a Moodle app without vendor/ runs composer install in its
// container after the container is up.
func TestRecreateApp_InstallsMoodleDependencies(t *testing.T) {
	app := config.AppContainer{Name: "Moodle", Folder: "mdle", URL: "mdle.localhost", Type: config.AppTypeMoodle, PHPVersion: "8.3", MoodleVersion: MoodleVersion51Plus}
	ws := stackHome(t, app)
	writeFile(t, filepath.Join(AppHTMLDir(ws, "mdle"), "composer.json"), "{}", 0o644)
	log := fakeStack(t, stackOpts{status: "running"})
	exe, buf := testExe()

	if err := RecreateApp(context.Background(), exe, buf, "mdle"); err != nil {
		t.Fatalf("RecreateApp: %v\n%s", err, buf.String())
	}
	data, _ := os.ReadFile(log)
	calls := string(data)
	want := "exec -u www-data -e HOME=/tmp -w /var/www/html mdle composer install --no-interaction --no-progress"
	i := strings.Index(calls, want)
	if i < 0 {
		t.Fatalf("composer install not run:\n%s", calls)
	}
	if j := strings.LastIndex(calls, "run "); j > i {
		t.Errorf("composer install ran before the container was created:\n%s", calls)
	}
}
