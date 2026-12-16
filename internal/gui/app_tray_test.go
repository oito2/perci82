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
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	managerai "github.com/oito2/perci82/internal/manager/ai"
	"github.com/oito2/perci82/internal/manager/gitaccount"
	"github.com/oito2/perci82/internal/selfupdate"
	"github.com/oito2/perci82/internal/statusnotifier"
)

// TestWriteAutostartDesktopFile writes the XDG autostart .desktop entry,
// checks it has the fields a hidden-on-login autostart entry needs
// (NoDisplay, Exec), then removes it and confirms it's gone.
func TestWriteAutostartDesktopFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := writeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatalf("writeAutostartDesktopFile: %v", err)
	}

	path := filepath.Join(home, ".config", "autostart", autostartFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ler arquivo gerado: %v", err)
	}
	content := string(data)
	if !strings.HasPrefix(content, "[Desktop Entry]") {
		t.Error("arquivo .desktop malformado — deveria começar com [Desktop Entry]")
	}
	if !strings.Contains(content, "NoDisplay=true") {
		t.Error("autostart deve ter NoDisplay=true (não deve aparecer no menu de apps, só rodar oculto no login)")
	}
	if !strings.Contains(content, "Exec=") {
		t.Error("arquivo .desktop sem linha Exec=")
	}

	if err := removeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatalf("removeAutostartDesktopFile: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("arquivo deveria ter sido removido")
	}
}

func TestRemoveAutostartDesktopFile_NeverEnabled(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := removeAutostartDesktopFile(config.AppDev); err != nil {
		t.Errorf("remover um autostart que nunca existiu não deveria ser erro: %v", err)
	}
}

// TestOpenCompactWindow_UnknownTab confirms that openCompactWindow silently
// ignores an unknown tab (compactTabs[tab] == false) instead of creating a
// window — doesn't depend on any real Wails window/app, it only exercises
// the early return that happens before any Wails API call.
func TestOpenCompactWindow_UnknownTab(t *testing.T) {
	a := &TrayService{}
	// Must not try to use a.wailsApp (nil) for an invalid tab — doing so
	// would panic (nil pointer dereference) instead of simply returning.
	a.openCompactWindow("aba-que-nao-existe")
	if a.compactWindow != nil {
		t.Error("openCompactWindow com aba inválida não deveria criar nenhuma janela")
	}
}

func TestDesktopExecQuote(t *testing.T) {
	cases := map[string]string{
		"/usr/local/bin/prci":  `"/usr/local/bin/prci"`,
		"/home/u/My Apps/prci": `"/home/u/My Apps/prci"`,
		`/opt/a"b`:             `"/opt/a\\"b"`,
		"/opt/$HOME/`x`":       "\"/opt/\\\\$HOME/\\\\`x\\\\`\"",
		`/opt/back\slash`:      `"/opt/back\\\\slash"`,
		"/opt/100%":            `"/opt/100%%"`,
	}
	for in, want := range cases {
		got, err := desktopExecQuote(in)
		if err != nil || got != want {
			t.Errorf("desktopExecQuote(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := desktopExecQuote("/opt/a\nb"); err == nil {
		t.Error("a newline can't be represented in a .desktop value and must be refused")
	}
}

// The autostart entry starts Perci hidden in the tray.
func TestWriteAutostartDesktopFile_StartsHidden(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := writeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatal(err)
	}
	path, _ := autostartDesktopPath(config.AppDev)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "Exec=") {
			if !strings.HasPrefix(line, `Exec="`) || !strings.HasSuffix(line, `" `+hiddenFlag) {
				t.Errorf("Exec line = %q, want a quoted binary followed by %s", line, hiddenFlag)
			}
			return
		}
	}
	t.Fatal("no Exec= line")
}

