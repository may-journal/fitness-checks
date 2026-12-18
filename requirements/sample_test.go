package requirements

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Paths in the sample repo that the release cases change.
const (
	sampleAlpha  = "cmd/fitness-check-alpha/main.go"
	sampleHelper = "internal/shared/shared.go"
	sampleWords  = "internal/shared/words/list.txt"
	sampleTest   = "cmd/fitness-check-gamma/requirements/0001_test.go"
)

// sampleChecks are the sample repo's checks, in folder order.
var sampleChecks = []string{"alpha", "beta", "gamma"}

// sampleFiles is three checks, alpha and beta sharing a helper with a word
// list, plus this module's go.mod, go.sum and release scripts. The checks
// print with os alone, so each links small.
func sampleFiles() (map[string]string, error) {
	files := map[string]string{
		sampleAlpha:                      "package main\n\nimport \"github.com/may-journal/fitness-checks/internal/shared\"\n\nfunc main() { shared.Describe(\"alpha\") }\n",
		"cmd/fitness-check-beta/main.go": "package main\n\nimport \"github.com/may-journal/fitness-checks/internal/shared\"\n\nfunc main() { shared.Describe(\"beta\") }\n",
		"cmd/fitness-check-gamma/main.go": `package main

import "os"

func main() { os.Stdout.WriteString("{\"name\":\"gamma\",\"scope\":\"files\",\"files\":\"\\\\.md$\"}\n") }
`,
		sampleTest: "package requirements\n\nimport \"testing\"\n\nfunc Test0001_1(t *testing.T) {}\n",
		sampleHelper: `// Package shared describes the sample checks.
package shared

import (
	_ "embed"
	"os"
)

//go:embed words/list.txt
var words string

// Describe prints the describe line of the check name.
func Describe(name string) {
	os.Stdout.WriteString("{\"name\":\"" + name + "\",\"scope\":\"files\",\"files\":\"\\\\.txt$\"}\n")
	_ = words
}
`,
		sampleWords: "alpha\nbeta\n",
		"cmd/fitness-check-alpha/testdata/failing.txtar": "-- README.md --\n# Alpha\n",
		"tests/requirements.sh":                          "#!/bin/sh\n",
	}
	for _, kept := range []string{"go.mod", "go.sum", "scripts/release-build.sh", "scripts/describe-patterns/main.go", "scripts/test-check.sh"} {
		data, err := os.ReadFile(filepath.Join("..", kept))
		if err != nil {
			return nil, err
		}
		files[kept] = string(data)
	}
	return files, nil
}

// sampleBase is the sample repo, built once for the whole test binary: one
// commit, with every check tagged v1.0.0 on it.
var sampleBase = sync.OnceValues(func() (string, error) {
	dir, err := sharedDir("sample-")
	if err != nil {
		return "", err
	}
	repo := filepath.Join(dir, "repo")
	files, err := sampleFiles()
	if err == nil {
		err = writeTree(repo, files)
	}
	if err != nil {
		return "", err
	}
	steps := [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "feat: add the checks"}}
	for _, check := range sampleChecks {
		steps = append(steps, []string{"tag", "fitness-check-" + check + "-v1.0.0"})
	}
	return repo, gitSteps(repo, steps)
})

// writeTree writes each file under root, a shell script executable.
func writeTree(root string, files map[string]string) error {
	for path, text := range files {
		mode := os.FileMode(0o644)
		if strings.HasSuffix(path, ".sh") {
			mode = 0o755
		}
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(text), mode); err != nil {
			return err
		}
	}
	return nil
}

// gitSteps runs each git command in repo, stopping at the first that fails.
func gitSteps(repo string, steps [][]string) error {
	for _, args := range steps {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, out)
		}
	}
	return nil
}

// sampleCopy is a copy of the sample repo of t's own.
func sampleCopy(t *testing.T) string {
	t.Helper()
	base, err := sampleBase()
	mustDo(t, err)
	repo := filepath.Join(t.TempDir(), "repo")
	mustDo(t, os.CopyFS(repo, os.DirFS(base)))
	return repo
}
