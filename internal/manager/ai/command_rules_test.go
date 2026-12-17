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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// withoutCommandRules returns list without the entries Perci writes for
// the command rules, in any agent's syntax.
func withoutCommandRules(list []any) []any {
	var out []any
	for _, v := range list {
		if s, ok := v.(string); ok && (isClaudeCommandRule(s) || isGeminiCommandRule(s)) {
			continue
		}
		if obj, ok := v.(map[string]any); ok && obj["effect"] != "allow" && openCodePermissionManaged(v) {
			continue
		}
		if obj, ok := v.(map[string]any); ok && slices.ContainsFunc(openCodeCommandPermissions(), func(p openCodePermission) bool {
			return obj["action"] == p.action && obj["resource"] == p.resource && obj["effect"] == p.effect
		}) {
			continue
		}
		out = append(out, v)
	}
	return out
}

func TestCommandRules_NoCommandHasTwoDecisions(t *testing.T) {
	seen := map[string]ruleDecision{}
	for _, r := range commandRules {
		if d, ok := seen[r.words]; ok {
			t.Errorf("%q is listed twice (%d and %d)", r.words, d, r.decision)
		}
		seen[r.words] = r.decision
	}
	// The order OpenCode needs: allow, then ask, then deny.
	if !slices.IsSortedFunc(commandRules, func(a, b commandRule) int { return int(a.decision) - int(b.decision) }) {
		t.Error("commandRules are not ordered allow, ask, deny")
	}
}

func TestCommandRules_PublishingIsDeniedAndReadingAllowed(t *testing.T) {
	deny := claudeCommandRules(ruleDeny)
	for _, want := range []string{"Bash(git push *)", "Bash(git commit *)", "Bash(gh release create *)", "Bash(gh workflow run *)", "Bash(gh pr merge *)"} {
		if !slices.Contains(deny, want) {
			t.Errorf("Claude Code deny lacks %s", want)
		}
	}
	allow := claudeCommandRules(ruleAllow)
	for _, want := range []string{"Bash(git fetch *)", "Bash(git status *)", "Bash(gh run watch *)", "Bash(gh release view *)", "Bash(gh api *)"} {
		if !slices.Contains(allow, want) {
			t.Errorf("Claude Code allow lacks %s", want)
		}
	}
	if !slices.Contains(claudeCommandRules(ruleAsk), "Bash(gh api * -X*)") {
		t.Error("gh api with another method does not ask")
	}
	// Agents matching leading words only get neither wildcards nor gh api.
	for _, d := range []ruleDecision{ruleAllow, ruleAsk, ruleDeny} {
		for _, w := range prefixRules(d) {
			if strings.Contains(w, "*") || w == "gh api" {
				t.Errorf("prefix rule %q", w)
			}
		}
	}
	codex := codexCommandRules()
	for _, want := range []string{
		`prefix_rule(pattern=["git", "push"], decision="forbidden")`,
		`prefix_rule(pattern=["git", "fetch"], decision="allow")`,
		`prefix_rule(pattern=["git", "branch"], decision="prompt")`,
	} {
		if !strings.Contains(codex, want+"\n") {
			t.Errorf("Codex rules lack %s", want)
		}
	}
	if strings.Contains(codex, `pattern=["gh", "api"],`) {
		t.Error("Codex allows gh api")
	}
}

func TestGenerate_CommandRulesForEveryAgentAndBack(t *testing.T) {
	isolateHome(t)
	project := t.TempDir()
	var out bytes.Buffer
	if err := GenerateSharedFiles(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), AgentIDs(), true, &out); err != nil {
		t.Fatal(err)
	}
	perms := jsonOf(t, filepath.Join(project, ".claude", "settings.json"))["permissions"].(map[string]any)
	if !slices.Contains(perms["deny"].([]any), any("Bash(git push *)")) || !slices.Contains(perms["ask"].([]any), any("Bash(git * push *)")) {
		t.Errorf("Claude Code permissions = %v", perms)
	}
	tools := jsonOf(t, filepath.Join(project, ".gemini", "settings.json"))["tools"].(map[string]any)
	if !slices.Contains(tools["exclude"].([]any), any("run_shell_command(git push)")) || !slices.Contains(tools["allowed"].([]any), any("run_shell_command(git fetch)")) {
		t.Errorf("Gemini tools = %v", tools)
	}
	if !strings.Contains(readFile(t, filepath.Join(project, ".codex", "rules", "perci.rules")), `pattern=["gh", "release", "create"], decision="forbidden"`) {
		t.Error("Codex rules lack the release block")
	}
	oc := jsonOf(t, filepath.Join(project, "opencode.json"))["permissions"].([]any)
	last := oc[len(oc)-1].(map[string]any)
	if last["action"] != "edit" || last["effect"] != "ask" || !slices.ContainsFunc(oc, func(v any) bool {
		m := v.(map[string]any)
		return m["resource"] == "git push *" && m["effect"] == "deny"
	}) {
		t.Errorf("OpenCode permissions = %v", oc)
	}
	if strings.Contains(readFile(t, filepath.Join(project, ".geminiignore")), "\n.gemini/\n") {
		t.Error(".geminiignore hides Gemini's own settings")
	}
	if !strings.Contains(readFile(t, filepath.Join(project, ".aiexclude")), "\n.gemini/\n") {
		t.Error(".aiexclude lost .gemini/")
	}

	// The agents left out lose every rule.
	if err := GenerateSharedFiles(context.Background(), testExe, project, ModelsNamed([]string{"Go"}), []string{AgentClaude}, true, &out); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{
		filepath.Join(".gemini", "settings.json"), filepath.Join(".codex", "rules", "perci.rules"), "opencode.json", ".geminiignore",
	} {
		if _, err := os.Stat(filepath.Join(project, gone)); !os.IsNotExist(err) {
			t.Errorf("%s survived", gone)
		}
	}
}
