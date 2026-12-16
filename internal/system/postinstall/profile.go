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

import (
	"context"
	"io"
	"slices"

	"github.com/oito2/perci82/internal/distro"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
)

// Action is one post-install step, applied on its own from the
// "Linux :: Pós-instalação" screen. Each per-distro Profile (Mint, Ubuntu,
// Fedora, ZorinCore, ZorinLite, PopOS below) is just a list of these
// Actions.
type Action struct {
	// ID is stable within a Profile — referenced by DependsOn and by the
	// GUI when the user submits their selection (internal/gui).
	ID string
	// Label and Description are message keys; LabelText and
	// DescriptionText return them in the current language, with Args
	// filling their placeholders.
	Label       string
	Description string
	Args        i18n.Args

	// DependsOn is another Action's ID in the same Profile, or "" for
	// none. This action can only be applied once DependsOn counts as
	// applied (Profile.Status). Profile.Actions is declared in
	// dependency order.
	DependsOn string

	// Applied detects on the system whether this action's result is
	// already in place. nil means the action leaves no state to detect
	// (e.g. refreshing the package index): its applied state is the
	// record saved after a successful run.
	Applied func(ctx context.Context, p *Probe) bool

	Run func(ctx context.Context, exe *executor.Executor, stdout io.Writer) error
}

// LabelText returns the action's label in the current language.
func (a Action) LabelText() string {
	return i18n.Tr(a.Label, a.Args)
}

// DescriptionText returns the action's description in the current
// language, "" when it has none.
func (a Action) DescriptionText() string {
	if a.Description == "" {
		return ""
	}
	return i18n.Tr(a.Description, a.Args)
}

// Profile is one supported OS/DE/version combination — 13 combos in
// total: Linux Mint Cinnamon, Linux Mint XFCE, Ubuntu 24.04 and 26.04
// (GNOME, and any other desktop), Ubuntu Budgie 24.04, Ubuntu Budgie 26.04, Fedora 44 (KDE and GNOME share
// the same actions), Fedora 44 Budgie, ZorinOS 18.1 Core, ZorinOS 18.1
// Lite, Pop!_OS 24.04 COSMIC.
type Profile struct {
	ID      string // e.g. "mint-cinnamon", "ubuntu-2404" — stable, used by the GUI
	Label   string // e.g. "Linux Mint Cinnamon" — the distribution's own name, shown as is
	Actions []Action
	// PreviousIDs are earlier IDs of this profile on the same machines,
	// whose recorded actions still count (Recorded).
	PreviousIDs []string
}

// Recorded returns the action IDs applied lists for p's ID and its
// PreviousIDs.
func (p *Profile) Recorded(applied map[string][]string) []string {
	out := slices.Clone(applied[p.ID])
	for _, id := range p.PreviousIDs {
		out = append(out, applied[id]...)
	}
	return out
}

// DetectProfile returns the Profile matching the machine perci is
// running on, or nil when it's not one of the officially supported
// combinations — the GUI shows "Seu Sistema Operacional não é suportado
// pelo Perci" in that case.
func DetectProfile() *Profile {
	return detectProfile(distro.RawID(), distro.DetectDE(), distro.VersionID())
}

// detectProfile picks the Profile for os-release ID id, desktop token de
// (distro.DetectDE) and os-release VERSION_ID ver.
//
// Fedora and ZorinOS don't check the version — only their DE (Budgie on
// Fedora, Core/Lite on ZorinOS) — because their post-install actions don't
// vary by exact version; Ubuntu's do (24.04 vs 26.04). On Ubuntu, GNOME
// and Budgie get their own profiles, and every other desktop profiles
// without the GNOME-only packages.
func detectProfile(id, de, ver string) *Profile {
	switch id {
	case "linuxmint":
		// Linux Mint 21 (and LMDE, numbered after Debian) lack packages
		// the profile installs, such as libfuse2t64.
		if distro.VersionLess(ver, "22") {
			return nil
		}
		switch de {
		case "cinnamon":
			return &mintCinnamonProfile
		case "xfce":
			return &mintXFCEProfile
		}
	case "ubuntu":
		switch {
		case de == "budgie" && ver == "24.04":
			return &ubuntuBudgie2404Profile
		case de == "budgie" && ver == "26.04":
			return &ubuntuBudgie2604Profile
		case de == "gnome" && ver == "24.04":
			return &ubuntu2404Profile
		case de == "gnome" && ver == "26.04":
			return &ubuntu2604Profile
		case ver == "24.04":
			return &ubuntuOther2404Profile
		case ver == "26.04":
			return &ubuntuOther2604Profile
		}
	case "fedora":
		if de == "budgie" {
			return &fedoraBudgieProfile
		}
		return &fedoraProfile
	case "zorin":
		// Zorin OS 17 is based on Ubuntu 22.04, which lacks libfuse2t64.
		if distro.VersionLess(ver, "18") {
			return nil
		}
		switch de {
		case "gnome":
			return &zorinCoreProfile
		case "xfce":
			return &zorinLiteProfile
		}
	case "pop":
		if de == "cosmic" && ver == "24.04" {
			return &poposProfile
		}
	}
	return nil
}
