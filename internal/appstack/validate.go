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
	"regexp"
	"slices"
	"strings"

	"github.com/oito2/perci82/internal/config"
)

// ValidAppFolder matches the characters allowed in a Container Aplicativo's
// folder name. The folder name doubles as the container name and as the
// fastcgi upstream hostname written into fastcgi_pass, and is used verbatim
// as a `docker run --name` argument, so anything outside this set is
// rejected before it can reach either. Docker also requires a container
// name to start with a letter or digit and to have at least 2 characters.
var ValidAppFolder = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{1,63}$`)

// ValidAppURL matches the URL field of an AppContainer: a single DNS label
// (letters, digits, hyphens, never leading/trailing with a hyphen) followed
// by the fixed ".localhost" suffix. The value is interpolated unescaped
// into the generated nginx server_name directive, so anything outside this
// set (space, {, }, ;, quotes, ...) is rejected.
//
// Exactly one label is enforced: the Nginx container's TLS certificate is a
// single wildcard for *.localhost, so a value like "foo.bar.localhost"
// would not match it.
var ValidAppURL = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.localhost$`)

// BehatHostSuffix is appended to an app's lowercased folder name to form
// the host name of its Behat test site. It stays outside ".localhost":
// libcurl and Chrome resolve every *.localhost name to the loopback address
// without asking DNS, so such a name could never reach the Nginx container
// from inside another container.
const BehatHostSuffix = "-behat.test"

// validBehatFolder matches the lowercased folder names that, followed by
// "-behat", form a valid DNS label: letters, digits and hyphens only (no
// underscore) and at most 57 characters, so the label stays within 63.
var validBehatFolder = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,56}$`)

// BehatHostFor returns the Behat test site's host name for an app folder,
// and false when the folder cannot form a valid host name.
func BehatHostFor(folder string) (string, bool) {
	lower := strings.ToLower(folder)
	if !validBehatFolder.MatchString(lower) {
		return "", false
	}
	return lower + BehatHostSuffix, true
}

// BehatHost returns the host name of app's Behat test site, and false when
// app has none: it is not a Moodle app, its Behat option is off, or its
// folder cannot form a valid host name.
func BehatHost(app config.AppContainer) (string, bool) {
	if app.Type != config.AppTypeMoodle || !app.Behat {
		return "", false
	}
	return BehatHostFor(app.Folder)
}

// xdebugModes are the xdebug.mode values an app can choose; "" is off.
var xdebugModes = []string{"", "debug", "develop,debug", "coverage"}

// ValidXdebugMode reports whether mode is one of xdebugModes.
func ValidXdebugMode(mode string) bool {
	return slices.Contains(xdebugModes, mode)
}

// ValidPHPMemoryLimit matches PHP's ini shorthand for memory_limit: a
// plain integer (bytes), optionally suffixed with K/M/G (case-insensitive),
// or "-1" for "no limit". The value is written verbatim into a
// bind-mounted php.ini snippet (WritePHPOverrides), so anything
// outside this set is rejected.
var ValidPHPMemoryLimit = regexp.MustCompile(`^(-1|[0-9]+[KMGkmg]?)$`)

// ValidAppType reports whether t is one of the 5 known config.AppType*
// values. CreateApp's switch and buildAppServerBlock both treat any
// unrecognized Type as PHP-family in their default case, so callers use
// this to reject an unknown Type before it creates the wrong kind of
// container.
func ValidAppType(t string) bool {
	switch t {
	case config.AppTypeMoodle, config.AppTypePHP, config.AppTypeGeneric, config.AppTypeNode, config.AppTypePHPNode:
		return true
	default:
		return false
	}
}
