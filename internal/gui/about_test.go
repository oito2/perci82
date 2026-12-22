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

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/i18n"
)

// The credited Go modules carry the versions go.mod requires, and the
// credited frontend libraries the versions their vendored copies state.
func TestAboutCredits_MatchSources(t *testing.T) {
	gomod, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	modules := map[string]string{
		"Wails":             "github.com/wailsapp/wails/v3 ",
		"godbus/dbus":       "github.com/godbus/dbus/v5 ",
		"go-yaml (yaml.v3)": "gopkg.in/yaml.v3 ",
	}
	vendored := map[string]string{
		"daisyUI":      "daisyui/daisyui.css",
		"Tailwind CSS": "tailwindcss/browser.js",
		"Lucide":       "lucide/icons.js",
	}
	for _, c := range commonCredits {
		if c.Name == "" || c.License == "" || !strings.HasPrefix(c.URL, "https://") {
			t.Errorf("incomplete credit %+v", c)
		}
		if mod, ok := modules[c.Name]; ok && !strings.Contains(string(gomod), mod+c.Version+"\n") {
			t.Errorf("%s %s is not the version go.mod requires", c.Name, c.Version)
		}
		if file, ok := vendored[c.Name]; ok {
			data, err := os.ReadFile(filepath.Join("web", "vendor", file))
			if err != nil {
				t.Fatal(err)
			}
			head := string(data[:min(len(data), 600)])
			if c.Version == "" || !strings.Contains(head, c.Version) {
				t.Errorf("%s %s is not the version of web/vendor/%s", c.Name, c.Version, file)
			}
		}
	}
	for name, credits := range map[string][]AboutCredit{"devCredits": devCredits(), "systemCredits": systemCredits()} {
		if len(credits) <= len(commonCredits) {
			t.Fatalf("%s adds nothing", name)
		}
		for _, c := range credits[len(commonCredits):] {
			if c.Name == "" || c.License == "" || !strings.HasPrefix(c.URL, "https://") {
				t.Errorf("incomplete credit %+v", c)
			}
		}
	}
}

func TestAboutInfo(t *testing.T) {
	pt := aboutInfo(i18n.PtBR, "Perci82 Dev", "about.devDesc", devCredits())
	en := aboutInfo(i18n.En, "Perci82 Dev", "about.devDesc", devCredits())
	if pt.Name != "Perci82 Dev" || pt.Version == "" || pt.Copyright != "© 2026 OITO2" || pt.License != "GPL-3.0" ||
		pt.LicenseURL != repoURL+"/blob/main/LICENSE" || strings.HasPrefix(pt.Description, "about.") {
		t.Errorf("about info = %+v", pt)
	}
	ids := []string{}
	for _, l := range pt.Links {
		ids = append(ids, l.ID)
		if !strings.HasPrefix(l.URL, repoURL) {
			t.Errorf("link %+v is outside the repository", l)
		}
	}
	if got := strings.Join(ids, ","); got != "repository,docs,issues,changelog" {
		t.Errorf("links = %s", got)
	}
	if !strings.HasSuffix(pt.Links[1].URL, "/docs/pt-br/index.md") || !strings.HasSuffix(en.Links[1].URL, "/docs/en/index.md") {
		t.Errorf("documentation links: %s, %s", pt.Links[1].URL, en.Links[1].URL)
	}
	if got := imageTag("selenium/standalone-chrome:4.52.0-20261101"); got != "4.52.0-20261101" {
		t.Errorf("imageTag = %q", got)
	}
}
