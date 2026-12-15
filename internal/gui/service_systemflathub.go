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
	"context"
	"fmt"
	"io"

	"github.com/oito2/perci82/internal/system/apps"
)

// FlathubApp is one application of the Flathub search or of the other
// installed Flatpaks in the Flatpaks screen.
type FlathubApp struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Summary   string `json:"summary,omitempty"`
	Installed bool   `json:"installed"`
}

// searchFlathub and otherFlatpaks are replaced in tests.
var (
	searchFlathub = apps.Search
	otherFlatpaks = apps.OtherInstalled
)

// SearchFlathub looks query up in the Flathub catalog (2 to 80
// characters) and marks the applications already installed.
func (l *LinuxService) SearchFlathub(query string) ([]FlathubApp, error) {
	ctx := context.Background()
	found, err := searchFlathub(ctx, l.exe, query)
	if err != nil {
		return nil, err
	}
	installed := apps.InstalledIDs(ctx, l.exe)
	out := make([]FlathubApp, 0, len(found))
	for _, f := range found {
		out = append(out, FlathubApp{ID: f.ID, Name: f.Name, Summary: f.Summary, Installed: installed[f.ID]})
	}
	return out, nil
}

// GetOtherFlatpaks lists the installed Flatpak applications that aren't
// in the screen's fixed list.
func (l *LinuxService) GetOtherFlatpaks() []FlathubApp {
	out := []FlathubApp{}
	for _, a := range otherFlatpaks(context.Background(), l.exe) {
		out = append(out, FlathubApp{ID: a.ID, Name: a.Name, Installed: true})
	}
	return out
}

// InstallFlatpak installs the Flathub application id in the configured
// scope.
func (l *LinuxService) InstallFlatpak(id string) error {
	return l.applyFlatpak([]string{id}, nil, id)
}

// RemoveFlatpak uninstalls the Flatpak application id from the scope it
// is installed in.
func (l *LinuxService) RemoveFlatpak(id string) error {
	return l.applyFlatpak(nil, []string{id}, id)
}

// applyFlatpak validates id and runs apps.Apply as an action; the cached
// check of pending updates is dropped afterwards.
func (l *LinuxService) applyFlatpak(toInstall, toRemove []string, id string) error {
	if !apps.ValidID(id) {
		return fmt.Errorf("invalid Flatpak ID %q", id)
	}
	return l.runAction(func(stdout io.Writer) error {
		defer forgetPending()
		return apps.Apply(context.Background(), l.exe, stdout, toInstall, toRemove)
	})
}
