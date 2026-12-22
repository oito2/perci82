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
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRepo is a git repository standing in for oito2_ui.
type fakeRepo struct {
	t   *testing.T
	dir string
}

// newFakeRepo creates an empty git repository, with git reading no user
// or system configuration.
func newFakeRepo(t *testing.T) *fakeRepo {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	r := &fakeRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q")
	return r
}

func (r *fakeRepo) git(args ...string) string {
	r.t.Helper()
	base := []string{"-C", r.dir, "-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}
	out, err := exec.CommandContext(r.t.Context(), "git", append(base, args...)...).CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// release writes every used and ignored file with content naming version,
// plus extra files, commits them and tags the commit with version.
func (r *fakeRepo) release(version string, extra ...string) {
	r.t.Helper()
	files := append(append(append([]string{}, usedFiles...), ignoredTokenFiles...), extra...)
	files = append(files, "conformance/qr/encode.json")
	for _, name := range files {
		r.write(name, "{\n\t\"file\": \""+name+"\",\n\t\"version\": \""+version+"\"\n}\n")
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", version)
	r.git("tag", version)
}

func (r *fakeRepo) write(name, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func readSource(t *testing.T, root string) sourceInfo {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, targetFolder, sourceRecord))
	if err != nil {
		t.Fatal(err)
	}
	var s sourceInfo
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSync_CopiesTheNewestReleaseAndRecordsIt(t *testing.T) {
	r := newFakeRepo(t)
	r.release("v0.5.0")
	r.release("v0.6.0")
	// A tag that isn't a release is not taken as the newest.
	r.git("tag", "v0.7.0-rc.1")
	// Work after the tag is not copied.
	r.write("tokens/color.tokens.json", "{}\n")

	root := t.TempDir()
	old := filepath.Join(root, targetFolder, "tokens.json")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if err := syncRelease(r.dir, "", root, false, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	for _, name := range usedFiles {
		want := r.git("show", "v0.6.0:"+name)
		got, err := os.ReadFile(filepath.Join(root, targetFolder, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("%s not copied byte for byte from v0.6.0 (err %v)", name, err)
		}
	}
	for _, name := range append(ignoredTokenFiles, "conformance/qr/encode.json") {
		if _, err := os.Stat(filepath.Join(root, targetFolder, filepath.FromSlash(name))); err == nil {
			t.Errorf("%s copied, but Perci82 doesn't use it", name)
		}
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("the old tokens.json was left in place")
	}
	src := readSource(t, root)
	if src.Repository != repository || src.Tag != "v0.6.0" || src.Commit != strings.TrimSpace(r.git("rev-parse", "v0.6.0^{commit}")) {
		t.Errorf("source.json = %+v", src)
	}
	if !strings.Contains(out.String(), "removed internal/theme/parity/tokens.json") {
		t.Errorf("stdout = %q", out.String())
	}
	if errOut.Len() != 0 {
		t.Errorf("unexpected warnings: %s", errOut.String())
	}
}

func TestSync_CheckFailsOnANewerRelease(t *testing.T) {
	r := newFakeRepo(t)
	r.release("v0.5.0")
	root := t.TempDir()
	var out, errOut bytes.Buffer
	if err := syncRelease(r.dir, "", root, false, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if err := syncRelease(r.dir, "", root, true, &out, &errOut); err != nil {
		t.Fatalf("check right after a sync: %v", err)
	}

	r.release("v0.6.0")
	errOut.Reset()
	if err := syncRelease(r.dir, "", root, true, &out, &errOut); err == nil {
		t.Fatal("check passed with the copies of an older release")
	}
	if !strings.Contains(errOut.String(), "doesn't name oito2/oito2_ui v0.6.0") {
		t.Errorf("stderr = %q", errOut.String())
	}
	if readSource(t, root).Tag != "v0.5.0" {
		t.Error("--check rewrote source.json")
	}
	// The recorded release still checks out when asked for by its tag.
	if err := syncRelease(r.dir, "v0.5.0", root, true, &out, &errOut); err != nil {
		t.Errorf("check of the recorded release: %v", err)
	}
}

func TestSync_CheckReportsOnlyUsedFiles(t *testing.T) {
	r := newFakeRepo(t)
	r.release("v0.6.0")
	root := t.TempDir()
	var out, errOut bytes.Buffer
	if err := syncRelease(r.dir, "", root, false, &out, &errOut); err != nil {
		t.Fatal(err)
	}

	// A copy changed by hand fails the check and is left as it is.
	edited := filepath.Join(root, targetFolder, "conformance", "schemes", "base.json")
	if err := os.WriteFile(edited, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if err := syncRelease(r.dir, "", root, true, &out, &errOut); err == nil {
		t.Fatal("check passed with an edited copy")
	}
	if !strings.Contains(errOut.String(), "internal/theme/parity/conformance/schemes/base.json differs") {
		t.Errorf("stderr = %q", errOut.String())
	}
	if got, _ := os.ReadFile(edited); string(got) != "{}\n" {
		t.Error("--check overwrote the copy")
	}
}

func TestSync_NewTokenFileIsAWarning(t *testing.T) {
	r := newFakeRepo(t)
	r.release("v0.6.0", "tokens/shadow.tokens.json")
	root := t.TempDir()
	var out, errOut bytes.Buffer
	if err := syncRelease(r.dir, "", root, false, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if err := syncRelease(r.dir, "", root, true, &out, &errOut); err != nil {
		t.Fatalf("a new token file failed the check: %v", err)
	}
	if !strings.Contains(errOut.String(), "warning: oito2_ui v0.6.0 has tokens/shadow.tokens.json") {
		t.Errorf("stderr = %q, want a warning about shadow.tokens.json", errOut.String())
	}
}

func TestRun_Failures(t *testing.T) {
	r := newFakeRepo(t)
	r.release("v0.6.0")
	cases := map[string][]string{
		"missing checkout": {"--from", filepath.Join(t.TempDir(), "none"), "--check"},
		"not a release":    {"--from", r.dir, "--tag", "main"},
		"unknown tag":      {"--from", r.dir, "--tag", "v9.9.9"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(args, t.TempDir(), &out, &errOut); code != 1 {
				t.Errorf("exit code = %d, want 1 (stderr %q)", code, errOut.String())
			}
		})
	}
}

func TestRun_NoReleaseTagFails(t *testing.T) {
	r := newFakeRepo(t)
	r.write("tokens/color.tokens.json", "{}\n")
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "first")
	var out, errOut bytes.Buffer
	if code := run([]string{"--from", r.dir}, t.TempDir(), &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "no release tag") {
		t.Errorf("exit code = %d, stderr %q", code, errOut.String())
	}
}
