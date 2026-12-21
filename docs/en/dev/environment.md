🌐 [Português](../../pt-br/dev/environment.md) | **English** | 🏠 [Index](../index.md)

---

# Environment

Installs, updates and removes the development tools: prerequisites, languages, AI apps, terminals and editors.

![Environment → Prerequisites](../../img/dev-environment.png)

Each screen of the side list has an **Items** tab (**Terminals** in [Terminals](#terminals), which also has a **Starship** tab), where you choose what to do, and a **Run** tab, which shows the output of the running action. Only one action runs at a time.

Packages come from `apt` (Debian/Ubuntu family) or `dnf` (Fedora). Package installs and removals ask for your password; what goes to your home folder doesn't. Several tools add lines to the startup file of your shell (`~/.bashrc`, `~/.zshrc` or `~/.config/fish/config.fish`, according to `$SHELL`) — open a new terminal to use them. Removing the Go, Rust or Flutter SDK takes its `PATH` line out of all three files, even if you changed shell since the install. Tools installed in `~/.local/bin` also add `export PATH="$HOME/.local/bin:$PATH"` (`fish_add_path $HOME/.local/bin` in fish) when that folder isn't in `PATH` yet.

## Prerequisites

Each row has its own **Install**, **Update** and **Uninstall** buttons. An item that depends on another shows **Requires: …** and its **Install** stays off until that item is installed. **Uninstall** asks for confirmation, with a warning when the removal takes more than the item itself. Installing and updating need Ubuntu 24.04, Debian 13, Linux Mint 22, LMDE 7, Zorin OS 18, Pop!_OS 24.04 or a later release: older releases lack some of the packages (such as `libfuse2t64`).

| Item | Source | Notes |
|---|---|---|
| Curl, Git, Lsof, CMake, Clang, GNOME Keyring, Flatpak, AppStream | Package of the same name (`apt`/`dnf`) | |
| Flatpak Builder | Package `flatpak-builder` | Requires Flatpak |
| Ninja | Package `ninja-build` | |
| Build Essential | Package `build-essential` (`apt`) or `gcc`, `gcc-c++`, `make` (`dnf`) | |
| OpenSSL | `openssl` plus `libssl-dev` (`apt`) or `openssl-devel` (`dnf`) | Uninstall keeps `openssl` |
| GTK3 Dev Headers | `libgtk-3-dev` / `gtk3-devel` | |
| GTK4 Dev Headers | `libgtk-4-dev` / `gtk4-devel` | |
| WebKitGTK 6.0 Dev Headers | `libwebkitgtk-6.0-dev` / `webkitgtk6.0-devel` | |
| WebKitGTK 4.1 Dev Headers | `libwebkit2gtk-4.1-dev` / `webkit2gtk4.1-devel` | |
| Libxdo Dev | `libxdo-dev` / `libxdo-devel` | |
| Wails3 CLI | `go install` of `wails3` v3.1.0 into Go's binary folder | Requires Go ([Languages & SDKs](#languages--sdks)); no password |
| Libsecret Tools | `libsecret-1-0`, `libsecret-1-dev`, `libsecret-tools` (`apt`) or `libsecret`, `libsecret-devel`, `git-credential-libsecret` (`dnf`) | Uninstall keeps the runtime library (`libsecret-1-0`, or `libsecret` on Fedora), which the desktop uses |
| Librsvg Tools | `librsvg2-bin` + `librsvg2-dev` (`apt`) or `librsvg2-tools` + `librsvg2-devel` (`dnf`) | |
| GitHub CLI (gh) | On `apt`, adds GitHub's signed repository (`/etc/apt/sources.list.d/github-cli.list`) and installs `gh`; on `dnf`, package `gh` | Requires Curl; uninstall also removes the repository |
| Docker Engine | `docker.io`, `docker-compose-v2` (`docker-compose` on Debian), `docker-buildx` (`apt`) or `moby-engine`, `docker-compose`, `docker-buildx` (`dnf`) | Enables the `docker` service and adds you to the `docker` group (root-equivalent access); log out and back in afterwards |
| Node.js | The LTS version through nvm v0.40.8 (official script, checked by SHA-256 before it runs) in `~/.nvm` | Requires Curl; no password. Update moves to the newest LTS, carrying over the global npm packages. Uninstall deletes the whole `~/.nvm` (every version and global package, Codex CLI and Gemini CLI included) and the nvm lines in the shell startup files |
| Flatpak Builder Tools | Packages `pipx`, `python3-aiohttp`, `python3-tomlkit`; clones `flatpak-builder-tools` into `~/tools/flatpak-builder-tools` at a fixed commit and installs `flatpak-node-generator` with `pipx` | Requires Git and Flatpak Builder. Uninstall keeps the three packages |
| Libfuse2 | `libfuse2t64` (`apt`) or `fuse-libs` (`dnf`) | |
| AppImageTool | Release 1.9.1 downloaded from GitHub (SHA-256 checked against the release's digest) into `/usr/local/bin/appimagetool`; x86_64 and arm64 only | Requires Curl |
| Mkcert | `mkcert` plus `libnss3-tools` (`apt`) or `nss-tools` (`dnf`) | |
| Zizmor | `pipx install` of `zizmor` 1.33.1 into `~/.local/bin`; package `pipx` first when it is missing | No password once `pipx` is installed. Uninstall keeps `pipx` |
| ShellCheck, Jq | Package `shellcheck` (`apt`) or `ShellCheck` (`dnf`); package `jq` | |
| Xmllint | `libxml2-utils` (`apt`) or `libxml2` (`dnf`) | On Fedora, uninstall removes nothing: `libxml2` is a system library |
| Golangci-lint, Govulncheck, Actionlint, Shfmt, nFPM, Cosign | `go install` into Go's binary folder of golangci-lint v2.14.0, govulncheck v1.10.0, actionlint v1.7.12, shfmt v3.14.1, nfpm v2.48.0 and cosign v3.1.6 — the versions Perci82's CI and Makefile use, where they use one | Require Go ([Languages & SDKs](#languages--sdks)); no password |
| Lychee, Cargo Deny, Tauri Driver | `cargo install --locked -j 2` into `~/.cargo/bin` of lychee 0.24.2, cargo-deny 0.22.3 and tauri-driver 2.2.0 | Require Rust ([Languages & SDKs](#languages--sdks)); no password; each build takes a few minutes |

**Update** upgrades the packages (`apt-get install --only-upgrade` or `dnf upgrade`) or reruns the installer. Before removing packages, Perci82 Dev simulates the removal: if other packages would go with them, nothing is removed and the run lists them.

## Languages & SDKs

Same buttons and rules as [Prerequisites](#prerequisites).

| SDK | Requires | Install | Uninstall |
|---|---|---|---|
| Go SDK | Curl | Newest stable release downloaded from `dl.google.com/go` (SHA-256 checked against `go.dev`) into `/usr/local/go` (password); adds `/usr/local/go/bin` to `PATH` | Removes `/usr/local/go` and its `PATH` line |
| Rust (rustup) | Curl, Build Essential | `rustup-init` 1.29.1 from `static.rust-lang.org` (SHA-256 checked; x86_64 and arm64 only); stable toolchain with the default profile plus `rust-analyzer`, in `~/.cargo` and `~/.rustup`; adds `~/.cargo/bin` to `PATH` | `rustup self uninstall` (removes `~/.cargo`, programs from `cargo install` included, and `~/.rustup`) and the `PATH` line |
| Flutter + Dart SDK | Git | See below | Removes `~/development/flutter` and its `PATH` line; the Android SDK and the Chrome wrapper stay |

**Update** installs the newest Go release (nothing happens when it is already current), runs `rustup update`, or runs `flutter upgrade`.

Installing Flutter:

- Clones the `stable` branch of `flutter/flutter` into `~/development/flutter` and adds its `bin` to `PATH`.
- Installs Flutter's Linux build packages (password); when there is no Java 17 or newer, also JDK 21 (`openjdk-21-jdk`, or `temurin-21-jdk` from Adoptium's repository on Fedora).
- Downloads the Android cmdline-tools (SHA-1 checked against Google's repository manifest) into `~/Android/Sdk/cmdline-tools/latest`, adds `ANDROID_HOME`, `ANDROID_SDK_ROOT` and the SDK folders to the shell startup file, **accepts the Android SDK licenses on your behalf** (terms at https://developer.android.com/studio/terms) and installs `platform-tools`.
- When Chrome is installed only as the Flatpak `com.google.Chrome`, creates the wrapper `~/.local/bin/google-chrome` and sets `CHROME_EXECUTABLE`.
- Ends with `flutter doctor`.

## AI

A checklist: check the apps you want, uncheck the ones to remove, then click **Run**.

| App | Install | Uninstall |
|---|---|---|
| Claude Code CLI | Official script `https://claude.ai/install.sh` | Removes the `claude` command and, when it points there, `~/.local/share/claude` |
| Gemini CLI | `npm install -g @google/gemini-cli@0.72.0`, after installing [Node.js](#prerequisites) through nvm when it is missing; needs Node.js 20 or newer | `npm uninstall -g @google/gemini-cli` (`~/.gemini` stays) |
| Antigravity CLI | Official script `https://antigravity.google/cli/install.sh` | Removes the `agy` command |
| Codex CLI | `npm install -g @openai/codex@0.162.1` (needs [Node.js](#prerequisites)) | `npm uninstall -g @openai/codex` |
| OpenCode CLI | Official script `https://opencode.ai/install` | Removes the `opencode` command, `~/.opencode/bin` and OpenCode's `PATH` lines in the shell startup files |

None of them asks for your password.

## Terminals

Two tabs: **Terminals** and **Starship**.

### Terminals tab

![Environment → Terminals](../../img/dev-terminals.png)

A checklist, like [AI](#ai).

| Terminal | Install | Uninstall |
|---|---|---|
| Kitty | Official installer into `~/.local/kitty.app`, with `kitty` and `kitten` linked in `~/.local/bin` | Removes `~/.local/kitty.app` and the two links |
| Alacritty | Package `alacritty` (password) | Removes the package (password) |
| Black Box | Flatpak `com.raggesilver.BlackBox` from Flathub, in the scope set by `flatpak_scope` in `~/.perci/config.yaml` (system by default) | Uninstalls the Flatpak |
| GNOME Console | Package `gnome-console` (password) | Removes the package (password) |

After each run, every installed terminal gets an **Open in <terminal>** entry in the folder context menu of Nautilus (Scripts submenu, `~/.local/share/nautilus/scripts/`), Nemo (`~/.local/share/nemo/scripts/`) and Dolphin (`~/.local/share/kio/servicemenus/`); removed terminals lose theirs. A Nautilus or Nemo script of the same name that Perci82 did not create is kept as it is.

### Starship tab

![Environment → Terminals → Starship](../../img/dev-terminals-starship.png)

Manages the [Starship](https://starship.rs/) prompt and its theme.

- **Install** runs Starship's official script into `~/.local/bin`, writes the **oito2 Catppuccin** theme (Mocha) to `~/.config/starship.toml` when that file doesn't exist, and adds Starship's startup line to `~/.bashrc`, `~/.zshrc` and `~/.config/fish/config.fish` (only the files that exist). The row shows the installed version.
- **Update** runs the official script again; the configuration stays as it is.
- **Uninstall** (asks for confirmation) removes the binary and those startup lines, and keeps the configuration as `~/.config/starship.toml.perci-bak`.

The themes need Starship installed, and most of them use Nerd Font icons: pick a Nerd Font in the terminal, or some icons show as squares.

- **oito2 Catppuccin**, in a card above the list: a two-line prompt. The first line shows, on the left, the system icon, `user@host` (only over SSH; as root, the user in red), the folder (up to four levels) and, after a `:`, the Git branch and status; on the right, separated by `│`, the version of each language the folder uses, how long the last command took (when it took 2 s or more) and the clock. The second line holds the arrow, which turns red when the last command fails. Pick the flavor (**Latte**, **Frappé**, **Macchiato** or **Mocha**) and click **Apply**. The design comes from Dionatan Simioni's [oh-my-bash theme](https://github.com/dionatansimioni/oh-my-bash-custom-diolinux) and the colors from [Catppuccin for Starship](https://github.com/catppuccin/starship) (MIT License); the generated file credits both and carries Catppuccin's license notice.
- **Starship presets**: the presets of the installed Starship (`starship preset --list`), each with **View**, which opens its page on starship.rs, and **Apply**.

**Apply** replaces `~/.config/starship.toml`. When the current file matches none of the themes (for example, you edited it), it is first copied to `~/.config/starship.toml.perci-bak`, or to a name with the date and time when that backup already exists. The theme the file holds shows **Applied** instead of the button; a file edited by hand shows none.

## IDEs

Same buttons and rules as [Prerequisites](#prerequisites).

| IDE | Install | Uninstall |
|---|---|---|
| Zed Editor | Official script `https://zed.dev/install.sh` into `~/.local` (requires Curl; no password) | Removes `~/.local/zed.app`, `~/.local/bin/zed` and the menu entry; `~/.config/zed` stays |
| VS Code | Adds Microsoft's signed repository and installs `code` (password) | Removes the `code` package and Microsoft's repository and key (one password prompt); `~/.config/Code` and `~/.vscode` stay |
| VSCodium | Adds VSCodium's signed repository and installs `codium` (password) | Removes the `codium` package and VSCodium's repository and key (one password prompt); `~/.config/VSCodium` and `~/.vscode-oss` stay |

**Update** runs the install again.

## Android Studio

Installs from a `.tar.gz` you download yourself from https://developer.android.com/studio. Click **Choose file**, pick the file, then **Install**; **Uninstall** doesn't need a file. There is no **Update**: Android Studio updates itself.

- The file must be an Android Studio archive (every entry under `android-studio/`).
- It is extracted into `/opt/android-studio`, owned by your user; the password is asked to prepare that folder. A previous install is kept as `/opt/android-studio.old` until the extraction succeeds; its contents are then deleted, and the empty folder is removed the next time the password is asked to prepare `/opt/android-studio`.
- The setup wizard opens in its own window. To get a menu entry, choose **Create Desktop Entry** in its gear (or three-dot) menu.
- **Uninstall** (password, after a confirmation) removes `/opt/android-studio` and `~/.local/share/applications/jetbrains-studio.desktop`.

## Antigravity IDE

Installs from the `.tar.gz` of Antigravity IDE (Standalone), downloaded from https://antigravity.google/download#antigravity-ide. Click **Choose file**, then **Install**, or **Update** for a newer archive; **Uninstall** doesn't need a file.

- **Install** refuses when `/opt/antigravity` already exists: use **Update**.
- The program goes to `/opt/antigravity`, owned by root (password). No file of the archive keeps a setuid or setgid permission, `chrome-sandbox` included: Google publishes no checksum to confirm the archive is genuine, so the menu entry runs the IDE with `--no-sandbox`. **Update** also removes the setuid permission an earlier version gave `chrome-sandbox`. An update replaces the previous version only once the new one is in place.
- Creates the menu entry `~/.local/share/applications/antigravity.desktop` and the icon `~/.local/share/icons/hicolor/512x512/apps/antigravity.png`.
- **Uninstall** (password, after a confirmation) removes `/opt/antigravity`, the menu entry and the icon.
