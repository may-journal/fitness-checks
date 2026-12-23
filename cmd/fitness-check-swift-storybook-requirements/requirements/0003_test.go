package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0003_1(t *testing.T) {
	t.Parallel()
	t.Run("0003.1.1 a branch for each WHEN passes", func(t *testing.T) {
		t.Parallel()
		out, code := branchCheck(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3"))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// Calls with other words are no page of these docs.
		sample := "let sample = StorybookBranches(\"0009.1\", requirements: docs) { StorybookBranch(\"0009.1.4\") { Text(\"\") } }\n" +
			"let alone = StorybookBranch(\"0009.1.4\", requirements: nil) { Text(\"\") }\n"
		out, code = branchCheck(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3")+sample)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0003.1.2 a WHEN left out fails naming the branch to add", func(t *testing.T) {
		t.Parallel()
		out, code := branchCheck(t, branchPage("0001.1.1", "0001.1.3"))
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:4 - StorybookBranches("0001.1") leaves out WHEN 0001.1.2, "it warns me"; add StorybookBranch("0001.1.2")`)
	})
	t.Run("0003.1.3 an ID the doc or the acceptance lacks fails", func(t *testing.T) {
		t.Parallel()
		out, code := branchCheck(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3", "0001.1.4", "0002.1.1"))
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:8 - StorybookBranch("0001.1.4") names 0001.1.4, but 0001.1 has 3 WHENs`,
			`App/Colors.swift:9 - StorybookBranch("0002.1.1") is in StorybookBranches("0001.1"), which shows only the WHENs of 0001.1`)
		out, code = branchCheck(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3")+
			"let a = StorybookBranches(\"0009.1\") {}\nlet b = StorybookBranch(\"0009.1.1\") {}\nlet c = StorybookBranch(\"0001.1\") {}\n")
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:10 - StorybookBranches("0009.1") names 0009.1, which no doc in docs/requirements defines`,
			`App/Colors.swift:11 - StorybookBranch("0009.1.1") names 0009.1.1, which no doc in docs/requirements defines`,
			`App/Colors.swift:12 - StorybookBranch("0001.1") does not name a WHEN; write its ID, such as "0001.1.2"`)
	})
	t.Run("0003.1.4 an ID that is no plain literal fails", func(t *testing.T) {
		t.Parallel()
		out, code := branchCheck(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3")+"let a = StorybookBranches(id) { StorybookBranch(\"0001.1.\\(n)\") {} }\n")
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:10 - StorybookBranches(id) has no plain literal ID; write the acceptance ID, such as "0001.1"`,
			`has no plain literal ID; write the WHEN ID, such as "0001.1.2"`)
	})
}

func Test0003_2(t *testing.T) {
	t.Parallel()
	t.Run("0003.2.1 a WHEN renumbered while its page stays fails", func(t *testing.T) {
		t.Parallel()
		given := map[string]string{
			`StorybookBranch("0001.1.%")`: branchPage("0001.1.1", "0001.1.2", "0001.1.3"),
			`page "0001.1.%"`:             whenPages("0001.1.1", "0001.1.2", "0001.1.3"),
		}
		for what, pages := range given {
			at := func(place string) string { return strings.Replace(what, "%", place, 1) }
			// Places 2 and 3 trade WHENs.
			out, code := renumbered(t, pages, tradedDoc(), "")
			acceptance.Sees(t, out, code, 1, at("2")+` still shows WHEN "it warns me", which is now 0001.1.3; give it that ID, since 0001.1.2 is now "it shows danger"`,
				at("3")+` still shows WHEN "it shows danger", which is now 0001.1.2`)
			// Without its first WHEN, the last page goes but the others stay.
			short := strings.Join(dropLine(pages, `"0001.1.3"`), "\n")
			out, code = renumbered(t, pages, shortDoc(), short)
			acceptance.Sees(t, out, code, 1, at("1")+` still shows WHEN "it is plain", which the doc dropped; 0001.1.1 is now "it warns me", which was 0001.1.2`)
		}
	})
	t.Run("0003.2.2 pages that take the new numbers pass", func(t *testing.T) {
		t.Parallel()
		trade := strings.NewReplacer(`Branch("0001.1.2")`, `Branch("0001.1.3")`, `Branch("0001.1.3")`, `Branch("0001.1.2")`)
		pages := branchPage("0001.1.1", "0001.1.2", "0001.1.3")
		out, code := renumbered(t, pages, tradedDoc(), trade.Replace(pages))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// Two pages that draw the same code need no edit when they trade places.
		out, code = renumbered(t, nestedPages("0001.1.1", "0001.1.2", "0001.1.3"), tradedDoc(), "")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0003.2.3 a reworded WHEN keeps its page", func(t *testing.T) {
		t.Parallel()
		out, code := renumbered(t, branchPage("0001.1.1", "0001.1.2", "0001.1.3"), strings.Replace(colorsDoc, "it warns me", "it asks for care", 1), "")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0003.2.4 a pull request with no shared commit gets a note", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", colorsApp(whenPages("0001.1.1", "0001.1.2", "0001.1.3")))
		out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "swift-storybook-requirements")
		acceptance.ShowsInfo(t, out, code, "swift-storybook-requirements", "WHEN numbers were not compared with the base branch, since git found no commit both share")
	})
}

