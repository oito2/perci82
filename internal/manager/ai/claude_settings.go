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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// claudeSettingsPath is Claude Code's project settings file, relative to
// the project root.
var claudeSettingsPath = filepath.Join(".claude", "settings.json")

// denyRules turns the patterns of an ignore file into Claude Code
// `permissions.deny` read rules: a directory pattern ("dir/") becomes
// "Read(dir/**)" and any other pattern "Read(pattern)". The .claude/
// directory is left out — denying it would keep Claude Code from reading
// its own project configuration.
func denyRules(ignoreFile string) []string {
	var rules []string
	for _, line := range strings.Split(ignoreFile, "\n") {
		p := strings.TrimSpace(line)
		if p == "" || strings.HasPrefix(p, "#") || p == ".claude/" {
			continue
		}
		rule := "Read(" + p + ")"
		if dirPattern, isDir := strings.CutSuffix(p, "/"); isDir {
			rule = "Read(" + dirPattern + "/**)"
		}
		if !slices.Contains(rules, rule) {
			rules = append(rules, rule)
		}
	}
	return rules
}

// sourceAmbiguous lists the ignore patterns that name build output or
// dependencies in most projects but may hold versioned source in others
// (e.g. a frontend committed under build/).
var sourceAmbiguous = []string{"build/", "out/", "env/", ".next/"}

// trackedTimeout bounds the listing of the files git tracks.
const trackedTimeout = 10 * time.Second

// gitTrackedFiles lists the files git tracks in dir, as slash-separated
// paths relative to the repository root. It returns nil without an error
// when git is missing or dir is not inside a work tree, and an error when
// the listing fails or takes longer than trackedTimeout. git runs with its
// fsmonitor hook off and without optional locks.
func gitTrackedFiles(ctx context.Context, exe *executor.Executor, dir string) ([]string, error) {
	if !exe.CommandAvailable(ctx, "git") {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, trackedTimeout)
	defer cancel()
	git := func(args ...string) (string, error) {
		return exe.Output(ctx, executor.Options{}, "git",
			append([]string{"-c", "core.fsmonitor=false", "--no-optional-locks", "-C", dir}, args...)...)
	}
	if _, err := git("rev-parse", "--is-inside-work-tree"); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("git rev-parse: %w", ctx.Err())
		}
		return nil, nil
	}
	out, err := git("ls-files", "-z")
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for f := range strings.SplitSeq(out, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}

// trackedFiles is gitTrackedFiles for a run on the project at dir: a
// failed listing is reported on stdout and gives nil, which keeps every
// sourceAmbiguous pattern.
func trackedFiles(ctx context.Context, exe *executor.Executor, dir string, stdout io.Writer) []string {
	files, err := gitTrackedFiles(ctx, exe, dir)
	if err != nil {
		ui.Warning(stdout, i18n.Tr("aic.run.trackedFailed", i18n.Args{"error": err.Error()}))
	}
	return files
}

// matchesTracked reports whether an ignore pattern covers any of the
// tracked files: a directory pattern ("dist/") matches a file below a
// directory of that name at any depth, any other pattern matches a file's
// base name.
func matchesTracked(pattern string, tracked []string) bool {
	dirPattern, isDir := strings.CutSuffix(pattern, "/")
	for _, f := range tracked {
		parts := strings.Split(f, "/")
		if isDir {
			for _, p := range parts[:len(parts)-1] {
				if ok, _ := path.Match(dirPattern, p); ok {
					return true
				}
			}
			continue
		}
		if ok, _ := path.Match(pattern, parts[len(parts)-1]); ok {
			return true
		}
	}
	return false
}

