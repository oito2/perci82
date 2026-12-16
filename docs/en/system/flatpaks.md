🌐 [Português](../../pt-br/system/flatpaks.md) | **English** | 🏠 [Index](../index.md)

---

# Flatpaks

Installs and removes desktop applications from [Flathub](https://flathub.org). The screen has three tabs before **Run**:

- **Suggested apps** — the list below.
- **Search Flathub** — any other application.
- **Installed apps** — every installed Flatpak application, to remove it.

![Flatpaks → Suggested apps](../../img/system-flatpaks.png)

## Suggested apps

Each checkbox shows whether the application is installed: check the ones you want, uncheck the ones to remove, then click **Run**. An installed application with an update waiting is marked **update available**; [Update OS & Apps](update.md) installs it.

| Application | Flatpak ID |
|---|---|
| Loupe — Photo viewer | `org.gnome.Loupe` |
| Celluloid — Video player | `io.github.celluloid_player.Celluloid` |
| VLC — Video player | `org.videolan.VLC` |
| Vinyl — Music player | `page.codeberg.M23Snezhok.Vinyl` |
| Calculator — Calculator | `org.gnome.Calculator` |
| Gradia — Screenshots | `be.alexandervanhee.gradia` |
| Apostrophe — Markdown | `org.gnome.gitlab.somas.Apostrophe` |
| Eyedropper — Color picker | `com.github.finefindus.eyedropper` |
| Gear Lever — AppImages | `it.mijorus.gearlever` |
| AppImage Pool | `io.github.prateekmedia.appimagepool` |
| Web Apps | `net.codelogistics.webapps` |
| Flatseal — Flatpak permissions | `com.github.tchx84.Flatseal` |
| Bazaar | `io.github.kolunmi.Bazaar` |
| Zen Browser | `app.zen_browser.zen` |
| Firefox | `org.mozilla.firefox` |
| Chromium | `org.chromium.Chromium` |
| FileZilla | `org.filezillaproject.Filezilla` |
| Inkscape | `org.inkscape.Inkscape` |
| Krita | `org.kde.krita` |
| Penpot | `com.authormore.penpotdesktop` |
| LibreOffice | `org.libreoffice.LibreOffice` |
| OnlyOffice | `org.onlyoffice.desktopeditors` |
| AnyDesk | `com.anydesk.Anydesk` |
| DBeaver Community | `io.dbeaver.DBeaverCommunity` (installed with network access granted) |
| Beekeeper Studio | `io.beekeeperstudio.Studio` |
| Meld — File comparison | `org.gnome.meld` |
| Tomatillo — Pomodoro | `io.github.diegopvlk.Tomatillo` |
| Extension Manager (GNOME) | `com.mattjakeman.ExtensionManager` |

## Search Flathub

![Flatpaks → Search Flathub](../../img/system-flatpaks-search.png)

Type at least 2 letters of the application's name and click **Search**: the screen lists up to 50 Flathub applications, with their summaries and IDs. **Install** installs one; an application already installed shows **Installed**. The search reads the Flathub catalog Flatpak keeps on disk; a search that finds nothing downloads the catalog again (until that succeeds once, waiting at most 2 minutes) and searches once more.

## Installed apps

![Flatpaks → Installed apps](../../img/system-flatpaks-installed.png)

Lists every Flatpak application installed for the system or for you, sorted by name, each with **update available** when an update is waiting and **Remove**, which asks first. Removing takes the application out of every scope it is installed in and keeps its data in your home folder.

## Scope

When Flatpak or the Flathub remote is missing, the run installs and adds them first. Applications are installed in the scope chosen in [Settings](settings.md): **System (every user)**, the default, asks for your password; **User (only you)** doesn't. An application that fails doesn't stop the others: the run ends listing the ones that failed, including one to remove that is no longer installed.
