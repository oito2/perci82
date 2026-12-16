🌐 [Português](../../pt-br/system/cleanup.md) | **English** | 🏠 [Index](../index.md)

---

# Cleanup

Frees up space by deleting caches and leftovers that are safe to remove. Each item shows how much space it takes; check the ones to clean and click **Clean**.

![Cleanup](../../img/system-cleanup.png)

## Items

| Item | What it deletes | Password |
|---|---|---|
| **Downloaded packages** | The packages the package manager kept after installing them: `apt-get clean` or `dnf clean all` | Yes |
| **Journal logs** | System logs older than 7 days: `journalctl --vacuum-time=7d` | Yes |
| **Unused Flatpak runtimes** | Runtimes no installed application uses any more: `flatpak uninstall --unused`, for the system and for you | For the system's |
| **Thumbnails** | The thumbnail cache of images and videos, `~/.cache/thumbnails` (never followed when it is a symbolic link); the file manager creates them again when needed | No |
| **Trash** | Empties the trash with `gio trash --empty`; the files in it are deleted for good, so it asks first | No |

Unchecked by default. The size of the unused Flatpak runtimes isn't known before removing them (**unknown size**). An item the system can't clean (no `apt` or `dnf`, no `journalctl`, no Flatpak, no `gio`) shows **not available on this system** and can't be checked.

The items that need a password run in one batch, so the password is asked once. An item that fails doesn't stop the others: the run ends with a warning, and the sizes are measured again.
