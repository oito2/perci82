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

// Command genoito2 writes the common frontend catalogs generated from the
// OITO2 UI text catalog (the folder -l10n, with one <locale>.arb per
// locale): one <locale>.json per supported locale in the folder -out,
// with every message that takes no argument under the key "oito2.<name>".
// With -check it writes nothing and fails when a file differs from the
// generated one.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/oito2/perci82/internal/i18n"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run parses args, then writes or checks the catalogs, returning the exit
// code.
func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("genoito2", flag.ContinueOnError)
	flags.SetOutput(stderr)
	l10nDir := flags.String("l10n", "", "folder of the OITO2 UI text catalog (<locale>.arb)")
	out := flags.String("out", "", "folder of the catalogs to write")
	check := flags.Bool("check", false, "fail when a catalog in -out differs from the generated one")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *l10nDir == "" || *out == "" {
		fmt.Fprintln(stderr, "Error: -l10n and -out are required")
		return 2
	}
	arbs := make(map[string][]byte)
	for _, locale := range i18n.Locales() {
		data, err := os.ReadFile(filepath.Join(*l10nDir, locale+".arb"))
		if err != nil {
			fmt.Fprintln(stderr, "Error:", err)
			return 1
		}
		arbs[locale] = data
	}
	files, err := generate(arbs)
	if err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 1
	}
	stale := false
	for _, locale := range i18n.Locales() {
		path := filepath.Join(*out, locale+".json")
		if *check {
			current, err := os.ReadFile(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				fmt.Fprintln(stderr, "Error:", err)
				return 1
			}
			if !bytes.Equal(current, files[locale]) {
				fmt.Fprintf(stderr, "%s is out of date: run `go generate ./internal/i18n`\n", path)
				stale = true
			}
			continue
		}
		if err := os.WriteFile(path, files[locale], 0o644); err != nil {
			fmt.Fprintln(stderr, "Error:", err)
			return 1
		}
	}
	if stale {
		return 1
	}
	return 0
}

// generate returns the catalog file of each supported locale built from
// the ARB contents of arbs, by locale. A message that takes arguments (it
// has a "{") is left out; it must take them in every locale. A doubled
// apostrophe, the ICU escape, becomes one. A missing locale, or a message
// missing from a locale, is an error.
func generate(arbs map[string][]byte) (map[string][]byte, error) {
	parsed := make(map[string]map[string]string)
	for _, locale := range i18n.Locales() {
		data, ok := arbs[locale]
		if !ok {
			return nil, fmt.Errorf("no %s.arb", locale)
		}
		var arb map[string]any
		if err := json.Unmarshal(data, &arb); err != nil {
			return nil, fmt.Errorf("parse %s.arb: %w", locale, err)
		}
		msgs := make(map[string]string)
		for name, v := range arb {
			if strings.HasPrefix(name, "@") {
				continue
			}
			msg, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s.arb: %q is not a text", locale, name)
			}
			msgs[name] = msg
		}
		parsed[locale] = msgs
	}

	first := i18n.Locales()[0]
	files := make(map[string][]byte)
	for _, locale := range i18n.Locales() {
		for name := range parsed[locale] {
			if _, ok := parsed[first][name]; !ok {
				return nil, fmt.Errorf("%s.arb has no message %q", first, name)
			}
		}
		catalog := make(map[string]string)
		for name, ref := range parsed[first] {
			msg, ok := parsed[locale][name]
			if !ok {
				return nil, fmt.Errorf("%s.arb has no message %q", locale, name)
			}
			if strings.Contains(ref, "{") != strings.Contains(msg, "{") {
				return nil, fmt.Errorf("%q takes arguments in only one of %s.arb and %s.arb", name, first, locale)
			}
			if strings.Contains(msg, "{") {
				continue
			}
			catalog["oito2."+name] = strings.ReplaceAll(msg, "''", "'")
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "\t")
		if err := enc.Encode(catalog); err != nil {
			return nil, fmt.Errorf("encode %s catalog: %w", locale, err)
		}
		files[locale] = buf.Bytes()
	}
	return files, nil
}
