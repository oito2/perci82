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
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/notify"
	"github.com/oito2/perci82/internal/statusnotifier"
	"github.com/oito2/perci82/internal/system/pending"
	"github.com/oito2/perci82/packaging"
)

// Perci82 System's watch for updates: the first check runs a few minutes
// after the tray appears, then every six hours while it stays on.
// Variables so tests can shorten them.
var (
	updateWatchFirst    = 2 * time.Minute
	updateWatchInterval = 6 * time.Hour
	sendNotification    = notify.Send
)

// notified remembers the pending updates already announced, so the same
// ones aren't announced again.
var (
	notifiedMu  sync.Mutex
	notifiedKey string
)

// systemTrayMenu returns Perci82 System's tray menu, labeled in locale:
// Abrir Aplicativo, Verificar atualizações (checks now and always answers
// with a notification) and Sair.
func (t *TrayService) systemTrayMenu(locale string) []statusnotifier.MenuItem {
	return []statusnotifier.MenuItem{
		{Label: i18n.T(locale, "tray.open", nil), OnClick: func() {
			application.InvokeAsync(t.FocusMainWindow)
		}},
		{Separator: true},
		{Label: i18n.T(locale, "tray.checkUpdates", nil), OnClick: t.checkUpdatesNow},
		{Separator: true},
		{Label: i18n.T(locale, "tray.quit", nil), OnClick: func() {
			application.InvokeAsync(func() {
				if t.quitBlocked() {
					return
				}
				t.wailsApp.Quit()
			})
		}},
	}
}

// checkingUpdates is true while a check started from the tray menu runs.
var checkingUpdates atomic.Bool

// trayCheckTimeout bounds a check started from the tray menu.
const trayCheckTimeout = 10 * time.Minute

// checkUpdatesNow checks for pending updates in the background and always
// answers with a notification. A click while a check from the menu still
// runs is ignored, so clicks never queue up checks.
func (t *TrayService) checkUpdatesNow() {
	if !checkingUpdates.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer checkingUpdates.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), trayCheckTimeout)
		defer cancel()
		t.notifyPending(ctx, true)
	}()
}

// watchUpdates checks for pending updates after updateWatchFirst and then
// every updateWatchInterval, until ctx ends.
func (t *TrayService) watchUpdates(ctx context.Context) {
	timer := time.NewTimer(updateWatchFirst)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		t.notifyPending(ctx, false)
		timer.Reset(updateWatchInterval)
	}
}

// notifyPending checks for pending updates and announces them with a
// desktop notification, unless the same updates were already announced.
// always announces the result in any case, "up to date" included.
func (t *TrayService) notifyPending(ctx context.Context, always bool) {
	r := pendingUpdates(ctx, &t.serviceBase, true)
	if ctx.Err() != nil {
		return
	}
	key := pendingKey(r)
	notifiedMu.Lock()
	seen := key == notifiedKey
	notifiedKey = key
	notifiedMu.Unlock()

	locale := trayLocale(t.app)
	title, body := i18n.T(locale, "tray.updatesTitle", nil), ""
	switch {
	case r.Total() > 0 && (always || !seen):
		body = i18n.T(locale, "tray.updatesBody", i18n.Args{"count": r.Total()})
	case r.Total() == 0 && always:
		body = i18n.T(locale, "tray.upToDate", nil)
	default:
		return
	}
	_ = sendNotification(ctx, "Perci82 System", packaging.IconName(packaging.AppSystem), title, body)
}

// pendingKey identifies a set of pending updates: every name and version,
// sorted; "" when there is none.
func pendingKey(r pending.Result) string {
	var parts []string
	for _, g := range r.Groups {
		for _, u := range g.Updates {
			parts = append(parts, g.Kind+":"+u.Name+"="+u.Version)
		}
	}
	slices.Sort(parts)
	return strings.Join(parts, "\n")
}
