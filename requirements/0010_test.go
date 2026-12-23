package requirements

import (
	"fmt"
	markup "go/doc/comment"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-checks/internal/sources"
)

// requirementDocs are the repo's requirement docs, the root's and each
// package's.
func requirementDocs(t *testing.T) []string {
	t.Helper()
	var paths []string
	for _, pattern := range []string{"../docs/requirements/*.md", "../cmd/*/docs/requirements/*.md"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, found...)
	}
	if len(paths) == 0 {
		t.Fatal("no requirement docs found")
	}
	return paths
}

// repeats are the errors that name an alike WHEN or a repeated THEN in the
// doc at path.
func repeats(t *testing.T, path string) []string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, errs := requirement.Parse(path, string(body))
	var out []string
	for _, e := range errs {
		if strings.Contains(e, "open with the same words") || strings.Contains(e, "repeats the THEN") {
			out = append(out, e)
		}
	}
	return out
}

func Test0010_1(t *testing.T) {
	t.Parallel()
	for _, path := range requirementDocs(t) {
		for _, e := range repeats(t, path) {
			t.Error(e)
		}
	}
}

// template is the requirement doc template in the Go file at path. It is
// the first code block of the package doc, as go doc renders it.
func template(t *testing.T, path string) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil || f.Doc == nil {
		t.Fatalf("%s holds no package doc: %v", path, err)
	}
	for _, block := range new(markup.Parser).Parse(f.Doc.Text()).Content {
		if code, ok := block.(*markup.Code); ok {
			return code.Text
		}
	}
	t.Fatalf("%s holds no code block in its package doc", path)
	return ""
}

func Test0010_2(t *testing.T) {
	t.Parallel()
	repo, rel, ok := strings.Cut(strings.TrimPrefix(requirement.NumberedForm(), "https://github.com/"), "/blob/main/")
	if !ok {
		t.Fatalf("NumberedForm %s does not link a file of the checks repo", requirement.NumberedForm())
	}
	doc := template(t, filepath.Join("..", rel))
	t.Run("0010.2 the linked package doc holds the template", func(t *testing.T) {
		t.Parallel()
		if !strings.HasPrefix(doc, "# 0001 ") || !strings.Contains(doc, "\n## Requirements\n") {
			t.Errorf("%s holds no requirement doc template, got:\n%s", rel, doc)
		}
	})
	t.Run("0010.2 the template parses with no error", func(t *testing.T) {
		t.Parallel()
		if _, errs := requirement.Parse("docs/requirements/0001-offline-sync.md", doc); len(errs) > 0 {
			t.Errorf("the template in %s fails to parse: %v", rel, errs)
		}
	})
	t.Run("0010.2 the link names today's checks repo with no setting", func(t *testing.T) {
		t.Parallel()
		if os.Getenv(sources.ChecksEnv) == "" && repo != sources.DefaultChecks {
			t.Errorf("NumberedForm links %s with no setting, want %s", repo, sources.DefaultChecks)
		}
	})
}

func Test0010_3(t *testing.T) {
	t.Parallel()
	const first, second = "      1. WHEN I add\n         1. THEN I see a sum\n", "WHEN I undo\n         1. THEN it is gone\n"
	for _, reqs := range []string{
		"1. Sums\n   1. GIVEN I have numbers\n   2. GIVEN I have a pen\n" + first + "      2. " + second,
		"1. Sums\n   1. GIVEN I have numbers\n" + first + "   2. GIVEN I have a pen\n      1. " + second,
	} {
		doc, _ := requirement.Parse("docs/requirements/0001-adds-numbers.md", acceptance.DocWith(reqs))
		var got []string
		for _, w := range doc.Acceptances[0].Whens {
			got = append(got, fmt.Sprintf("%s %d %s", w.ID, w.Line-doc.Acceptances[0].Line, w.When))
		}
		want := "0001.1.1 " + strconv.Itoa(strings.Count(reqs[:strings.Index(reqs, "WHEN I add")], "\n")) + " I add"
		want += ", 0001.1.2 " + strconv.Itoa(strings.Count(reqs[:strings.Index(reqs, "WHEN I undo")], "\n")) + " I undo"
		if strings.Join(got, ", ") != want {
			t.Errorf("WHENs = %s, want %s", strings.Join(got, ", "), want)
		}
	}
}
