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

package notify

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
)

// fakeNotify replaces callNotify for the test, recording the arguments
// and the context's deadline, and returning err.
func fakeNotify(t *testing.T, err error) *[]any {
	t.Helper()
	var got []any
	orig := callNotify
	callNotify = func(ctx context.Context, args ...any) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("Notify called without a deadline")
		}
		got = args
		return err
	}
	t.Cleanup(func() { callNotify = orig })
	return &got
}

// Send passes the notification's fields to Notify in the order and types
// the org.freedesktop.Notifications specification sets.
func TestSend_NotifyArguments(t *testing.T) {
	got := fakeNotify(t, nil)
	if err := Send(t.Context(), "Perci82 System", "perci82-system", "Updates", "3 pending"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	want := []any{"Perci82 System", uint32(0), "perci82-system", "Updates", "3 pending",
		[]string{}, map[string]dbus.Variant{}, int32(-1)}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("Notify args = %#v, want %#v", *got, want)
	}
}

// A failed call is returned to the caller.
func TestSend_ReturnsTheCallError(t *testing.T) {
	boom := errors.New("no notification server")
	fakeNotify(t, boom)
	if err := Send(t.Context(), "a", "", "s", "b"); !errors.Is(err, boom) {
		t.Errorf("Send = %v, want %v", err, boom)
	}
}
