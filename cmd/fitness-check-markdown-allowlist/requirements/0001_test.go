// Package requirements proves the markdown-allowlist check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo.
package requirements

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain keeps the host's git config out of the example repos.
func TestMain(m *testing.M) { acceptance.Main(m) }

// Why the rule exists and the next step, as each failing line says them.
const (
	why  = "a Markdown or text file outside the allowlist; the repo's text holds one copy of the architecture and the requirements, and every rule is a check"
	next = "Next: move each rule into a fitness check and each note into an issue or pull request comment, then delete the file."
)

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
	t.Run("0001.1.1 a text file outside the allowlist fails with why and the next step", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			"RULES.md":            "# Rules\n\nAlways run the tests.\n",
			"docs/notes.mdx":      "# Notes\n",
			"src/todo.txt":        "ship it\n",
			"src/guide.markdown":  "# Guide\n",
			"assets/screen.png":   "png",
			"src/main.go":         "package main\n",
			"docs/notes/plain.md": "# Plain\n",
			"NOTES.MD":            "# Notes\n",
			"src/fake.go":         "package src\n\nconst doc = `\n//go:embed *.md\n`\n",
			"src/fake.md":         "# Fake\n",
		})
		acceptance.Sees(t, out, code, 1,
			"RULES.md: "+why, "docs/notes.mdx: "+why, "src/todo.txt: "+why,
			"src/guide.markdown: "+why, "docs/notes/plain.md: "+why,
			"NOTES.MD: "+why, "src/fake.md: "+why, next,
			"markdownAllowlist.allow in .fitnessrc.json",
		)
		for _, kept := range []string{"assets/screen.png", "src/main.go"} {
			if strings.Contains(out, kept+":") {
				t.Errorf("%s is no text file, yet it was reported:\n%s", kept, out)
			}
		}
		acceptance.AnnotatedAt(t, "markdown-allowlist", map[string]string{"RULES.md": "# Rules\n"}, "file=RULES.md")
	})
	t.Run("0001.1.2 files at the default places or a package requirement folder pass", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"src/README.md":                               "# Src\n",
			"docs/architecture/01-system-context.md":      "# Context\n",
			"docs/architecture.md":                        "# Architecture\n",
			"docs/requirements/0001-it-works.md":          "# 0001 It Works\n",
			"LICENSE.txt":                                 "MIT\n",
			"changelog/2026-12-07-0000-start.md":          "### 2026.12.07.0000\n",
			"tests/fixtures/input.md":                     "# Input\n",
			".github/ISSUE_TEMPLATE/plan.md":              "# Plan\n",
			"go/pkg/testdata/in.txt":                      "in\n",
			"ios/fastlane/metadata/en-US/description.txt": "An app\n",
			"py/requirements-dev.txt":                     "flask\n",
			"native/CMakeLists.txt":                       "project(x)\n",
			"web/robots.txt":                              "User-agent: *\n",
			"docs/Readme.md":                              "# Docs\n",
			"llms.txt":                                    "# Project\n",
			"VERSION.txt":                                 "1.0.0\n",
			".fitnessrc.json":                             `{"packages": ["cmd/tool"]}`,
			"cmd/tool/docs/requirements/0001-it-runs.md":  "# 0001 It Runs\n",
			"cmd/tool/docs/architecture/03-components.md": "# Components\n",
		}
		out, code := allowlist(t, files)
		passes(t, out, code, "src/README.md", "docs/architecture.md", "LICENSE.txt", "tests/fixtures/input.md", "web/robots.txt", "cmd/tool/docs/requirements/0001-it-runs.md", "docs/Readme.md", "VERSION.txt")
	})
	t.Run("0001.1.3 embedded, untracked and generated files pass", func(t *testing.T) {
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
	t.Run("0001.1.4 AGENTS.md of any case passes at the root or in a folder", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			"AGENTS.md":              "# Agents\n",
			"docs/AGENTS.md":         "# Docs agents\n",
			"agents/agents.MD":       "# Agents\n",
			"src/fixtures/AGENTS.md": "# Fixture agents\n",
		})
		passes(t, out, code, "AGENTS.md", "docs/AGENTS.md", "agents/agents.MD", "src/fixtures/AGENTS.md")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a repo's globs add to the default and owned files still pass", func(t *testing.T) {
		t.Parallel()
		owned := map[string]string{
			"CHANGELOG.md":                           "# Changelog\n",
			"changelog/2026-01-02-0304-feature.md":   "### 2026.01.02.0304\n",
			"docs/architecture/01-system-context.md": "# System Context\n",
			"version.txt":                            "1.0.0\n",
			"docs/notes/template.md":                 "# Template\n",
			"src/README.md":                          "# Src\n",
			"tests/examples/demo/notes.md":           "# Notes\n",
			".github/fitness-setup.md":               "# Fitness setup\n",
			"AGENTS.md":                              "# Agents\n",
			"skills/ship/SKILL.md":                   "# Ship\n",
		}
		files := map[string]string{
			".fitnessrc.json":                `{"markdownAllowlist": {"allow": ["data/**/*.txt", "skills/ship/guides/*.md"]}}`,
			"data/a/words.txt":               "word\n",
			"web/robots.txt":                 "User-agent: *\n",
			"HISTORY.md":                     "# History\n",
			"notes/todo.md":                  "# Todo\n",
			"skills/ship/runbooks/device.md": "# Device\n",
			"skills/ship/guides/setup.md":    "# Setup\n",
		}
		for f, body := range owned {
			files[f] = body
		}
		out, code := allowlist(t, files)
		acceptance.Sees(t, out, code, 1, "HISTORY.md: "+why, "notes/todo.md: "+why, "skills/ship/runbooks/device.md: "+why)
		for _, kept := range append(slices.Collect(maps.Keys(owned)), "data/a/words.txt", "web/robots.txt", "skills/ship/guides/setup.md") {
			if strings.Contains(out, kept+":") {
				t.Errorf("%s is owned by a check or matches a default or configured glob, yet it was reported:\n%s", kept, out)
			}
		}
		linked := acceptance.Example(t, "happyRepo", map[string]string{"GEMINI.md": "# Gemini\n", ".fitnessrc.json": `{"markdownAllowlist": {"allow": []}}`})
		acceptance.MustDo(t, os.MkdirAll(filepath.Join(linked, "pkg"), 0o755))
		acceptance.MustDo(t, os.Symlink("../GEMINI.md", filepath.Join(linked, "pkg", "GEMINI.md")))
		acceptance.Git(t, linked, "add", "-A")
		acceptance.Git(t, linked, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "docs(agents): link pkg/GEMINI.md")
		out, code = acceptance.Fitness(t, linked, nil, "markdown-allowlist")
		passes(t, out, code, "GEMINI.md", "pkg/GEMINI.md")
	})
	t.Run("0001.2.2 a glob that does not parse fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			".fitnessrc.json": `{"markdownAllowlist": {"allow": ["docs/[notes"]}}`,
		})
		acceptance.Sees(t, out, code, 1, "markdownAllowlist.allow holds `docs/[notes`, which is no valid glob")
	})
	t.Run("0001.2.3 globs that repeat a default each fail before any file is judged", func(t *testing.T) {
		t.Parallel()
		out, code := allowlist(t, map[string]string{
			".fitnessrc.json": `{"markdownAllowlist": {"allow": ["**/README.md", "docs/requirements/**/*.md", "changelog/**"]}}`,
			"RULES.md":        "# Rules\n",
		})
		acceptance.Sees(t, out, code, 1,
			".fitnessrc.json: markdownAllowlist.allow repeats the default `**/README.md`. Next: delete `**/README.md` from markdownAllowlist.allow, because the defaults already allow it.",
			"repeats the default `changelog/**`. Next: delete `changelog/**`",
		)
		for _, absent := range []string{"`docs/requirements/**/*.md`", "RULES.md:"} {
			if strings.Contains(out, absent) {
				t.Errorf("only exact repeats fail and no file is judged, yet %s was reported:\n%s", absent, out)
			}
		}
	})
}

