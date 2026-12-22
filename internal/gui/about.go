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
	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/version"
)

// repoURL is the project's GitHub repository.
const repoURL = "https://github.com/oito2/perci82"

// AboutLink is one of the project links of the "Sobre" screen: ID names
// its label (i18n key "about.link.<ID>") and URL is opened in the browser.
type AboutLink struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// AboutCredit is one third-party component bundled with or used by the
// application. Version is empty when the bundled copy does not state one.
type AboutCredit struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	License string `json:"license"`
	URL     string `json:"url"`
}

// AboutInfo is what the "Sobre" screen shows.
type AboutInfo struct {
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description"`
	Copyright   string        `json:"copyright"`
	License     string        `json:"license"`
	LicenseURL  string        `json:"licenseUrl"`
	Links       []AboutLink   `json:"links"`
	Credits     []AboutCredit `json:"credits"`
}

// commonCredits are the components both applications ship: the Go
// modules they build with and the frontend libraries they bundle.
var commonCredits = []AboutCredit{
	{Name: "Wails", Version: "v3.1.0", License: "MIT", URL: "https://wails.io"},
	{Name: "godbus/dbus", Version: "v5.2.4", License: "BSD-2-Clause", URL: "https://github.com/godbus/dbus"},
	{Name: "go-yaml (yaml.v3)", Version: "v3.0.1", License: "MIT, Apache-2.0", URL: "https://github.com/go-yaml/yaml"},
	{Name: "daisyUI", Version: "5.7.33", License: "MIT", URL: "https://daisyui.com"},
	{Name: "Tailwind CSS", Version: "4.3.3", License: "MIT", URL: "https://tailwindcss.com"},
	{Name: "Lucide", Version: "0.460.0", License: "ISC", URL: "https://lucide.dev"},
	{Name: "xterm.js", License: "MIT", URL: "https://xtermjs.org"},
}

// systemCredits are the programs, MCP servers and skills Perci82 System's
// 3D Modeling screen sets up, after commonCredits. They have no version:
// the screen installs their latest release.
func systemCredits() []AboutCredit {
	return append(append([]AboutCredit(nil), commonCredits...),
		AboutCredit{Name: "Blender", License: "GPL-2.0-or-later", URL: "https://www.blender.org"},
		AboutCredit{Name: "CrealityPrint", License: "AGPL-3.0", URL: "https://github.com/CrealityOfficial/CrealityPrint"},
		AboutCredit{Name: "Gemini CLI", License: "Apache-2.0", URL: "https://github.com/google-gemini/gemini-cli"},
		AboutCredit{Name: "uv", License: "MIT, Apache-2.0", URL: "https://github.com/astral-sh/uv"},
		AboutCredit{Name: "MCP for Blender", License: "GPL-3.0", URL: "https://github.com/ahujasid/mcp-for-blender"},
		AboutCredit{Name: "Blender Lab MCP", License: "GPL-3.0-or-later", URL: "https://projects.blender.org/lab/blender_mcp"},
		AboutCredit{Name: "AI-Toolkit", License: "MIT", URL: "https://github.com/sanchousf/ai-toolkit"},
		AboutCredit{Name: "Pixel Print Kit", License: "MIT", URL: "https://github.com/barissinall/pixel-print-kit"},
		AboutCredit{Name: "creality-print-skill", License: "MIT", URL: "https://github.com/KeWang0622/creality-print-skill"},
		AboutCredit{Name: "skills", License: "MIT", URL: "https://github.com/vercel-labs/skills"},
	)
}

// devCredits are the container images and PHP tools Perci82 Dev sets up,
// after commonCredits.
func devCredits() []AboutCredit {
	return append(append([]AboutCredit(nil), commonCredits...),
		AboutCredit{Name: "Nginx", Version: imageTag(appstack.NginxImage), License: "BSD-2-Clause", URL: "https://nginx.org"},
		AboutCredit{Name: "MariaDB", Version: imageTag(appstack.MariaDBImage), License: "GPL-2.0", URL: "https://mariadb.org"},
		AboutCredit{Name: "PHP", License: "PHP-3.01", URL: "https://www.php.net"},
		AboutCredit{Name: "Node.js", License: "MIT", URL: "https://nodejs.org"},
		AboutCredit{Name: "Selenium", Version: imageTag(appstack.SeleniumImage), License: "Apache-2.0", URL: "https://www.selenium.dev"},
		AboutCredit{Name: "Mailpit", Version: imageTag(appstack.MailpitImage), License: "MIT", URL: "https://mailpit.axllent.org"},
		AboutCredit{Name: "Redis", Version: imageTag(appstack.RedisImage), License: "AGPL-3.0", URL: "https://redis.io"},
		AboutCredit{Name: "Adminer", Version: imageTag(appstack.AdminerImage), License: "Apache-2.0", URL: "https://www.adminer.org"},
		AboutCredit{Name: "Composer", License: "MIT", URL: "https://getcomposer.org"},
		AboutCredit{Name: "PHPUnit", License: "BSD-3-Clause", URL: "https://phpunit.de"},
		AboutCredit{Name: "PHP_CodeSniffer", License: "BSD-3-Clause", URL: "https://github.com/PHPCSStandards/PHP_CodeSniffer"},
		AboutCredit{Name: "moodle-cs", License: "GPL-3.0", URL: "https://github.com/moodlehq/moodle-cs"},
	)
}

// imageTag returns the tag of a "name:tag" image reference.
func imageTag(ref string) string {
	for i := len(ref) - 1; i >= 0; i-- {
		if ref[i] == ':' {
			return ref[i+1:]
		}
	}
	return ""
}

// aboutInfo builds the AboutInfo of the application named name, with its
// description key and credits, in locale. The documentation link points at
// the index of locale's documentation.
func aboutInfo(locale, name, descKey string, credits []AboutCredit) AboutInfo {
	docs := repoURL + "/blob/main/docs/en/index.md"
	if locale == i18n.PtBR {
		docs = repoURL + "/blob/main/docs/pt-br/index.md"
	}
	return AboutInfo{
		Name:        name,
		Version:     version.Version,
		Description: i18n.T(locale, descKey, nil),
		Copyright:   "© 2026 OITO2",
		License:     "GPL-3.0",
		LicenseURL:  repoURL + "/blob/main/LICENSE",
		Links: []AboutLink{
			{ID: "repository", URL: repoURL},
			{ID: "docs", URL: docs},
			{ID: "issues", URL: repoURL + "/issues/new/choose"},
			{ID: "changelog", URL: repoURL + "/blob/main/CHANGELOG.md"},
		},
		Credits: credits,
	}
}

// GetAboutInfo returns what Perci82 System's "Sobre" screen shows.
func (h *SystemHomeService) GetAboutInfo() AboutInfo {
	return aboutInfo(h.GetLanguage().Locale, "Perci82 System", "about.systemDesc", systemCredits())
}

// GetAboutInfo returns what Perci82 Dev's "Sobre" screen shows.
func (h *DevHomeService) GetAboutInfo() AboutInfo {
	return aboutInfo(h.GetLanguage().Locale, "Perci82 Dev", "about.devDesc", devCredits())
}
