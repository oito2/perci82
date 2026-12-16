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
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/oito2/perci82/internal/config"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/statusnotifier"
)

// TrayService binds the system tray / compact window domain. mainWindow
// is captured on the main window's creation; tray is non-nil only while
// TrayEnabled is on; compactWindow is the single compact window the
// "Contêineres" tray menu item opens/focuses (one reused window).
// windowIcon, trayIconName and the tray pixmaps are set by Run before the
// app starts. windowMu protects tray, trayDark and compactWindow — each
// bound method the frontend calls runs on its own goroutine, so concurrent
// SetTrayEnabled calls (e.g. a quick double-click on the tray toggle) can't
// leave `tray` inconsistent.
type TrayService struct {
	serviceBase
	// app is the application the tray belongs to, set by Run; the zero
	// value is Perci82 Dev.
	app           config.App
	mainWindow    *application.WebviewWindow
	windowMu      sync.Mutex
	tray          trayIcon
	compactWindow *application.WebviewWindow
	windowIcon    []byte
	// trayIconName is the themed icon the panel paints in its own color.
	trayIconName string
	// trayPixmapDark and trayPixmapLight are the PNG fallbacks for dark and
	// light desktops, shown when the panel doesn't find trayIconName.
	trayPixmapDark  []byte
	trayPixmapLight []byte
	// trayDark reports whether the desktop prefers a dark color scheme.
	trayDark bool
	// stopWatch stops Perci82 System's watch for updates; nil while it
	// doesn't run. Guarded by windowMu.
	stopWatch context.CancelFunc
	// locale is the tray's language, read from the config on first use and
	// then kept by setLanguage; "" until then. Guarded by windowMu.
	locale string
}

// trayIcon is the part of a statusnotifier.Item the tray service uses.
type trayIcon interface {
	SetPixmap(p statusnotifier.Pixmap)
	SetMenu(items []statusnotifier.MenuItem)
	HostRegistered() bool
	Close() error
}

// startTrayIcon shows a tray icon on the panel; tests replace it.
var startTrayIcon = func(opts statusnotifier.Options) (trayIcon, error) {
	return statusnotifier.Start(opts)
}

// isSystem reports whether the tray belongs to Perci82 System.
func (t *TrayService) isSystem() bool { return t.app == config.AppSystem }

// appOrDev returns app, or Perci82 Dev for the zero value.
func appOrDev(app config.App) config.App {
	if app == "" {
		return config.AppDev
	}
	return app
}

// trayEnabled reads the tray setting of app from cfg: system_tray_enabled
// for Perci82 System, tray_enabled for Perci82 Dev.
func trayEnabled(cfg *config.Config, app config.App) bool {
	if app == config.AppSystem {
		return cfg.SystemTrayEnabled
	}
	return cfg.TrayEnabled
}

// compactTabs is the fixed set of tabs the single compact window's tab
// bar offers — each one matches the `?compact=` query value /
// "compact-switch-tab" event payload, which the frontend resolves back to
// a MenuItem by actionId — the key here is literally the actionId of the
// item ("docker-manage").
var compactTabs = map[string]bool{
	"docker-manage": true,
}

// GetTrayEnabled exposes the tray toggle's current state (Home ::
// Configurações), so it starts checked correctly.
func (t *TrayService) GetTrayEnabled() bool {
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return trayEnabled(cfg, t.app)
}

// SetTrayEnabled turns the system tray icon on/off (Home ::
// Configurações) — applies instantly, no restart needed: the icon is
// created and removed at runtime. Turning it on is refused when the panel
// shows no status notifier icons (GNOME without an AppIndicator
// extension). Turning it on creates the icon before
// saving the setting, and removes the icon again when saving fails, so
// the setting is never on without an icon. Always reloads the config
// before writing — don't overwrite fields another process changed while
// the GUI was open.
func (t *TrayService) SetTrayEnabled(enabled bool) error {
	if enabled {
		if err := t.ensureTray(); err != nil {
			return err
		}
		if !t.trayShown() {
			t.destroyTray()
			return errors.New(i18n.Tr("tray.noHost", nil))
		}
	}
	if err := config.Update(func(cfg *config.Config) error {
		if t.isSystem() {
			cfg.SystemTrayEnabled = enabled
		} else {
			cfg.TrayEnabled = enabled
		}
		return nil
	}); err != nil {
		if enabled {
			t.destroyTray()
		}
		return err
	}
	if enabled {
		return writeAutostartDesktopFile(t.app)
	}
	t.destroyTray()
	return removeAutostartDesktopFile(t.app)
}

