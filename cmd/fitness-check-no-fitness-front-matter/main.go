package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/frontmatter"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "no-fitness-front-matter",
			Scope: checkkit.ScopeFiles,
			Files: match.Exts(mdx.WithMDX...),
		},
		Run: run,
	})
}

// message is what each finding says about a file that holds a fitness key.
const message = "front matter holds fitnessFunctions or relatedConfigurations, which no check reads; run `fitness strip-front-matter`"

// rule names what the check enforces: no fitness keys in front matter.
const rule = "no-fitness-front-matter"

// fix says how to pass: let the fixer delete the keys.
const fix = "run `fitness strip-front-matter` from the repo root and commit the result"

// run judges every in-scope .md file under root, test fixtures left out.
func run(root string, _ []string) (checkkit.Result, error) {
	var found []checkkit.Finding
	judged := 0
	for _, file := range walkfs.InScope(walkfs.FilesByExt(root, mdx.WithMDX...)) {
		if fixture(file) {
			continue
		}
		judged++
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return checkkit.Result{}, err
		}
		if frontmatter.HasFitnessKeys(string(raw)) {
			found = append(found, findings.At(file, keyLine(string(raw)), findings.Problem{Rule: rule, Fix: fix, Message: message}))
		}
	}
	return checkkit.Found(judged, errorLine, found...), nil
}

// fitnessKey matches a fitness key where a front matter entry opens with it.
var fitnessKey = regexp.MustCompile(`(?m)^(?:` + strings.Join(frontmatter.FitnessKeys, "|") + `)[ \t]*:`)

// keyLine is the 1-based line of the first fitness key in content, whose
// front matter holds one. That block opens the file, so no key sits above it.
func keyLine(content string) int {
	at := fitnessKey.FindStringIndex(content)
	if at == nil {
		return 1
	}
	return 1 + strings.Count(content[:at[0]], "\n")
}

// fixture reports a slash-separated path under a testdata folder or a
// tests/examples folder, where fixture repos keep blocks as test data.
func fixture(rel string) bool {
	dir := "/" + rel
	return strings.Contains(dir, "/testdata/") || strings.Contains(dir, "/tests/examples/")
}

// errorLine renders a finding as "<path>:<line>: <message>".
func errorLine(f checkkit.Finding) string {
	return findings.Place(f.File, f.Line) + f.Message
}
