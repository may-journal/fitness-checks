package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0170_1(t *testing.T) {
	t.Parallel()
	const test = "Tests/MenuTests.swift"
	typed := "import Testing\nimport UITestingLibrary\n\n@MainActor @Suite struct MenuSpec {\n" +
		"  @Test func test0001_1() async throws { try await menu.user.sees(.text(\"Cancel\")) }\n}\n"
	repo := example(t, "happyRepo", map[string]string{
		".fitnessrc.json":                `{"localizedText": {"reference": "Words"}}` + "\n",
		"App/Words.xcstrings":            `{"sourceLanguage": "en", "strings": {"Cancel": {}}, "version": "1.0"}` + "\n",
		"docs/requirements/0001-menu.md": acceptance.DocWith(acceptance.Acceptances("0001.1")),
		test:                             typed,
	})
	checks := []string{"--policy=external", "--checks=localized-text,requirements"}
	out, code := fitness(t, repo, nil, append(checks, "--all")...)
	sees(t, out, code, 1, `"Cancel" types catalog entry`)
	write(t, repo, map[string]string{test: strings.Replace(typed, `"Cancel"`, "Words.cancel", 1)})
	acceptance.Git(t, repo, "add", "-A")
	out, code = fitness(t, repo, nil, checks...)
	sees(t, out, code, 0, "All 2 checks passed")
}
