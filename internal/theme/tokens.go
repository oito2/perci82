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
	"encoding/json"
	"fmt"
	"strings"
)

// tokenGroup is a group of a design token file: its tokens and subgroups
// by name, plus the properties whose names start with "$".
type tokenGroup map[string]json.RawMessage

// tokenFile reads the embedded token file name (without ".tokens.json").
func tokenFile(name string) (tokenGroup, error) {
	var g tokenGroup
	err := readJSON("parity/tokens/"+name+".tokens.json", &g)
	return g, err
}

// group returns the subgroup at path (names separated by dots).
func (g tokenGroup) group(path string) (tokenGroup, error) {
	cur := g
	for name := range strings.SplitSeq(path, ".") {
		raw, ok := cur[name]
		if !ok {
			return nil, fmt.Errorf("design tokens: no group %s", path)
		}
		var next tokenGroup
		if err := json.Unmarshal(raw, &next); err != nil {
			return nil, fmt.Errorf("design tokens: group %s: %w", path, err)
		}
		cur = next
	}
	return cur, nil
}

// values decodes the $value of every token of the group at path into a
// map by token name, skipping subgroups and "$" properties.
func values[T any](g tokenGroup, path string) (map[string]T, error) {
	grp, err := g.group(path)
	if err != nil {
		return nil, err
	}
	out := map[string]T{}
	for name, raw := range grp {
		if strings.HasPrefix(name, "$") {
			continue
		}
		var tok struct {
			Value *json.RawMessage `json:"$value"`
		}
		if err := json.Unmarshal(raw, &tok); err != nil || tok.Value == nil {
			continue
		}
		var v T
		if err := json.Unmarshal(*tok.Value, &v); err != nil {
			return nil, fmt.Errorf("design tokens: %s.%s: %w", path, name, err)
		}
		out[name] = v
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("design tokens: %s has no tokens", path)
	}
	return out, nil
}

// dimension is the value of a dimension token.
type dimension struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// UnmarshalJSON decodes a dimension, which must be in pixels.
func (d *dimension) UnmarshalJSON(raw []byte) error {
	type plain dimension
	var p plain
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	if p.Unit != "px" {
		return fmt.Errorf("unit %q, want px", p.Unit)
	}
	*d = dimension(p)
	return nil
}

// colorToken is the value of a color token; only its hex form is read.
type colorToken struct {
	Hex string `json:"hex"`
}

// textStyle is the value of a typography token; LineHeight is a ratio of
// the font size.
type textStyle struct {
	FontSize      dimension `json:"fontSize"`
	FontWeight    int       `json:"fontWeight"`
	LetterSpacing dimension `json:"letterSpacing"`
	LineHeight    float64   `json:"lineHeight"`
}

// pixels returns the values of a dimension map.
func pixels(m map[string]dimension) map[string]float64 {
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = v.Value
	}
	return out
}

// hexValues returns the hex forms of a color map, in upper case.
func hexValues(m map[string]colorToken) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = strings.ToUpper(v.Hex)
	}
	return out
}

// readTokens builds Tokens from the dimension, color and typography token
// files.
func readTokens() (Tokens, error) {
	var t Tokens
	dim, err := tokenFile("dimension")
	if err != nil {
		return t, err
	}
	color, err := tokenFile("color")
	if err != nil {
		return t, err
	}
	typo, err := tokenFile("typography")
	if err != nil {
		return t, err
	}

	t.Radius = map[string]map[string]float64{}
	for _, style := range []string{"round", "slightlyRound", "square"} {
		r, err := values[dimension](dim, "radius."+style)
		if err != nil {
			return t, err
		}
		t.Radius[style] = pixels(r)
	}
	spacing, err := values[dimension](dim, "spacing")
	if err != nil {
		return t, err
	}
	t.Spacing = pixels(spacing)
	sizes, err := values[dimension](dim, "size")
	if err != nil {
		return t, err
	}
	t.Sizes = pixels(sizes)

	accents, err := values[colorToken](color, "color.accent")
	if err != nil {
		return t, err
	}
	t.Accents = hexValues(accents)
	t.Neutrals = map[string]map[string]string{}
	for _, mode := range []string{"light", "dark"} {
		n, err := values[colorToken](color, "color.neutral."+mode)
		if err != nil {
			return t, err
		}
		t.Neutrals[mode] = hexValues(n)
	}

	families, err := values[json.RawMessage](typo, "typography.fontFamily")
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(families["fallback"], &t.Typography.FontFamilyFallback); err != nil {
		return t, fmt.Errorf("design tokens: typography.fontFamily.fallback: %w", err)
	}
	weights, err := values[int](typo, "typography.fontWeight")
	if err != nil {
		return t, err
	}
	t.Typography.EmphasisWeight = weights["emphasis"]
	scale, err := values[textStyle](typo, "typography.scale")
	if err != nil {
		return t, err
	}
	t.Typography.Scale = map[string]TextStyle{}
	for name, s := range scale {
		t.Typography.Scale[name] = TextStyle{
			FontSize:      s.FontSize.Value,
			LineHeight:    s.FontSize.Value * s.LineHeight,
			FontWeight:    s.FontWeight,
			LetterSpacing: s.LetterSpacing.Value,
		}
	}
	return t, nil
}
