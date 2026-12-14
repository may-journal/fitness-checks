package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/requirement"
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

// template is the requirement doc template in the package doc of the file
// at path, with its comment markers taken off.
func template(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head, _, found := strings.Cut(string(body), "\npackage ")
	if !found {
		t.Fatalf("%s holds no package clause", path)
	}
	var lines []string
	for _, line := range strings.Split(head, "\n") {
		if code, ok := strings.CutPrefix(line, "//\t"); ok {
			lines = append(lines, code)
		} else if line == "//" && len(lines) > 0 {
			lines = append(lines, "")
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func Test0010_2(t *testing.T) {
	t.Parallel()
	const prefix = "https://github.com/may-journal/fitness-checks/blob/main/"
	rel, ok := strings.CutPrefix(requirement.NumberedForm, prefix)
	if !ok {
		t.Fatalf("NumberedForm %s does not link a file of this repo", requirement.NumberedForm)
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
}
