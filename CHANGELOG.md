# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Each app is versioned on its own, following [Semantic Versioning](https://semver.org/spec/v2.0.0.html): Perci82 System releases are tagged `system-vX.Y.Z` and Perci82 Dev releases `dev-vX.Y.Z`.

## [Unreleased]

### Changed

- Perci82 Dev: the PHP images for PHP 8.3 and later come with PHPUnit 12.5.48. **Update image** rebuilds an existing image with it.

## [System 1.8.0] - 2026-12-22

### Added

- Perci82 System: **3D Modeling** tab. **Programs** installs, updates and uninstalls Blender (official release, with the 3D Print Toolbox and 3MF extensions) and CrealityPrint (official AppImage), always the latest stable release. **AI agents** installs Claude Code and the Gemini CLI, switches the Blender MCP server between MCP for Blender and the Blender Lab MCP, turns the AI-Toolkit CAD MCP server on and off, and installs 3D printing skills: Perci's own `oito2-3d-printing`, AI-Toolkit and Pixel Print Kit.
- Perci82 System: **About** credits what 3D Modeling sets up: Blender, CrealityPrint, Gemini CLI, uv, MCP for Blender, Blender Lab MCP, AI-Toolkit, Pixel Print Kit, creality-print-skill and the skills CLI.

### Changed

- Perci82 System: the **Flatpaks** tab is now called **Apps**.

## [Dev 1.13.0] - 2026-12-22

### Added

- Perci82 Dev: **Gemini CLI** in Environment → AI, installed with npm; Node.js is installed through nvm first when it is missing.

## [Dev 1.12.0] - 2026-12-18

### Added

- Perci82 Dev: **Environment → Terminals** has a **Starship** tab: install, update (showing the version) and uninstall Starship; apply the **oito2 Catppuccin** theme in a card, in the Latte, Frappé, Macchiato or Mocha flavor (design by Dionatan Simioni, colors by Catppuccin); and apply any preset of the installed Starship, with a link to its page. The applied theme is marked, and a configuration edited by hand is backed up before it is replaced. The checklist tab is now called **Terminals**.

### Changed

- Perci82 Dev: installing Starship writes the oito2 Catppuccin theme (Mocha) when there is no `~/.config/starship.toml`, instead of the `gruvbox-rainbow` preset.

## [Dev 1.11.0] - 2026-12-17

### Added

- Perci82 Dev: **Environment → Prerequisites** installs the linters and release tools at fixed versions: **ShellCheck**, **Jq** and **Xmllint** (distro packages); **Zizmor** 1.33.1 (pipx); **Golangci-lint** v2.14.0, **Govulncheck** v1.10.0, **Actionlint** v1.7.12, **Shfmt** v3.14.1, **nFPM** v2.48.0 and **Cosign** v3.1.6 (`go install`, requires Go); **Lychee** 0.24.2, **Cargo Deny** 0.22.3 and **Tauri Driver** 2.2.0 (`cargo install`, requires Rust).
- Perci82 Dev: AI Contexts has a **Rust** standard (`RUST.md`) and a **Dart** standard (`DART.md`) for code without a framework, and the project types **Rust tool (CLI or library)** and **Dart tool (CLI or package)**, suggested for a folder with `Cargo.toml` or with a `pubspec.yaml` that doesn't use Flutter.

### Changed

