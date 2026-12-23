package requirements

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// twoLines is a README with bold on lines 3 and 8, the second after a code
// block.
const twoLines = "# App\n\nA **short** app.\n\n```\n**code**\n```\nIt is **clean**.\n"

func Test0020_1(t *testing.T) {
	t.Parallel()
	t.Run("0020.1.1 a README finding on line 3 and one on line 8 each get their annotation and their mark in the view", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{"README.md": twoLines}
		acceptance.AnnotatedAt(t, "markdown-no-bold-italic", files, "file=README.md,line=3", "file=README.md,line=8")
		page := filepath.Join(t.TempDir(), "view.html")
		out, code := fitness(t, example(t, "happyRepo", files), nil, "view", "markdown-no-bold-italic", "--out", page)
		sees(t, out, code, 0)
		drawn, err := os.ReadFile(page)
		mustDo(t, err)
		for _, label := range []string{"Line 3", "Line 8"} {
			if !strings.Contains(string(drawn), label) {
				t.Errorf("the view marks no %q", label)
			}
		}
	})
	t.Run("0020.1.2 a broken diagram or callout table gets its annotation at its line", func(t *testing.T) {
		t.Parallel()
		noWhy := "| # | Description |\n| --- | --- |\n| 1 | step |\n"
		for check, c := range map[string]struct {
			text  string
			lines []int
		}{
			"mermaid-syntax":            {acceptance.Diagram("flowchart TD", "A -->"), []int{5}},
			"mermaid-callout-why":       {noWhy, []int{3}},
			"mermaid-callouts":          {noWhy + "\n" + acceptance.Diagram("flowchart LR", "a --> b"), []int{7, 3}},
			"mermaid-diagram-prose":     {acceptance.Diagram("flowchart LR", "a -->|1 calls| b"), []int{3}},
			"mermaid-diagram-table-gap": {acceptance.Diagram("flowchart LR", "a[1 A]") + "\nProse here.\n\n" + noWhy, []int{8}},
			"mermaid-legend":            {acceptance.Diagram("flowchart LR", "a[1 A]:::x"), []int{3}},
		} {
			var want []string
			for _, line := range c.lines {
				want = append(want, fmt.Sprintf("file=docs/flow.md,line=%d", line))
			}
			acceptance.AnnotatedAt(t, check, map[string]string{"docs/flow.md": "# Flow\n\n" + c.text}, want...)
		}
	})
	t.Run("0020.1.3 a file out of place or unformatted gets an annotation with no line", func(t *testing.T) {
		t.Parallel()
		for check, path := range map[string]string{"markdown-allowlist": "notes/todo.md", "gofmt": "app/main.go"} {
			acceptance.AnnotatedAt(t, check, map[string]string{path: "package  main\n"}, "file="+path)
		}
	})
}

// faulty maps each statement the scan must fail to how its fault ends.
var faulty = map[string]string{
	`_ = checkkit.Finding{File: "a"}`:                         "use findings.At or findings.OnFile",
	`_ = []checkkit.Finding{{File: "a"}}`:                     "use findings.At or findings.OnFile",
	`_ = &checkkit.Finding{File: "a"}`:                        "use findings.At or findings.OnFile",
	`_ = []*checkkit.Finding{{File: "a"}}`:                    "use findings.At or findings.OnFile",
	`_ = map[string]checkkit.Finding{"k": {File: "a"}}`:       "use findings.At or findings.OnFile",
	`_ = "a: " + fmt.Sprintf("line %d: row", 1)`:              "open it with findings.Place",
	`_ = findings.OnFile("a", "", findings.Problem{})`:        "say why no line fits",
	`_ = findings.At("a", 0, findings.Problem{})`:             "use findings.OnFile with a reason",
	`_ = fmt.Sprintf("%s: row (line %d)", "a", 1)`:            "open it with findings.Place",
	`_ = fmt.Sprintf("%s: "+"line %d", "a", 1)`:               "open it with findings.Place",
	`_ = fmt.Sprintf("job %s writes $%s at line %d", "", "")`: "open it with findings.Place",
}

// sound are statements the scan must pass.
var sound = []string{
	`_ = []checkkit.Finding{}`,
	`_ = findings.OnFile("a", "why", findings.Problem{})`,
	`_ = fmt.Sprintf("line %d: row", 1)`,
	`_ = fmt.Sprintf("%s: baseline %d ms", "a", 1)`,
}

// faultAt11 matches one fault on line 11 of main.go.
var faultAt11 = regexp.MustCompile(`^main\.go:11:[^\n]+$`)

// sampleOf is a check's source whose main holds body on line 11.
func sampleOf(body string) string {
	return "package main\n\nimport (\n\t\"fmt\"\n\n\t\"" + helperPath + "\"\n\t\"" + checkkitPath + "\"\n)\n\nfunc main() {\n\t" + body + "\n}\n"
}

func Test0020_2(t *testing.T) {
	t.Parallel()
	t.Run("0020.2.1 every check builds its findings with a place", func(t *testing.T) {
		t.Parallel()
		for _, path := range checkSources(t) {
			for _, fault := range scanCheck(t, path).faults {
				t.Error(fault)
			}
		}
	})
	t.Run("0020.2.1 a finding by hand or with no reason or a hidden line fails", func(t *testing.T) {
		t.Parallel()
		for body, want := range faulty {
			got := strings.Join(scanSource(t, "sample", "main.go", sampleOf(body)).faults, "\n")
			if !faultAt11.MatchString(got) || !strings.HasSuffix(got, want) {
				t.Errorf("%s: want one fault on line 11 ending %q, got %q", body, want, got)
			}
		}
	})
	t.Run("0020.2.1 a finding with its place passes", func(t *testing.T) {
		t.Parallel()
		for _, body := range sound {
			if got := scanSource(t, "sample", "main.go", sampleOf(body)).faults; len(got) > 0 {
				t.Errorf("%s: want a pass, got %q", body, got)
			}
		}
	})
	t.Run("0020.2.2 each listed exception has a message that needs it", func(t *testing.T) {
		t.Parallel()
		used := map[string]bool{}
		for _, path := range checkSources(t) {
			maps.Copy(used, scanCheck(t, path).used)
		}
		for entry := range secondLine {
			if !used[entry] {
				t.Errorf("no message needs the exception %q; delete it", entry)
			}
		}
	})
}
