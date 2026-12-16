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

package pending

import (
	"slices"
	"testing"
)

// A package whose name dnf wrapped onto its own line is still counted.
func TestParseDnf_WrappedName(t *testing.T) {
	out := "Available Upgrades\n" +
		"kernel.x86_64                          6.9.4-200.fc40        updates\n" +
		"texlive-collection-latexrecommended-svn12345.noarch\n" +
		"                                       10:svn65512-72.fc40   updates\n" +
		"bash.x86_64                            5.2.26-3.fc40         updates\n"
	var names []string
	for _, u := range parseDnf(out) {
		names = append(names, u.Name)
	}
	want := []string{"kernel.x86_64", "texlive-collection-latexrecommended-svn12345.noarch", "bash.x86_64"}
	if !slices.Equal(names, want) {
		t.Errorf("parseDnf names = %v, want %v", names, want)
	}
}
