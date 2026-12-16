🌐 [Português](../../pt-br/dev/troubleshooting.md) | **English** | 🏠 [Index](../index.md)

---

# Troubleshooting

## The app doesn't start: `libwebkitgtk-6.0.so.4` or `libgtk-4.so.1` not found

The GTK 4 or WebKitGTK 6.0 runtime library is missing. Install it:

```bash
# Debian/Ubuntu
sudo apt install -y libgtk-4-1 libwebkitgtk-6.0-4
# Fedora
sudo dnf install -y gtk4 webkitgtk6.0
```

## "pkexec is not installed, so the password can't be asked"

Actions that need your password ask it through pkexec (polkit), which the package installs with it. When it was removed, install it again:

```bash
# Debian/Ubuntu
sudo apt install -y pkexec
# Fedora
sudo dnf install -y polkit
```

## The installer says "This release has no WebKitGTK 6.0"

The distribution release is older than the supported ones (Debian 13, Ubuntu 24.04, Linux Mint 22 or newer): it has no `libwebkitgtk-6.0-4`, which Perci82 Dev needs. Upgrade the distribution.

## The installer says the repository key "does not have the expected fingerprint"

The key downloaded from `https://oito2.github.io/perci82/perci82.asc` isn't the one the script expects, so it stops before changing anything. Check the network (a proxy may be answering in its place) and run it again; if it keeps failing, report it in the repository's issues.

## An older version still opens after installing the package

Perci82 Dev 1.1 and older were installed as `/usr/local/bin/perci82-dev`, which comes before the package's `/usr/bin/perci82-dev` in `PATH`. Remove the old file:

```bash
sudo rm -f /usr/local/bin/perci82-dev
```

## The installer kept the old Perci: "No terminal to ask on"

The script asks on the terminal before removing the old Perci; with no terminal to ask on, it keeps it. Run the script again from a terminal, or remove the files it listed by hand.

## Opening Perci82 Dev only brings back an old window

Perci82 Dev runs once per session, so opening it again focuses the window that is already running — including one started hidden in the tray at login. After installing or building a new version, quit the running one with **Quit** in the tray menu (or close its window when the tray is off), then open it again.

## The tray icon doesn't show

The icon needs a desktop with StatusNotifierItem support. KDE, XFCE and COSMIC show it natively; on GNOME, install and turn on the "AppIndicator and KStatusNotifierItem Support" extension.

## "Another action of Perci82 System is running — wait for it to finish."

Actions that need administrator rights never run in both apps at once. Wait for the action in Perci82 System to finish, then try again.

## The window doesn't close

The window stays open while an action runs. Follow it in the **Run** tab and close the window after it finishes, or stop it with **Cancel** when the action shows that button.

## An action fails right after the password dialog

The authentication was cancelled or the password was wrong. Run the action again. The app uses the desktop's authentication dialog (`pkexec`), so a PolicyKit authentication agent must be running, as it is in the usual desktop sessions.

## Overview shows "Docker unreachable"

Docker isn't installed, isn't running, or your user can't reach it. Install Docker in [Environment → Prerequisites](environment.md): it adds your user to the `docker` group, which only takes effect after you log out and back in.

## Moodle's server checks warn about Composer, the router, HTTPS or `zend.exception_ignore_args`

- **"Composer dependencies were not found":** the folder has no `vendor/`. Run `mdle composer install` (the app's command), or **Recreate** the container or use **Update image**, which run it when `vendor/` is missing.
- **"The router is not configured":** add `$CFG->routerconfigured = true;` to `config.php`. Nginx already routes to `r.php`.
- **"It has been detected that your site is not secured using HTTPS":** set `$CFG->wwwroot` to `https://<url>`.
- **`zend.exception_ignore_args`:** use **Update image** on the app, so its PHP image is rebuilt with the setting on.

**Moodle configuration** (Docker → Manage Containers) shows the `config.php` lines. See [Docker → Moodle](docker.md#moodle).

## Behat says "http://<folder>-behat.test is not available"

Moodle's Behat initialization couldn't reach the test site from inside the app container. Check that **Behat test site** is on for the app (Docker → Manage Containers → Edit), that Nginx is running, and that `config.php` uses the address shown in **Moodle configuration**, never a `*.localhost` one. When the run log of the last change warned that the Nginx network names couldn't be updated, use **Recreate** on Nginx. The check command in [Docker → Behat](docker.md#behat) shows where it fails.

## "secret-tool not found — install Libsecret Tools in Environment → Prerequisites"

A Git account's API token is stored in the system keyring through `secret-tool`. Install **Libsecret Tools** in [Environment → Prerequisites](environment.md) and save the account again.

## "Path not picked in the file chooser"

Folders and files that an action writes to must be chosen in the app's own file chooser, in the same session. Choose the folder again with the screen's button instead of typing it.

## "Couldn't check for updates"

Overview reads the newest version from the package repository site and, when it can't, from the GitHub API, which limits how often one address can ask (60 times an hour without a token; more when the `PERCI82_GITHUB_TOKEN` environment variable holds a GitHub token, which needs no permissions). Check the network connection and click **Check** again.
