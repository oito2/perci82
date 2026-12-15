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
	"slices"
	"sync"
	"time"

	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/pending"
)

// PendingGroup is one kind of pending update, as shown by Atualizar SO &
// Apps: its title and one "name version" line per update.
type PendingGroup struct {
	Kind   string   `json:"kind"`
	Title  string   `json:"title"`
	Items  []string `json:"items"`
	Failed bool     `json:"failed"`
}

// PendingInfo is the result of a check for pending updates. ListsNote
// says, on apt systems, when the package lists were last refreshed.
type PendingInfo struct {
	Total     int            `json:"total"`
	Groups    []PendingGroup `json:"groups"`
	ListsNote string         `json:"listsNote,omitempty"`
}

// pendingTTL is how long a check is reused before tools are asked again.
const pendingTTL = 10 * time.Minute

// pendingCache keeps the last check, shared by Visão Geral, Atualizar and
// the tray. checkPending replaces the check in tests.
var (
	pendingMu    sync.Mutex
	pendingAt    time.Time
	pendingLast  pending.Result
	checkPending = pending.Check
	timeNow      = time.Now
)

// pendingUpdates returns the last check while it is younger than
// pendingTTL, or a new one; force always checks again.
func pendingUpdates(ctx context.Context, l *serviceBase, force bool) pending.Result {
	pendingMu.Lock()
	defer pendingMu.Unlock()
	if !force && !pendingAt.IsZero() && timeNow().Sub(pendingAt) < pendingTTL {
		return pendingLast
	}
	pendingLast = checkPending(ctx, l.exe)
	pendingAt = timeNow()
	return pendingLast
}

// forgetPending drops the cached check, after something changed what is
// pending (an update, an install).
func forgetPending() {
	pendingMu.Lock()
	pendingAt = time.Time{}
	pendingMu.Unlock()
}

// GetPendingUpdates lists the updates waiting for the system, without a
// password; force asks the tools again instead of reusing a check made in
// the last 10 minutes.
func (l *LinuxService) GetPendingUpdates(force bool) PendingInfo {
	return pendingInfo(pendingUpdates(context.Background(), &l.serviceBase, force))
}

// GetPendingCount is the number of pending updates for Visão Geral,
// reusing a recent check.
func (h *SystemHomeService) GetPendingCount() int {
	return pendingUpdates(context.Background(), &h.serviceBase, false).Total()
}

// pendingTitles maps each kind of pending update to the message key of its
// title.
var pendingTitles = map[string]string{
	pending.KindPackages:      "pending.kind.packages",
	pending.KindSnap:          "pending.kind.snap",
	pending.KindFlatpakSystem: "pending.kind.flatpak-system",
	pending.KindFlatpakUser:   "pending.kind.flatpak-user",
}

// pendingInfo turns a pending.Result into its display texts.
func pendingInfo(r pending.Result) PendingInfo {
	info := PendingInfo{Total: r.Total(), Groups: []PendingGroup{}}
	for _, g := range r.Groups {
		pg := PendingGroup{Kind: g.Kind, Title: i18n.Tr(pendingTitles[g.Kind], nil), Failed: g.Failed, Items: []string{}}
		for _, u := range g.Updates {
			line := u.Name
			if u.Version != "" {
				line += " " + u.Version
			}
			pg.Items = append(pg.Items, line)
		}
		info.Groups = append(info.Groups, pg)
	}
	if !r.ListsTime.IsZero() {
		info.ListsNote = i18n.Tr("pending.listsNote", i18n.Args{"date": r.ListsTime.Local().Format("2006-01-02 15:04")})
	}
	return info
}

// flatpakAppUpdates returns the IDs of the installed Flatpak applications
// with an update waiting; replaced in tests.
var flatpakAppUpdates = pending.FlatpakApps

// GetFlatpakUpdates lists, sorted, the IDs of the installed Flatpak
// applications that have an update waiting.
func (l *LinuxService) GetFlatpakUpdates() []string {
	ids := []string{}
	for id := range flatpakAppUpdates(context.Background(), l.exe) {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