- Perci82 Dev: AI Contexts write **command rules** into the settings of Claude Code, Gemini CLI, Codex and OpenCode: the agents read repositories, run `git fetch`/`git clone` and follow pushes, workflow runs and releases with read-only `gh` commands without asking, but are blocked from changing the local history (`git add`, `commit`, `stash`, `reset`…) and from publishing (`git push`, `gh release create`, `gh pr merge`, `gh workflow run`…); `gh api` requests that write ask first. `AGENTS.md` describes the same limits and lets an agent adjust its own settings only after the user approves, and `.geminiignore` no longer hides `.gemini/`. Existing contexts show as outdated until **Update**.
- Perci82 Dev: the **Project documentation** standard licenses the documentation (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/`) under CC BY-SA 4.0, in a `LICENSE-DOCS` file next to the GPL-3.0 `LICENSE` of the code; the README's License section names both. Projects using it show it as outdated until **Update**.
- Perci82 Dev: **Rust + Tauri v2** now complements **Rust** and **Dart + Flutter** complements **Dart**: the language rules moved to the new standards, and Apply adds them to projects that use Tauri or Flutter. Projects already using `TAURI.md` or `FLUTTER.md` show them as outdated until **Update**.

## [System 1.7.0] - 2026-12-16

### Changed

- Perci82 System: the Overview re-reads its cards at most once a minute, and again after any action ends.
- Perci82 System: the release binaries are built without symbol tables, so the packages are smaller.
- Perci82 System: the interface-load and checksum error messages are in English.
- Perci82 System: on Ubuntu with a desktop other than GNOME (Kubuntu, Xubuntu, Lubuntu…), the post-install no longer installs GNOME Tweaks or GNOME Software's Flatpak plugin; actions already applied there still count.

### Security

- Perci82 System: the update check no longer uses the GitHub CLI's token or `GH_TOKEN`/`GITHUB_TOKEN`; only an optional `PERCI82_GITHUB_TOKEN` is read.
- Perci82 System: the package repository site verifies each package's build attestation before signing it.
- Perci82 System: the windows' Content Security Policy forbids form submission (`form-action 'none'`).
- Perci82 System: the environment entries of commands run with the password are validated and passed after `env --`, and every program run with the password is named by its absolute path in a root-owned folder.
- Perci82 System: Cleanup never follows a `~/.cache/thumbnails` that is a symbolic link.
- Perci82 System: font installs copy only regular `.ttf` files from the archive, never a symbolic link.

### Fixed

- Perci82 System: turning the tray on is refused, with the reason, when the desktop panel shows no tray icons (GNOME without the AppIndicator extension), and closing the window then quits instead of hiding it where it can't be reached.
- Perci82 System: Fedora updates whose package name dnf wraps onto its own line are counted.
- Perci82 System: while an install or removal runs, the Flathub search buttons stay disabled after the installed list refreshes.
- Perci82 System: the tray icon reports an error instead of staying invisible when its D-Bus name is already taken.
- Perci82 System: when the session ends or the app is stopped from outside while an action runs, the app waits for the action (up to 30 seconds), cancelling it first when it can be cancelled.
- Perci82 System: the packages depend on pkexec (`pkexec` on apt, `polkit` on dnf), which asks for the password; when it is missing, actions that need the password say which package to install instead of failing with a bare error.
- Perci82 System: Templates never uses the home folder itself as the templates folder, even when `xdg-user-dir` reports it with a trailing slash; unchecking a template there could delete a file of yours.
- Perci82 System: error messages no longer start with "RuntimeError:".
- Perci82 System: **Quit** at the end of an uninstall is refused while an action runs, like closing the window.
- Perci82 System: the Flatpak search no longer waits forever for a catalog refresh, and a failed refresh is tried again on the next search.
- Perci82 System: turning the tray icon on when the setting can't be saved removes the icon again, and an icon that can't be shown is no longer saved as on.
- Perci82 System: a file name typed in a save dialog without `.yaml` no longer replaces an existing `<name>.yaml` without asking.
- Perci82 System: the buttons of a table opened while an action runs start disabled.
- Perci82 System: a theme or a Flatpak scope that can't be saved goes back to the previous choice.
- Perci82 System: a mandatory step of a password-protected batch that fails with status 97 is reported as a failure, not as "completed with warnings".
- Perci82 System: the configuration file is synced to disk after it is renamed into place.
- Perci82 System: removing a Flatpak installed in both the system and the user scope removes it from both.
- Perci82 System: removing a Flatpak that isn't installed, installing a font with no package for the distribution, and a failed NTFS install on Fedora are reported as failures instead of success.
- Perci82 System: when the font cache refresh fails, the fonts that failed are still reported.
- Perci82 System: on a btrfs root, the swapfile is created in its own `/swap` subvolume (`/swap/swapfile`), so Timeshift snapshots and the update's **Snapshot** option keep working.
- Perci82 System: repeated clicks on the tray's **Check for updates** no longer queue up checks and notifications.
- Perci82 System: the pending-updates count refreshes after a cleanup and after applying the Flatpak catalogue.
- Perci82 System: a continuation line in a DEB822 apt source no longer counts as a field when checking which repositories are enabled.

## [Dev 1.10.0] - 2026-12-16

### Added

- Perci82 Dev: **Cancel** in the **Run** tab stops the actions that only download: checking and cloning repositories (**Clone pending** keeps the ones not cloned yet) and the pulls and builds of **Update image** and **Update images**, before any container is touched. A clone stopped halfway leaves no folder behind.

### Changed

- Perci82 Dev: the repository list looks for repositories up to 6 folder levels below the account's folder.
- Perci82 Dev: the Overview re-reads its cards at most once a minute, and again after any action ends.
- Perci82 Dev: **Start**, **Stop** and **Restart** refresh the container list once.
- Perci82 Dev: the release binaries are built without symbol tables, so the packages are smaller.
- Perci82 Dev: the interface-load and checksum error messages are in English.
- Perci82 Dev: Diagnostics counts orphan folders without computing their size, and moving an orphan folder to the trash no longer walks every orphan folder.
- Perci82 Dev: Dart + Flutter adds the `flutter/agent-plugins` marketplace to Claude Code at the same pinned commit as Codex (needs Claude Code 2.1.324 or later).

### Security

- Perci82 Dev: importing AI contexts refuses a folder outside both the home folder and the workspace until you choose it with **Change folder**.
- Perci82 Dev: Antigravity IDE no longer makes any file of the chosen archive setuid root. Google publishes no checksum to confirm the archive is genuine, so `chrome-sandbox` stays a plain file and the menu entry runs the IDE with `--no-sandbox`; **Update** removes the setuid permission an earlier version gave it.
- Perci82 Dev: the Claude Code, Antigravity CLI, OpenCode, Zed, Kitty and Starship installers download the vendor's script in full before running it, so a download cut short never runs part of a script.
- Perci82 Dev: the update check no longer uses the GitHub CLI's token or `GH_TOKEN`/`GITHUB_TOKEN`; only an optional `PERCI82_GITHUB_TOKEN` is read.
- Perci82 Dev: the package repository site verifies each package's build attestation before signing it.
- Perci82 Dev: the windows' Content Security Policy forbids form submission (`form-action 'none'`).
- Perci82 Dev: the environment entries of commands run with the password are validated and passed after `env --`, and every program run with the password is named by its absolute path in a root-owned folder.
- Perci82 Dev: the Git accounts and AI contexts imports refuse a file that changed after the preview, like the Docker import.
- Perci82 Dev: reading the state of an account's repositories no longer runs a repository's `core.fsmonitor` command, and takes no optional git locks.
- Perci82 Dev: registering an MCP server with Claude Code fails when `~/.claude.json` can't be read, instead of skipping the check for an entry Perci82 Dev did not create.
- Perci82 Dev: removing a skill removes it only when it was installed from the catalogue's repository; a skill with the same name from another repository is kept, with a warning.
- Perci82 Dev: an MCP release binary that is a symlink is never treated as Perci82 Dev's own, so it is never replaced or removed.

### Fixed

- Perci82 Dev: turning the tray on is refused, with the reason, when the desktop panel shows no tray icons (GNOME without the AppIndicator extension), and closing the window then quits instead of hiding it where it can't be reached.
- Perci82 Dev: the Dolphin "Open in" entry quotes its command the way desktop entries require, so Dolphin runs it.
- Perci82 Dev: a repository whose git commands hang no longer holds up the repository list.
- Perci82 Dev: the PHP version list of a Moodle app stays usable when no version matches.
- Perci82 Dev: the tray icon reports an error instead of staying invisible when its D-Bus name is already taken.
- Perci82 Dev: when the session ends or the app is stopped from outside while an action runs, the app waits for the action (up to 30 seconds), cancelling it first when it can be cancelled.
- Perci82 Dev: the packages depend on pkexec (`pkexec` on apt, `polkit` on dnf), which asks for the password; when it is missing, actions that need the password say which package to install instead of failing with a bare error.
- Perci82 Dev: Settings → Work Environment saves the backups folder and turning localhost on or off again, instead of failing with "Perci82 Dev does not write the setting". Uninstalling Perci82 Dev removes those two settings too, and the uninstall page lists them and `ai_context_groups` among the keys to delete by hand.
- Perci82 Dev: removing a terminal's **Open in** entries deletes only the Nautilus and Nemo scripts Perci82 created. A script of yours with the same name is kept, instead of being replaced and later deleted, and one an earlier version saved as `.perci-bak` is put back.
- Perci82 Dev: repository files never copy what a `.gitignore` link points to (such as a file in `~/.ssh`) into the repository, and **Remove** no longer deletes files outside the repository through a folder that is a link.
- Perci82 Dev: error messages no longer start with "RuntimeError:".
- Perci82 Dev: Settings → Work Environment keeps its switches and folder buttons disabled while a change is saved, so quick clicks can't leave the tab showing something other than what was saved.
- Perci82 Dev: removing a container while Docker doesn't answer keeps it registered, instead of dropping it from Perci82 Dev and leaving the container behind.
- Perci82 Dev: when updating the Nginx network names of the Behat test sites fails, Nginx is put back on the Docker network without them, so the apps stay reachable; if that fails too, the action reports an error instead of a warning.
- Perci82 Dev: **Install Moodle** creates the database before cloning, and empties the folder again when `config.php` can't be written, so a failed installation can be retried.
- Perci82 Dev: Start, Stop, Restart and Remove show Docker's own message when they fail, such as "port is already allocated".
- Perci82 Dev: **Quit** at the end of an uninstall is refused while an action runs, like closing the window.
- Perci82 Dev: importing Docker settings mounts development folders inside the workspace this machine already had, not only inside the home folder.
- Perci82 Dev: a file picked to be opened (an SSH key, an export to import) can no longer be written to; only paths picked in a save dialog are. A new repository's folder can no longer lead outside the account folder through a link.
- Perci82 Dev: turning the tray icon on when the setting can't be saved removes the icon again, and an icon that can't be shown is no longer saved as on.
- Perci82 Dev: a file name typed in a save dialog without `.yaml` no longer replaces an existing `<name>.yaml` without asking.
- Perci82 Dev: moving an orphan folder to the trash waits for the running action, so it can't trash the folders of an app being created.
- Perci82 Dev: **Normalize permissions** gives up after the same scan time limit as the folder list.
- Perci82 Dev: choosing a container kind before the Create Container form has loaded no longer shows an unexpected error, and a late MariaDB password no longer clears the form.
- Perci82 Dev: the Git account passphrase and token are cleared on **Cancel**, on leaving the form and after a failed save.
- Perci82 Dev: the buttons of a table opened while an action runs start disabled.
- Perci82 Dev: a theme that can't be saved goes back to the previous choice.
- Perci82 Dev: a mandatory step of a password-protected batch that fails with status 97 is reported as a failure, not as "completed with warnings".
- Perci82 Dev: the configuration file is synced to disk after it is renamed into place.
- Perci82 Dev: cancelling a repository check reports the cancellation instead of "timed out" for each repository.
- Perci82 Dev: restoring a backup into one database also refuses files that switch or create databases with `CREATE SCHEMA`, `connect`, `\u` or a `USE` after a comment, and the client skips statements meant for another database.
- Perci82 Dev: the systemd unit of a mounted development folder escapes `%` in its description.
- Perci82 Dev: removing an app container also deletes its PHP settings folder (`~/.perci/appstack/php-conf/<folder>`).
- Perci82 Dev: Docker status checks and Diagnostics give up after 15 seconds when the Docker daemon doesn't answer, instead of hanging the screen.
- Perci82 Dev: validation errors about the app type, Behat on non-Moodle apps, unknown tools and invalid Docker export files are translated.
- Perci82 Dev: an app whose start or worker command has a line break is refused when created or edited, not only on import.
- Perci82 Dev: when git can't list a project's tracked files while applying an AI context, the run log warns that `build/`, `out/`, `env/` and `.next/` stay hidden from the agents.
- Perci82 Dev: reinstalling Android Studio no longer warns that `/opt/android-studio.old` could not be removed; its contents are deleted and the empty folder goes at the next install.
- Perci82 Dev: when moving the new Android cmdline-tools into place fails, the previous `cmdline-tools/latest` is restored instead of being lost.
- Perci82 Dev: Rust and AppImageTool fail with a clear message on architectures other than x86_64 and arm64, instead of downloading the x86_64 binary.
- Perci82 Dev: an HTTP error from go.dev is reported with its status code, not as a JSON decode error.
- Perci82 Dev: removing Go, Rust or Flutter takes the PATH line out of `~/.bashrc`, `~/.zshrc` and fish's `config.fish`, even if the shell changed since the install.
- Perci82 Dev: Starship warns when it can't update a shell startup file.
- Perci82 Dev: the Docker package check (`apt-cache`) stops when the action is cancelled.
## [System 1.6.0] - 2026-12-15

### Changed

- Perci82 System follows the revised OITO2 design system: new colors in every scheme and preset, and corners of 2 px on check boxes and 8 px elsewhere. When following the system, the accent color is matched by hue to the closest of the six OITO2 accents (blue, cyan, green, orange, purple and pink), which replace the nine of before: GNOME's teal becomes cyan, yellow becomes orange, red becomes pink and slate becomes blue, and a gray accent gets blue.

## [Dev 1.9.0] - 2026-12-15

### Changed

- Perci82 Dev follows the revised OITO2 design system: new colors in every scheme and preset, and corners of 2 px on check boxes and 8 px elsewhere. When following the system, the accent color is matched by hue to the closest of the six OITO2 accents (blue, cyan, green, orange, purple and pink), which replace the nine of before: GNOME's teal becomes cyan, yellow becomes orange, red becomes pink and slate becomes blue, and a gray accent gets blue.

### Fixed

- Perci82 Dev: the scrollbar of a screen that scrolls no longer covers the right edge of its content.

## [System 1.5.0] - 2026-12-15

### Added

- Perci82 System: Overview has a **System health** section with the free space of `/` (and of `/home` when it is a disk of its own, marked when under 10% or 5 GiB), memory, swap, uptime, a notice when the system needs a restart, the number of pending updates and a Diagnostics card.
- Perci82 System: Update OS & Apps shows what is pending before running, grouped into system packages, Snaps and the system's and the user's Flatpaks, without a password; on apt systems it says when the package list was last refreshed. The update ends with a notice when the system needs a restart.
- Perci82 System: Update OS & Apps has two more options, both unchecked: **Create a Timeshift snapshot first** (when Timeshift is set up; if the snapshot fails, nothing is updated) and **Update the firmware (fwupd)**.
- Perci82 System: Post-install has a **Pending items** card listing, in order, every item not applied yet, and **Apply pending**, which applies them all; the video drivers, the Budgie backports and the additional drivers are left to the user. An item that fails doesn't stop the others, but skips the ones that depend on it.
- Perci82 System: Flatpaks has three tabs: **Suggested apps** (the list it already had, with the installed applications that have an update marked), **Search Flathub**, to install any other application, and **Installed apps**, every installed Flatpak application with its update mark and **Remove**.
- Perci82 System: a **Cleanup** screen shows the size of the downloaded packages, the journal logs, the unused Flatpak runtimes, the thumbnail cache and the trash, and cleans the checked ones.
- Perci82 System: a **Diagnostics** screen checks the package manager, half-installed packages, disk space, a pending restart, the PolicyKit authentication agent, Flathub and the post-install profile, without changing anything, with a button to the screen that fixes each problem.
- Perci82 System: Settings → **System tray** shows Perci82 System in the tray and starts it hidden with the session; it checks for updates every 6 hours and shows a desktop notification when there are new ones. The tray menu has Open, **Check for updates** and Quit.

### Changed

- Built with the stable Wails v3.1.0, which replaces the v3.0.0-beta.28 pre-release.
- Perci82 System: About, the application menu entry and the package describe the new system health, cleanup and diagnostics.

### Fixed

- Perci82 System: Overview no longer shows "To update, run in a terminal:" with an empty command when there is no command to show, and the uninstall window no longer shows an empty command row with Copy before uninstalling.

## [Dev 1.8.0] - 2026-12-15

### Added

- Perci82 Dev: Settings → Work Environment sets up the workspace structure: the localhost folder (on by default), the DevNotes folder and a new Backups folder, each with a created/not created badge, a default folder inside the workspace and a Create structure button for the missing ones. While the localhost folder is off, no container can be created or imported.
- Perci82 Dev: the MariaDB Backup can save one database instead of all of them, and Restore can load a one-database backup into an existing or new database, leaving the others alone.
- Perci82 Dev: with a Backups folder set, the MariaDB backup and restore dialogs open in its `mariadb/` subfolder and every export and import dialog in `exports/`; the automatic backup before a MariaDB image update goes to `mariadb/auto/` instead of `~/.perci/appstack/backups`.
- Perci82 Dev: PHP apps have an **Xdebug** mode (Off, `debug`, `develop,debug` or `coverage`). Editing only Xdebug or the PHP memory limit restarts the container instead of recreating it.
- Perci82 Dev: three optional shared containers in Create Container: **Mailpit** (`axllent/mailpit:v1.34.1`) catches the apps' e-mail at `mailpit:1025` and shows it at `https://mailpit.localhost`; **Redis** (`redis:8.12.2-alpine`, a security release adopted before the usual 14 days) at `redis:6379`; **Adminer** (`adminer:6.3.1`) at `https://adminer.localhost` for MariaDB's databases. They are listed in Manage Containers (with **Open in the browser** for the web ones), exported and imported, and updated by **Update images**. The Moodle configuration shows the `smtphosts` line when Mailpit exists and the Redis session lines when Redis exists.
- Perci82 Dev: Docker → Diagnostics checks the workspace, Docker, the ports of Nginx and MariaDB, the mkcert CA and certificate, the development folders, the images and the orphan folders without changing anything, and shows what to do for each problem, with a button to the screen that fixes it. A Diagnostics card in Overview shows the number of problems.
- Perci82 Dev: Docker → Orphan Folders lists the folders of `localhost/html`, `data` and `logs` that no container owns, with their sizes, and moves the chosen ones to the system trash; without a trash nothing is removed.
- Perci82 Dev: Moodle apps have a **Moodle cron (every minute)** option, run by a timer of the user's systemd (no password, only while the session is open) and skipped while the container is stopped. Manage Containers shows the last run of each app's cron; turning it off or removing the app removes the timer.
- Perci82 Dev: **Install Moodle**, in the row of a Moodle app with an empty folder, clones the chosen stable branch of the app's Moodle version, creates its database, writes `config.php` (never over an existing one) and runs `composer install`, ending with the address of the web installer.

### Changed

- Built with the stable Wails v3.1.0, which replaces the v3.0.0-beta.28 pre-release.
- Perci82 Dev: Environment → Prerequisites installs the Wails3 CLI v3.1.0.
- Perci82 Dev: Settings is split into the General tab (language, theme, system tray) and the Work Environment tab (workspace, its structure, Normalize permissions). The workspace is saved as soon as it is picked.
- Perci82 Dev: the PHP images come with Composer 2.11.3, moodle-cs 3.9.2 and, for PHP 8.3 and later, PHPUnit 12.5.45. **Update image** rebuilds an existing image with them.

### Fixed

- Perci82 Dev: Overview no longer shows "To update, run in a terminal:" with an empty command when there is no command to show, and the uninstall window no longer shows an empty command row with Copy before uninstalling.
- Perci82 Dev: the workspace can no longer change while containers or Development Folders are registered, which left their containers, mounts and app commands pointing at the old folder.

## [Dev 1.7.0] - 2026-12-11

### Security

- Built with Go 1.27.5, which fixes vulnerabilities in the standard library's `net/http` and `encoding/json` (GO-2026-7037, GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052). Building from source requires Go 1.27.5 or later.

### Changed

- Perci82 Dev: the AI Contexts side list is now **Manage Categories**, **Manage Groups**, **Manage Projects**, **Manage Contexts** and **Export/Import**. **Manage Groups** only creates, edits and deletes the groups, in a table with each group's DevNotes base and number of projects. **Manage Projects** lists every project again, with a **Group** column and a group filter, and its form picks the **Group** next to the **Category**.
- Perci82 Dev: a registered project may now join a group, leave it or change groups when its context is applied again; its notes folder follows the group and is moved or kept as with any change of notes folder.
- Perci82 Dev: the `AGENTS.md` of a project in a group now tells the agent to analyse the group folder to understand the whole project before a task. Projects in groups show as outdated until updated.
- Perci82 Dev: the AI agents are listed as Claude Code, Gemini, Antigravity, ChatGPT CLI (Codex) and OpenCode, under a line saying which agents the contexts are created for; the categories screen describes categories as only a way to organize the projects.

## [System 1.3.2] - 2026-12-11

### Security

- Built with Go 1.27.5, which fixes vulnerabilities in the standard library's `net/http` and `encoding/json` (GO-2026-7037, GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052). Building from source requires Go 1.27.5 or later.

## [Dev 1.6.0] - 2026-12-10

### Added

- Perci82 Dev: **project groups** in AI Contexts. The new **Project groups** screen creates groups of projects that share a notes folder (name, folder inside the project notes folder, optional instructions) and adds projects to the chosen group, each with its own notes folder (with its `PROJECT.md`) inside the group folder. The agents of a group's projects may write the whole group folder, and their `AGENTS.md` tells them to use the group's `INDEX.md` to find, ask about and record the subfolders of shared work, plus the group's instructions. A project doesn't move between groups: it is removed and applied again on the other screen; one whose notes folder already is the chosen folder is added without moving anything. Export/Import carries the groups.

### Changed

- Perci82 Dev: the AI Contexts side list is now **Manage Categories**, **Projects**, **Project groups**, **Manage Contexts** and **Export/Import**. **Projects** (formerly Manage Projects) lists only the projects without a group, and the categories moved from a tab to their own screen.

## [Dev 1.5.0] - 2026-12-09

### Added

- Perci82 Dev: **Notes folder** in AI Contexts → Manage Projects → Apply context chooses each project's notes folder anywhere inside the project notes folder (for example `<notes folder>/clients/<project>`), typed or picked. The generated contexts point the agents at it; changing it moves the current notes there when the new folder is missing or empty. The project's details show it, and Export/Import carries it relative to the project notes folder.

## [Dev 1.4.1] - 2026-12-02

### Changed

- Perci82 Dev is now part of OITO2 APPS: new app icon in the menu, the window and the packages, and the OITO2 APPS logo in the About tab. The copyright holder, shown in the About tab and the package, is now written OITO2.

## [System 1.3.1] - 2026-12-02

### Changed

- Perci82 System is now part of OITO2 APPS: new app icon in the menu, the window and the packages, and the OITO2 APPS logo in the About tab. The copyright holder, shown in the About tab and the package, is now written OITO2.

## [Dev 1.4.0] - 2026-12-01

### Added

- Perci82 Dev: an **About** tab, after Settings, with the oito2 LABS logo, the app's version and description, its copyright and license, links to the repository, the documentation, issue reporting and the release notes, and the third-party credits.
- Perci82 Dev: **Filter by app** in Docker → Development Folders → Mounted folders, shown when two or more apps have mounted folders.
- Perci82 Dev: **Normalize permissions** in Settings removes the group and other write permission from your folders and files in the workspace folders MEGAsync syncs, chosen in a window that counts what will change. Execution permission, private files, links, the MariaDB data and the mounted development folders are left as they are.

### Changed

- Perci82 Dev: the PHP images pin PHPUnit 10.5.67, 11.5.58 and 12.5.44; **Update image** rebuilds an image with them.

### Fixed

- Perci82 Dev: **Update image** now also runs `composer install` in a running Moodle app whose folder has `composer.json` but no `vendor/`, as creating or recreating it does.

## [System 1.3.0] - 2026-12-01

### Added

- Perci82 System: an **About** tab, after Settings, with the oito2 LABS logo, the app's version and description, its copyright and license, links to the repository, the documentation, issue reporting and the release notes, and the third-party credits.

## [Dev 1.3.1] - 2026-11-30

### Added

- Perci82 Dev: creating or recreating a Moodle app whose folder has `composer.json` but no `vendor/` runs `composer install` in its container (development packages included), so Moodle's server checks find the Composer dependencies. A failure is only a warning in the run log.

### Changed

- Perci82 Dev: **Behat configuration** is now **Moodle configuration** and shows on every Moodle app. Its `config.php` lines start with `$CFG->wwwroot` at the app's `https://` address and, for Moodle 5.0 and `5.1+`, `$CFG->routerconfigured = true;`; the Behat lines and commands follow when the Behat test site is on.
- Perci82 Dev: the PHP images set `zend.exception_ignore_args = On`, as Moodle's environment check recommends. **Update image** rebuilds an image with it.

## [Dev 1.3.0] - 2026-11-24

### Added

- Perci82 Dev: AI Contexts projects can be filed under **categories**. The new **Categories** tab adds, renames and deletes them (a deleted category leaves its projects without one; no project file changes). **Apply context** gets a **Category** select, and **Applied contexts** a **Filter** by category; **Update all** then covers only the folders shown. Export and import carry each folder's category, creating the missing ones.
- Perci82 Dev: a **+** button in **Applied contexts** shows a folder's category, standards and agents as badges.
- A weekly workflow checks the tool versions the PHP images pin (Composer, PHPUnit, PHP_CodeSniffer, moodle-cs, PHPCSExtra, PHPCSUtils) against their newest releases at least 14 days old.

### Changed

- Perci82 Dev: **AI Contexts → Apply Context** is now **Manage Projects**. In its **Apply context** tab the folder alert reads "Choose the project folder", the category comes before the name, separators set off **AI agents** (shown disabled until a folder is chosen) and **Project type**. **Applied contexts** shows only **Name**, **Folder**, **State** and the actions; the **Export** list shows each folder's name, path, and applied agents and contexts as badges.
- Perci82 Dev: AI contexts no longer keep `dist/` out of the agents' reach (`.aiexclude`, `.geminiignore` and Claude Code's read rules); `build/`, `out/` and `.next/` still are. Use **Update** on a project to regenerate its files.
- Perci82 Dev: the PHP images pin Composer 2.11.2, PHPUnit 10.5.66, 11.5.57 and 12.5.43, PHP_CodeSniffer 3.13.6 and moodle-cs 3.9.0; **Update image** rebuilds an image with them.
- Perci82 Dev: AI Contexts' **Apply**, **Update**, **Update all** and **Import** no longer keep a `.perci-bak` copy of each replaced file on their own: when existing files would be replaced, the confirmation offers **Keep a .perci-bak copy of the replaced files**, unchecked each time.
- Perci82 Dev: icon buttons of the tables have no background in any state; the icon takes the theme's accent color on hover (red for a removal).

