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
// Command parity-sync copies the files of an OITO2 UI release
// (oito2/oito2_ui) that Perci82 uses into internal/theme/parity, byte for
// byte and under the same paths, and records the release in
// internal/theme/parity/source.json.
//
//	go run ./tools/parity-sync [--from <dir>] [--tag <tag>]          copy the files
//	go run ./tools/parity-sync [--from <dir>] [--tag <tag>] --check  copy nothing; fail when a file differs
//
// <dir> is a git checkout of oito2_ui (default: references/oito2_ui); the
// files are read from <tag> with git, so the checkout may be on any
// branch. <tag> defaults to the newest release tag of the checkout
// (vX.Y.Z). It runs from the repository root.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// usedFiles are the files of an oito2_ui release that Perci82 copies and
// compares, relative to the root of the release.
var usedFiles = []string{
	"tokens/color.tokens.json",
	"tokens/dimension.tokens.json",
	"tokens/typography.tokens.json",
	"conformance/schemes/base.json",
	"conformance/schemes/presets.json",
	"conformance/color/contrast-ratio.json",
	"conformance/color/foreground-for.json",
	"conformance/color/contrast-ensure.json",
	"conformance/platform/desktop-environment.json",
	"conformance/platform/system-settings-fallback.json",
	"l10n/en.arb",
	"l10n/pt-BR.arb",
}

// ignoredTokenFiles are the token files of oito2_ui that Perci82 doesn't
// use.
var ignoredTokenFiles = []string{"tokens/motion.tokens.json", "tokens/opacity.tokens.json"}

const (
	targetFolder = "internal/theme/parity"
	sourceRecord = "source.json"
	repository   = "oito2/oito2_ui"
)

// releaseTag matches the tag of a release: vMAJOR.MINOR.PATCH.
var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// errStale is returned by --check when a file differs from the release
// or the copies come from an older release.
var errStale = errors.New("parity files are out of date: run `go run ./tools/parity-sync`")

func main() {
	os.Exit(run(os.Args[1:], ".", os.Stdout, os.Stderr))
}

// run parses args and syncs the files of root, returning the exit code.
func run(args []string, root string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("parity-sync", flag.ContinueOnError)
	flags.SetOutput(stderr)
	from := flags.String("from", filepath.Join("references", "oito2_ui"), "git checkout of oito2_ui")
	tag := flags.String("tag", "", "release tag to copy (default: the newest vX.Y.Z tag)")
	check := flags.Bool("check", false, "compare only; fail when a file differs")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if err := syncRelease(*from, *tag, root, *check, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 1
	}
	return 0
}

// sourceInfo is the content of source.json.
type sourceInfo struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Commit     string `json:"commit"`
}

