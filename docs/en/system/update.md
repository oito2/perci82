🌐 [Português](../../pt-br/system/update.md) | **English** | 🏠 [Index](../index.md)

---

# Update OS & Apps

Updates the operating system and the applications in one run, asking for your password once. Before running, it shows what will be updated.

![Update OS & Apps](../../img/system-update.png)

## What will be updated

When the screen opens, it lists what is waiting, without a password, grouped into **System packages** (`apt list --upgradable` or `dnf list --upgrades`), **Snaps** (`snap refresh --list`), **System Flatpaks** and **User Flatpaks** (`flatpak remote-ls --updates`). Each group opens to show its packages and versions; a group that couldn't be read says so.

On `apt` systems the list comes from the last package list refresh, and the screen shows its date: the update refreshes it first, so there may be more packages. The check is reused for 10 minutes by Overview, this screen and the [system tray](settings.md#system-tray); **Check** checks again at once, and every update run forgets it.

## Steps

**Run the update** runs, in order, the steps that apply to the machine:

| Step | `apt` systems | `dnf` systems |
|---|---|---|
| Packages | `apt-get update`, `apt-get full-upgrade`, `apt-get autoclean` | `dnf upgrade --refresh` |
| Snap packages (when `snap` is installed) | `snap refresh` | `snap refresh` |
| System Flatpaks (when Flatpak is installed) | `flatpak update --system` | `flatpak update --system` |
| User Flatpaks (when Flatpak is installed) | `flatpak update --user` | `flatpak update --user` |

Every privileged step runs as one batch, so the password is asked once. A step that fails doesn't stop the others: the run ends with a warning naming what failed.

## Options

All are unchecked by default:

- **Clean journal logs older than 7 days** — `journalctl --vacuum-time=7d`.
- **Remove orphan packages (autoremove) and unused Flatpak runtimes** — `apt-get autoremove` or `dnf autoremove`, and `flatpak uninstall --unused` for the system and the user.
- **Create a Timeshift snapshot first** — before anything else, `timeshift --create --scripted --comments "Perci82 System"`. It may take a few minutes. If the snapshot fails, nothing is updated. The option is off, with the reason next to it, when Timeshift isn't installed or has no snapshot disk set up yet (set it up in Timeshift first).
- **Update the firmware (fwupd)** — after the packages, `fwupdmgr refresh` and `fwupdmgr update` for the devices that support it. The option is off when `fwupd` isn't installed. A firmware step that fails doesn't stop the run; some firmware updates are only installed at the next restart, and the run says so.

## After the update

When the system needs a restart to finish the update, the run ends with a warning saying so. Overview shows the same notice until you restart.

## Unsupported systems

On a system with neither `apt` nor `dnf`, the update stops with "Unsupported distribution: no known package manager."