// ensureTray creates the tray icon if it doesn't exist yet — idempotent
// (called both at boot, when TrayEnabled is already on, and from
// SetTrayEnabled(true)). Panels open the menu themselves (right click; a
// single left click on GNOME's); activating the icon (left click; a double
// click on GNOME's) shows the main window.
func (t *TrayService) ensureTray() error {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()

	if t.tray != nil {
		return nil
	}
	opts := statusnotifier.Options{
		ID:         "perci82-" + string(appOrDev(t.app)),
		Title:      appOrDev(t.app).DisplayName(),
		IconName:   t.trayIconName,
		OnActivate: func() { application.InvokeAsync(t.FocusMainWindow) },
		Menu:       t.trayMenu(t.localeLocked()),
	}
	if p, ok := t.fallbackPixmap(); ok {
		opts.Pixmap = &p
	}
	item, err := startTrayIcon(opts)
	if err != nil {
		return fmt.Errorf("show the tray icon: %w", err)
	}
	t.tray = item
	if t.isSystem() {
		ctx, cancel := context.WithCancel(context.Background())
		t.stopWatch = cancel
		go t.watchUpdates(ctx)
	}
	return nil
}

// fallbackPixmap returns the tray pixmap matching the desktop's color
// scheme: the white pictogram on dark desktops, the graphite one on light
// ones. The caller holds windowMu.
func (t *TrayService) fallbackPixmap() (statusnotifier.Pixmap, bool) {
	data := t.trayPixmapLight
	if t.trayDark {
		data = t.trayPixmapDark
	}
	if len(data) == 0 {
		return statusnotifier.Pixmap{}, false
	}
	p, err := statusnotifier.PixmapFromPNG(data)
	if err != nil {
		return statusnotifier.Pixmap{}, false
	}
	return p, true
}

// setColorScheme records the desktop's color scheme ("dark", "light" or
// "" for no preference) and swaps the tray's fallback pixmap to match.
func (t *TrayService) setColorScheme(scheme string) {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()

	dark := scheme == "dark"
	if dark == t.trayDark {
		return
	}
	t.trayDark = dark
	if t.tray == nil {
		return
	}
	if p, ok := t.fallbackPixmap(); ok {
		t.tray.SetPixmap(p)
	}
}

// trayLocale returns the locale of app's language choice (field
// system_language for Perci82 System, language for Perci82 Dev); an
// unreadable config reads as "system".
func trayLocale(app config.App) string {
	cfg, err := config.Load()
	if err != nil {
		return i18n.Resolve(i18n.SystemChoice)
	}
	if app == config.AppSystem {
		return i18n.Resolve(cfg.SystemLanguage)
	}
	return i18n.Resolve(cfg.Language)
}

// currentLocale returns the tray's language.
func (t *TrayService) currentLocale() string {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()
	return t.localeLocked()
}

// localeLocked returns the tray's language, reading it from the config the
// first time. The caller holds windowMu.
func (t *TrayService) localeLocked() string {
	if t.locale == "" {
		t.locale = trayLocale(t.app)
	}
	return t.locale
}

// trayShown reports whether the tray icon exists and a panel shows it.
func (t *TrayService) trayShown() bool {
	t.windowMu.Lock()
	icon := t.tray
	t.windowMu.Unlock()
	return icon != nil && icon.HostRegistered()
}

// setLanguage keeps locale as the tray's language and rebuilds the tray
// menu in it while the tray icon exists.
func (t *TrayService) setLanguage(locale string) {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()

	t.locale = locale
	if t.tray == nil {
		return
	}
	t.tray.SetMenu(t.trayMenu(locale))
}

// destroyTray undoes ensureTray when the toggle is turned off.
func (t *TrayService) destroyTray() {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()

	if t.tray == nil {
		return
	}
	if t.stopWatch != nil {
		t.stopWatch()
		t.stopWatch = nil
	}
	_ = t.tray.Close()
	t.tray = nil
}