### Fixed

- Perci82 Dev: in Docker → Create Container, the Nginx and Selenium explanations and the Behat test site hint no longer widen the form with a horizontal scroll bar; the Nginx and Selenium ones are now an information alert, with the noVNC address and password set apart.
- The package repository at `https://oito2.github.io/perci82/` lacked Perci82 Dev 1.2.0: when both apps are tagged on the same commit, GitHub Pages kept the first release's site. Now only the release run that finds every release of its commit published deploys the site, and the site can be rebuilt by hand from a new commit (Actions → Pages → Run workflow).
- `install.sh` stopped with "This release has no WebKitGTK 6.0" on releases that have it (Ubuntu 24.04 and its derivatives among them): its check failed whenever `apt-cache` kept writing after the line it looked for.

## [Dev 1.2.0] - 2026-11-19

### Added

- Perci82 Dev is published as `.deb` and `.rpm` packages for amd64 (Debian 13+, Ubuntu 24.04+, Linux Mint 22+, LMDE 7+, Zorin OS 18+, Pop!_OS 24.04+ and Fedora 40+), in a signed `apt`/`dnf` repository at `https://oito2.github.io/perci82/` (key `A1B1 AC75 B535 0344 B6C8  043C FF9E 1B0F 3C2A 545F`), so `apt upgrade` and `dnf upgrade` update it. Each release also attaches the packages, their `checksums.txt` and build attestations.
- Perci82 Dev: Overview → Updates shows, when a newer release exists and the app runs from its package, the command that installs it, with **Copy**.
- Perci82 Dev: after **Uninstall**, a window shows the command that removes the package, with **Copy** and **Close the app**.

