// Package agents names agent Markdown: the instruction files agents read,
// such as AGENTS.md and skills. agent-rules-enforced judges their rule
// lines, and markdown-allowlist counts most of them as files that check owns.
package agents

// cspell:ignore bmatcuk

import (
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// entries are the globs, from the repo root, of the files an agent loads by
// name. A repo adds its own through agentRulesEnforced.files.
var entries = []string{
	"**/AGENTS.md",
	"**/GEMINI.md",
	"**/skills/**/SKILL.md",
	"**/llms.txt",
	".claude/**/*.md",
	".cursor/**/*.md",
	".cursor/**/*.mdc",
	".github/copilot-instructions.md",
}

// skillPages is every Markdown file in a skill folder, such as a runbook
// beside SKILL.md.
const skillPages = "**/skills/*/**/*.{md,mdx,markdown}"

// testFolders hold fixtures, whose agent files instruct no agent.
var testFolders = []string{"tests", "test", "testdata", "__tests__", "fixtures"}

// Is reports whether file, a repo path, is agent Markdown: an entry file or a
// page in a skill folder. It also is when it matches one of extra.
func Is(file string, extra ...string) bool {
	return Owned(file) || matches(file, append([]string{skillPages}, extra...))
}

// Owned reports whether markdown-allowlist counts file as one that
// agent-rules-enforced owns. A repo still allows a page beside SKILL.md by name.
func Owned(file string) bool {
	return matches(file, entries)
}

// matches reports whether file matches one of globs. Globs match in any
// case, as markdown-allowlist matches them, and a file in a test folder is a
// fixture, never agent Markdown.
func matches(file string, globs []string) bool {
	lower := strings.ToLower(file)
	return !inTestFolder(lower) && slices.ContainsFunc(globs, func(g string) bool {
		ok, _ := doublestar.Match(strings.ToLower(g), lower)
		return ok
	})
}

// inTestFolder reports whether a folder of file, in lower case, is a test
// folder.
func inTestFolder(file string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(d string) bool { return slices.Contains(testFolders, d) })
}
