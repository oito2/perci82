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

package transferfile

import (
	"os"
	"path/filepath"
	"testing"
)

type sample struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
}

// A written file reads back as written, readable only by the user.
func TestWriteReadDecode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "export.yaml")
	if err := Write(path, sample{Version: 1, Name: "a"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v", info, err)
	}
	data, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	var got sample
	if err := Decode(data, &got); err != nil || got != (sample{Version: 1, Name: "a"}) {
		t.Errorf("Decode = %+v, %v", got, err)
	}
	if _, err := Read(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("Read of a missing file succeeded")
	}
}

// A key the target has no field for is refused.
func TestDecode_UnknownKeyRefused(t *testing.T) {
	var got sample
	if err := Decode([]byte("version: 1\nkind: other\n"), &got); err == nil {
		t.Error("an unknown key was accepted")
	}
}

func TestCheckVersion(t *testing.T) {
	for _, c := range []struct {
		version, supported int
		ok                 bool
	}{{0, 2, false}, {1, 2, true}, {2, 2, true}, {3, 2, false}} {
		if err := CheckVersion(c.version, c.supported); (err == nil) != c.ok {
			t.Errorf("CheckVersion(%d, %d) = %v", c.version, c.supported, err)
		}
	}
}