// syncRelease compares every used file of tag (the newest release tag of
// the checkout from when empty) with its copy under root. With check it
// only reports what differs, including a source.json naming another
// release, and returns errStale; otherwise it overwrites the copies,
// removes the files of targetFolder that are no longer used and writes
// source.json. A token file the release has that Perci82 neither uses nor
// ignores is reported as a warning on stderr.
func syncRelease(from, tag, root string, check bool, stdout, stderr io.Writer) error {
	if tag == "" {
		latest, err := latestTag(from)
		if err != nil {
			return err
		}
		tag = latest
	} else if !releaseTag.MatchString(tag) {
		return fmt.Errorf("%q is not a release tag (vX.Y.Z)", tag)
	}
	commit, err := git(from, "rev-parse", "--verify", tag+"^{commit}")
	if err != nil {
		return fmt.Errorf("find %s in %s: %w", tag, from, err)
	}
	commit = strings.TrimSpace(commit)

	if names, err := git(from, "ls-tree", "--name-only", tag, "tokens/"); err == nil {
		for _, name := range strings.Fields(names) {
			if !slices.Contains(usedFiles, name) && !slices.Contains(ignoredTokenFiles, name) {
				fmt.Fprintf(stderr, "warning: oito2_ui %s has %s, which Perci82 doesn't use yet\n", tag, name)
			}
		}
	}

	targetDir := filepath.Join(root, targetFolder)
	var changed []string
	for _, name := range usedFiles {
		src, err := git(from, "show", tag+":"+name)
		if err != nil {
			return fmt.Errorf("read %s of %s: %w", name, tag, err)
		}
		dst := filepath.Join(targetDir, filepath.FromSlash(name))
		current, err := os.ReadFile(dst)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read copy: %w", err)
		}
		if bytes.Equal([]byte(src), current) {
			continue
		}
		changed = append(changed, targetFolder+"/"+name)
		if check {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(dst), err)
		}
		if err := os.WriteFile(dst, []byte(src), 0o644); err != nil {
			return fmt.Errorf("write copy: %w", err)
		}
	}

	want := sourceInfo{Repository: repository, Tag: tag, Commit: commit}
	if check {
		var got sourceInfo
		raw, err := os.ReadFile(filepath.Join(targetDir, sourceRecord))
		if err == nil {
			err = json.Unmarshal(raw, &got)
		}
		if err != nil || got != want {
			fmt.Fprintf(stderr, "%s/%s doesn't name %s %s\n", targetFolder, sourceRecord, repository, tag)
			changed = append(changed, targetFolder+"/"+sourceRecord)
		}
		for _, path := range changed {
			if !strings.HasSuffix(path, sourceRecord) {
				fmt.Fprintf(stderr, "%s differs from oito2_ui %s\n", path, tag)
			}
		}
		if len(changed) > 0 {
			return errStale
		}
		fmt.Fprintf(stdout, "parity files are up to date with oito2_ui %s\n", tag)
		return nil
	}

	removed, err := removeUnused(targetDir)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(want, "", "\t")
	if err != nil {
		return fmt.Errorf("encode %s: %w", sourceRecord, err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, sourceRecord), append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", sourceRecord, err)
	}
	for _, path := range changed {
		fmt.Fprintf(stdout, "updated %s\n", path)
	}
	for _, path := range removed {
		fmt.Fprintf(stdout, "removed %s\n", path)
	}
	return nil
}

// removeUnused deletes the files under targetDir that are neither a used
// file nor source.json, then the folders left empty, and returns the
// deleted files as repository paths, sorted. It works inside targetDir
// only: a link is never followed out of it.
func removeUnused(targetDir string) ([]string, error) {
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", targetFolder, err)
	}
	defer root.Close()
	var removed, dirs []string
	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if rel != "." {
				dirs = append(dirs, rel)
			}
			return nil
		case rel == sourceRecord || slices.Contains(usedFiles, rel):
			return nil
		}
		removed = append(removed, rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", targetFolder, err)
	}
	for _, rel := range removed {
		if err := root.Remove(rel); err != nil {
			return nil, fmt.Errorf("remove unused files: %w", err)
		}
	}
	// Deepest folders first; a folder that still holds files stays.
	slices.Reverse(dirs)
	for _, dir := range dirs {
		_ = root.Remove(dir)
	}
	out := make([]string, len(removed))
	for i, rel := range removed {
		out[i] = targetFolder + "/" + rel
	}
	slices.Sort(out)
	return out, nil
}

// latestTag returns the newest release tag (vX.Y.Z) of the checkout dir.
func latestTag(dir string) (string, error) {
	out, err := git(dir, "tag", "--list", "v*", "--sort=-v:refname")
	if err != nil {
		return "", fmt.Errorf("list the tags of %s: %w", dir, err)
	}
	for _, tag := range strings.Fields(out) {
		if releaseTag.MatchString(tag) {
			return tag, nil
		}
	}
	return "", fmt.Errorf("%s has no release tag (vX.Y.Z)", dir)
}

// git runs git with args in dir and returns its standard output.
func git(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...) //nolint:gosec // fixed program; every argument is passed on its own
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("git %s: %s", args[0], msg)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}
