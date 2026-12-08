// Package owned names the Markdown and text files each fitness check owns.
// A file one of these checks owns holds that check's facts, and
// markdown-allowlist fails every other such file.
package owned

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/changelog"
	"github.com/may-journal/fitness-runner/go/pkg/mdtemplate"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// Owner is one check and the exact files it owns.
type Owner struct {
	// Check names the check that judges the files.
	Check string
	// Page says which file holds the check's facts, for a prompt that moves
	// stray facts there.
	Page string
	// words mark a stray file whose facts belong on this check's page.
	words []string
	// owns reports whether the check owns file, a repo path, given the run's
	// package roots.
	owns func(roots []string, file string) bool
}

// Owners lists each check that owns files, in the order a stray file's
// facts are matched to them; the first is the fallback.
var Owners = []Owner{
	{
		Check: "architecture-components",
		Page:  "the numbered pages in docs/architecture",
		words: []string{"architecture", "design", "system", "org"},
		owns: func(roots []string, file string) bool {
			return architecture.IsView(packages.Rel(packages.Of(roots, file), file))
		},
	},
	{
		Check: "requirements",
		Page:  "a numbered requirement doc in docs/requirements",
		words: []string{"requirement", "rule", "spec", "agent", "plan"},
		owns: func(roots []string, file string) bool {
			return requirement.InDocs(roots, file) && mdx.IsMarkdown(file) && !mdtemplate.IsTemplate(file)
		},
	},
	{
		Check: "changelog",
		Page:  "an entry in changelog/",
		words: []string{"changelog", "changes", "history", "release"},
		owns: func(_ []string, file string) bool {
			return changelog.IsEntryPath(file) || file == "CHANGELOG.md"
		},
	},
	{
		Check: "release-changelog",
		Page:  "version.txt at the repo root",
		words: []string{"version"},
		owns:  func(_ []string, file string) bool { return file == "version.txt" },
	},
	{
		Check: "readme-behavior",
		Page:  "the README.md of the folder it describes",
		words: []string{"readme", "guide", "usage", "notes"},
		owns: func(_ []string, file string) bool {
			return path.Base(file) == "README.md" && !inTestFolder(file)
		},
	},
	{
		Check: "doc-template",
		Page:  "the template that governs the folder",
		words: []string{"template"},
		owns:  func(_ []string, file string) bool { return mdtemplate.IsTemplate(file) },
	},
	{
		Check: "prettier",
		Page:  "the setup page the org syncs to " + setupPage,
		owns:  func(_ []string, file string) bool { return file == setupPage },
	},
	{
		Check: "requirements",
		Page:  "a fixture in tests/examples that a requirement test reads",
		owns: func(_ []string, file string) bool {
			return strings.HasPrefix(file, examples) || strings.Contains(file, "/"+examples)
		},
	},
}

// setupPage is the hook setup page may-journal/.github syncs to each repo,
// formatted by prettier's shared config.
const setupPage = ".github/fitness-setup.md"

// examples holds the sample repos the requirement tests run on, test data
// those tests own.
const examples = "tests/examples/"

// testFolders hold fixtures, whose READMEs describe no shipped folder.
var testFolders = []string{"tests", "test", "testdata", "__tests__", "fixtures"}

// inTestFolder reports whether a folder of file is a test folder.
func inTestFolder(file string) bool {
	dirs := strings.Split(path.Dir(file), "/")
	return slices.ContainsFunc(dirs, func(d string) bool { return slices.Contains(testFolders, strings.ToLower(d)) })
}

// Of returns the owner of file, a repo path, given the run's package roots.
func Of(roots []string, file string) (Owner, bool) {
	i := slices.IndexFunc(Owners, func(o Owner) bool { return o.owns(roots, file) })
	if i < 0 {
		return Owner{}, false
	}
	return Owners[i], true
}

// Home returns the owner whose page should hold a stray file's facts: the
// first whose words its path names, else the architecture pages.
func Home(file string) Owner {
	lower := strings.ToLower(file)
	i := slices.IndexFunc(Owners, func(o Owner) bool {
		return slices.ContainsFunc(o.words, func(w string) bool { return strings.Contains(lower, w) })
	})
	if i < 0 {
		return Owners[0]
	}
	return Owners[i]
}
