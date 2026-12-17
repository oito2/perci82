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

// Command rules: the Git and GitHub CLI commands a context lets the
// coding agents run without asking (reading and following the
// repositories), makes them ask for, or keeps them from running (local
// history changes and publishing). Each agent gets them in its own
// per-project settings, in the syntax it reads.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ruleDecision is what an agent does with a command a rule matches.
type ruleDecision int

const (
	ruleAllow ruleDecision = iota // runs without asking
	ruleAsk                       // asks the user each time
	ruleDeny                      // never runs
)

// commandRule is a shell command, given by its leading words, and what
// the agents do with it. A "*" in words stands for any text; only Claude
// Code and OpenCode match it, so the other agents leave such rules out.
type commandRule struct {
	words    string
	decision ruleDecision
}

// wildcard reports whether r needs an agent that matches "*" anywhere.
func (r commandRule) wildcard() bool { return strings.Contains(r.words, "*") }

// rulesOf returns the rules with decision d, as commandRule values.
func rulesOf(d ruleDecision, words ...string) []commandRule {
	out := make([]commandRule, len(words))
	for i, w := range words {
		out[i] = commandRule{words: w, decision: d}
	}
	return out
}

// commandRules are the rules every context writes, allow first, then
// ask, then deny: OpenCode applies the last rule that matches, so the
// stricter ones come after the ones they narrow.
var commandRules = slices.Concat(
	rulesOf(ruleAllow,
		// Reading this repository and any other used as a reference.
		"git status", "git diff", "git log", "git show", "git blame", "git grep",
		"git shortlog", "git describe", "git ls-files", "git ls-tree", "git ls-remote",
		"git rev-parse", "git rev-list", "git merge-base", "git cat-file",
		"git for-each-ref", "git show-ref", "git remote -v",
		// Comparing with the remote and downloading references.
		"git fetch", "git clone",
		// Following pushes, workflow runs and releases.
		"gh run list", "gh run view", "gh run watch",
		"gh release list", "gh release view", "gh release download",
		"gh pr list", "gh pr view", "gh pr checks", "gh pr diff", "gh pr status",
		"gh issue list", "gh issue view", "gh repo view",
		"gh workflow list", "gh workflow view",
		"gh attestation verify", "gh auth status", "gh search",
		// GET requests; the ask rules below catch the ones that write.
		"gh api",
	),
	rulesOf(ruleAsk,
		// Listing is reading; a name creates or deletes.
		"git branch", "git tag", "git config",
		// Indirect forms of the denied push.
		"git * push *",
		// gh api requests that write: another method, fields or a body.
		"gh api * -X*", "gh api * --method*", "gh api * -f *", "gh api * -F *",
		"gh api * --field*", "gh api * --raw-field*", "gh api * --input*", "gh api graphql",
	),
	rulesOf(ruleDeny,
		// Local history, index, branches and working tree.
		"git add", "git rm", "git mv", "git commit", "git stash", "git checkout",
		"git switch", "git restore", "git merge", "git pull", "git rebase",
		"git cherry-pick", "git revert", "git reset", "git clean", "git am",
		"git update-ref",
		// Publishing.
		"git push",
		"gh release create", "gh release edit", "gh release upload", "gh release delete",
		"gh release delete-asset",
		"gh pr create", "gh pr merge", "gh pr close", "gh pr reopen", "gh pr edit",
		"gh pr comment", "gh pr review", "gh pr ready",
		"gh issue create", "gh issue edit", "gh issue close", "gh issue reopen",
		"gh issue comment", "gh issue delete", "gh issue transfer", "gh issue lock",
		"gh repo create", "gh repo edit", "gh repo delete", "gh repo rename",
		"gh repo archive", "gh repo unarchive", "gh repo fork", "gh repo sync",
		"gh repo deploy-key",
		"gh workflow run", "gh workflow enable", "gh workflow disable",
		"gh run rerun", "gh run cancel", "gh run delete",
		"gh secret", "gh variable", "gh label create", "gh label edit", "gh label delete",
		"gh label clone", "gh gist create", "gh gist edit", "gh gist delete",
		"gh cache delete",
	),
)