// TestHandleSecondInstance confirms that a second launch focuses the running
// instance's main window, except for the hidden autostart launch.
func TestHandleSecondInstance(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"/usr/local/bin/prci"}, true},
		{[]string{"/usr/local/bin/prci", "--other"}, true},
		{[]string{"/usr/local/bin/prci", hiddenFlag}, false},
		{[]string{hiddenFlag}, true},
		{nil, true},
	}
	for _, c := range cases {
		focused := false
		handleSecondInstance(c.args, func() { focused = true })
		if focused != c.want {
			t.Errorf("handleSecondInstance(%q): focused = %v, want %v", c.args, focused, c.want)
		}
	}
}

// TestLaunchedHidden confirms that hiddenFlag counts only after the
// program name and that empty arguments are accepted.
func TestLaunchedHidden(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{}, false},
		{[]string{hiddenFlag}, false},
		{[]string{"/usr/local/bin/prci", hiddenFlag}, true},
		{[]string{"/usr/local/bin/prci", "--other"}, false},
	}
	for _, c := range cases {
		if got := launchedHidden(c.args); got != c.want {
			t.Errorf("launchedHidden(%q) = %v, want %v", c.args, got, c.want)
		}
	}
}

// newTestTray returns a TrayService whose events are recorded.
func newTestTray() (*TrayService, *recorder) {
	rec := &recorder{done: make(chan struct{})}
	t := &TrayService{}
	t.emitFn = func(name string, data any) {
		rec.mu.Lock()
		rec.events = append(rec.events, recordedEvent{name, data})
		rec.mu.Unlock()
	}
	return t, rec
}

func (r *recorder) names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, e := range r.events {
		out = append(out, e.name)
	}
	return out
}

// Quitting is refused, and announced to the frontend, only while an action
// holds the action lock.
func TestQuitBlocked(t *testing.T) {
	tray, rec := newTestTray()
	if tray.quitBlocked() {
		t.Fatal("idle: quit must be allowed")
	}
	if len(rec.names()) != 0 {
		t.Errorf("idle: unexpected events %v", rec.names())
	}

	runMu.Lock()
	blocked := tray.quitBlocked()
	runMu.Unlock()
	if !blocked {
		t.Fatal("an action is running: quit must be refused")
	}
	if got := rec.names(); len(got) != 1 || got[0] != "quit-blocked" {
		t.Errorf("events = %v, want [quit-blocked]", got)
	}
	if !runMu.TryLock() {
		t.Fatal("quitBlocked left the action lock held")
	}
	runMu.Unlock()
}

// A quit that was decided on purpose (finished uninstall) is never refused,
// even though the uninstall itself still holds the action lock.
func TestQuitBlocked_AllowedWhenQuitting(t *testing.T) {
	quitAllowed.Store(true)
	defer quitAllowed.Store(false)
	tray, _ := newTestTray()
	runMu.Lock()
	defer runMu.Unlock()
	if tray.quitBlocked() {
		t.Error("quit must not be refused once it was allowed")
	}
}

// Closing the main window: hides into the tray when its icon is on a panel
// that shows it; cancels while an action runs; quits when idle otherwise.
func TestMainCloseDecision(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tray, rec := newTestTray()

	if cancel, hide := tray.mainCloseDecision(); cancel || hide {
		t.Errorf("idle, tray off: cancel=%v hide=%v, want both false", cancel, hide)
	}

	runMu.Lock()
	cancel, hide := tray.mainCloseDecision()
	runMu.Unlock()
	if !cancel || hide {
		t.Errorf("running, tray off: cancel=%v hide=%v, want cancel only", cancel, hide)
	}
	if got := rec.names(); len(got) != 1 || got[0] != "quit-blocked" {
		t.Errorf("events = %v, want [quit-blocked]", got)
	}

	tray.tray = &fakeTrayIcon{noHost: true}
	if cancel, hide := tray.mainCloseDecision(); cancel || hide {
		t.Errorf("icon without a panel: cancel=%v hide=%v, want both false", cancel, hide)
	}
	tray.tray = &fakeTrayIcon{}
	if cancel, hide := tray.mainCloseDecision(); !cancel || !hide {
		t.Errorf("tray on: cancel=%v hide=%v, want both true", cancel, hide)
	}
}

