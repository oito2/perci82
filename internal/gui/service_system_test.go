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
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/cleanup"
	"github.com/oito2/perci82/internal/system/health"
	"github.com/oito2/perci82/internal/system/pending"
)

func TestHealthInfo(t *testing.T) {
	i18n.SetLocale(i18n.PtBR)
	info := healthInfo(health.Report{
		Disks:          []health.Disk{{Path: "/", Total: 100 << 30, Free: 2 << 30}},
		Memory:         health.Memory{Total: 16 << 30, Available: 8 << 30},
		Uptime:         26 * time.Hour,
		Reboot:         true,
		RebootPackages: []string{"linux-base"},
	})
	if len(info.Disks) != 1 || !info.Disks[0].Low || !strings.Contains(info.Disks[0].Text, "2.0 GiB livres de 100.0 GiB (2%)") {
		t.Errorf("disks = %+v", info.Disks)
	}
	if info.Swap != "Sem swap" || info.Uptime != "1 d e 2 h" || !info.Reboot || !strings.Contains(info.RebootDetail, "linux-base") {
		t.Errorf("info = %+v", info)
	}
	if got := uptimeText(90 * time.Minute); got != "1 h e 30 min" {
		t.Errorf("uptimeText = %q", got)
	}
}

// fakePending replaces the check for pending updates, counting its calls,
// and starts with no cached check.
func fakePending(t *testing.T, r pending.Result) *int {
	t.Helper()
	calls := 0
	var mu sync.Mutex
	old := checkPending
	checkPending = func(context.Context, *executor.Executor) pending.Result {
		mu.Lock()
		calls++
		mu.Unlock()
		return r
	}
	forgetPending()
	t.Cleanup(func() { checkPending = old; forgetPending() })
	return &calls
}

// A check is reused for ten minutes unless forced or forgotten.
func TestPendingCache(t *testing.T) {
	i18n.SetLocale(i18n.PtBR)
	calls := fakePending(t, pending.Result{Groups: []pending.Group{
		{Kind: pending.KindPackages, Updates: []pending.Update{{Name: "firefox", Version: "130.0"}}},
		{Kind: pending.KindSnap, Failed: true},
	}, ListsTime: time.Date(2026, 12, 15, 9, 30, 0, 0, time.Local)})
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.Local)
	oldNow := timeNow
	timeNow = func() time.Time { return now }
	t.Cleanup(func() { timeNow = oldNow })

	l := &LinuxService{}
	info := l.GetPendingUpdates(false)
	if info.Total != 1 || info.Groups[0].Title != "Pacotes do sistema" || !slices.Equal(info.Groups[0].Items, []string{"firefox 130.0"}) || !info.Groups[1].Failed {
		t.Errorf("info = %+v", info)
	}
	if !strings.Contains(info.ListsNote, "2026-12-15 09:30") {
		t.Errorf("ListsNote = %q", info.ListsNote)
	}
	if (&SystemHomeService{}).GetPendingCount() != 1 || *calls != 1 {
		t.Errorf("cached check not reused: %d calls", *calls)
	}
	l.GetPendingUpdates(true)
	now = now.Add(11 * time.Minute)
	l.GetPendingUpdates(false)
	forgetPending()
	l.GetPendingUpdates(false)
	if *calls != 4 {
		t.Errorf("calls = %d, want 4", *calls)
	}
}

func TestGetCleanupItems(t *testing.T) {
	i18n.SetLocale(i18n.PtBR)
	old := scanCleanup
	t.Cleanup(func() { scanCleanup = old })
	scanCleanup = func(context.Context, *executor.Executor) []cleanup.Item {
		return []cleanup.Item{
			{ID: cleanup.PackageCache, Size: 2048, Available: true},
			{ID: cleanup.FlatpakUnused, Size: -1, Available: true},
			{ID: cleanup.Trash, Size: 0},
		}
	}
	got := (&LinuxService{}).GetCleanupItems()
	var sizes []string
	for _, it := range got {
		sizes = append(sizes, it.SizeText)
	}
	if !slices.Equal(sizes, []string{"2.0 KiB", "tamanho desconhecido", "não disponível neste sistema"}) || got[0].Label != "Pacotes baixados" {
		t.Errorf("items = %+v", got)
	}
}

// An invalid Flatpak ID is refused before any action starts.
func TestFlatpakRefusesInvalidID(t *testing.T) {
	isolateActions(t)
	b, rec := newTestBase(t)
	l := &LinuxService{*b}
	for _, id := range []string{"--system", "org.gnome", "a b.c.d"} {
		if err := l.InstallFlatpak(id); err == nil {
			t.Errorf("InstallFlatpak(%q) accepted", id)
		}
		if err := l.RemoveFlatpak(id); err == nil {
			t.Errorf("RemoveFlatpak(%q) accepted", id)
		}
	}
	if len(rec.names()) != 0 {
		t.Errorf("events = %v", rec.names())
	}
}