// prefixRules returns the rules with decision d that agents matching by
// leading words only (Codex, Gemini CLI) can apply. gh api is left out:
// without the ask rules that catch its writes, allowing it would allow
// them too.
func prefixRules(d ruleDecision) []string {
	var out []string
	for _, r := range commandRules {
		if r.decision == d && !r.wildcard() && r.words != "gh api" {
			out = append(out, r.words)
		}
	}
	return out
}

// claudeCommandRules returns the Claude Code permission rules of the
// command rules with decision d: "Bash(<words> *)", which also matches
// the command with no further argument.
func claudeCommandRules(d ruleDecision) []string {
	var out []string
	for _, r := range commandRules {
		if r.decision == d {
			out = append(out, claudeCommandRule(r.words))
		}
	}
	return out
}

// claudeCommandRule is the Claude Code Bash rule of words.
func claudeCommandRule(words string) string {
	if strings.HasSuffix(words, "*") {
		return "Bash(" + words + ")"
	}
	return "Bash(" + words + " *)"
}

// isClaudeCommandRule reports whether s is a Claude Code rule Perci writes
// for a command rule.
func isClaudeCommandRule(s string) bool {
	return slices.ContainsFunc(commandRules, func(r commandRule) bool { return claudeCommandRule(r.words) == s })
}

// geminiCommandRules returns the Gemini CLI tool entries of the prefix
// rules with decision d ("run_shell_command(<words>)").
func geminiCommandRules(d ruleDecision) []string {
	words := prefixRules(d)
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = "run_shell_command(" + w + ")"
	}
	return out
}

// isGeminiCommandRule reports whether s is a Gemini CLI entry Perci writes
// for a command rule.
func isGeminiCommandRule(s string) bool {
	return slices.ContainsFunc(commandRules, func(r commandRule) bool { return "run_shell_command("+r.words+")" == s })
}

// codexDecisions are the Codex prefix_rule decisions of each ruleDecision.
var codexDecisions = map[ruleDecision]string{ruleAllow: "allow", ruleAsk: "prompt", ruleDeny: "forbidden"}

// codexCommandRules returns the Codex prefix_rule lines of the prefix
// rules, one per line, allow first.
func codexCommandRules() string {
	var b strings.Builder
	for _, d := range []ruleDecision{ruleAllow, ruleAsk, ruleDeny} {
		for _, w := range prefixRules(d) {
			var tokens []string
			for _, t := range strings.Fields(w) {
				tokens = append(tokens, strconv.Quote(t))
			}
			fmt.Fprintf(&b, "prefix_rule(pattern=[%s], decision=%q)\n", strings.Join(tokens, ", "), codexDecisions[d])
		}
	}
	return b.String()
}

// openCodeEffects are the OpenCode permission effects of each
// ruleDecision.
var openCodeEffects = map[ruleDecision]string{ruleAllow: "allow", ruleAsk: "ask", ruleDeny: "deny"}

// openCodeConfigFiles are OpenCode's own project settings; editing them
// asks the user first.
var openCodeConfigFiles = []string{"opencode.json", "opencode.jsonc", ".opencode/*"}

// openCodeCommandPermissions returns the OpenCode "permissions" entries of
// the command rules, in order, and the ask entries for editing its own
// settings.
func openCodeCommandPermissions() []openCodePermission {
	var out []openCodePermission
	for _, r := range commandRules {
		resource := r.words
		if !strings.HasSuffix(resource, "*") {
			resource += " *"
		}
		out = append(out, openCodePermission{"shell", resource, openCodeEffects[r.decision]})
	}
	for _, f := range openCodeConfigFiles {
		out = append(out, openCodePermission{"edit", f, "ask"})
	}
	return out
}