// Turning the tray on where no panel shows its icon is refused: the icon
// is removed and the setting stays off.
func TestSetTrayEnabled_RefusedWithoutHost(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	icon := &fakeTrayIcon{noHost: true}
	fakeTrayStart(t, icon, nil)
	tray, _ := newTestTray()
	err := tray.SetTrayEnabled(true)
	if err == nil || err.Error() != i18n.Tr("tray.noHost", nil) {
		t.Fatalf("SetTrayEnabled(true) = %v, want tray.noHost", err)
	}
	if !icon.closed || tray.tray != nil {
		t.Error("the icon was kept")
	}
	if tray.GetTrayEnabled() {
		t.Error("the setting was turned on")
	}
}

// The tray keeps the language setLanguage gave it instead of reading the
// config again.
func TestTrayLocale_KeptBySetLanguage(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tray, _ := newTestTray()
	tray.setLanguage("en")
	if err := config.Update(func(c *config.Config) error { c.Language = "pt-BR"; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := tray.currentLocale(); got != "en" {
		t.Errorf("currentLocale() = %q, want en", got)
	}
}

// Turning the tray off persists the setting and removes the autostart
// entry (no tray icon exists here).
func TestSetTrayEnabled_Off(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := config.Update(func(c *config.Config) error { c.TrayEnabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := writeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatal(err)
	}
	tray, _ := newTestTray()
	if err := tray.SetTrayEnabled(false); err != nil {
		t.Fatalf("SetTrayEnabled(false): %v", err)
	}
	if tray.GetTrayEnabled() {
		t.Error("TrayEnabled still true in config")
	}
	path, _ := autostartDesktopPath(config.AppDev)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("autostart entry should be gone")
	}
}

// fakeTrayIcon records whether it was closed; noHost makes it report no
// panel showing it.
type fakeTrayIcon struct{ closed, noHost bool }

func (f *fakeTrayIcon) HostRegistered() bool { return !f.noHost }

func (f *fakeTrayIcon) SetPixmap(statusnotifier.Pixmap)   {}
func (f *fakeTrayIcon) SetMenu([]statusnotifier.MenuItem) {}
func (f *fakeTrayIcon) Close() error                      { f.closed = true; return nil }

// fakeTrayStart replaces startTrayIcon for the test with one that returns
// icon, or err when err is set.
func fakeTrayStart(t *testing.T, icon *fakeTrayIcon, err error) {
	t.Helper()
	orig := startTrayIcon
	startTrayIcon = func(statusnotifier.Options) (trayIcon, error) {
		if err != nil {
			return nil, err
		}
		return icon, nil
	}
	t.Cleanup(func() { startTrayIcon = orig })
}

// Turning the tray on when the setting cannot be saved removes the icon
// it created and leaves no autostart entry.
func TestSetTrayEnabled_OnRollsBackWhenSavingFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".perci"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".perci", "config.yaml"), []byte("tray_enabled: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	icon := &fakeTrayIcon{}
	fakeTrayStart(t, icon, nil)
	tray, _ := newTestTray()

	if err := tray.SetTrayEnabled(true); err == nil {
		t.Fatal("SetTrayEnabled(true) succeeded with an unreadable config")
	}
	if !icon.closed {
		t.Error("tray icon not removed after the save failed")
	}
	if tray.tray != nil {
		t.Error("tray field still set after the save failed")
	}
	path, _ := autostartDesktopPath(config.AppDev)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("autostart entry written although the save failed")
	}
}

// When the icon cannot be shown, turning the tray on fails before the
// setting is saved.
func TestSetTrayEnabled_OnKeepsSettingWhenIconFails(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	fakeTrayStart(t, nil, errors.New("no session bus"))
	tray, _ := newTestTray()

	if err := tray.SetTrayEnabled(true); err == nil {
		t.Fatal("SetTrayEnabled(true) succeeded without an icon")
	}
	if tray.GetTrayEnabled() {
		t.Error("tray_enabled saved although the icon could not be shown")
	}
}