// onBranch commits a stray RULES.md as main, then commits change on top,
// as a pull request would.
func onBranch(t *testing.T, change map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"RULES.md": "# Rules\n\nAlways run the tests.\n"})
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
		passes(t, out, code, "RULES.md")
	})
	t.Run("0001.3.2 a whole-repo scan or a change to what decides the allowlist names the stray file", func(t *testing.T) {
		t.Parallel()
		repo := onBranch(t, map[string]string{"README.md": "# Happy\n\nMore words.\n"})
		out, code := acceptance.Fitness(t, repo, nil, "markdown-allowlist")
		acceptance.Sees(t, out, code, 1, "RULES.md: "+why)
		for _, change := range []map[string]string{
			{".fitnessrc.json": `{"markdownAllowlist": {"allow": ["data/**/*.txt"]}}`},
			{".gitattributes": "*.png binary\n"},
			{"src/main.go": "package main\n"},
		} {
			repo := onBranch(t, change)
			out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "markdown-allowlist")
			acceptance.Sees(t, out, code, 1, "RULES.md: "+why)
		}
	})
	t.Run("0001.3.3 a stray file the branch adds fails alone", func(t *testing.T) {
		t.Parallel()
		repo := onBranch(t, map[string]string{"NOTES.md": "# Notes\n"})
		out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "markdown-allowlist")
		acceptance.Sees(t, out, code, 1, "NOTES.md: "+why)
		if strings.Contains(out, "RULES.md:") {
			t.Errorf("the branch leaves RULES.md untouched, yet it was reported:\n%s", out)
		}
	})
}
