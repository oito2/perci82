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
	"errors"
	"io"
	"testing"
	"time"
)

// startedEvent returns the data of rec's "action-start" event.
func startedEvent(t *testing.T, rec *recorder) map[string]any {
	t.Helper()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.events) == 0 || rec.events[0].name != "action-start" {
		t.Fatalf("first event = %+v, want action-start", rec.events)
	}
	return rec.events[0].data.(map[string]any)
}

// A cancellable action is announced as such, CancelAction stops it, and
// it ends reported as cancelled.
func TestRunCancellable_CancelAction(t *testing.T) {
	b, rec := newTestBase(t)
	started := make(chan struct{})
	if err := b.runCancellable(func(ctx context.Context, _ io.Writer) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if got := startedEvent(t, rec)["cancellable"]; got != true {
		t.Errorf("action-start cancellable = %v, want true", got)
	}
	if err := cancelAction(); err != nil {
		t.Fatalf("CancelAction: %v", err)
	}
	_, done := rec.wait(t)
	if done["ok"] != false || done["cancelled"] != true {
		t.Errorf("action-done = %v, want a cancelled failure", done)
	}
	if done["error"] != errActionCancelled.Error() {
		t.Errorf("error = %v, want %q", done["error"], errActionCancelled.Error())
	}
	<-runGoroutines.wait()
	if err := cancelAction(); !errors.Is(err, errNotCancellable) {
		t.Errorf("CancelAction with nothing running = %v, want errNotCancellable", err)
	}
}

// An ordinary action is not cancellable: CancelAction refuses and the
// action goes on.
func TestRunAction_NotCancellable(t *testing.T) {
	b, rec := newTestBase(t)
	release := make(chan struct{})
	started := make(chan struct{})
	if err := b.runAction(func(io.Writer) error {
		close(started)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if got := startedEvent(t, rec)["cancellable"]; got != false {
		t.Errorf("action-start cancellable = %v, want false", got)
	}
	if err := cancelAction(); !errors.Is(err, errNotCancellable) {
		t.Errorf("CancelAction = %v, want errNotCancellable", err)
	}
	close(release)
	if _, done := rec.wait(t); done["ok"] != true || done["cancelled"] != false {
		t.Errorf("action-done = %v, want success", done)
	}
	<-runGoroutines.wait()
}

// After commitAction the action can no longer be cancelled, and the
// frontend is told so.
func TestCommitAction_EndsCancellation(t *testing.T) {
	b, rec := newTestBase(t)
	committed := make(chan error, 1)
	release := make(chan struct{})
	if err := b.runCancellable(func(ctx context.Context, _ io.Writer) error {
		committed <- b.commitAction(ctx)
		<-release
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if err := <-committed; err != nil {
		t.Fatalf("commitAction: %v", err)
	}
	if err := cancelAction(); !errors.Is(err, errNotCancellable) {
		t.Errorf("CancelAction after commit = %v, want errNotCancellable", err)
	}
	close(release)
	if _, done := rec.wait(t); done["ok"] != true {
		t.Errorf("action-done = %v, want success", done)
	}
	<-runGoroutines.wait()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	found := false
	for _, e := range rec.events {
		if e.name == "action-cancellable" && e.data.(map[string]any)["cancellable"] == false {
			found = true
		}
	}
	if !found {
		t.Error("no action-cancellable event with cancellable false")
	}
}

// commitAction on a context already cancelled reports the cancellation.
func TestCommitAction_AlreadyCancelled(t *testing.T) {
	b, _ := newTestBase(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := b.commitAction(ctx); !errors.Is(err, errActionCancelled) {
		t.Errorf("commitAction = %v, want errActionCancelled", err)
	}
}

// waitActions cancels a cancellable action and returns once it ended.
func TestWaitActions_CancelsAndWaits(t *testing.T) {
	b, rec := newTestBase(t)
	started := make(chan struct{})
	if err := b.runCancellable(func(ctx context.Context, _ io.Writer) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if !waitActions(5 * time.Second) {
		t.Fatal("waitActions timed out")
	}
	if _, done := rec.wait(t); done["cancelled"] != true {
		t.Errorf("action-done = %v, want cancelled", done)
	}
}

// waitActions gives up after its timeout on an action that can't be
// cancelled.
func TestWaitActions_Timeout(t *testing.T) {
	b, rec := newTestBase(t)
	release := make(chan struct{})
	started := make(chan struct{})
	if err := b.runAction(func(io.Writer) error {
		close(started)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if waitActions(50 * time.Millisecond) {
		t.Error("waitActions reported an uncancellable action as ended")
	}
	close(release)
	rec.wait(t)
	<-runGoroutines.wait()
}

// Once the application shuts down, no event is emitted any more.
func TestEmit_SilentDuringShutdown(t *testing.T) {
	b, rec := newTestBase(t)
	shuttingDown.Store(true)
	t.Cleanup(func() { shuttingDown.Store(false) })
	b.emit("log-line", map[string]any{"text": "x"})
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.events) != 0 {
		t.Errorf("events emitted during shutdown: %+v", rec.events)
	}
}