// Turning the tray on with a working icon saves the setting and keeps the
// icon.
func TestSetTrayEnabled_On(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	icon := &fakeTrayIcon{}
	fakeTrayStart(t, icon, nil)
	tray, _ := newTestTray()

	if err := tray.SetTrayEnabled(true); err != nil {
		t.Fatalf("SetTrayEnabled(true): %v", err)
	}
	if !tray.GetTrayEnabled() || icon.closed {
		t.Errorf("enabled=%v closed=%v, want true/false", tray.GetTrayEnabled(), icon.closed)
	}
}

// testPNG returns a size×size PNG.
func testPNG(t *testing.T, size int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, size, size))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The fallback pixmap follows the desktop's color scheme: the dark-desktop
// pictogram only when the scheme is "dark".
func TestTrayFallbackPixmapFollowsColorScheme(t *testing.T) {
	tray := &TrayService{trayPixmapLight: testPNG(t, 1), trayPixmapDark: testPNG(t, 2)}
	for _, tc := range []struct {
		scheme string
		width  int32
	}{
		{"", 1},
		{"dark", 2},
		{"light", 1},
	} {
		tray.setColorScheme(tc.scheme)
		p, ok := tray.fallbackPixmap()
		if !ok || p.Width != tc.width {
			t.Errorf("scheme %q: pixmap width %d (ok=%v), want %d", tc.scheme, p.Width, ok, tc.width)
		}
	}
	if _, ok := (&TrayService{}).fallbackPixmap(); ok {
		t.Error("got a pixmap without PNG data")
	}
}

// Each application looks up its own releases: System the system-v* tags,
// Dev the dev-v* tags.
func TestSelfUpdateInfo_PerApp(t *testing.T) {
	var apps []string
	prev := latestRelease
	latestRelease = func(_ context.Context, app string) (*selfupdate.Release, error) {
		apps = append(apps, app)
		if app == "dev" {
			return nil, errors.New("offline")
		}
		return &selfupdate.Release{App: app, Version: "v99.0.0"}, nil
	}
	t.Cleanup(func() { latestRelease = prev })

	sys := (&SystemHomeService{}).GetSelfUpdateInfo()
	if sys.LatestVersion != "v99.0.0" || !sys.UpdateAvailable || sys.Error != "" {
		t.Errorf("System info = %+v, want v99.0.0 available", sys)
	}
	dev := (&DevHomeService{}).GetSelfUpdateInfo()
	if dev.Error != "offline" || dev.UpdateAvailable {
		t.Errorf("Dev info = %+v, want the lookup error", dev)
	}
	if !slices.Equal(apps, []string{"system", "dev"}) {
		t.Errorf("looked up %v, want [system dev]", apps)
	}
}

// GetPackageInfo gives the package manager commands only when the app runs
// from its package, asking about its own app.
func TestPackageInfo_PerApp(t *testing.T) {
	var apps []string
	prev := packaged
	packaged = func(_ context.Context, app string) bool {
		apps = append(apps, app)
		return app == "dev"
	}
	t.Cleanup(func() { packaged = prev })

	if sys := (&SystemHomeService{}).GetPackageInfo(); sys != (PackageInfo{}) {
		t.Errorf("System info = %+v, want not packaged and no commands", sys)
	}
	dev := (&DevHomeService{}).GetPackageInfo()
	if !dev.Packaged || (dev.RemoveCommand != "" && !strings.HasSuffix(dev.RemoveCommand, " perci82-dev")) {
		t.Errorf("Dev info = %+v, want packaged with its own commands", dev)
	}
	if !slices.Equal(apps, []string{"system", "dev"}) {
		t.Errorf("asked about %v, want [system dev]", apps)
	}
}

// uninstallCall records one call of uninstallApp.
type uninstallCall struct {
	app  string
	opts selfupdate.UninstallOptions
}

