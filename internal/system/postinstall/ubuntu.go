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

package postinstall

import "slices"

var ubuntuPackages = []string{
	"ubuntu-restricted-extras",
	"ffmpeg",
	"gnome-tweaks",
	"build-essential",
	"gparted",
	"gdebi",
	"libfuse2t64",
	"unrar",
	"unzip",
	"ntfs-3g",
	"7zip",
	"curl",
	"wget",
	"git",
	"htop",
	"make",
	"tree",
	"jq",
	"plocate",
	"net-tools",
	"python3-pip",
	"software-properties-common",
	"ubuntu-drivers-common",
	"timeshift",
	"gnome-software-plugin-flatpak",
}

// ubuntuActions is the checklist for Ubuntu 24.04 and 26.04, which share
// the same apt commands; each version and desktop has its own Profile.
// essentialsDescription and pkgs are the essential-packages step's
// description and packages. Built from the shared Debian-family blocks.
func ubuntuActions(essentialsDescription string, pkgs []string) []Action {
	return []Action{
		actEnableUbuntuComponents(),
		actUpdateIndex("enable-repos"),
		actAptUpgrade("update-index"),
		// The package lists include ubuntu-restricted-extras (codecs),
		// which pulls in the Microsoft fonts — hence the EULA.
		actAptInstall("install-essentials", "pi.essentialsCodecs",
			essentialsDescription,
			"update-index", true, pkgs...),
		actSysctl(),
		actSwap(),
		actTRIM(),
		actAptVAAPIIntel("enable-repos"),
		actAptVAAPIAMD("enable-repos"),
		actFlatpakEssentials("pi.flatpakSetup", flatpakSetupDescription),
		actUbuntuDrivers("enable-repos"),
	}
}

// The GNOME profiles install ubuntuPackages; the other-desktop profiles
// install ubuntuNonGnomePackages.
var (
	ubuntu2404Profile      = Profile{ID: "ubuntu-2404", Label: "Ubuntu 24.04", Actions: ubuntuActions("pi.ubuntuEssentials.desc", ubuntuPackages)}
	ubuntu2604Profile      = Profile{ID: "ubuntu-2604", Label: "Ubuntu 26.04", Actions: ubuntuActions("pi.ubuntuEssentials.desc", ubuntuPackages)}
	ubuntuOther2404Profile = Profile{ID: "ubuntu-other-2404", Label: "Ubuntu 24.04", Actions: ubuntuActions("pi.nonGnomeEssentials.desc", ubuntuNonGnomePackages), PreviousIDs: []string{"ubuntu-2404"}}
	ubuntuOther2604Profile = Profile{ID: "ubuntu-other-2604", Label: "Ubuntu 26.04", Actions: ubuntuActions("pi.nonGnomeEssentials.desc", ubuntuNonGnomePackages), PreviousIDs: []string{"ubuntu-2604"}}
)

// ubuntuNonGnomePackages is ubuntuPackages without the GNOME-only entries:
// gnome-tweaks, and gnome-software-plugin-flatpak, which would install
// GNOME Software alongside the desktop's own software store.
var ubuntuNonGnomePackages = slices.DeleteFunc(slices.Clone(ubuntuPackages), func(pkg string) bool {
	return pkg == "gnome-tweaks" || pkg == "gnome-software-plugin-flatpak"
})

// ubuntuBudgieActions is the checklist for Ubuntu Budgie: ubuntuActions
// with ubuntuNonGnomePackages, and flatpakApps as the Flathub apps of the
// Flatpak step. backports adds "pi.backportsBudgie" after the
// system upgrade, for the releases the PPA publishes to.
func ubuntuBudgieActions(flatpakApps []string, flatpakDescription string, backports bool) []Action {
	actions := []Action{
		actEnableUbuntuComponents(),
		actUpdateIndex("enable-repos"),
		actAptUpgrade("update-index"),
	}
	if backports {
		actions = append(actions, actBackportsBudgie("update-index"))
	}
	return append(actions,
		actAptInstall("install-essentials", "pi.essentialsCodecs",
			"pi.nonGnomeEssentials.desc",
			"update-index", true, ubuntuNonGnomePackages...),
		actSysctl(),
		actSwap(),
		actTRIM(),
		actAptVAAPIIntel("enable-repos"),
		actAptVAAPIAMD("enable-repos"),
		actFlatpakApps("pi.flatpakSetup", flatpakDescription, flatpakApps...),
		actUbuntuDrivers("enable-repos"),
	)
}

var ubuntuBudgie2404Profile = Profile{ID: "ubuntu-budgie-2404", Label: "Ubuntu Budgie 24.04",
	Actions: ubuntuBudgieActions(flatpakEssentialApps, flatpakSetupDescription, false)}

// Ubuntu Budgie 26.04 ships VLC as a distro package, so the Flatpak step
// installs only the web-app manager. The backports-budgie PPA publishes to
// 26.04 (not to 24.04), so only this profile offers it.
var ubuntuBudgie2604Profile = Profile{ID: "ubuntu-budgie-2604", Label: "Ubuntu Budgie 26.04",
	Actions: ubuntuBudgieActions(flatpakWebAppsOnly, flatpakWebAppsDescription, true)}
