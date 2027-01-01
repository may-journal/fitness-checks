package main

import (
	"testing"

	"github.com/may-journal/fitness-runner/go/check"
)

// judged is the verdict on a repo with one test file that holds code.
func judged(t *testing.T, code string) check.Result {
	t.Helper()
	return check.Judge(t, Rule, check.Repo(t, map[string]string{"Tests/ShopTests.swift": code}))
}

// fails fails t unless code has one finding, on line.
func fails(t *testing.T, code string, line int) {
	t.Helper()
	got := judged(t, code).Findings
	if len(got) != 1 || got[0].Line != line {
		t.Errorf("want one finding on line %d of %q, got %v", line, code, got)
	}
}

func Test0001_1(t *testing.T) {
	t.Run("each way to switch a test off", func(t *testing.T) {
		fails(t, "@Test(.disabled(\"slow\")) func opens() {}\n", 1)
		fails(t, "@Test(\n  \"Opens\",\n  .enabled(if: false)\n) func opens() {}\n", 3)
		fails(t, "@Suite(.disabled()) struct Shop {}\n", 1)
		fails(t, "withKnownIssue { open() }\n", 1)
		fails(t, "throw XCTSkip(\"later\")\n", 1)
		fails(t, "try XCTSkipIf(true)\n", 1)
		fails(t, "XCTExpectFailure(\"broken\")\n", 1)
		fails(t, "try Test.cancel()\n", 1)
	})
	t.Run("a test in a comment", func(t *testing.T) {
		fails(t, "import Testing\n\n  // @Test func opens() {}\n", 3)
		fails(t, "/* @Test func opens() {} */\n", 1)
	})
}

func Test0001_2(t *testing.T) {
	passesIn(t, "Sources/Kit.swift", "/// @Test func opens() {}\nstruct Kit {}\n")
	code := "// Opens the shop.\n@Test(.timeLimit(.minutes(1))) func opens() { button.disabled(true) }\n"
	if got := judged(t, code); !got.Ok {
		t.Errorf("a test that runs must pass, got %v", got.Errors)
	}
}

// failsIn fails t unless file, holding code, has one finding on line that says why.
func failsIn(t *testing.T, file, code string, line int, says string) {
	t.Helper()
	got := check.Judge(t, Rule, check.Repo(t, map[string]string{file: code})).Findings
	if len(got) != 1 || got[0].Line != line || got[0].Message != "a test is "+says {
		t.Errorf("want one finding, %s, on line %d of %q, got %v", says, line, code, got)
	}
}

// passesIn fails t unless file, holding code, has no finding.
func passesIn(t *testing.T, file, code string) {
	t.Helper()
	if got := check.Judge(t, Rule, check.Repo(t, map[string]string{file: code})); !got.Ok {
		t.Errorf("%q must pass, got %v", code, got.Errors)
	}
}
