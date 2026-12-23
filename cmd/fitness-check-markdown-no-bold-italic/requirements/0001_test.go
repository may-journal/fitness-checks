// Package requirements proves the markdown-no-bold-italic check's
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

// rule is the advice every finding carries.
const rule = " (use only when explicitly required): "

// emphasis runs the check on happyRepo with files written over it.
func emphasis(t *testing.T, files map[string]string, args ...string) (string, int) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", files)
	return acceptance.Fitness(t, repo, nil, append([]string{"markdown-no-bold-italic"}, args...)...)
}

// readme runs the check with text as the README.
func readme(t *testing.T, text string) (string, int) {
	t.Helper()
	return emphasis(t, map[string]string{"README.md": "# App\n\n" + text})
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 emphasis fails once per occurrence", func(t *testing.T) {
		t.Parallel()
		out, code := readme(t, "Some **strong** and *soft* words.\n")
		acceptance.Sees(t, out, code, 1,
			`README.md:3: disallowed **bold**`+rule+`"**strong**"`,
			`README.md:3: disallowed *italic*`+rule+`"*soft*"`)
		out, code = readme(t, "Some __strong__ and _soft_ words.\n")
		acceptance.Sees(t, out, code, 1,
			`README.md:3: disallowed __bold__`+rule+`"__strong__"`,
			`README.md:3: disallowed _italic_`+rule+`"_soft_"`)
	})
	t.Run("0001.1.2 code and links pass", func(t *testing.T) {
		t.Parallel()
		out, code := readme(t, "Use `**strong**` here.\n\n```\n_soft_ and **strong**\n```\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		out, code = readme(t, "See [the _dev_ path](https://example.com/_dev_/to_page_).\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.3 asterisk list markers pass", func(t *testing.T) {
		t.Parallel()
		out, code := readme(t, "* first item\n* second item\n* third item\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.4 a body is judged as the description", func(t *testing.T) {
		t.Parallel()
		out, code := emphasis(t, map[string]string{"body.md": "Hello _there_.\n"}, "--body-file", "body.md")
		acceptance.Sees(t, out, code, 1, `(description):1: disallowed _italic_`+rule+`"_there_"`)
	})
	t.Run("0001.1.5 only bold outside a release scope fails", func(t *testing.T) {
		t.Parallel()
		changelog := "# Changelog\n\n## Changes\n\n## [1.1.1](https://github.com/o/r/compare/v1.1.0...v1.1.1) (2026-10-10)\n\n" +
			"### Features\n\n* **install:** change **everything** ([#239](https://github.com/o/r/issues/239))\n\n" +
			"### 2026.10.09.1500\n\n- Fix: one.\n"
		out, code := emphasis(t, map[string]string{"CHANGELOG.md": changelog})
		acceptance.Sees(t, out, code, 1, `CHANGELOG.md:9: disallowed **bold**`+rule+`"**everything**"`)
		if n := strings.Count(out, "disallowed"); n != 1 {
			t.Errorf("only the bold outside a scope must fail, got %d findings:\n%s", n, out)
		}
	})
	t.Run("0001.1.6 a repo with no Markdown passes with no files", func(t *testing.T) {
		t.Parallel()
		out, code := emphasis(t, map[string]string{"README.md": "", "CHANGELOG.md": ""})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWithNoFiles(t, out, "markdown-no-bold-italic")
	})
	t.Run("0001.1.7 a finding after cut text names its line in the file as written", func(t *testing.T) {
		t.Parallel()
		for name, ending := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
			out, code := emphasis(t, map[string]string{"README.md": strings.Join(cutLines, ending)})
			acceptance.Sees(t, out, code, 1,
				`README.md:7: disallowed **bold**`+rule+`"**one**"`,
				`README.md:15: disallowed _italic_`+rule+`"_two_"`,
				`README.md:18: disallowed *italic*`+rule+`"*three*"`,
				`README.md:18: disallowed __bold__`+rule+`"__four__"`)
			if n := strings.Count(out, "disallowed"); n != 4 {
				t.Errorf("%s: want 4 findings, got %d:\n%s", name, n, out)
			}
		}
	})
}

// cutLines is a README with emphasis on lines 7, 15 and 18. Before it sit front
// matter, a code block, then inline code and a link that each span two lines.
var cutLines = []string{
	"---", "title: App", "---", "", "# App", "",
	"The **one** word.", "",
	"```", "**code**", "", "```", "",
	"Run `a` or `b", "_c_` for _two_ words.", "",
	"See [the", "path](https://example.com/_x_) for *three* and __four__ words.", "",
}