// newUninstallHome prepares a temp HOME with a registered Nginx (so a
// backup has something to export) and replaces the uninstall step with a
// recorder that never touches the real binary.
func newUninstallHome(t *testing.T, onUninstall func() error) (*DevHomeService, *int) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	calls := 0
	prev := uninstallApp
	uninstallApp = func(_ io.Writer, app string, opts selfupdate.UninstallOptions) error {
		calls++
		lastUninstall = uninstallCall{app, opts}
		return onUninstall()
	}
	t.Cleanup(func() { uninstallApp = prev; lastUninstall = uninstallCall{} })
	exe := executor.New(nil, nil)
	exe.DryRun = true
	return &DevHomeService{homeCore: homeCore{serviceBase{exe: exe}}}, &calls
}

// lastUninstall is the last call newUninstallHome's recorder received.
var lastUninstall uninstallCall

// Perci82 Dev uninstalls itself as "dev". Removing its settings takes
// ~/.perci/git, and ~/.perci/appstack only with the containers that mount
// it; the MariaDB dumps in appstack/backups always stay.
func TestDevSelfUninstall_PassesItsAppAndDataDirs(t *testing.T) {
	h, _ := newUninstallHome(t, func() error { return nil })
	appstackDir := filepath.Join(os.Getenv("HOME"), ".perci", "appstack")
	cases := []struct {
		removeConfig, removeDocker, backups bool
		want                                []string
	}{
		{false, false, false, nil},
		{true, false, true, []string{"git"}},
		{true, true, false, []string{"git", "appstack"}},
		{true, true, true, []string{"git", "appstack/certs", "appstack/nginx"}},
	}
	for _, c := range cases {
		_ = os.RemoveAll(appstackDir)
		for _, d := range []string{"certs", "nginx"} {
			if err := os.MkdirAll(filepath.Join(appstackDir, d), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if c.backups {
			if err := os.MkdirAll(filepath.Join(appstackDir, "backups"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		var out bytes.Buffer
		if err := h.selfUninstall(&out, c.removeConfig, c.removeDocker, "", "", ""); err != nil {
			t.Fatalf("selfUninstall: %v", err)
		}
		got := lastUninstall
		if got.app != "dev" || got.opts.RemoveConfig != c.removeConfig || !slices.Equal(got.opts.DataDirs, c.want) {
			t.Errorf("%+v: uninstall got %+v", c, got)
		}
		if c.removeConfig && c.removeDocker && c.backups && !strings.Contains(out.String(), filepath.Join(appstackDir, "backups")) {
			t.Errorf("%+v: the log does not say where the backups stay:\n%s", c, out.String())
		}
	}
}

func registerNginx(t *testing.T) {
	t.Helper()
	if err := config.Update(func(c *config.Config) error { c.Docker.NginxCreated = true; return nil }); err != nil {
		t.Fatal(err)
	}
}

// A backup that fails stops the uninstall before anything is removed.
func TestSelfUninstall_FailedBackupAborts(t *testing.T) {
	h, calls := newUninstallHome(t, func() error { return nil })
	registerNginx(t)
	if err := writeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// The destination's parent is a regular file: the export cannot succeed.
	err := h.selfUninstall(io.Discard, true, true, filepath.Join(blocker, "backup.yaml"), "", "")
	if err == nil || !strings.Contains(err.Error(), "nada foi removido") {
		t.Fatalf("err = %v, want the backup failure", err)
	}
	if err == nil || *calls != 0 {
		t.Errorf("uninstall ran after a failed backup (calls=%d, err=%v)", *calls, err)
	}
	if path, _ := autostartDesktopPath(config.AppDev); !fileExists(path) {
		t.Error("the autostart entry was removed despite the failed backup")
	}
	if cfg, err := config.Load(); err != nil || !cfg.Docker.NginxCreated {
		t.Error("the configuration was altered despite the failed backup")
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// With a working backup, the file exists before the uninstall step runs,
// and the autostart entry goes away after it succeeds.
func TestSelfUninstall_BackupBeforeUninstall(t *testing.T) {
	backup := filepath.Join(t.TempDir(), "backup.yaml")
	backedUp := false
	h, calls := newUninstallHome(t, func() error {
		backedUp = fileExists(backup)
		return nil
	})
	registerNginx(t)
	if err := writeAutostartDesktopFile(config.AppDev); err != nil {
		t.Fatal(err)
	}
	err := h.selfUninstall(io.Discard, false, false, backup, "", "")
	if err != nil || *calls != 1 {
		t.Fatalf("err=%v calls=%d, want success after one uninstall", err, *calls)
	}
	if !backedUp {
		t.Error("the uninstall ran before the backup was written")
	}
	if path, _ := autostartDesktopPath(config.AppDev); fileExists(path) {
		t.Error("the autostart entry should be removed after the uninstall")
	}
}

// "Nothing to export" is only a warning: the uninstall goes on.
func TestSelfUninstall_NothingToExportIsWarning(t *testing.T) {
	h, calls := newUninstallHome(t, func() error { return nil })
	backup := filepath.Join(t.TempDir(), "backup.yaml")
	var out strings.Builder
	err := h.selfUninstall(&out, false, false, backup, "", "")
	if err != nil || *calls != 1 {
		t.Fatalf("err=%v calls=%d, want the uninstall to proceed", err, *calls)
	}
	if !strings.Contains(out.String(), appstack.ErrNothingToExport.Error()) {
		t.Errorf("no warning in the output: %q", out.String())
	}
	if fileExists(backup) {
		t.Error("no backup file expected")
	}
}

// registerGitAccount records one Git account whose folder exists.
func registerGitAccount(t *testing.T) config.GitAccount {
	t.Helper()
	acc := config.GitAccount{
		ID: "oito2", Name: "OITO2", Provider: "github", Host: "github.com", Username: "oito2",
		GitName: "Oito Dois", GitEmail: "oito2@example.com", Folder: t.TempDir(),
	}
	if err := config.Update(func(c *config.Config) error { c.GitAccounts = []config.GitAccount{acc}; return nil }); err != nil {
		t.Fatal(err)
	}
	return acc
}

// The repositories backup is its own file; failing to write it stops the
// uninstall, and "nothing to export" is only a warning.
func TestSelfUninstall_ReposBackup(t *testing.T) {
	h, calls := newUninstallHome(t, func() error { return nil })
	var out strings.Builder
	empty := filepath.Join(t.TempDir(), "repos.yaml")
	if err := h.selfUninstall(&out, false, false, "", empty, ""); err != nil {
		t.Fatalf("without accounts: err=%v, want the uninstall to proceed", err)
	}
	if !strings.Contains(out.String(), gitaccount.ErrNothingToExport.Error()) || fileExists(empty) {
		t.Errorf("without accounts: output %q, file written %v", out.String(), fileExists(empty))
	}

	registerGitAccount(t)
	backup := filepath.Join(t.TempDir(), "repos.yaml")
	if err := h.selfUninstall(io.Discard, false, false, "", backup, ""); err != nil {
		t.Fatalf("err=%v, want success", err)
	}
	if data, err := os.ReadFile(backup); err != nil || !strings.Contains(string(data), "username: oito2") {
		t.Errorf("repositories backup = %q, %v", data, err)
	}

	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	before := *calls
	err := h.selfUninstall(io.Discard, true, true, "", filepath.Join(blocker, "repos.yaml"), "")
	if err == nil || !strings.Contains(err.Error(), "nada foi removido") || *calls != before {
		t.Errorf("err=%v calls=%d, want the backup failure before the uninstall", err, *calls-before)
	}
}

// The AI contexts backup is its own file, with folders inside the
// workspace relative to it; failing to write it stops the uninstall, and
// "nothing to export" is only a warning.
func TestSelfUninstall_AIContextsBackup(t *testing.T) {
	h, calls := newUninstallHome(t, func() error { return nil })
	var out strings.Builder
	empty := filepath.Join(t.TempDir(), "ai.yaml")
	if err := h.selfUninstall(&out, false, false, "", "", empty); err != nil {
		t.Fatalf("without contexts: err=%v, want the uninstall to proceed", err)
	}
	if !strings.Contains(out.String(), managerai.ErrNothingToExport.Error()) || fileExists(empty) {
		t.Errorf("without contexts: output %q, file written %v", out.String(), fileExists(empty))
	}

	ws := t.TempDir()
	if err := config.Update(func(c *config.Config) error { c.WorkspacePath = ws; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := managerai.RecordContext("App", filepath.Join(ws, "app"), nil, []string{managerai.AgentCodex}); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "ai.yaml")
	if err := h.selfUninstall(io.Discard, false, false, "", "", backup); err != nil {
		t.Fatalf("err=%v, want success", err)
	}
	f, err := managerai.LoadTransfer(backup)
	if err != nil || len(f.Contexts) != 1 || f.Contexts[0].Path != "app" || !f.Contexts[0].Relative {
		t.Errorf("AI contexts backup = %+v, %v", f, err)
	}

	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	before := *calls
	err = h.selfUninstall(io.Discard, true, true, "", "", filepath.Join(blocker, "ai.yaml"))
	if err == nil || !strings.Contains(err.Error(), "nada foi removido") || *calls != before {
		t.Errorf("err=%v calls=%d, want the backup failure before the uninstall", err, *calls-before)
	}
}

// Removing the configuration also forgets the Git accounts — read before
// ~/.perci goes away — and only after the uninstall succeeded.
func TestSelfUninstall_RemoveConfigForgetsGitAccounts(t *testing.T) {
	h, _ := newUninstallHome(t, func() error {
		home, _ := os.UserHomeDir()
		_ = os.RemoveAll(filepath.Join(home, ".perci"))
		return nil
	})
	registerGitAccount(t)
	var out strings.Builder
	if err := h.selfUninstall(&out, true, false, "", "", ""); err != nil {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(out.String(), "Regra da conta OITO2 removida") {
		t.Errorf("the account rule was not removed:\n%s", out.String())
	}

	registerGitAccount(t)
	out.Reset()
	if err := h.selfUninstall(&out, false, false, "", "", ""); err != nil {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(out.String(), "Regra da conta") {
		t.Errorf("the account was forgotten although the configuration stays:\n%s", out.String())
	}

	failing, _ := newUninstallHome(t, func() error { return errors.New("falhou") })
	registerGitAccount(t)
	out.Reset()
	if err := failing.selfUninstall(&out, true, false, "", "", ""); err == nil || strings.Contains(out.String(), "Regra da conta") {
		t.Errorf("a failed uninstall forgot the accounts (err=%v):\n%s", err, out.String())
	}
}

// Perci82 System's "Desinstalar" runs the uninstall of "system" as an
// action, with the "Também remover configurações" choice; a failed
// uninstall is reported in action-done and keeps the window open.
func TestSystemSelfUninstall_RunsAsAction(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var got []uninstallCall
	prev := uninstallApp
	uninstallApp = func(_ io.Writer, app string, opts selfupdate.UninstallOptions) error {
		got = append(got, uninstallCall{app, opts})
		return errors.New("cancelled")
	}
	t.Cleanup(func() { uninstallApp = prev })
	b, rec := newTestBase(t)
	if err := (&SystemHomeService{homeCore: homeCore{*b}}).RunSelfUninstall(true); err != nil {
		t.Fatal(err)
	}
	<-rec.done
	if len(got) != 1 || got[0].app != "system" || !got[0].opts.RemoveConfig || len(got[0].opts.DataDirs) != 0 {
		t.Errorf("uninstall calls = %+v, want one system call removing the config", got)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	last := rec.events[len(rec.events)-1]
	if last.name != "action-done" || !strings.Contains(fmt.Sprint(last.data), "cancelled") {
		t.Errorf("last event = %+v, want action-done with the error", last)
	}
}

// QuitApp, like the other ways out, is refused while an action runs.
func TestQuitApp_RefusedWhileActionRuns(t *testing.T) {
	h := &homeCore{}
	runMu.Lock()
	err := h.QuitApp()
	runMu.Unlock()
	if !errors.Is(err, errActionRunning) {
		t.Errorf("QuitApp during an action = %v, want errActionRunning", err)
	}
	if quitAllowed.Load() {
		t.Error("a refused quit allowed quitting")
	}
	if err := h.QuitApp(); err != nil {
		t.Errorf("idle QuitApp = %v", err)
	}
}
