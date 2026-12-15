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

package apps

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

func TestValidID(t *testing.T) {
	for id, want := range map[string]bool{
		"org.gnome.Loupe":               true,
		"app.zen_browser.zen":           true,
		"com.github.x-y.Z9":             true,
		"org.gnome":                     false,
		"--user":                        false,
		"org.gnome.Loupe; rm":           false,
		"1org.example.App":              false,
		"org..example":                  false,
		strings.Repeat("a.", 200) + "b": false,
	} {
		if got := ValidID(id); got != want {
			t.Errorf("ValidID(%q) = %v, want %v", id, got, want)
		}
	}
}

// Only Flathub applications with a valid ID are kept, once each.
func TestParseSearch(t *testing.T) {
	out := "org.gnome.Loupe\tLoupe\tView images\tflathub\n" +
		"org.gnome.Loupe\tLoupe\tView images\tflathub,fedora\n" +
		"org.fedora.Only\tOnly\tElsewhere\tfedora\n" +
		"bad id\tBad\tx\tflathub\n" +
		"No matches found\n"
	got := parseSearch(out)
	if len(got) != 1 || got[0] != (Found{ID: "org.gnome.Loupe", Name: "Loupe", Summary: "View images"}) {
		t.Errorf("parseSearch = %+v", got)
	}
}

func TestSearchRefusesBadQueries(t *testing.T) {
	exe := &executor.Executor{DryRun: true}
	for _, q := range []string{"", " a ", strings.Repeat("x", 81), "a\nb"} {
		if _, err := Search(context.Background(), exe, q); err == nil {
			t.Errorf("Search(%q) accepted", q)
		}
	}
}

// IDs outside Catalogue come after it, sorted and once each.
func TestWithExtraApps(t *testing.T) {
	byID := map[string]App{}
	for _, a := range Catalogue {
		byID[a.FlatID] = a
	}
	got := withExtraApps(byID, []string{"org.z.App", "org.gnome.Loupe"}, []string{"org.a.App", "org.z.App"})
	var extra []string
	for _, a := range got[len(Catalogue):] {
		extra = append(extra, a.FlatID)
	}
	if !slices.Equal(extra, []string{"org.a.App", "org.z.App"}) {
		t.Errorf("extra = %v", extra)
	}
}

func TestApplyRefusesInvalidID(t *testing.T) {
	var buf bytes.Buffer
	exe := &executor.Executor{DryRun: true, Stdout: &buf, Stderr: &buf}
	if err := Apply(context.Background(), exe, &buf, []string{"--system"}, nil); err == nil {
		t.Error("Apply accepted an invalid ID")
	}
	if buf.Len() != 0 {
		t.Errorf("something ran:\n%s", buf.String())
	}
}

// Every valid application is kept once, named by its ID when it has no name.
func TestParseInstalled(t *testing.T) {
	out := parseInstalled("org.gnome.Loupe\tLoupe\nbad id\tBad\norg.example.NoName\t\n", nil)
	out = parseInstalled("org.gnome.Loupe\tLoupe\n", out)
	want := []Installed{{ID: "org.gnome.Loupe", Name: "Loupe"}, {ID: "org.example.NoName", Name: "org.example.NoName"}}
	if !slices.Equal(out, want) {
		t.Errorf("parseInstalled = %+v", out)
	}
}
