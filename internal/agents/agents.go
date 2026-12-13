// Package agents names agent Markdown: the instruction files agents read,
// such as AGENTS.md, CLAUDE.md and skills. agent-rules-enforced judges their
// rule lines, and markdown-allowlist counts them as files that check owns.
package agents

// cspell:ignore bmatcuk

import (
	"slices"

	"github.com/bmatcuk/doublestar/v4"
)

// Defaults are the globs, from the repo root, that hold agent instructions in
// every repo. A repo adds its own through agentRulesEnforced.files.
var Defaults = []string{
	"**/AGENTS.md",
	"**/CLAUDE.md",
	"**/GEMINI.md",
	"**/skills/**/SKILL.md",
	"**/llms.txt",
	".claude/**/*.md",
	".cursor/**/*.md",
	".cursor/**/*.mdc",
	".github/copilot-instructions.md",
}

// Is reports whether file, a repo path, is agent Markdown under the default
// globs or one of extra.
func Is(file string, extra ...string) bool {
	return slices.ContainsFunc(append(slices.Clone(Defaults), extra...), func(g string) bool {
		ok, _ := doublestar.Match(g, file)
		return ok
	})
}
