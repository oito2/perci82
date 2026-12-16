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

package apps

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/oito2/perci82/internal/executor"
)

// validID matches a Flatpak application ID: three or more dot-separated
// parts of letters, digits, "_" and "-", the first not starting with a
// digit.
var validID = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+){2,}$`)

// ValidID reports whether id is a well-formed Flatpak application ID of at
// most 255 characters.
func ValidID(id string) bool {
	return len(id) <= 255 && validID.MatchString(id)
}

// Found is one application of a Flathub search.
type Found struct {
	ID      string
	Name    string
	Summary string
}

// maxResults caps the applications a search returns.
const maxResults = 50

// appstream guards the refresh of the Flathub catalog: done is true once a
// refresh succeeded, after which it is not run again in this run of the
// application. A failed refresh is tried again by the next search.
var appstream struct {
	sync.Mutex
	done bool
}

// appstreamTimeout bounds one refresh of the Flathub catalog.
const appstreamTimeout = 2 * time.Minute

// Search looks query up in the Flathub catalog Flatpak keeps on disk and
// returns at most 50 applications. A search that finds nothing refreshes
// the catalog, until one refresh succeeds, and tries again. query must have 2 to 80
// characters and no line break.
func Search(ctx context.Context, exe *executor.Executor, query string) ([]Found, error) {
	query = strings.TrimSpace(query)
	if n := utf8.RuneCountInString(query); n < 2 || n > 80 || strings.ContainsAny(query, "\r\n") {
		return nil, fmt.Errorf("invalid search %q", query)
	}
	if !exe.CommandAvailable(ctx, "flatpak") {
		return nil, fmt.Errorf("flatpak is not installed")
	}
	found, err := search(ctx, exe, query)
	if err != nil || len(found) > 0 {
		return found, err
	}
	if !refreshAppstream(ctx, exe) {
		return found, nil
	}
	return search(ctx, exe, query)
}

// refreshAppstream refreshes the Flathub catalog, within appstreamTimeout,
// unless a refresh already succeeded; it reports whether it ran one that
// succeeded.
func refreshAppstream(ctx context.Context, exe *executor.Executor) bool {
	appstream.Lock()
	defer appstream.Unlock()
	if appstream.done {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, appstreamTimeout)
	defer cancel()
	if err := exe.Run(ctx, executor.Options{Env: []string{"TERM=dumb"}}, "flatpak", "update", "--appstream", "--noninteractive"); err != nil {
		return false
	}
	appstream.done = true
	return true
}

// search runs one `flatpak search` and keeps the Flathub applications.
func search(ctx context.Context, exe *executor.Executor, query string) ([]Found, error) {
	out, err := exe.Output(ctx, executor.Options{Env: []string{"LC_ALL=C"}},
		"flatpak", "search", "--columns=application,name,description,remotes", "--", query)
	if err != nil {
		return nil, fmt.Errorf("flatpak search: %w", err)
	}
	return parseSearch(out), nil
}

// parseSearch reads `flatpak search --columns=application,name,
// description,remotes`: tab-separated lines, of which only the valid IDs
// offered by Flathub are kept, once each.
func parseSearch(out string) []Found {
	var found []Found
	for _, line := range strings.Split(out, "\n") {
		cols := strings.Split(line, "\t")
		if len(cols) < 4 {
			continue
		}
		id := strings.TrimSpace(cols[0])
		if !ValidID(id) || !slices.Contains(strings.Split(strings.TrimSpace(cols[3]), ","), "flathub") {
			continue
		}
		if slices.ContainsFunc(found, func(f Found) bool { return f.ID == id }) {
			continue
		}
		found = append(found, Found{ID: id, Name: strings.TrimSpace(cols[1]), Summary: strings.TrimSpace(cols[2])})
		if len(found) == maxResults {
			break
		}
	}
	return found
}

// Installed is an installed Flatpak application outside Catalogue.
type Installed struct {
	ID   string
	Name string
}

// InstalledApps lists the Flatpak applications installed in either scope,
// sorted by name, once each.
func InstalledApps(ctx context.Context, exe *executor.Executor) []Installed {
	var out []Installed
	for _, scope := range []string{"--system", "--user"} {
		list, err := exe.Output(ctx, executor.Options{}, "flatpak", "list", scope, "--app", "--columns=application,name")
		if err != nil {
			continue
		}
		out = parseInstalled(list, out)
	}
	slices.SortFunc(out, func(a, b Installed) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// parseInstalled appends to out the applications of a "flatpak list
// --columns=application,name" output that have a valid ID and aren't in out
// yet; an application without a name is named by its ID.
func parseInstalled(list string, out []Installed) []Installed {
	for _, line := range strings.Split(list, "\n") {
		id, name, _ := strings.Cut(line, "\t")
		id = strings.TrimSpace(id)
		if !ValidID(id) || slices.ContainsFunc(out, func(i Installed) bool { return i.ID == id }) {
			continue
		}
		if name = strings.TrimSpace(name); name == "" {
			name = id
		}
		out = append(out, Installed{ID: id, Name: name})
	}
	return out
}
