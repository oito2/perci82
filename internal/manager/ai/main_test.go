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

package ai

import (
	"os"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// testExe runs the commands of the tests, with their output discarded.
var testExe = executor.New(nil, nil)

// mustTracked is gitTrackedFiles for dir, failing the test on an error.
func mustTracked(t *testing.T, dir string) []string {
	t.Helper()
	files, err := gitTrackedFiles(t.Context(), testExe, dir)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestMain points HOME at an empty folder for every test of the package:
// the generation reads the project notes setting from ~/.perci, and no
// test may see (or write) the real one.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "perci-ai-home-*")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("HOME", home)
	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}
