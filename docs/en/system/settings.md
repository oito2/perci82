🌐 [Português](../../pt-br/system/settings.md) | **English** | 🏠 [Index](../index.md)

---

# Settings

Perci82 System's own preferences. Every change is saved and applied at once; there is no Save button.

![Settings](../../img/system-settings.png)

## General

**Language** chooses the language of the whole app, including the progress messages of its actions:

- **System default** — Portuguese when the system language (`LC_ALL`, `LC_MESSAGES` or `LANG`) is Portuguese, English otherwise.
- **Português (Brasil)**.
- **English**.

The switch applies at once, without a restart. Technical error details are shown in English. Perci82 Dev has its own language setting.

## Theme

- **System default** follows the desktop's light or dark preference, accent color and high contrast, and changes with them while the app is open.
- The 13 OITO2 presets: Everforest Light, Everforest Dark, Rosé Pine, Rosé Pine Moon, Rosé Pine Dawn, Nord Dark, Nord Light, Dracula, Alucard, Catppuccin Latte, Catppuccin Frappé, Catppuccin Macchiato and Catppuccin Mocha.

Perci82 System keeps its theme apart from Perci82 Dev's.

## System tray

**Show Perci82 System in the tray and announce updates**, off by default. When on:

- Perci82 System starts hidden in the tray with the session (an autostart entry in `~/.config/autostart/io.github.oito2.perci82.system.desktop`);
- closing the window hides it in the tray; **Quit** in the icon's menu quits the app;
- it checks for updates 2 minutes after starting and then every 6 hours, and shows a desktop notification when there are new ones. The same updates are announced once;
- the icon's menu has **Open Application**, **Check for updates** (which always answers, with a notification) and **Quit**.

The icon needs StatusNotifierItem support: it works on KDE, XFCE, Cinnamon, Budgie and COSMIC; on GNOME, only with the AppIndicator extension. Without such support the setting doesn't turn on and says why, and closing the window quits the app instead of hiding it. Perci82 Dev has its own tray setting.

## Flatpak

**Installation scope** is where [Flatpaks](flatpaks.md) and the Flatpak items of [Post-install](post-install.md) install applications:

- **System (every user)** — the default; asks for your password.
- **User (only you)** — installs in your home folder, without a password.

## Where the settings are saved

In `~/.perci/config.yaml`, shared with Perci82 Dev. Each app writes only its own keys and keeps the others as they are. A `config.yaml` that is a symbolic link (a dotfiles manager's) stays one: its target is written.

| Key | Holds |
|---|---|
| `system_language` | The language: `system`, `pt-BR` or `en` |
| `system_gui_theme` | The theme |
| `flatpak_scope` | `system` or `user` |
| `system_tray_enabled` | Whether the system tray is on |
| `postinstall_applied` | The post-install items that ran successfully, per profile |
| `postinstall_machine_id` | The `/etc/machine-id` those records belong to |
