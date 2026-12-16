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
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// A failed catalog refresh is tried again by the next search; once one
// succeeds, no other runs.
func TestRefreshAppstream_RetriesAfterFailure(t *testing.T) {
	appstream.Lock()
	appstream.done = false
	appstream.Unlock()
	t.Cleanup(func() {
		appstream.Lock()
		appstream.done = false
		appstream.Unlock()
	})

	bin := t.TempDir()
	flag := filepath.Join(bin, "ok")
	log := filepath.Join(bin, "calls.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\n[ -e '" + flag + "' ]\n"
	if err := os.WriteFile(filepath.Join(bin, "flatpak"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	exe := executor.New(io.Discard, io.Discard)

	if refreshAppstream(t.Context(), exe) {
		t.Fatal("a failed refresh was reported as done")
	}
	if err := os.WriteFile(flag, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !refreshAppstream(t.Context(), exe) {
		t.Fatal("the refresh was not tried again after a failure")
	}
	if refreshAppstream(t.Context(), exe) {
		t.Error("the catalog was refreshed again after a success")
	}
	data, _ := os.ReadFile(log)
	if got := strings.Count(string(data), "update --appstream"); got != 2 {
		t.Errorf("refreshes = %d, want 2:\n%s", got, data)
	}
}