// Perci82 System's tray is its own setting with its own autostart entry,
// and leaves Perci82 Dev's alone.
func TestSystemTraySetting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config.SetApp(config.AppSystem)
	t.Cleanup(func() { config.SetApp("") })
	tray, _ := newTestTray()
	tray.app = config.AppSystem

	if err := writeAutostartDesktopFile(config.AppSystem); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(home, ".config", "autostart", systemAutostartFileName))
	if err != nil || !strings.Contains(string(data), "Name=Perci82 System") {
		t.Fatalf("autostart = %q, %v", data, err)
	}
	if err := tray.SetTrayEnabled(false); err != nil {
		t.Fatalf("SetTrayEnabled(false): %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "autostart", systemAutostartFileName)); !os.IsNotExist(err) {
		t.Error("System autostart entry should be gone")
	}
	if err := config.Update(func(c *config.Config) error { c.SystemTrayEnabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !tray.GetTrayEnabled() || cfg.TrayEnabled {
		t.Errorf("System tray = %v, Dev tray = %v", tray.GetTrayEnabled(), cfg.TrayEnabled)
	}
	tray.tray = &fakeTrayIcon{}
	if cancel, hide := tray.mainCloseDecision(); !cancel || !hide {
		t.Errorf("tray on: cancel=%v hide=%v", cancel, hide)
	}
}

// The same pending updates are announced once; asking always answers.
func TestNotifyPending(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	result := pending.Result{Groups: []pending.Group{{Kind: pending.KindPackages, Updates: []pending.Update{{Name: "a", Version: "1"}}}}}
	fakePending(t, result)
	var bodies []string
	old := sendNotification
	t.Cleanup(func() { sendNotification = old })
	sendNotification = func(_ context.Context, _, _, _, body string) error {
		bodies = append(bodies, body)
		return nil
	}
	notifiedMu.Lock()
	notifiedKey = ""
	notifiedMu.Unlock()
	tray := &TrayService{app: config.AppSystem}

	tray.notifyPending(context.Background(), false)
	tray.notifyPending(context.Background(), false)
	tray.notifyPending(context.Background(), true)
	fakePending(t, pending.Result{})
	tray.notifyPending(context.Background(), false)
	tray.notifyPending(context.Background(), true)
	if len(bodies) != 3 || !strings.Contains(bodies[0], "1") || bodies[2] == bodies[0] {
		t.Errorf("notifications = %q", bodies)
	}
}

// Clicks on "Check for updates" while a check from the menu runs are
// ignored; once it ends, the next click checks again.
func TestCheckUpdatesNow_CoalescesClicks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	release := make(chan struct{})
	var calls atomic.Int32
	old := checkPending
	checkPending = func(context.Context, *executor.Executor) pending.Result {
		calls.Add(1)
		<-release
		return pending.Result{}
	}
	forgetPending()
	t.Cleanup(func() { checkPending = old; forgetPending() })
	sent := make(chan string, 4)
	oldSend := sendNotification
	t.Cleanup(func() { sendNotification = oldSend })
	sendNotification = func(_ context.Context, _, _, _, body string) error {
		sent <- body
		return nil
	}
	waitIdle := func() {
		t.Helper()
		select {
		case <-sent:
		case <-time.After(5 * time.Second):
			t.Fatal("no notification")
		}
		for checkingUpdates.Load() {
			runtime.Gosched()
		}
	}
	tray := &TrayService{app: config.AppSystem}

	tray.checkUpdatesNow()
	tray.checkUpdatesNow()
	tray.checkUpdatesNow()
	close(release)
	waitIdle()
	if n := calls.Load(); n != 1 {
		t.Errorf("checks = %d, want 1", n)
	}
	tray.checkUpdatesNow()
	waitIdle()
	if n := calls.Load(); n != 2 {
		t.Errorf("checks after the first ended = %d, want 2", n)
	}
}

// Cleaning up and applying the Flatpak catalogue drop the cached check of
// pending updates.
func TestCleanupAndFlatpakApps_ForgetPending(t *testing.T) {
	isolateActions(t)
	calls := fakePending(t, pending.Result{})
	home := &SystemHomeService{}
	home.GetPendingCount()

	b, rec := newTestBase(t)
	l := &LinuxService{*b}
	if err := l.RunCleanup([]string{"unknown"}); err != nil {
		t.Fatal(err)
	}
	rec.wait(t)
	home.GetPendingCount()
	if *calls != 2 {
		t.Errorf("after RunCleanup: checks = %d, want 2", *calls)
	}

	if err := l.flatpakAppsChecklist().apply(io.Discard, nil, nil); err != nil {
		t.Fatal(err)
	}
	home.GetPendingCount()
	if *calls != 3 {
		t.Errorf("after the Flatpak apps: checks = %d, want 3", *calls)
	}
}