### Changed

- One install script, `install.sh`, installs Perci82 Dev, Perci82 System or both: it asks which ones, or takes `system`, `dev` or `all` as arguments. It adds the package repository (checking the key's fingerprint) and installs the packages; `install-system.sh` and `install-dev.sh` are gone.
- Perci82 Dev is installed as `/usr/bin/perci82-dev`; an older `/usr/local/bin/perci82-dev` comes first in `PATH` and must be removed (`sudo rm -f /usr/local/bin/perci82-dev`).
- Perci82 Dev: the update check reads the newest version from the repository site (`latest/dev.json`) and falls back to the GitHub API, authenticated with the GitHub CLI's token when there is one.
- Perci82 Dev: **Uninstall** removes the app's settings and data but no longer its binary, menu entry or icons, which belong to the package, and no longer closes the window on its own.

### Removed

- Perci82 Dev: the built-in self-update (**Update** button). The package manager updates the app.
- The standalone binary (`perci82-dev-linux-amd64`) and the menu entry archive (`perci82-dev-menu.tar.gz`) are no longer published.

### Fixed

- The installer and the update check failed with HTTP 403 when GitHub's limit for requests without login (60 an hour per address) was reached, common on shared networks: the installer no longer uses the GitHub API, and the update check asks it only when the repository site can't answer.

## [System 1.2.0] - 2026-11-19

### Added

- Perci82 System is published as `.deb` and `.rpm` packages for amd64 (Debian 13+, Ubuntu 24.04+, Linux Mint 22+, LMDE 7+, Zorin OS 18+, Pop!_OS 24.04+ and Fedora 40+), in a signed `apt`/`dnf` repository at `https://oito2.github.io/perci82/` (key `A1B1 AC75 B535 0344 B6C8  043C FF9E 1B0F 3C2A 545F`), so `apt upgrade` and `dnf upgrade` update it. Each release also attaches the packages, their `checksums.txt` and build attestations.
- Perci82 System: Overview → Updates shows, when a newer release exists and the app runs from its package, the command that installs it, with **Copy**.
- Perci82 System: after **Uninstall**, a window shows the command that removes the package, with **Copy** and **Close the app**.

### Changed

- One install script, `install.sh`, installs Perci82 System, Perci82 Dev or both: it asks which ones, or takes `system`, `dev` or `all` as arguments. It adds the package repository (checking the key's fingerprint) and installs the packages; `install-system.sh` and `install-dev.sh` are gone.
- Perci82 System is installed as `/usr/bin/perci82-system`; an older `/usr/local/bin/perci82-system` comes first in `PATH` and must be removed (`sudo rm -f /usr/local/bin/perci82-system`).
- Perci82 System: the update check reads the newest version from the repository site (`latest/system.json`) and falls back to the GitHub API, authenticated with the GitHub CLI's token when there is one.
- Perci82 System: **Uninstall** removes the app's settings and data but no longer its binary, menu entry or icons, which belong to the package, and no longer closes the window on its own.

### Removed

- Perci82 System: the built-in self-update (**Update** button). The package manager updates the app.
- The standalone binary (`perci82-system-linux-amd64`) and the menu entry archive (`perci82-system-menu.tar.gz`) are no longer published.

### Fixed

- The installer and the update check failed with HTTP 403 when GitHub's limit for requests without login (60 an hour per address) was reached, common on shared networks: the installer no longer uses the GitHub API, and the update check asks it only when the repository site can't answer.

## [Dev 1.1.0] - 2026-11-18

### Added

- Perci82 Dev: Moodle apps have a **Behat test site** option (off by default). When on, Nginx also serves the app's folder at `http://<folder>-behat.test` over HTTP, without the `/behat/` and `/fixtures/` blocks of the app's own site, and the Nginx container answers to that name on the Docker network, so Behat in the app container reaches it. Turning the option on or off reconnects Nginx to the network without recreating it. The name stays outside `.localhost`, which PHP's curl and Chrome resolve to the loopback address.
- Perci82 Dev: **Behat configuration** in Docker → Manage Containers shows the lines to add to the app's `config.php` (Perci82 Dev never edits it) and the commands that initialize the test site and run the scenarios of the app's mounted plugins, each with **Copy**.
- Perci82 Dev: an optional shared **Selenium** container (`selenium/standalone-chrome:4.52.0-20261101`, 2 GB `/dev/shm`, two sessions, noVNC at `http://localhost:7900`) runs Chrome for the `@javascript` Behat scenarios of every Moodle app. It is created, managed, updated, exported and imported like Nginx and MariaDB, removed by the uninstall with the other containers, and doesn't start again on its own after the computer restarts. `selenium` is now a reserved app folder name.
- Perci82 Dev: the PHP Perci82 AI context of Moodle apps gains a "Moodle Tests" section — PHPUnit, and the Behat site, `config.php` lines and commands, following the app's Behat option and the Selenium container. Projects with the context applied show as outdated until updated.

### Changed

- Perci82 Dev: the Moodle AI context explains that Behat can't use a `*.localhost` site name inside containers, that the Behat site must not block `/behat/` and `/fixtures/`, and that `@javascript` scenarios need a WebDriver browser set in `$CFG->behat_profiles`.

## [Dev 1.0.2] - 2026-11-17

### Fixed

- Perci82 Dev: the PHP images lacked the `en_AU.UTF-8` locale, so Moodle's PHPUnit refused to initialize ("Required locale 'en_AU.UTF-8' is not installed"). The images now generate `en_AU.UTF-8` and `pt_BR.UTF-8`; existing containers get them with Docker → Gerenciar Contêineres → Recriar, which rebuilds the image.

## [System 1.0.1] - 2026-11-16

### Fixed

- Perci82 System: the symbolic app icon is drawn with filled shapes, so desktops that recolor symbolic icons show the gear instead of a solid shape.

## [Dev 1.0.1] - 2026-11-16

### Fixed

- Perci82 Dev: the system tray icon did nothing when clicked, and turning the tray on with the app already open showed an icon without a menu; turning it off now removes the icon at once. The tray now uses its own StatusNotifierItem implementation.
- Perci82 Dev: the tray icon was always white, invisible on light panels. It is now the symbolic app icon, drawn by the panel in its own text color, with the white or graphite pictogram as fallback following the desktop's color scheme. The symbolic app icon is drawn with filled shapes, so desktops can recolor it.

## [Dev 1.0.0] - 2026-11-16

First release of Perci82 Dev.

### Added

- Documentation of every Perci82 Dev screen, of installing and of uninstalling, in English (`docs/en/dev/`) and Portuguese (`docs/pt-br/dev/`).
- **Perci82 Dev** (`perci82-dev`), split from Perci 1.9.0: the development screens (Ambiente, Docker, Repositórios, Contextos de IA, Skills & MCPs) and the system tray.
- A new icon, under the application ID `io.github.oito2.perci82.dev`.
- The installer `install-dev.sh`: it installs Perci82 Dev's newest release with its application menu entry and offers to remove the old Perci (`prci`), keeping `~/.perci`.
- Configurações → Idioma chooses between "Definido pelo sistema" (Portuguese when the system language is Portuguese, English otherwise), Português (Brasil) and English, saved as `language`. The switch applies at once, without a restart, including the tray menu. Every screen is translated, including the progress messages of the actions; technical error details are shown in English.
- Docker → Pastas de Desenvolvimento, which replaces Dev Tools → Plugins Moodle, mounts a development folder into any app container: as a plugin in a Moodle app (as before), or at a folder relative to the project root in PHP, Genérico, Node and PHP + Node apps (inside `api/` or `app/` for PHP + Node). Nginx is restarted only for the apps it serves. The mounts stay recorded under `moodle_plugins`, so the settings and Docker export files of Perci 1.9 keep working.
- Each app container gets one command named after its folder in `~/.local/bin` (for example `loja composer install`, `mdle-401 phpcs --standard=moodle local/x`, `site npm test`): a subcommand picks the tool (composer, phpunit, phpcs, phpcbf, and npm in Node and PHP + Node apps), anything else runs through `php` (`node` in Node apps), the working folder inside the container follows the current folder, and host paths into the project are rewritten. It replaces the `php-<app>`, `composer-<app>`, `phpcs-<app>`, `phpcbf-<app>`, `phpunit-<app>` and `npm-<app>` commands when the container is created, recreated or edited; Gerenciar Contêineres offers to switch an app without recreating it. When another program already has the app's name, the command is not created and the old ones are kept.
- Criar Contêiner and Editar have a checklist of the command's tools (Composer, PHPUnit, PHP_CodeSniffer and, for Moodle, moodle-cs), saved as `disabled_tools`; a tool turned off answers that it isn't enabled. The PHP image adds the Moodle coding standard (moodle-cs 3.7.0, with PHPCSExtra 1.5.1 and PHPCSUtils 1.2.3, checked by SHA-256), which phpcs and phpcbf know in the Moodle apps with moodle-cs on.
- Configurações → Anotações de projeto sets a folder for project notes, saved as `project_notes_path`. With it, applying an AI context gives the project a notes folder `<folder>/<project>` (PROJECT.md, notes/, plans/, references/) outside the repository: the project rules move there from `.instructions/PROJECT.md` (kept as `PROJECT.md.perci-bak`; rules written in AGENTS.md move too), and the agent files point at it and let Claude Code, Gemini, Codex and OpenCode read and write it (`.claude/settings.json`, `.gemini/settings.json`, `.codex/config.toml`, `opencode.json`). Without the setting, nothing changes.
- The "PHP Perci82" standard (in the Moodle plugin and PHP + Slim presets) writes `.instructions/PHP-PERCI82.md` from the settings of the Docker app that holds the project, as its project root or a mounted development folder: its command and tools, versions, URL, folders, database (without the password), mounts and logs. It is rewritten when the app changes and skipped when no app holds the project. It also lets the agents run the app's command without asking (`.claude/settings.json`, `.gemini/settings.json`, `.codex/rules/perci.rules`, `opencode.json`).
- Skills & MCPs → MCPs offers Build82 (Moodle context) and Sync82 (project memory): installing one downloads the binary of its latest release from GitHub (`oito2/mcp-build82`, `oito2/mcp-sync82`), checks it against the release's `checksums.txt` (SHA-256), installs it as `~/.local/bin/build82` or `~/.local/bin/sync82` and registers it with Claude Code, Codex and Antigravity. Atualizar installs a newer release when there is one; Remover deletes the binary once no scope registers it. The installed release is shown in the list and saved under `mcp_binaries`. A binary or a registration with the same name that Perci did not create is kept, never replaced. Build82's Moodle folder is set afterwards through its `init_moodle_context` tool.
- The "Open in <terminal>" entries that Terminais adds to the Nautilus, Nemo and Dolphin context menus follow the chosen language.
- Contextos de IA → Gerenciar Contextos: the "Contextos do Perci82" tab lists the standards Perci82 Dev ships, each with Visualizar (read only), and the "Contextos personalizados" tab creates, views, edits and deletes your own contexts (name, an optional "Quando usar" sentence and the content), saved in `~/.perci/user-contexts/`. They show in Aplicar Contexto under "Contextos Personalizados" and are written as `.instructions/CUSTOM-<ID>.md`, listed in `AGENTS.md` and loaded by Claude Code in every session. Editing one marks the projects that use it as outdated; deleting one is refused while a registered folder uses it. The AI contexts export file carries the custom contexts its folders use, and importing it creates the missing ones.

### Changed

- The tray opens only the Contêineres window; the Atualizar Sistema shortcut was removed.
- Visão Geral shows the Docker containers running, the Git accounts and their repositories, and the version with an update badge. Desinstalar opens a confirmation window with the options: the Docker, repositories and AI contexts backups (each saved to its own file), removing the Docker containers, and "Também remover configurações".
- The login autostart entry is `~/.config/autostart/io.github.oito2.perci82.dev.desktop`.
- Releases are tagged `dev-vX.Y.Z`. Self-update looks only at Perci82 Dev's releases, and uninstall removes only its binary, menu entry and icons; "Também remover configurações" removes only its settings, its Docker stack files and its Git account files, and `~/.perci` only when neither Perci82 System nor the old Perci is installed and nothing else is left in it.
- Perci82 Dev shares `~/.perci/config.yaml` safely with Perci82 System: each app writes only its own settings and leaves the others, including settings it doesn't know, exactly as they were. Settings saved by Perci 1.9 and its export files keep working.
- Actions that need administrator rights never run in both apps at once: while one app runs such an action, the other refuses with a message naming that app.
- Building from source requires Go 1.27.4 or later.
- New window layout: sections as tabs at the top (Visão Geral, Ambiente, Docker, Repositórios, Contextos de IA, Skills & MCPs, Configurações), a side list for the screens of a section (the Git accounts are grouped under "Contas" in Repositórios; Contextos de IA has Aplicar Contexto, Gerenciar Contextos and Exportar/Importar), and the screen's own tabs below its title. The window is at least 1180 × 640 px.
- The Svelte MCP entry is named "Svelte MCP"; its description says it is the official one.
- The Moodle and PHP + Slim standards no longer describe the `php-<app>` wrappers or the Docker setup; that is in PHP Perci82.
- AI contexts no longer keep `vendor/` out of the agents' reach (`.claude/settings.json`, `.aiexclude`, `.geminiignore`): applying or updating a context removes that rule from projects that have it.
- Themes come from the oito2 design system: Configurações → Tema offers "Definido pelo sistema", which follows the desktop's light or dark preference, accent color and high contrast (and changes with them while the app is open), and the 13 oito2 presets (Everforest, Rosé Pine, Nord, Dracula/Alucard, Catppuccin). A daisyUI theme saved by Perci 1.9 shows as "Definido pelo sistema" until another theme is chosen.
- Contextos de IA → Aplicar Contexto (formerly Configurar Projeto) holds the registered folders in its "Contextos aplicados" tab (formerly Gerenciar Contextos), with more space between the form's fields; Exportar/Importar has an Exportar and an Importar tab; the project type that matches no preset reads "Customizado".
- Repositórios → Gerenciar Repositórios is now Repositórios → Exportar/Importar, as in Docker.
- Docker → Pastas de Desenvolvimento → Pastas montadas: the button that rewrites outdated mount units reads "Corrigir".
- The export files of Docker, Repositórios and Contextos de IA, and the uninstall backups, get the `.yaml` extension when the name typed in the save window has no `.yaml` or `.yml` extension.
- Focused text fields and selects no longer show a thick outline around them; their border takes the theme's accent color instead.
- Ambiente installs and updates prerequisites and Flutter's packages only on Ubuntu 24.04, Debian 13, Linux Mint 22, LMDE 7, Zorin OS 18, Pop!_OS 24.04 or later: older releases lack packages such as `libfuse2t64` and `openjdk-21-jdk`, and get a message naming the release needed.

### Removed

- The sidebar mascot's app icon choice (Ícone do Aplicativo): the app has a single icon.
- The daisyUI themes of Perci 1.9 (light, dark, cupcake, synthwave, retro, valentine, halloween, garden).
- The sidebar, its breadcrumb and the mascot logo, replaced by the section tabs; the sidebar logo choice (Logo da Sidebar) in Configurações went first, and a logo saved by Perci 1.9 is kept in `config.yaml` but no longer shown.

### Fixed

- The PHP images pick the PHPUnit release by the image's full PHP version: 9.6 for PHP 7.4 and 8.0 (they got 12.5 and 10.5, which don't run there), 10.5 for 8.1, 11.5 for 8.2 and 8.3, and 12.5 for 8.4.
- Ambiente → Docker Engine installs on Debian, where Compose v2 is the `docker-compose` package (`docker-compose-v2` exists only on Ubuntu and its derivatives).
- Contextos de IA no longer fails to preview, update or remove a project whose Claude Code rule for PHP Perci82 is still there after the standard was unchecked or its Docker app was removed.
- Contextos aplicados → Alterar opens the Aplicar contexto tab on the row's folder (it opened without a folder).
- The "Tipo de projeto" select no longer shows its first option as the raw key `aic.custom` when the screen loads before the translations.
- "Também remover configurações" removes `~/.perci/appstack` only together with the Docker containers, which still use it, and always keeps the MariaDB backups in `~/.perci/appstack/backups`.
- Two projects in different places with the same folder name no longer share a notes folder: the second gets `<name>-2` (`-3`…), saved in its context's record as `notes`, so it never moves.
- Ambiente finds the tools whose installers only change the shell startup files when Perci82 Dev was opened from the desktop menu: Go (`/usr/local/go/bin`, `~/go/bin`), Rust (`~/.cargo/bin`) and OpenCode (`~/.opencode/bin`). The Wails3 CLI no longer reads "Requires Go" after Go is installed, and OpenCode shows as installed and can be removed.
- Uninstalling Libsecret Tools on Fedora keeps the `libsecret` package, which GNOME Shell, gvfs and KWallet need: the removal no longer stops.
- A Flutter clone that fails or is cancelled no longer leaves a `~/development/flutter` that blocks the next install.
- Listing an account's repositories tells a token without permission (HTTP 403) apart from the rate limit.
- An account folder with `*`, `?`, `[` or `\` in its path is refused: Git reads them as a pattern in the `includeIf` rule, which then missed the account's repositories.
- When saving an account fails, its `includeIf` rule and gitconfig file are put back as they were.
- An app folder must start with a letter or digit and have at least 2 characters, as Docker requires for a container name: such names were accepted and failed only after the image was built.
- Editing an app never creates a second container for a folder that isn't registered, and switching an app's command validates its entry first.
- In PHP + Node apps, the start command and the worker run with `HOME=/tmp`, like the app's command: npm and npx no longer fail on `/root`.
- Docker → Importar applies exactly the file the tab listed: a file changed after it was chosen is refused.
- Self-update has no fixed 5-minute limit: a slow download is never cut (it stops only when no data arrives for a minute), and the password dialog of the final step is never interrupted.
- The Execução tab shows only its own action: a window no longer takes the output or the result of an action another window (the tray's) started.
- Docker → Gerenciar: Iniciar, Parar and Reiniciar run one at a time, so a second click no longer shows an error.
- Contextos de IA → Exportar/Importar's save dialog and file name follow the language; the Node.js-missing message of npm installs, the keyring label of the account tokens and the repository files' result message are translated.
- Uninstalling VS Code or VSCodium also removes the repository and key their install added, in the same password prompt; uninstalling Android Studio or Antigravity IDE asks first, like every other uninstall.
- Testing an account's connection names a private key others can read as the cause (`chmod 600`), instead of telling to register the key on the provider.
- The account's repository list says when it shows only the first 1000.
- A `config.yaml` that is a symbolic link (dotfiles managers) stays one when the settings are saved.
- Opening the window or ending an action never waits more than 5 seconds for the shell that refreshes `PATH` (a slow `nvm.sh`).

### Security

- Repositórios → Arquivos never writes through a file or folder that is a link to outside the repository (a cloned repository could point `SUPPORT.md` at `~/.bashrc`); that file is skipped with the reason, and `.perci-bak` copies keep the original's permissions.
- Listing an account's repositories refuses a redirect to another host or from https to http, so the API token never leaves the account's server.
- Importing Git accounts refuses a new account whose folder in the file is outside the home folder or the home folder itself, until a folder is picked; importing Docker settings never mounts a development folder outside the home folder, the home folder itself or one inside a hidden folder of it; importing AI contexts refuses folders that are the home folder, above it, a hidden folder of it or led out of the workspace by a link, until a folder is picked.
- The agents' settings files an AI context merges into (`.claude/settings.json`, `.gemini/settings.json`, `opencode.json`) keep their permissions and get no `.perci-bak` copy, since they may hold tokens.
- An MCP entry whose command or arguments were changed (an API key, an extra option) is no longer taken for Perci's: Instalar, Atualizar and Remover leave it alone, and Antigravity's own entries keep the keys Perci does not write, such as `env`.
- `install-dev.sh` checks, when the GitHub CLI is logged in, that `checksums.txt` was attested by the release workflow (covering the binary and the menu entry archive), and extracts only menu entries and icons from the archive.
- Installing or updating the Antigravity IDE refuses an extracted app folder or a `chrome-sandbox` replaced by a symbolic link while the password dialog is open, so the setuid bit can only land on the verified copy in `/opt/antigravity`.
- The systemd units of Docker → Pastas de Desenvolvimento refuse to mount when a folder on the way to the development folder or to the destination has become a symbolic link, and a destination reached through a link is refused when the mount is created. Mounts made earlier show a warning on the Pastas montadas tab with Atualizar unidades, which rewrites their units.
- The SSH command of the Git accounts accepts only the server keys in Perci82 Dev's `known_hosts` (`StrictHostKeyChecking=yes`), whatever the user's `~/.ssh/config` says; repository URLs from an import file reach git only in Perci's own SSH form; a key's passphrase goes to ssh-keygen and ssh-add through a 0600 file instead of an environment variable.
- In `opencode.json`, Perci's `allow` permissions go first, so the user's later `deny` or `ask` rules keep the last word (OpenCode applies the last matching rule).
- The nvm installer is run only after its SHA-256 matches.
- A folder chosen in a file dialog is accepted only for the setting it was chosen for: the workspace, the notes folder and the Filesystem MCP folder each need their own choice, and the notes folder must be a folder.

## [System 1.0.0] - 2026-11-16

First release of Perci82 System, split from Perci 1.9.0.

### Added

- **Perci82 System** (`perci82-system`): the Linux administration screens of Perci 1.9.0 — Pós-instalação, Atualizar (Atualizar SO & Apps), Fontes, Templates and Flatpaks — plus Visão Geral and Configurações.
- A new icon, under the application ID `io.github.oito2.perci82.system`.
- Visão Geral shows the detected system, the desktop environment and the version, with an "up to date" or "update available" badge after each check; **Atualizar** appears only when a newer release exists. **Desinstalar** opens a confirmation window with the "Também remover as configurações do Perci82 System" option.
- The installer `install-system.sh`: it installs Perci82 System's newest release with its application menu entry and offers to remove the old Perci (`prci`), keeping `~/.perci`.
- Configurações → Idioma chooses between "Definido pelo sistema" (Portuguese when the system language is Portuguese, English otherwise), Português (Brasil) and English, saved as `system_language`. The switch applies at once, without a restart. The app is fully translated, including the progress messages of its actions; technical error details are shown in English.
- Documentation of every screen, of installing and of uninstalling, in English (`docs/en/`) and Portuguese (`docs/pt-br/`).

### Changed

- Releases are tagged `system-vX.Y.Z`. Self-update looks only at Perci82 System's releases, and uninstall removes only its binary, menu entry and icons; "Também remover as configurações" removes only its settings (language, theme, Flatpak scope and the post-install records), and `~/.perci` only when neither Perci82 Dev nor the old Perci is installed and nothing else is left in it.
- Perci82 System shares `~/.perci/config.yaml` safely with Perci82 Dev: each app writes only its own settings and leaves the others, including settings it doesn't know, exactly as they were. Settings saved by Perci 1.9 keep working.
- Perci82 System saves its theme apart from Perci82 Dev's (`system_gui_theme`), so the two apps can use different themes.
- Actions that need administrator rights never run in both apps at once: while one app runs such an action, the other refuses with a message naming that app.
- Building from source requires Go 1.27.4 or later.
- New window layout: sections as tabs at the top (Visão Geral, Pós-instalação, Atualizar, Fontes, Templates, Flatpaks, Configurações) and the screen's own tabs (Itens, Execução) below its title. Section, screen and tab names follow the chosen language. The window is at least 1180 × 640 px.
- Flatpak scope options read "Sistema (todos os usuários)" and "Usuário (só você)".
- Themes come from the oito2 design system: Configurações → Tema offers "Definido pelo sistema", which follows the desktop's light or dark preference, accent color and high contrast (and changes with them while the app is open), and the 13 oito2 presets (Everforest, Rosé Pine, Nord, Dracula/Alucard, Catppuccin).
- Focused text fields and selects no longer show a thick outline around them; their border takes the theme's accent color instead.
- Pós-instalação's Aplicar buttons sit further from the window's right edge, so the scrollbar no longer covers them.
- Pós-instalação offers the Linux Mint profiles from Linux Mint 22 and the Zorin OS profiles from Zorin OS 18 on; older releases (and LMDE) are shown as not supported, since they lack packages the profiles install, such as `libfuse2t64`.

### Removed

- The app icon choice (Ícone do Aplicativo): the app has a single icon.
- The daisyUI themes of Perci 1.9 (light, dark, cupcake, synthwave, retro, valentine, halloween, garden).
- The sidebar, its breadcrumb and the mascot logo, replaced by the section tabs, and the sidebar logo choice (Logo da Sidebar).

### Fixed

- Gerenciar Fontes installs Noto from `fonts-noto-core`, the package that holds "Noto Sans": removing the `fonts-noto` metapackage left the font installed and checked.
- Self-update has no fixed 5-minute limit: a slow download is never cut (it stops only when no data arrives for a minute), and the password dialog of the final step is never interrupted.
- The Execução tab shows only the action this window started.
- `make release` writes one `checksums.txt` covering both applications.
- Pós-instalação's "Enabling the … component" message is translated.
- A `config.yaml` that is a symbolic link (dotfiles managers) stays one when the settings are saved.
- Perci82 System no longer refreshes `PATH` from a login shell at start and after each action: only Perci82 Dev installs tools that need it.

### Security

- `install-system.sh` checks, when the GitHub CLI is logged in, that `checksums.txt` was attested by the release workflow (covering the binary and the menu entry archive), and extracts only menu entries and icons from the archive.

[Unreleased]: https://github.com/oito2/perci82/compare/dev-v1.13.0...HEAD
[System 1.8.0]: https://github.com/oito2/perci82/releases/tag/system-v1.8.0
[Dev 1.13.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.13.0
[Dev 1.12.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.12.0
[Dev 1.11.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.11.0
[System 1.7.0]: https://github.com/oito2/perci82/releases/tag/system-v1.7.0
[Dev 1.10.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.10.0
[System 1.6.0]: https://github.com/oito2/perci82/releases/tag/system-v1.6.0
[Dev 1.9.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.9.0
[System 1.5.0]: https://github.com/oito2/perci82/releases/tag/system-v1.5.0
[Dev 1.8.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.8.0
[Dev 1.7.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.7.0
[System 1.3.2]: https://github.com/oito2/perci82/releases/tag/system-v1.3.2
[Dev 1.6.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.6.0
[Dev 1.5.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.5.0
[Dev 1.4.1]: https://github.com/oito2/perci82/releases/tag/dev-v1.4.1
[System 1.3.1]: https://github.com/oito2/perci82/releases/tag/system-v1.3.1
[Dev 1.4.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.4.0
[System 1.3.0]: https://github.com/oito2/perci82/releases/tag/system-v1.3.0
[Dev 1.3.1]: https://github.com/oito2/perci82/releases/tag/dev-v1.3.1
[Dev 1.3.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.3.0
[Dev 1.2.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.2.0
[System 1.2.0]: https://github.com/oito2/perci82/releases/tag/system-v1.2.0
[Dev 1.1.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.1.0
[Dev 1.0.2]: https://github.com/oito2/perci82/releases/tag/dev-v1.0.2
[System 1.0.1]: https://github.com/oito2/perci82/releases/tag/system-v1.0.1
[Dev 1.0.1]: https://github.com/oito2/perci82/releases/tag/dev-v1.0.1
[Dev 1.0.0]: https://github.com/oito2/perci82/releases/tag/dev-v1.0.0
[System 1.0.0]: https://github.com/oito2/perci82/releases/tag/system-v1.0.0