// withoutTrackedSource removes from ignoreFile the sourceAmbiguous patterns
// that cover files tracked in tracked, so the read rules built from it do
// not hide versioned source code or images from Claude Code.
func withoutTrackedSource(ignoreFile string, tracked []string) string {
	if len(tracked) == 0 {
		return ignoreFile
	}
	lines := strings.Split(ignoreFile, "\n")
	kept := lines[:0]
	for _, line := range lines {
		p := strings.TrimSpace(line)
		if slices.Contains(sourceAmbiguous, p) && matchesTracked(p, tracked) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// withoutPattern returns the ignore file patterns without the lines that
// hold exactly pattern.
func withoutPattern(patterns, pattern string) string {
	lines := strings.Split(patterns, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if strings.TrimSpace(line) != pattern {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// ignorePatterns is the canonical list of files kept out of the agents'
// context for a project whose git-tracked files are tracked:
// templates/ignore/patterns, without the sourceAmbiguous patterns that
// cover any of them.
func ignorePatterns(tracked []string) (string, error) {
	tpl, err := readTpl("templates/ignore/patterns")
	if err != nil {
		return "", err
	}
	return withoutTrackedSource(tpl, tracked), nil
}

// legacyIgnoreFiles are the .aiexclude files earlier versions wrote.
var legacyIgnoreFiles = []string{"templates/legacy/aiexclude-1.0", "templates/legacy/aiexclude-1.2"}

// legacyPatterns are the earlier versions of templates/ignore/patterns, from
// which they wrote .aiexclude, .geminiignore and the Claude Code read rules.
var legacyPatterns = []string{"templates/legacy/patterns-1.2"}

// legacyPatternFiles returns the .aiexclude and .geminiignore files the
// earlier pattern lists (legacyPatterns) produced for a project whose
// git-tracked files are tracked, so the ones still as Perci wrote them are
// recognized.
func legacyPatternFiles(tracked []string) (aiexcludes, geminiignores []string, err error) {
	for _, path := range legacyPatterns {
		old, err := readTpl(path)
		if err != nil {
			return nil, nil, err
		}
		old = withoutTrackedSource(old, tracked)
		a, err := ignoreFile("templates/ignore/aiexclude-header", old)
		if err != nil {
			return nil, nil, err
		}
		g, err := ignoreFile("templates/ignore/geminiignore-header", old)
		if err != nil {
			return nil, nil, err
		}
		aiexcludes, geminiignores = append(aiexcludes, a), append(geminiignores, g)
	}
	return aiexcludes, geminiignores, nil
}

// managedDenyRules returns every read rule any Perci version generated:
// the ones a run no longer generates are removed from settings.json, while
// rules the user added stay.
func managedDenyRules() ([]string, error) {
	var rules []string
	sources := append([]string{"templates/ignore/patterns"}, legacyIgnoreFiles...)
	for _, path := range append(sources, legacyPatterns...) {
		tpl, err := readTpl(path)
		if err != nil {
			return nil, err
		}
		for _, r := range denyRules(tpl) {
			if !slices.Contains(rules, r) {
				rules = append(rules, r)
			}
		}
	}
	return rules, nil
}

// mergeDenyRules sets the Perci rules of the permissions.deny list of the
// settings document in existing (empty for none): every rule of managed
// that is not in rules is removed, every rule of rules is added once. The
// user's own rules and every other key are kept; an empty deny list, and
// then an empty permissions object, are dropped. changed is false when
// nothing had to change. A document that is not a
// JSON object, or whose permissions or deny have another type, is an error
// rather than being replaced.
func mergeDenyRules(existing []byte, rules, managed []string) (merged []byte, changed bool, err error) {
	doc := map[string]any{}
	if len(bytes.TrimSpace(existing)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(existing))
		dec.UseNumber() // keeps numbers exactly as written
		if err := dec.Decode(&doc); err != nil {
			return nil, false, fmt.Errorf("not valid JSON: %w", err)
		}
		if doc == nil {
			return nil, false, errors.New("does not hold a JSON object")
		}
	}

	permissions := map[string]any{}
	if raw, ok := doc["permissions"]; ok {
		if permissions, ok = raw.(map[string]any); !ok {
			return nil, false, errors.New(`"permissions" is not an object`)
		}
	}
	var deny []any
	if raw, ok := permissions["deny"]; ok {
		if deny, ok = raw.([]any); !ok {
			return nil, false, errors.New(`"permissions.deny" is not a list`)
		}
	}
	kept := deny[:0:0]
	for _, r := range deny {
		if s, ok := r.(string); ok && slices.Contains(managed, s) && !slices.Contains(rules, s) {
			changed = true
			continue
		}
		kept = append(kept, r)
	}
	deny = kept
	for _, rule := range rules {
		if !slices.Contains(deny, any(rule)) {
			deny = append(deny, rule)
			changed = true
		}
	}
	if !changed {
		return existing, false, nil
	}
	if len(deny) > 0 {
		permissions["deny"] = deny
	} else {
		delete(permissions, "deny")
	}
	if len(permissions) > 0 {
		doc["permissions"] = permissions
	} else {
		delete(doc, "permissions")
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

// writeClaudeSettings makes dir's .claude/settings.json deny Claude Code
// the given read rules and no other rule Perci generates (nil rules remove
// them all), keeping everything else the file holds; a file left empty is
// removed. An existing file that cannot be merged is left untouched and
// reported.
func writeClaudeSettings(dir string, rules []string, stdout io.Writer) error {
	path := filepath.Join(dir, claudeSettingsPath)
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if len(rules) == 0 && len(existing) == 0 {
		return nil
	}
	managed, err := managedDenyRules()
	if err != nil {
		return err
	}
	merged, changed, err := mergeDenyRules(existing, rules, managed)
	if err != nil {
		ui.Warning(stdout, i18n.Tr("aic.run.claudeSettingsBad", i18n.Args{"path": path, "error": err.Error()}))
		return nil //nolint:nilerr // the user's file is kept as is and the problem reported as a warning
	}
	if !changed {
		if len(rules) > 0 {
			ui.Info(stdout, i18n.Tr("aic.run.exists", i18n.Args{"path": path}))
		}
		return nil
	}
	if string(bytes.TrimSpace(merged)) == "{}" {
		// Nothing but Perci's rules was in it.
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove %s: %w", path, err)
		}
		ui.Info(stdout, i18n.Tr("aic.run.removed", i18n.Args{"path": path}))
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := writeMergedConfig(path, merged); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	ui.Info(stdout, i18n.Tr("aic.run.updated", i18n.Args{"path": path}))
	return nil
}
