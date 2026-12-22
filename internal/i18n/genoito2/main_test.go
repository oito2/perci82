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

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// arbs is a text catalog in two locales: plain texts, an ICU-escaped
// apostrophe, a message with an argument and metadata.
var arbs = map[string]string{
	"en": `{
	"@@locale": "en",
	"ok": "OK",
	"copied": "Copied & done",
	"dontSave": "Don''t save",
	"pageOf": "Page {page} of {count}",
	"@pageOf": {"placeholders": {"page": {}, "count": {}}}
}`,
	"pt-BR": `{
	"@@locale": "pt-BR",
	"ok": "OK",
	"copied": "Copiado",
	"dontSave": "Não salvar",
	"pageOf": "Página {page} de {count}"
}`,
}

// writeCatalog writes the ARB files of catalog into a new folder and
// returns it.
func writeCatalog(t *testing.T, catalog map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for locale, content := range catalog {
		if err := os.WriteFile(filepath.Join(dir, locale+".arb"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRun_WritesThenChecks(t *testing.T) {
	l10n := writeCatalog(t, arbs)
	out := t.TempDir()
	var stderr bytes.Buffer

	if code := run([]string{"-l10n", l10n, "-out", out, "-check"}, &stderr); code != 1 {
		t.Fatalf("check before writing got exit %d, want 1", code)
	}
	if code := run([]string{"-l10n", l10n, "-out", out}, &stderr); code != 0 {
		t.Fatalf("write got exit %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(out, "en.json"))
	if err != nil {
		t.Fatal(err)
	}
	var en map[string]string
	if err := json.Unmarshal(data, &en); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"oito2.ok": "OK", "oito2.copied": "Copied & done", "oito2.dontSave": "Don't save"}
	if len(en) != len(want) {
		t.Errorf("en got %v, want %v", en, want)
	}
	for k, v := range want {
		if en[k] != v {
			t.Errorf("en[%s] got %q, want %q", k, en[k], v)
		}
	}
	if !strings.Contains(string(data), "&") {
		t.Errorf("HTML characters escaped: %s", data)
	}

	stderr.Reset()
	if code := run([]string{"-l10n", l10n, "-out", out, "-check"}, &stderr); code != 0 {
		t.Fatalf("check after writing got exit %d: %s", code, stderr.String())
	}
	if err := os.WriteFile(filepath.Join(out, "pt-BR.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-l10n", l10n, "-out", out, "-check"}, &stderr); code != 1 {
		t.Fatalf("check of a stale catalog got exit %d, want 1", code)
	}
}

func TestGenerate_Errors(t *testing.T) {
	cases := map[string]map[string]string{
		"missing locale":  {"en": `{"ok": "OK"}`},
		"missing message": {"en": `{"ok": "OK", "no": "No"}`, "pt-BR": `{"ok": "OK"}`},
		"argument in one": {"en": `{"n": "{count} items"}`, "pt-BR": `{"n": "itens"}`},
		"not a text":      {"en": `{"ok": 1}`, "pt-BR": `{"ok": "OK"}`},
		"invalid JSON":    {"en": `{`, "pt-BR": `{}`},
	}
	for name, catalog := range cases {
		t.Run(name, func(t *testing.T) {
			in := make(map[string][]byte)
			for locale, content := range catalog {
				in[locale] = []byte(content)
			}
			if _, err := generate(in); err == nil {
				t.Error("got nil error, want one")
			}
		})
	}
}

func TestRun_MissingCatalogFails(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-l10n", t.TempDir(), "-out", t.TempDir()}, &stderr); code != 1 {
		t.Errorf("got exit %d, want 1", code)
	}
}

func TestRun_Usage(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-out", t.TempDir()}, &stderr); code != 2 {
		t.Errorf("got exit %d, want 2", code)
	}
}

// The committed catalogs match the committed text catalog.
func TestCommittedCatalogsUpToDate(t *testing.T) {
	var stderr bytes.Buffer
	args := []string{"-l10n", "../../theme/parity/l10n", "-out", "../../gui/web/i18n/oito2", "-check"}
	if code := run(args, &stderr); code != 0 {
		t.Errorf("got exit %d: %s", code, stderr.String())
	}
}
