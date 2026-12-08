// Package requirements proves the markdown-allowlist check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain keeps the host's git config out of the example repos.
func TestMain(m *testing.M) { acceptance.Main(m) }

// why is the reason each failing line gives, and next opens its next step.
const (
	why  = "no check owns this Markdown or text file; the repo's text holds one copy of the architecture and the requirements, each in a file a check judges, and every rule is a check"
	next = "Next: move its facts into "
)

// homeOf is the next step that sends a stray file's facts to page, which check judges.
func homeOf(page, check string) string {
	return next + page + ", which " + check + " judges"
}

// allowlist runs the check on happyRepo with files written over it.
func allowlist(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "markdown-allowlist")
}

// passes asserts the check passed and named none of paths.
func passes(t *testing.T, out string, code int, paths ...string) {
	t.Helper()
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	for _, p := range paths {
		if strings.Contains(out, p+":") {
			t.Errorf("%s is allowed, yet it was reported:\n%s", p, out)
		}
	}
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a file no check owns fails naming the page for its facts", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			"AGENTS.md":          "# Rules\n\nAlways run the tests.\n",
			"docs/notes.mdx":     "# Notes\n",
			"src/todo.txt":       "ship it\n",
			"src/guide.markdown": "# Guide\n",
			"assets/screen.png":  "png",
			"src/main.go":        "package main\n",
			"NOTES.MD":           "# Notes\n",
			"HISTORY.md":         "# History\n",
			"src/fake.go":        "package src\n\nconst doc = `\n//go:embed *.md\n`\n",
			"src/fake.md":        "# Fake\n",
		})
		acceptance.Sees(t, out, code, 1,
			"AGENTS.md: "+why, "docs/notes.mdx: "+why, "src/todo.txt: "+why,
			"src/guide.markdown: "+why, "NOTES.MD: "+why, "src/fake.md: "+why,
			"AGENTS.md: "+why+". "+homeOf("a numbered requirement doc in docs/requirements", "requirements"),
			"HISTORY.md: "+why+". "+homeOf("an entry in changelog/", "changelog"),
			"src/todo.txt: "+why+". "+homeOf("the numbered pages in docs/architecture", "architecture-components"),
			"exact path is added to markdownAllowlist.allow in .fitnessrc.json",
		)
		for _, kept := range []string{"assets/screen.png", "src/main.go"} {
			if strings.Contains(out, kept+":") {
				t.Errorf("%s is no text file, yet it was reported:\n%s", kept, out)
			}
		}
	})
	t.Run("0001.1.2 an extra architecture page or a README in a test folder fails", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			"docs/architecture/01-system-context.md": "# Context\n",
			"docs/architecture/org.md":               "# Org\n",
			"docs/architecture.md":                   "# Architecture\n",
			"tests/fixtures/README.md":               "# Fixtures\n",
			"src/testdata/README.md":                 "# Data\n",
		})
		acceptance.Sees(t, out, code, 1,
			"docs/architecture/org.md: "+why+". "+homeOf("the numbered pages in docs/architecture", "architecture-components"),
			"docs/architecture.md: "+why,
			"tests/fixtures/README.md: "+why+". "+homeOf("the README.md of the folder it describes", "readme-behavior"),
			"src/testdata/README.md: "+why,
		)
		if strings.Contains(out, "docs/architecture/01-system-context.md:") {
			t.Errorf("a numbered architecture page is owned, yet it was reported:\n%s", out)
		}
	})
	t.Run("0001.1.3 each owned file passes", func(t *testing.T) {
		t.Parallel()
		owned := map[string]string{
			"docs/architecture/01-system-context.md":      "# Context\n",
			"docs/architecture/05-user-journey.md":        "# Journey\n",
			"architecture/02-containers.md":               "# Containers\n",
			"docs/requirements/0001-it-works.md":          "# 0001 It Works\n",
			"docs/requirements/template.md":               "# Template\n",
			"changelog/2026-12-07-0000-start.md":          "### 2026.12.07.0000\n",
			"CHANGELOG.md":                                "# Changelog\n",
			"src/README.md":                               "# Src\n",
			".github/ISSUE_TEMPLATE/plan.md":              "# Plan\n",
			".github/PULL_REQUEST_TEMPLATE.md":            "# PR\n",
			"version.txt":                                 "1.0.0\n",
			".fitnessrc.json":                             `{"packages": ["cmd/tool"]}`,
			"cmd/tool/docs/requirements/0001-it-runs.md":  "# 0001 It Runs\n",
			"cmd/tool/docs/architecture/03-components.md": "# Components\n",
			"cmd/tool/README.md":                          "# Tool\n",
			".github/fitness-setup.md":                    "# Fitness setup\n",
			"tests/examples/demo/notes.md":                "# Notes\n",
		}
		out, code := allowlist(t, owned)
		var paths []string
		for p := range owned {
			paths = append(paths, p)
		}
		passes(t, out, code, paths...)
	})
	t.Run("0001.1.4 embedded, untracked and generated files pass", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", map[string]string{
			".gitattributes":                 "gen/*.md linguist-generated\n",
			"gen/api.md":                     "# API\n",
			"internal/words/words.go":        "package words\n\nimport \"embed\"\n\n//go:embed dict/*.txt \"all:notes\" \"my words.txt\"\nvar FS embed.FS\n",
			"internal/words/dict/en.txt":     "word\n",
			"internal/words/my words.txt":    "word\n",
			"internal/words/notes/deep/a.md": "# A\n",
		})
		acceptance.Write(t, repo, map[string]string{".gitignore": "scratch/\n", "scratch/notes.md": "# Notes\n"})
		out, code := acceptance.Fitness(t, repo, nil, "markdown-allowlist")
		passes(t, out, code, "internal/words/dict/en.txt", "internal/words/my words.txt", "internal/words/notes/deep/a.md", "gen/api.md", "scratch/notes.md")
		out, code = allowlist(t, map[string]string{
			"internal/pages/pages.go":       "package pages\n\nimport \"embed\"\n\n//go:embed\tdocs\nvar FS embed.FS\n",
			"internal/pages/docs/ok.md":     "# OK\n",
			"internal/pages/docs/_draft.md": "# Draft\n",
		})
		acceptance.Sees(t, out, code, 1, "internal/pages/docs/_draft.md: "+why)
		if strings.Contains(out, "internal/pages/docs/ok.md:") {
			t.Errorf("a tab-led //go:embed names internal/pages/docs/ok.md, yet it was reported:\n%s", out)
		}
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a listed exact path passes", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			".fitnessrc.json":         `{"markdownAllowlist": {"allow": ["tests/fixtures/input.md"]}}`,
			"tests/fixtures/input.md": "# Input\n",
			"tests/fixtures/other.md": "# Other\n",
		})
		acceptance.Sees(t, out, code, 1, "tests/fixtures/other.md: "+why)
		if strings.Contains(out, "tests/fixtures/input.md:") {
			t.Errorf("tests/fixtures/input.md is listed by its exact path, yet it was reported:\n%s", out)
		}
	})
	t.Run("0001.2.2 a glob entry fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			".fitnessrc.json": `{"markdownAllowlist": {"allow": ["docs/**"]}}`,
		})
		acceptance.Sees(t, out, code, 1, "markdownAllowlist.allow holds `docs/**`, a glob")
	})
}

// onBranch commits a stray AGENTS.md as main, then commits change on top,
// as a pull request would.
func onBranch(t *testing.T, change map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"AGENTS.md": "# Rules\n\nAlways run the tests.\n"})
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, change, "docs(readme): say more")
	return repo
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a branch that leaves a stray file untouched passes", func(t *testing.T) {
		t.Parallel()
		repo := onBranch(t, map[string]string{"README.md": "# Happy\n\nMore words.\n"})
		out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "markdown-allowlist")
		passes(t, out, code, "AGENTS.md")
	})
	t.Run("0001.3.2 a whole-repo scan or a change to what decides the allowlist names the stray file", func(t *testing.T) {
		t.Parallel()
		repo := onBranch(t, map[string]string{"README.md": "# Happy\n\nMore words.\n"})
		out, code := acceptance.Fitness(t, repo, nil, "markdown-allowlist")
		acceptance.Sees(t, out, code, 1, "AGENTS.md: "+why)
		for _, change := range []map[string]string{
			{".fitnessrc.json": `{"markdownAllowlist": {"allow": ["README.md"]}}`},
			{".gitattributes": "*.png binary\n"},
			{"src/main.go": "package main\n"},
		} {
			repo := onBranch(t, change)
			out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "markdown-allowlist")
			acceptance.Sees(t, out, code, 1, "AGENTS.md: "+why)
		}
	})
	t.Run("0001.3.3 a stray file the branch adds fails alone", func(t *testing.T) {
		t.Parallel()
		repo := onBranch(t, map[string]string{"NOTES.md": "# Notes\n"})
		out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "markdown-allowlist")
		acceptance.Sees(t, out, code, 1, "NOTES.md: "+why)
		if strings.Contains(out, "AGENTS.md:") {
			t.Errorf("the branch leaves AGENTS.md untouched, yet it was reported:\n%s", out)
		}
	})
}