// trayMenu returns the tray menu, labeled in locale — Abrir Aplicativo
// (shows/focuses the main window, same as the compact window's header
// button) + Contêineres (opens/focuses the single compact window, already
// on its tab) + Sair (the only way to quit Perci82 Dev while the tray is
// enabled, since closing the main window only hides it). The clicks arrive
// on the D-Bus goroutine and run on the UI thread.
func (t *TrayService) trayMenu(locale string) []statusnotifier.MenuItem {
	if t.isSystem() {
		return t.systemTrayMenu(locale)
	}
	return []statusnotifier.MenuItem{
		{Label: i18n.T(locale, "tray.open", nil), OnClick: func() {
			application.InvokeAsync(t.FocusMainWindow)
		}},
		{Separator: true},
		{Label: i18n.T(locale, "tray.containers", nil), OnClick: func() {
			application.InvokeAsync(func() { t.openCompactWindow("docker-manage") })
		}},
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

// quitAllowed is set by QuitApp once it has checked that no action runs,
// so the closing it starts is not refused again.
var quitAllowed atomic.Bool

// quitBlocked reports whether quitting must be refused because an action
// holds the action lock. When it does, it shows the main window and emits
// "quit-blocked" so the frontend opens the Execução tab with a notice.
func (t *TrayService) quitBlocked() bool {
	if quitAllowed.Load() || !actionRunning() {
		return false
	}
	t.FocusMainWindow()
	// The action may be running in the compact window: it is brought to
	// the front too, above the main window.
	t.windowMu.Lock()
	if t.compactWindow != nil {
		t.compactWindow.Show().Focus()
	}
	t.windowMu.Unlock()
	t.emit("quit-blocked", nil)
	return true
}

// mainCloseDecision decides what closing the main window does: with the
// tray icon on a panel that shows it, it cancels the close and hides the
// window; otherwise it
// cancels the close only while an action is running (quitBlocked), and lets
// the application quit when idle.
func (t *TrayService) mainCloseDecision() (cancel, hide bool) {
	if t.trayShown() {
		return true, true
	}
	if t.quitBlocked() {
		return true, false
	}
	return false, false
}

// FocusMainWindow brings the main window to the front — used by the tray
// menu's "Abrir Aplicativo" item and the button of the same name in the
// compact window's header (#compact-header), to scale up from the tray to
// the full app (also when it starts hidden).
func (t *TrayService) FocusMainWindow() {
	if t.mainWindow == nil {
		return
	}
	t.mainWindow.Show().Focus()
}

// openCompactWindow opens the tray menu's single compact window (if it
// doesn't exist yet) already on the requested tab, or — if it's already
// open — just focuses it and tells the frontend to switch tabs via an
// event (one window, sized 735×825). The header (image+"Perci82 Dev"+"Abrir
// Aplicativo") and the tabs themselves live entirely in the frontend
// (?compact=<tab> skips the sidebar).
func (t *TrayService) openCompactWindow(tab string) {
	if !compactTabs[tab] {
		return
	}

	t.windowMu.Lock()
	defer t.windowMu.Unlock()

	if t.compactWindow != nil {
		t.compactWindow.Show().Focus()
		t.wailsApp.Event.Emit("compact-switch-tab", tab)
		return
	}

	win := t.wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Perci82 Dev",
		Width:     735,
		Height:    825,
		MinWidth:  480,
		MinHeight: 560,
		URL:       "/?compact=" + tab,
		Linux: application.LinuxWindow{
			Icon:             t.windowIcon,
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})
	t.compactWindow = win

	win.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		t.windowMu.Lock()
		t.compactWindow = nil
		t.windowMu.Unlock()
	})
}

// autostartDesktopPath is where writeAutostartDesktopFile/
// removeAutostartDesktopFile read/write — XDG autostart, read by the
// graphical session at login (not by the application menu:
// NoDisplay=true below).
// autostartFileName is Perci82 Dev's login autostart entry's file name
// under ~/.config/autostart; Perci82 System's is systemAutostartFileName.
const (
	autostartFileName       = "io.github.oito2.perci82.dev.desktop"
	systemAutostartFileName = "io.github.oito2.perci82.system.desktop"
)

func autostartDesktopPath(app config.App) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	name := autostartFileName
	if app == config.AppSystem {
		name = systemAutostartFileName
	}
	return filepath.Join(home, ".config", "autostart", name), nil
}

// writeAutostartDesktopFile creates/updates the hidden tray autostart
// entry — called from inside SetTrayEnabled(true). Exec points at the
// real binary resolved via os.Executable() (the same function
// internal/selfupdate uses to find the binary itself), not the `perci`
// symlink — which may not exist, depending on how it was installed.
func writeAutostartDesktopFile(app config.App) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path, err := autostartDesktopPath(app)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	execLine, err := desktopExecQuote(exe)
	if err != nil {
		return err
	}
	name := appOrDev(app).DisplayName()
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Comment=%s iniciado oculto na bandeja do sistema
Exec=%s %s
X-GNOME-Autostart-enabled=true
NoDisplay=true
Terminal=false
`, name, name, execLine, hiddenFlag)
	return os.WriteFile(path, []byte(content), 0o644)
}

// hiddenFlag starts Perci with its main window hidden — passed by the
// tray's autostart entry, so logging in doesn't pop the full window up.
const hiddenFlag = "--hidden"

// desktopExecQuote renders one argument for a Desktop Entry's Exec key: in
// double quotes, with double quote, backtick, dollar sign and backslash
// backslash-escaped (the spec's quoting rule), every backslash then escaped
// again (its string escaping rule, applied first when reading), and `%`
// doubled (field codes).
func desktopExecQuote(arg string) (string, error) {
	if strings.ContainsAny(arg, "\n\r") {
		return "", fmt.Errorf("invalid path for a .desktop file: %q", arg)
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '"', '`', '$':
			b.WriteString(`\\`)
			b.WriteRune(r)
		case '\\':
			b.WriteString(`\\\\`)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String(), nil
}

// removeAutostartDesktopFile undoes writeAutostartDesktopFile when the
// toggle is turned off — a missing file (never enabled) is not an error.
func removeAutostartDesktopFile(app config.App) error {
	path, err := autostartDesktopPath(app)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
