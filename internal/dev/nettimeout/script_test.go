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

package nettimeout

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/oito2/perci82/internal/executor"
)

// fakeCurl puts a curl first on PATH that writes body to the file after -o
// and exits with code.
func fakeCurl(t *testing.T, body, code string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nout=\"\"; prev=\"\"; for a; do [ \"$prev\" = -o ] && out=\"$a\"; prev=\"$a\"; done\nprintf '%s\\n' '" + body + "' > \"$out\"\nexit " + code + "\n"
	if err := os.WriteFile(filepath.Join(bin, "curl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// A complete download runs with the given arguments; one cut short runs
// nothing, not even what had arrived.
func TestRunInstallScript(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	exe := executor.New(io.Discard, io.Discard)
	opts := executor.Options{Stdout: io.Discard, Stderr: io.Discard}

	fakeCurl(t, `printf "%s" "$1" > `+marker, "28")
	if err := RunInstallScript(t.Context(), exe, opts, "sh", "https://example.invalid/install.sh", "launch=n"); err == nil {
		t.Error("a failed download succeeded")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("a partial script ran")
	}

	fakeCurl(t, `printf "%s" "$1" > `+marker, "0")
	if err := RunInstallScript(t.Context(), exe, opts, "sh", "https://example.invalid/install.sh", "launch=n"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(marker); string(got) != "launch=n" {
		t.Errorf("script argument = %q, want launch=n", got)
	}
}
