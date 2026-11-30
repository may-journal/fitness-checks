package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// name is the check's name.
const name = "build-output-untracked"

// Messages verbatim from the TS enUS catalog.
const (
	msgNotIgnored   = "Add dist/ to .gitignore (git check-ignore reports dist is not git-ignored)"
	msgRemovePrefix = "Remove tracked files:"
)

// importSpecifierRe matches the specifier of `from '…'`, `import('…')`, and
// `require('…')`.
var importSpecifierRe = regexp.MustCompile(`\b(?:from|import|require)\s*\(?\s*['"]([^'"]+)['"]`)

// distSpecifierRe is true when a specifier reaches into a dist/ build-output
// path; the ../dist alternative deliberately has no trailing slash.
var distSpecifierRe = regexp.MustCompile(`(^|/)dist/|\.\./dist`)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:     name,
			Scope:    checkkit.ScopeFiles,
			Requires: []checkkit.Requirement{checkkit.RequiresRepo},
		},
		Run: run,
	})
}

func run(root string, _ []string) (checkkit.Result, error) {
	files, dist, output, err := scope(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	return judge(root, files, dist, output)
}

// judge passes a repo the dist rules do not apply to, else reports what it
// finds in the tracked files and the sources.
func judge(root string, files []string, dist bool, output []string) (checkkit.Result, error) {
	if !dist && len(output) == 0 {
		return checkkit.Pass(0), nil
	}
	errs, err := buildErrors(root, files, dist, output)
	if err != nil || len(errs) == 0 {
		return checkkit.Pass(len(files) + 1), err
	}
	return checkkit.Fail(len(files)+1, errs...), nil
}

// buildErrors joins the tracking errors and the import errors.
func buildErrors(root string, files []string, dist bool, output []string) ([]string, error) {
	imports, err := importErrors(root, files)
	if err != nil {
		return nil, err
	}
	tracking, err := trackingErrors(root, dist, output)
	return append(tracking, imports...), err
}

// importErrors reports rule B over the code view of every scanned source
// file, so a commented-out import never counts.
func importErrors(root string, files []string) ([]string, error) {
	var errors []string
	for _, file := range files {
		raw, err := comments.CodeFile(root, file)
		if err != nil {
			return nil, err
		}
		errors = append(errors, scanFileForDistImports(file, string(raw))...)
	}
	return errors, nil
}

// scope reads what the check judges: source files to scan, whether the dist
// rules apply, and tracked build output, dist included.
func scope(root string) (files []string, dist bool, output []string, err error) {
	files = collectSourceFiles(root)
	tracked, err := trackedDistFiles(root)
	if err != nil {
		return nil, false, nil, err
	}
	return files, applies(root, files, tracked), dedupeSorted(tracked, trackedOutput(root)), nil
}

// applies reports whether the dist rules have anything to judge: scanned
// source, a dist directory on disk, or tracked dist files. A docs-only repo
// has none, so the check passes clean there and is safe in the default list.
func applies(root string, files, tracked []string) bool {
	if len(files) > 0 || len(tracked) > 0 {
		return true
	}
	_, err := os.Stat(filepath.Join(root, "dist"))
	return err == nil
}

// trackingErrors reports rule A: dist must be git-ignored when its rules
// apply, and no build output may have tracked files. The not-ignored error
// always precedes the tracked-files one, which names dist and module
// output files together.
func trackingErrors(root string, dist bool, output []string) ([]string, error) {
	var errors []string
	if dist {
		ignored, err := isDistIgnored(root)
		if err != nil {
			return nil, err
		}
		if !ignored {
			errors = append(errors, msgNotIgnored)
		}
	}
	if len(output) > 0 {
		errors = append(errors, fmt.Sprintf(
			"%s %s (git rm --cached)", msgRemovePrefix, strings.Join(output, ", ")))
	}
	return errors, nil
}

// trackedOutput returns the tracked build output files each language
// module finds in the repo, sorted.
func trackedOutput(root string) []string {
	return dedupeSorted(lang.BuildOutput(langs.All, root))
}

// isDistIgnored reports whether `git check-ignore -q dist` exits 0 in root
// (dist is git-ignored). Exit 1 is not ignored; git failing to answer, with
// exit 128 or no start, is an internal error.
func isDistIgnored(root string) (bool, error) {
	code, err := git.Exits(root, "check-ignore", "-q", "dist")
	return code == 0, err
}

// trackedDistFiles returns the git-tracked files under dist, sorted. One
// `git ls-files` call takes the root `dist` pathspec and the nested `**/dist/**` one.
func trackedDistFiles(root string) ([]string, error) {
	lines, err := git.Lines(root, "ls-files", "--", "dist", "**/dist/**")
	return dedupeSorted(lines), err
}

// dedupeSorted merges the given lists into one sorted list without duplicates.
func dedupeSorted(lists ...[]string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, list := range lists {
		for _, item := range list {
			if !seen[item] {
				seen[item] = true
				out = append(out, item)
			}
		}
	}
	sort.Strings(out)
	return out
}

// collectSourceFiles returns the sorted TypeScript source files under root,
// tests included, the files whose imports can reach into dist.
func collectSourceFiles(root string) []string {
	return walkfs.FilesByExt(root, node.TypeScriptExts...)
}

// scanFileForDistImports reports rule B: a `path:line imports build output`
// error for each import specifier reaching into dist, quoted like
// JSON.stringify.
func scanFileForDistImports(relPath, content string) []string {
	var errors []string
	for index, line := range strings.Split(content, "\n") {
		for _, match := range importSpecifierRe.FindAllStringSubmatch(line, -1) {
			if spec := match[1]; distSpecifierRe.MatchString(spec) {
				errors = append(errors, fmt.Sprintf(
					"%s:%d imports build output: %s", relPath, index+1, jsonQuote(spec)))
			}
		}
	}
	return errors
}

// jsonQuote renders s as a JSON string literal the way JSON.stringify does —
// no HTML escaping of <, >, or &.
func jsonQuote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(buf.String(), "\n")
}
