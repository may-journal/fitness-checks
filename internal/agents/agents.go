// Package agents names agent Markdown: the instruction files agents read,
// such as AGENTS.md and skills. agent-rules-enforced judges their
// rule lines, and markdown-allowlist counts them as files that check owns.
package agents

// cspell:ignore bmatcuk

import (
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Defaults are the globs, from the repo root, that hold agent instructions in
// every repo. A repo adds its own through agentRulesEnforced.files.
var Defaults = []string{
	"**/AGENTS.md",
	"**/GEMINI.md",
	"**/skills/**/SKILL.md",
	"**/llms.txt",
	".claude/**/*.md",
	".cursor/**/*.md",
	".cursor/**/*.mdc",
	".github/copilot-instructions.md",
}

// testFolders hold fixtures, whose agent files instruct no agent.
var testFolders = []string{"tests", "test", "testdata", "__tests__", "fixtures"}

// Is reports whether file, a repo path, is agent Markdown under the default
// globs or one of extra. Globs match in any case, as markdown-allowlist
// matches them, and a file in a test folder is a fixture, never agent
// Markdown.
func Is(file string, extra ...string) bool {
	lower := strings.ToLower(file)
	return !inTestFolder(lower) && slices.ContainsFunc(append(slices.Clone(Defaults), extra...), func(g string) bool {
		ok, _ := doublestar.Match(strings.ToLower(g), lower)
		return ok
	})
}

// inTestFolder reports whether a folder of file, in lower case, is a test
// folder.
func inTestFolder(file string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(d string) bool { return slices.Contains(testFolders, d) })
}
