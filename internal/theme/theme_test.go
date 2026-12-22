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

package theme

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// nullable is a vector value that may be null.
func nullable(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// vectors reads the cases of the conformance vector file path (under
// parity/conformance) into cases, failing the test when it has none, and
// returns the file's other top-level properties.
func vectors[T any](t *testing.T, path string, cases *[]T) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("parity", "conformance", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := json.Unmarshal(file["cases"], cases); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(*cases) == 0 {
		t.Fatalf("%s has no cases", path)
	}
	return file
}

func hexes(t *testing.T, values []string) []rgb {
	t.Helper()
	out := make([]rgb, len(values))
	for i, v := range values {
		out[i] = mustHex(v)
	}
	return out
}

// The contrast math gives the result of every case of the color vectors.
func TestContrast_Vectors(t *testing.T) {
	var ratio []struct {
		Input    struct{ A, B string }
		Expected float64
	}
	file := vectors(t, "color/contrast-ratio.json", &ratio)
	var tolerance float64
	if err := json.Unmarshal(file["tolerance"], &tolerance); err != nil || tolerance <= 0 {
		t.Fatalf("contrast-ratio tolerance = %s (%v)", file["tolerance"], err)
	}
	for _, c := range ratio {
		if got := contrastRatio(mustHex(c.Input.A), mustHex(c.Input.B)); math.Abs(got-c.Expected) > tolerance {
			t.Errorf("ratio(%s, %s) = %v, want %v", c.Input.A, c.Input.B, got, c.Expected)
		}
	}
	var fg []struct {
		Input    struct{ Background string }
		Expected string
	}
	vectors(t, "color/foreground-for.json", &fg)
	for _, c := range fg {
		if got := foregroundFor(mustHex(c.Input.Background)).hex(); got != c.Expected {
			t.Errorf("foregroundFor(%s) = %s, want %s", c.Input.Background, got, c.Expected)
		}
	}
	var ensure []struct {
		Input struct {
			Color       string
			Backgrounds []string
			Target      float64
		}
		Expected string
	}
	vectors(t, "color/contrast-ensure.json", &ensure)
	for _, c := range ensure {
		if got := ensureContrast(mustHex(c.Input.Color), hexes(t, c.Input.Backgrounds), c.Input.Target).hex(); got != c.Expected {
			t.Errorf("ensure(%s, %v, %v) = %s, want %s", c.Input.Color, c.Input.Backgrounds, c.Input.Target, got, c.Expected)
		}
	}
}

// Desktop detection gives the result of every case of the
// desktop-environment vectors.
func TestDetectDesktop_Vectors(t *testing.T) {
	var cases []struct {
		Input struct {
			XdgCurrentDesktop *string `json:"xdgCurrentDesktop"`
			DesktopSession    *string `json:"desktopSession"`
		}
		Expected string
	}
	vectors(t, "platform/desktop-environment.json", &cases)
	for _, c := range cases {
		xdg, session := nullable(c.Input.XdgCurrentDesktop), nullable(c.Input.DesktopSession)
		if got := DetectDesktop(xdg, session); got != c.Expected {
			t.Errorf("DetectDesktop(%q, %q) = %q, want %q", xdg, session, got, c.Expected)
		}
	}
}

// With nothing read from the desktop, the settings are oito2_ui's Linux
// fallback: no accent, no color scheme, normal contrast — resolved to the
// light scheme with the blue accent.
func TestCompose_NothingReadIsTheLinuxFallback(t *testing.T) {
	var cases []struct {
		Input struct {
			OS                 string  `json:"os"`
			IsWeb              bool    `json:"isWeb"`
			DesktopEnvironment *string `json:"desktopEnvironment"`
		}
		Expected struct {
			AccentColor  *string `json:"accentColor"`
			ColorScheme  *string `json:"colorScheme"`
			HighContrast bool    `json:"highContrast"`
		}
	}
	vectors(t, "platform/system-settings-fallback.json", &cases)
	checked := 0
	for _, c := range cases {
		if c.Input.OS != "linux" || c.Input.IsWeb {
			continue
		}
		de := DesktopUnknown
		if c.Input.DesktopEnvironment != nil {
			de = *c.Input.DesktopEnvironment
		}
		got := compose(context.Background(), portalValues{}, de, func(context.Context, string, string) string { return "" })
		want := SystemSettings{HighContrast: c.Expected.HighContrast, Accent: nullable(c.Expected.AccentColor), ColorScheme: nullable(c.Expected.ColorScheme)}
		if got != want {
			t.Errorf("desktop %q: settings = %+v, want %+v", de, got, want)
		}
		if r := got.Resolve(); r.Scheme != "light-blue" || r.HighContrast {
			t.Errorf("desktop %q: resolved = %+v, want light-blue", de, r)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no Linux case in the system-settings-fallback vectors")
	}
}

func u32(v uint32) *uint32 { return &v }

// The portal's answers come first; GNOME's settings fill in what it
// doesn't answer, only on a GNOME-family desktop.
func TestCompose(t *testing.T) {
	gnome := map[string]string{
		gnomeInterface + "/color-scheme": "'prefer-dark'\n",
		gnomeInterface + "/accent-color": "'teal'\n",
		gnomeA11y + "/high-contrast":     "true\n",
	}
	get := func(_ context.Context, schema, key string) string { return gnome[schema+"/"+key] }

	cases := []struct {
		name   string
		portal portalValues
		de     string
		want   SystemSettings
	}{
		{"portal only", portalValues{colorScheme: u32(2), accent: &[3]float64{1, 0, 0}, highContrast: u32(0)}, DesktopKDE,
			SystemSettings{ColorScheme: "light", Accent: "#FF0000"}},
		{"portal wins over GNOME", portalValues{colorScheme: u32(2), accent: &[3]float64{0, 0, 1}, highContrast: u32(1)}, DesktopGNOME,
			SystemSettings{ColorScheme: "light", Accent: "#0000FF", HighContrast: true}},
		{"portal without preference", portalValues{colorScheme: u32(0), accent: &[3]float64{-1, -1, -1}}, DesktopGNOME,
			SystemSettings{HighContrast: true}},
		{"no portal on GNOME", portalValues{}, DesktopGNOME, SystemSettings{ColorScheme: "dark", Accent: "#2190A4", HighContrast: true}},
		{"no portal on KDE", portalValues{}, DesktopKDE, SystemSettings{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := compose(context.Background(), c.portal, c.de, get); got != c.want {
				t.Errorf("compose = %+v, want %+v", got, c.want)
			}
		})
	}
}

// Every oito2 accent resolves to itself; any other color to the closest.
func TestResolve(t *testing.T) {
	for name, hex := range DesignTokens().Accents {
		if got := (SystemSettings{ColorScheme: "dark", Accent: hex}).Resolve(); got.Scheme != "dark-"+name {
			t.Errorf("accent %s resolved to %q", name, got.Scheme)
		}
	}
	got := SystemSettings{Accent: "#3080E0", HighContrast: true}.Resolve()
	if got.Scheme != "light-blue-hc" || !got.HighContrast {
		t.Errorf("near-blue high contrast = %+v", got)
	}
	for _, gray := range []string{"#808080", "#000000", "#FFFFFF"} {
		if got := (SystemSettings{Accent: gray}).Resolve(); got.Scheme != "light-blue" {
			t.Errorf("gray %s resolved to %q, want light-blue", gray, got.Scheme)
		}
	}
}

// Every GNOME accent-color value resolves to the OITO2 accent of the
// closest hue.
func TestResolve_GNOMEAccents(t *testing.T) {
	want := map[string]string{
		"blue": "blue", "teal": "cyan", "green": "green", "yellow": "orange", "orange": "orange",
		"red": "pink", "pink": "pink", "purple": "purple", "slate": "blue",
	}
	if len(gnomeAccents) != len(want) {
		t.Fatalf("%d GNOME accents, want %d", len(gnomeAccents), len(want))
	}
	for name, hex := range gnomeAccents {
		if got := (SystemSettings{ColorScheme: "dark", Accent: hex}).Resolve().Scheme; got != "dark-"+want[name] {
			t.Errorf("GNOME %s resolved to %q, want dark-%s", name, got, want[name])
		}
	}
}

// The scheme vectors give the 24 base schemes, the 13 presets in both
// contrasts, and unique names.
func TestSchemesAndPresets(t *testing.T) {
	schemes := Schemes()
	if len(schemes) != 50 {
		t.Errorf("%d schemes, want 50", len(schemes))
	}
	seen := map[string]bool{}
	for _, s := range schemes {
		if seen[s.Name] {
			t.Errorf("duplicate scheme %q", s.Name)
		}
		seen[s.Name] = true
	}
	presets := Presets()
	if len(presets) != 13 {
		t.Fatalf("%d presets, want 13", len(presets))
	}
	for _, p := range presets {
		if !seen[p.Scheme] || !seen[p.Scheme+"-hc"] || p.Label == "" {
			t.Errorf("preset %+v lacks a scheme or a label", p)
		}
	}
	if presets[0].ID != "everforestLight" || presets[0].Scheme != "everforest-light" {
		t.Errorf("first preset = %+v", presets[0])
	}
}

// The design tokens have every radius size of the corner style the apps use.
func TestRoundness(t *testing.T) {
	radius, ok := DesignTokens().Radius[Roundness]
	if !ok {
		t.Fatalf("the design tokens have no corner style %q", Roundness)
	}
	for _, size := range []string{"xs", "s", "m", "l", "full"} {
		if radius[size] <= 0 {
			t.Errorf("%s radius %s = %v", Roundness, size, radius[size])
		}
	}
}

// A preset ID or "system" is kept; anything else — such as a daisyUI theme
// saved by Perci 1.9 — becomes "system".
func TestChoiceOrSystem(t *testing.T) {
	for in, want := range map[string]string{
		"system": "system", "nordDark": "nordDark", "catppuccinMocha": "catppuccinMocha",
		"": "system", "dark": "system", "garden": "system", "nord-dark": "system",
	} {
		if got := ChoiceOrSystem(in); got != want {
			t.Errorf("ChoiceOrSystem(%q) = %q, want %q", in, got, want)
		}
	}
}

// The committed stylesheet is the generated one, and it has a rule for
// every scheme and the daisyUI mapping.
func TestGeneratedCSSIsCurrent(t *testing.T) {
	committed, err := os.ReadFile("../gui/web/css/oito2.css")
	if err != nil {
		t.Fatal(err)
	}
	css := GenerateCSS()
	if string(committed) != css {
		t.Fatal("internal/gui/web/css/oito2.css is out of date: run `go generate ./internal/theme`")
	}
	for _, s := range Schemes() {
		if !strings.Contains(css, ":root[data-oito2-scheme='"+s.Name+"'] {") {
			t.Errorf("no rule for %s", s.Name)
		}
	}
	for _, m := range daisyMapping {
		if !strings.Contains(css, "\t"+m[0]+": ") {
			t.Errorf("daisyUI variable %s not mapped", m[0])
		}
	}
}

// Every semantic color gets a text color that reaches at least 4.5:1, and
// every variable the daisyUI mapping refers to is set by every scheme.
func TestGeneratedCSS_SchemesDefineMappedVariables(t *testing.T) {
	css := GenerateCSS()
	rules := strings.Split(css, ":root[data-oito2-scheme='")[1:]
	for _, rule := range rules {
		name, body, _ := strings.Cut(rule, "'] {")
		body, _, _ = strings.Cut(body, "}")
		for _, m := range daisyMapping {
			ref, ok := strings.CutPrefix(m[1], "var(")
			if !ok || !strings.Contains(ref, "-color-") && !strings.Contains(ref, "-chrome-") {
				continue
			}
			ref = strings.TrimSuffix(ref, ")")
			if !strings.Contains(body, "\t"+ref+": ") {
				t.Errorf("scheme %s doesn't set %s", name, ref)
			}
		}
	}
	for _, s := range Schemes() {
		for _, k := range []string{"info", "success", "warning"} {
			bg := mustHex(s.Theme.Semantic[k])
			if r := contrastRatio(foregroundFor(bg), bg); r < 4.5 {
				t.Errorf("%s: text on %s reaches only %.2f:1", s.Name, k, r)
			}
		}
	}
}

// The shell stylesheet takes every corner radius from the design system,
// each radius it names is generated, and the apps' pages use no Tailwind
// radius of a fixed size.
func TestStylesheetsUseDesignRadii(t *testing.T) {
	shell, err := os.ReadFile("../gui/web/css/shell.css")
	if err != nil {
		t.Fatal(err)
	}
	css := GenerateCSS()
	for _, m := range regexp.MustCompile(`border-radius:\s*([^;}]+)`).FindAllStringSubmatch(string(shell), -1) {
		name, ok := strings.CutPrefix(strings.TrimSpace(m[1]), "var(")
		if !ok || !strings.HasPrefix(name, "--oito2-radius-") {
			t.Errorf("shell.css sets border-radius: %s", m[1])
			continue
		}
		if name = strings.TrimSuffix(name, ")"); !strings.Contains(css, "\t"+name+": ") {
			t.Errorf("shell.css uses %s, which oito2.css doesn't define", name)
		}
	}
	pages, err := filepath.Glob("../../cmd/*/frontend/dist/index.html")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no app pages: %v", err)
	}
	fixed := regexp.MustCompile(`\brounded(-(t|r|b|l|s|e|tl|tr|br|bl|ss|se|es|ee))?(-(none|xs|sm|md|lg|xl|2xl|3xl|4xl))?["\s]`)
	for _, page := range pages {
		html, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fixed.FindAllString(string(html), -1) {
			t.Errorf("%s uses the fixed radius %q: use rounded-selector, rounded-field or rounded-box", page, strings.TrimSpace(strings.Trim(m, `"`)))
		}
	}
}

// The embedded files are the ones parity-sync copied from an OITO2 UI
// release.
func TestParityFilesRecorded(t *testing.T) {
	raw, err := os.ReadFile("parity/source.json")
	if err != nil {
		t.Fatal(err)
	}
	var src struct{ Repository, Tag, Commit string }
	if err := json.Unmarshal(raw, &src); err != nil {
		t.Fatal(err)
	}
	if src.Repository != "oito2/oito2_ui" || !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(src.Tag) || len(src.Commit) != 40 {
		t.Errorf("source.json = %+v", src)
	}
}

// The design tokens are read from the token files: dimensions in pixels,
// colors in hex and line heights turned from ratios into pixels.
func TestDesignTokens(t *testing.T) {
	tok := DesignTokens()
	if tok.Spacing["page"] != 20 || tok.Sizes["iconSize"] != 16 || tok.Radius["round"]["full"] != 9999 {
		t.Errorf("dimensions: spacing %v, sizes %v", tok.Spacing, tok.Sizes)
	}
	if len(tok.Accents) != 6 || tok.Accents["pink"] != "#EC2777" || tok.Neutrals["dark"]["surface"] != "#202428" {
		t.Errorf("colors: accents %v, dark neutrals %v", tok.Accents, tok.Neutrals["dark"])
	}
	body := tok.Typography.Scale["bodyMedium"]
	if body.FontSize != 14 || math.Abs(body.LineHeight-20.02) > 1e-9 || body.FontWeight != 400 {
		t.Errorf("bodyMedium = %+v", body)
	}
	if tok.Typography.EmphasisWeight != 600 || len(tok.Typography.FontFamilyFallback) == 0 || tok.Typography.Scale["displayLarge"].LetterSpacing != -0.25 {
		t.Errorf("typography = %+v", tok.Typography)
	}
}

// A dimension in another unit than pixels is refused.
func TestDimension_OnlyPixels(t *testing.T) {
	var d dimension
	if err := json.Unmarshal([]byte(`{"value": 1, "unit": "rem"}`), &d); err == nil {
		t.Error("a rem dimension was accepted")
	}
	if err := json.Unmarshal([]byte(`{"value": 4, "unit": "px"}`), &d); err != nil || d.Value != 4 {
		t.Errorf("4px = %+v, %v", d, err)
	}
}
