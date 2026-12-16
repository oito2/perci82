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

// Package notify shows desktop notifications through the session bus's
// org.freedesktop.Notifications service.
package notify

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	service = "org.freedesktop.Notifications"
	path    = dbus.ObjectPath("/org/freedesktop/Notifications")
	timeout = 5 * time.Second
)

// Send shows a notification from appName with summary and body; icon is a
// themed icon name ("" for none). It fails when the desktop has no
// notification server.
func Send(ctx context.Context, appName, icon, summary, body string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// Notify(app_name, replaces_id, app_icon, summary, body, actions,
	// hints, expire_timeout): a new notification, no actions or hints,
	// expiring after the server's default time.
	return callNotify(ctx, appName, uint32(0), icon, summary, body, []string{}, map[string]dbus.Variant{}, int32(-1))
}

// callNotify calls the notification service's Notify method with args on
// the session bus; tests replace it.
var callNotify = func(ctx context.Context, args ...any) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect to the session bus: %w", err)
	}
	defer func() { _ = conn.Close() }()
	call := conn.Object(service, path).CallWithContext(ctx, service+".Notify", 0, args...)
	if call.Err != nil {
		return fmt.Errorf("send the notification: %w", call.Err)
	}
	return nil
}
