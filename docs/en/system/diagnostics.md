🌐 [Português](../../pt-br/system/diagnostics.md) | **English** | 🏠 [Index](../index.md)

---

# Diagnostics

Checks the system without changing anything and says what to do about each problem. The checks run when the screen opens; **Check again** runs them once more. The **Diagnostics** card on [Overview](overview.md) shows how many problems were found.

![Diagnostics](../../img/system-diagnostics.png)

## Checks

| Check | Looks at | When there is a problem |
|---|---|---|
| **Package manager** | Whether `apt` or `dnf` is installed | Update, Post-install and the package fonts don't work on this system |
| **Broken packages** | `dpkg --audit` (`apt` systems only) | Some packages are half installed: run `sudo dpkg --configure -a` in a terminal |
| **Disk space** | The free space of `/` and of a separate `/home` | Less than 10% or less than 5 GiB free: **Open Cleanup** |
| **Restart** | Whether the system asks for a restart to finish updates | Restart when you can |
| **Password dialog (PolicyKit)** | Whether a PolicyKit authentication agent is running | Actions that ask for a password may fail right after they start: install and start your desktop's agent (for example, `polkit-gnome` or `lxpolkit`) |
| **Flatpak and Flathub** | Whether Flatpak is installed and Flathub is set up | **Open Flatpaks**: installing an application there installs Flatpak and adds Flathub |
| **Post-install** | Whether this system has a [post-install](post-install.md) profile | Post-install has no items here; the other screens work |

Each check shows a green, yellow or red card. A problem that another screen fixes has a button that opens it. A check that couldn't run shows **Not checked** and the reason.
