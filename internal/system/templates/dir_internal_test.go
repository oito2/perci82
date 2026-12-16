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

package templates

import "testing"

// The home folder is refused however xdg-user-dir writes it.
func TestReportedDir(t *testing.T) {
	cases := []struct {
		out, want string
		ok        bool
	}{
		{"/home/u/Modelos\n", "/home/u/Modelos", true},
		{"/home/u/Modelos/\n", "/home/u/Modelos", true},
		{"/home/u\n", "", false},
		{"/home/u/\n", "", false},
		{"/home/u/.\n", "", false},
		{"/home//u\n", "", false},
		{"\n", "", false},
		{"Modelos\n", "", false},
	}
	for _, c := range cases {
		got, ok := reportedDir("/home/u", c.out)
		if got != c.want || ok != c.ok {
			t.Errorf("reportedDir(%q) = %q, %v; want %q, %v", c.out, got, ok, c.want, c.ok)
		}
	}
}