// tradedDoc is colorsDoc whose second and third WHENs trade places.
func tradedDoc() string {
	return strings.NewReplacer("it warns me", "it shows danger", "it shows danger", "it warns me").Replace(colorsDoc)
}

// shortDoc is colorsDoc without its first WHEN.
func shortDoc() string {
	return strings.NewReplacer("      1. WHEN it is plain\n         1. THEN it is black\n", "", "      2. WHEN", "      1. WHEN", "      3. WHEN", "      2. WHEN").Replace(colorsDoc)
}

// dropLine is the lines of text that hold no part.
func dropLine(text, part string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, part) {
			out = append(out, line)
		}
	}
	return out
}

// branchPage is a page of 0001.1, named in line 3, whose
// StorybookBranches call holds a branch for each ID, from line 5.
func branchPage(ids ...string) string {
	body := "import Storybook\n\n#Preview(\"0001.1 Colors\") {\n    StorybookBranches(\"0001.1\") {\n"
	for _, id := range ids {
		body += "        StorybookBranch(\"" + id + "\") { Text(\"body" + id[len(id)-1:] + "\") }\n"
	}
	return body + "    }\n}\n"
}

// whenPages is nestedPages with code of its own in each page.
func whenPages(ids ...string) string {
	pages := nestedPages(ids...)
	for _, id := range ids {
		pages = strings.Replace(pages, `"`+id+`") { BadgeView()`, `"`+id+`") { Text("body`+id[len(id)-1:]+`")`, 1)
	}
	return pages
}

// colorsApp is an app of colorsDoc with these pages.
func colorsApp(pages string) map[string]string {
	return map[string]string{"docs/requirements/0001-badge.md": colorsDoc, "App/Colors.swift": pages}
}

// branchCheck runs the check on colorsApp with these pages.
func branchCheck(t *testing.T, pages string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", colorsApp(pages)), nil, "swift-storybook-requirements")
}

// renumbered commits colorsApp with pages, then gives it doc, and after when
// it is set. It runs the check before the commit and on a pull request, which
// must agree, and returns the pull request's run.
func renumbered(t *testing.T, pages, doc, after string) (string, int) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", colorsApp(pages))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	change := map[string]string{"docs/requirements/0001-badge.md": doc}
	if after != "" {
		change["App/Colors.swift"] = after
	}
	acceptance.Write(t, repo, change)
	acceptance.Git(t, repo, "add", "-A")
	_, staged := acceptance.Fitness(t, repo, nil, "swift-storybook-requirements")
	acceptance.Commit(t, repo, change, "docs(colors): renumber")
	out, code := acceptance.Fitness(t, repo, acceptance.PullRequestEnv, "swift-storybook-requirements")
	if staged != code {
		t.Errorf("the staged run exits %d and the pull request %d, want the same", staged, code)
	}
	return out, code
}
