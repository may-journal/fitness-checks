package requirements

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"

	"github.com/may-journal/fitness-checks/internal/program"
)

func Test0001_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"engine-free go dependencies for every check, sharing code only under internal", func(t *testing.T) {
			t.Parallel()
			for _, folder := range checkFolders(t, "..") {
				for _, dep := range strayDeps(t, folder) {
					t.Errorf("%s depends on %s", filepath.Base(folder), dep)
				}
			}
		}},
		{"checks read no config key the engine declares", func(t *testing.T) {
			t.Parallel()
			for _, use := range engineConfigReads(t, "..") {
				t.Errorf("%s reads engine config; declare the key in the check", use)
			}
		}},
		{"describe prints itself then declares the keys with their defaults", func(t *testing.T) {
			t.Parallel()
			ours := installOnly(t)
			for _, folder := range checkFolders(t, "..") {
				name := filepath.Base(folder)
				got := describeMap(t, filepath.Join(ours, name))
				for _, problem := range append(describeProblems(name, got), keyProblems(name, got)...) {
					t.Error(problem)
				}
			}
		}},
		{"config schema and explain show each check's keys", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", nil)
			var schema map[string]any
			stdoutJSON(t, repo, &schema, "config", "schema")
			for check, keys := range checkKeys {
				schemaLists(t, schema, keys)
				if check != byNameOnly {
					explainLists(t, repo, check, keys)
				}
			}
		}},
		{"installed engine starts each check program", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", nil)
			all, code := fitness(t, repo, nil)
			sees(t, all, code, 0)
			for _, folder := range checkFolders(t, "..") {
				check := strings.TrimPrefix(filepath.Base(folder), "fitness-check-")
				out := all
				if !strings.Contains(all, "→ "+check+"\n") {
					out, _ = fitness(t, repo, nil, check)
				}
				if !ranOurs(out, check) {
					t.Errorf("the engine did not run this repo's program for %s", check)
				}
			}
		}},
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0001.2.1 one file in one check names only that check", func(t *testing.T) {
			t.Parallel()
			clone, base := changedClone(t, sampleAlpha)
			if got := changedChecks(t, clone, base); !slices.Equal(got, []string{"alpha"}) {
				t.Errorf("changed-checks = %v, want only alpha", got)
			}
		}},
		{"0001.2.1 a changed test of a check tests only that check", func(t *testing.T) {
			t.Parallel()
			clone, base := changedClone(t, sampleTest)
			if got := changedChecks(t, clone, base); !slices.Equal(got, []string{"gamma"}) {
				t.Errorf("changed-checks = %v, want only gamma", got)
			}
		}},
		{"0001.2.1 shared helper names dependent checks", func(t *testing.T) {
			t.Parallel()
			for _, file := range []string{sampleHelper, sampleWords} {
				t.Run(file, func(t *testing.T) {
					t.Parallel()
					clone, base := changedClone(t, file)
					if got := changedChecks(t, clone, base); !slices.Equal(got, []string{"alpha", "beta"}) {
						t.Errorf("after %s, changed-checks = %v, want alpha and beta, the checks that import shared", file, got)
					}
				})
			}
		}},
		{"0001.2.1 go mod change or no base names all checks", func(t *testing.T) {
			t.Parallel()
			clone, base := changedClone(t, "go.mod")
			var every []string
			for _, folder := range checkFolders(t, clone) {
				every = append(every, strings.TrimPrefix(filepath.Base(folder), "fitness-check-"))
			}
			for _, got := range [][]string{changedChecks(t, clone, base), changedChecks(t, clone)} {
				if !slices.Equal(got, every) {
					t.Errorf("changed-checks = %v, want every check, %v", got, every)
				}
			}
		}},
		{"0001.2.1 test script builds vets and tests one check", func(t *testing.T) {
			t.Parallel()
			out, err := exec.Command(filepath.Join(sampleCopy(t), "scripts", "test-check.sh"), "alpha").CombinedOutput()
			if err != nil || !strings.Contains(string(out), `{"name":"alpha"`) || !strings.Contains(string(out), "internal/shared") {
				t.Errorf("test-check.sh alpha: %v\n%s", err, out)
			}
		}},
		{"0001.2.2 each root test runs once", func(t *testing.T) {
			t.Parallel()
			tests := rootTests(t)
			for _, n := range []int{1, 3, 8} {
				runs := shareRuns(t, tests, n)
				for _, test := range tests {
					if runs[test] != 1 {
						t.Errorf("split into %d jobs, %s runs in %d of them, want exactly one", n, test, runs[test])
					}
				}
			}
		}},
		{"0001.2.2 only the changed checks' folders run", func(t *testing.T) {
			t.Parallel()
			got := strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", `["no-folder-yet","swiftlint"]`))
			if want := []string{"./cmd/fitness-check-swiftlint/requirements"}; !slices.Equal(got, want) {
				t.Errorf("folders for a check with no folder and swiftlint = %v, want %v", got, want)
			}
			if got := runScript(t, "..", "requirement-shard.sh", "checks", "[]"); got != "" {
				t.Errorf("folders for no changed check = %q, want none", got)
			}

		}},
		{"0001.2.2 changed folders run once across their shares", func(t *testing.T) {
			t.Parallel()
			for checks, count := range map[string]int{`["no-folder-yet"]`: 0, `["swiftlint"]`: 1} {
				shares := dealtLabels(t, checks)
				if len(shares) != count {
					t.Errorf("shares for %q = %v, want %d", checks, shares, count)
				}
				wantOnce(t, shareFolders(t, checks, shares), strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", checks)))
			}
			if shares := dealtLabels(t, ""); len(shares) <= 6 {
				t.Errorf("a suite run deals %v, want more than six shares", shares)
			}
		}},
		{"0001.2.2 a suite run's shares each fit the step budget", func(t *testing.T) {
			t.Parallel()
			shares := dealtLabels(t, "")
			wantOnce(t, shareFolders(t, "", shares), strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", "")))
			largest := largestShare(t, shares)
			budget, err := strconv.Atoi(strings.TrimSpace(runScript(t, "..", "requirement-shard.sh", "budget", "")))
			mustDo(t, err)
			// The step budget is whole minutes, so it rounds the largest share plus 25% up.
			// It keeps the two minutes the step had, which also cover the build.
			if want := max(2, int(math.Ceil(largest*1.25/60))); budget != want {
				t.Errorf("budget = %d minutes, want %d for a largest share of %.0f s", budget, want, largest)
			}
			if budget > 2 {
				t.Errorf("the largest share takes %.0f s, so its %d minute budget passes the two minutes a share had", largest, budget)
			}
		}},
		{"0001.2.2 the slowest folders in CI land in different shares", func(t *testing.T) {
			t.Parallel()
			slowest := slowestFolders(t, 6)
			seen := dealtShares(t, len(dealtLabels(t, "")))
			shares := map[string]bool{}
			for _, folder := range slowest {
				if seen[folder] == "" {
					t.Errorf("no share runs %s", folder)
				}
				shares[seen[folder]] = true
			}
			if len(shares) != len(slowest) {
				t.Errorf("the six slowest folders %v share jobs: %v", slowest, seen)
			}
			apart(t, seen, folderOf("requirements"), folderOf("requirements/docs"))
		}},
		{"0001.2.2 shared suite changes run every folder and the slow cases", func(t *testing.T) {
			t.Parallel()
			for file, want := range map[string]string{"tests/requirements.sh": "true", "scripts/release-bundle-build.sh": "true", sampleAlpha: "false"} {
				t.Run(file, func(t *testing.T) {
					t.Parallel()
					clone, base := changedClone(t, file)
					if got := strings.TrimSpace(runScript(t, clone, "requirement-shard.sh", "suite", base)); got != want {
						t.Errorf("after %s, suite = %s, want %s", file, got, want)
					}
				})
			}
		}},
		{"0001.2.3 each recorded time names a folder that exists", func(t *testing.T) {
			t.Parallel()
			for name := range folderSeconds(t) {
				if _, err := os.Stat(filepath.Join("..", folderOf(name))); err != nil {
					t.Errorf("tests/requirement-folder-times.tsv times %s, whose folder is gone; delete its line", name)
				}
			}
		}},
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"major tag is never the last release", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "fix(alpha): change alpha", true, sampleAlpha)
			git(t, clone, "tag", "fitness-check-alpha-v1", "HEAD")
			if got := releasePlan(t, clone); !slices.Equal(got, []string{"fitness-check-alpha-v1.0.1"}) {
				t.Errorf("release-plan = %v, want only alpha at 1.0.1", got)
			}
		}},
		{"fix commit plans patch for one check", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "fix(alpha): change alpha", true, sampleAlpha)
			if got := releasePlan(t, clone); !slices.Equal(got, []string{"fitness-check-alpha-v1.0.1"}) {
				t.Errorf("release-plan = %v, want only alpha at 1.0.1", got)
			}
		}},
		{"feat on helper plans minor for dependents", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "feat(shared): change shared", true, sampleHelper)
			if got := releasePlan(t, clone); !slices.Equal(got, []string{"fitness-check-alpha-v1.1.0", "fitness-check-beta-v1.1.0"}) {
				t.Errorf("release-plan = %v, want alpha and beta, the checks that import shared, at 1.1.0", got)
			}
		}},
		{"deps commit plans patch for all checks", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "build(deps): change go.mod", true, "go.mod")
			if got, want := releasePlan(t, clone), tagsFor(t, clone, "1.0.1"); !slices.Equal(got, want) {
				t.Errorf("release-plan = %v, want every check at 1.0.1, %v", got, want)
			}
		}},
		{"docs breaking and revert commit kinds", func(t *testing.T) {
			t.Parallel()
			cases := map[string][]string{
				"docs(alpha): change alpha":          {},
				"refactor(alpha)!: change alpha":     {"fitness-check-alpha-v2.0.0"},
				`Revert "feat(alpha): change alpha"`: {"fitness-check-alpha-v1.0.1"},
			}
			for message, want := range cases {
				t.Run(message, func(t *testing.T) {
					t.Parallel()
					clone := releaseClone(t, message, true, sampleAlpha)
					if got := releasePlan(t, clone); !slices.Equal(got, want) {
						t.Errorf("after %q, release-plan = %v, want %v", message, got, want)
					}
				})
			}
		}},
		{"unreleased check plans first release", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "docs(alpha): change alpha", false, sampleAlpha)
			if got, want := releasePlan(t, clone), tagsFor(t, clone, "1.0.0"); !slices.Equal(got, want) {
				t.Errorf("release-plan = %v, want every check's first release, %v", got, want)
			}
		}},
	})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"index keeps each check's own releases", func(t *testing.T) {
			t.Parallel()
			index, _, err := indexRun(t, publishedIndex)
			mustDo(t, err)
			var published struct {
				Checks map[string]any `json:"checks"`
			}
			mustDo(t, json.Unmarshal([]byte(publishedIndex), &published))
			if got, want := index.Checks["gofmt"], published.Checks["gofmt"]; !reflect.DeepEqual(got, want) {
				t.Errorf("gofmt = %v, want its published entry %v", got, want)
			}
		}},
		{"check only a bundle holds is listed by name", func(t *testing.T) {
			t.Parallel()
			index, _, err := indexRun(t, publishedIndex)
			mustDo(t, err)
			want := map[string]any{"latest": "1.0.0", "majors": map[string]any{}, "versions": map[string]any{}}
			if got := index.Checks["vet"]; !reflect.DeepEqual(got, want) || len(index.Checks) != 2 {
				t.Errorf("checks = %v, want gofmt plus vet as %v", index.Checks, want)
			}
		}},
		{"unreadable published index stops the run", func(t *testing.T) {
			t.Parallel()
			for _, published := range []string{"", "not json", "[]"} {
				if _, out, err := indexRun(t, published); err == nil || !strings.Contains(out, "cannot read the published index") {
					t.Errorf("run over %q = %v with %q, want an error naming the published index", published, err, out)
				}
			}
		}},
	})
}

func Test0001_9(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"tag lists only its check's commits", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "fix(alpha): change alpha", true, sampleAlpha)
			if got := strings.TrimSpace(runScript(t, clone, "release-tag.sh")); got != "fitness-check-alpha-v1.0.1" {
				t.Errorf("release-tag printed %q, want alpha's tag alone", got)
			}
			if got, want := tagCommit(clone, "fitness-check-alpha-v1.0.1"), gitOut(t, clone, "rev-parse", "HEAD"); got != want {
				t.Errorf("alpha's tag marks %q, want HEAD %q", got, want)
			}
			notes := gitOut(t, clone, "tag", "-l", "--format=%(contents)", "fitness-check-alpha-v1.0.1")
			if want := "- " + gitOut(t, clone, "log", "-1", "--format=%H %s"); notes != want {
				t.Errorf("alpha's notes = %q, want %q", notes, want)
			}
			if got := releasePlan(t, clone); len(got) != 0 {
				t.Errorf("after tagging, release-plan = %v, want nothing left to tag", got)
			}
		}},
		{"failed plan stops the run", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "fix(alpha): change alpha", true, sampleAlpha)
			mustDo(t, os.WriteFile(filepath.Join(clone, "go.mod"), []byte("not a module"), 0o644))
			script, err := filepath.Abs(filepath.Join("..", "scripts", "release-tag.sh"))
			mustDo(t, err)
			cmd := exec.Command(script)
			cmd.Dir = clone
			if out, err := cmd.CombinedOutput(); err == nil {
				t.Errorf("release-tag passed with %q, want the failed plan to stop it", out)
			}
		}},
		{"first release says so", func(t *testing.T) {
			t.Parallel()
			clone := releaseClone(t, "docs(alpha): change alpha", false, sampleAlpha)
			runScript(t, clone, "release-tag.sh")
			if notes := gitOut(t, clone, "tag", "-l", "--format=%(contents)", "fitness-check-gamma-v1.0.0"); !strings.Contains(notes, "First release of fitness-check-gamma") {
				t.Errorf("gamma's notes = %q, want its first release", notes)
			}
		}},
	})
}

func Test0001_8(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"README names the check and opens with the described summary", func(t *testing.T) {
			t.Parallel()
			var ours string
			eachReadme(t, func(folder, name, readme string) {
				if ours == "" {
					ours = installOnly(t)
				}
				checkDocumentedReadme(t, ours, folder, name, readme)
			})
		}},
		{"relative links resolve", func(t *testing.T) {
			t.Parallel()
			eachReadme(t, func(folder, _, readme string) {
				for _, target := range readmeLinks(readme) {
					if _, err := os.Stat(filepath.Join(folder, target)); err != nil {
						t.Errorf("%s/README.md links %s, which does not resolve: %v", folder, target, err)
					}
				}
			})
		}},
	})
}

// checkDocumentedReadme fails t for each way a check folder's README differs
// from what its binary says.
func checkDocumentedReadme(t *testing.T, ours, folder, name, readme string) {
	t.Helper()
	summary := program.Summary(readme)
	if !plainSentence(summary) {
		t.Errorf("%s/README.md has no plain sentence in the paragraph under its title; --describe prints %q", folder, summary)
	}
	if described := describeMap(t, filepath.Join(ours, "fitness-check-"+name))["summary"]; described != summary {
		t.Errorf("%s --describe summary is %q, want the README's %q", name, described, summary)
	}
	if title := "# " + name + "\n"; !strings.HasPrefix(readme, title) {
		t.Errorf("%s/README.md does not open with the title %q", folder, title)
	}
}

// plainSentence reports whether summary starts with a letter and holds no
// Markdown link, as a sentence of prose does.
func plainSentence(summary string) bool {
	return summary != "" && unicode.IsLetter([]rune(summary)[0]) && !strings.Contains(summary, "](")
}

// eachReadme calls visit with each check folder that has a README.md, its
// name, and the README's text.
func eachReadme(t *testing.T, visit func(folder, name, readme string)) {
	t.Helper()
	for _, folder := range checkFolders(t, "..") {
		if readme, ok := readFolder(t, folder, "README.md"); ok {
			visit(folder, strings.TrimPrefix(filepath.Base(folder), "fitness-check-"), readme)
		}
	}
}

// relativeLink matches a Markdown link whose target is a file path, without
// its #fragment.
var relativeLink = regexp.MustCompile(`\]\(([^)#:\s]+)(?:#[^)]*)?(?:\s+"[^"]*")?\)`)

// referenceLink matches a reference-style link definition, "[x]: path", whose
// target is a file path, without its #fragment.
var referenceLink = regexp.MustCompile(`(?m)^ {0,3}\[[^\]]+\]:\s*<?([^\s>#:]+)(?:#\S*)?>?(?:\s+.*)?$`)

// codeFence matches a fenced code block, which holds example text and no links.
var codeFence = regexp.MustCompile("(?ms)^ {0,3}```.*?^ {0,3}```[^\\n]*$|^ {0,3}~~~.*?^ {0,3}~~~[^\\n]*$")

// readmeLinks lists the relative file targets the Markdown text links, inline
// or by reference, outside fenced code.
func readmeLinks(readme string) []string {
	readme = codeFence.ReplaceAllString(readme, "")
	var targets []string
	for _, m := range relativeLink.FindAllStringSubmatch(readme, -1) {
		targets = append(targets, m[1])
	}
	for _, m := range referenceLink.FindAllStringSubmatch(readme, -1) {
		targets = append(targets, m[1])
	}
	return targets
}

// engineOnly reports whether dep is, or lies under, an engine package no
// check may depend on.
func engineOnly(dep string) bool {
	if strings.HasSuffix(dep, "/cmd/fitness") {
		return true
	}
	return slices.ContainsFunc([]string{"metadata", "aftereffect", "dupe", "report"}, func(name string) bool {
		return strings.HasSuffix(dep, "/internal/"+name) || strings.Contains(dep, "/internal/"+name+"/")
	})
}

// engineConfig names, by import path, the engine identifiers that read a
// check's config key or file list. A check declares its own instead.
var engineConfig = map[string][]string{
	"github.com/may-journal/fitness-runner/go/pkg/conf":        {"Load", "Defaults", "Config", "MaxListItems"},
	"github.com/may-journal/fitness-runner/go/pkg/adr":         {"LoadAllow", "Allow"},
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang": {"LoadConfig", "Defaults", "Config"},
	"github.com/may-journal/fitness-runner/go/pkg/lang":        {"ScanExts"},
}

// engineConfigReads lists each use, as file:line name, of an engineConfig
// identifier in the Go files under root's cmd and internal folders.
func engineConfigReads(t *testing.T, root string) []string {
	t.Helper()
	var uses []string
	fset := token.NewFileSet()
	for _, dir := range []string{"cmd", "internal"} {
		mustDo(t, filepath.WalkDir(filepath.Join(root, dir), func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(name) != ".go" {
				return err
			}
			file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			uses = append(uses, configSelectors(fset, file)...)
			return nil
		}))
	}
	return uses
}

// configSelectors lists each selector in file that names an engineConfig
// identifier through its import.
func configSelectors(fset *token.FileSet, file *ast.File) []string {
	names := map[string][]string{}
	for _, spec := range file.Imports {
		imported, _ := strconv.Unquote(spec.Path.Value)
		if banned, ok := engineConfig[imported]; ok {
			local := path.Base(imported)
			if spec.Name != nil {
				local = spec.Name.Name
			}
			names[local] = banned
		}
	}
	var uses []string
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && slices.Contains(names[pkg.Name], sel.Sel.Name) {
			uses = append(uses, fmt.Sprintf("%s %s.%s", fset.Position(sel.Pos()), pkg.Name, sel.Sel.Name))
		}
		return true
	})
	return uses
}

// checkFolders lists the check folders of the repo at root, such as
// cmd/fitness-check-gofmt.
func checkFolders(t *testing.T, root string) []string {
	t.Helper()
	folders, err := filepath.Glob(filepath.Join(root, "cmd", "fitness-check-*"))
	mustDo(t, err)
	if len(folders) == 0 {
		t.Fatal("no check folders under cmd")
	}
	return folders
}

// strayDeps lists what the check in folder depends on, tests included, that
// is the engine or another check.
func strayDeps(t *testing.T, folder string) []string {
	t.Helper()
	all, err := checkDeps()
	mustDo(t, err)
	own := "/cmd/" + filepath.Base(folder)
	return slices.DeleteFunc(slices.Clone(all[own]), func(dep string) bool {
		pkg := strings.TrimSuffix(strings.Trim(dep, "[]"), ".test")
		// A package under the check's own folder, such as a helper package, is part of it.
		mine := strings.HasSuffix(pkg, own) || strings.Contains(pkg, own+"/")
		other := strings.Contains(pkg, "/cmd/fitness-check-") && !mine
		return !other && !engineOnly(pkg)
	})
}

// checkDeps maps each check folder, as /cmd/<folder>, to what its package
// and tests depend on, from one go list of every check.
var checkDeps = sync.OnceValues(func() (map[string][]string, error) {
	cmd := exec.Command("go", "list", "-test", "-f", "{{.ImportPath}} {{join .Deps \" \"}}", "./cmd/...")
	cmd.Dir = ".."
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	sets := map[string]map[string]bool{}
	for line := range strings.Lines(string(out)) {
		addDeps(sets, strings.Fields(line))
	}
	all := map[string][]string{}
	for key, set := range sets {
		all[key] = slices.Sorted(maps.Keys(set))
	}
	return all, nil
})

// addDeps adds one go list line, a package and its deps, to the set of its
// check folder. A test variant prints as "pkg [pkg.test]", whose bracket
// part is no dep.
func addDeps(sets map[string]map[string]bool, fields []string) {
	key, ok := checkFolderOf(fields[0])
	if !ok {
		return
	}
	if sets[key] == nil {
		sets[key] = map[string]bool{}
	}
	for _, dep := range fields {
		if !strings.HasPrefix(dep, "[") {
			sets[key][dep] = true
		}
	}
}

// checkFolderOf names the folder /cmd/<folder> of a check package, its
// external tests pkg_test or its test main pkg.test, and is false below one.
func checkFolderOf(pkg string) (string, bool) {
	_, own, found := strings.Cut(strings.TrimSuffix(strings.TrimSuffix(pkg, ".test"), "_test"), "/cmd/")
	return "/cmd/" + own, found && !strings.Contains(own, "/")
}

// goBuild builds the packages into a fresh folder and returns it.
func goBuild(t *testing.T, packages ...string) string {
	t.Helper()
	bin := t.TempDir()
	build := exec.Command("go", append([]string{"build", "-o", bin + string(os.PathSeparator)}, packages...)...)
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// describeMap runs program with --describe and decodes what it prints.
func describeMap(t *testing.T, program string) map[string]any {
	t.Helper()
	out, err := exec.Command(program, "--describe").Output()
	mustDo(t, err)
	var got map[string]any
	mustDo(t, json.Unmarshal(out, &got))
	return got
}

// describeProblems lists what is wrong with a check's --describe output.
func describeProblems(name string, got map[string]any) []string {
	var problems []string
	if got["protocol"] != float64(1) {
		problems = append(problems, fmt.Sprintf("%s --describe has protocol %v, want 1", name, got["protocol"]))
	}
	if got["name"] != strings.TrimPrefix(name, "fitness-check-") {
		problems = append(problems, fmt.Sprintf("%s --describe names the check %v", name, got["name"]))
	}
	if summary, _ := got["summary"].(string); summary == "" {
		problems = append(problems, name+" --describe has no summary")
	}
	if !slices.Contains([]any{"files", "blob", "git", "github"}, got["scope"]) {
		problems = append(problems, fmt.Sprintf("%s --describe has scope %v, want files, blob, git or github", name, got["scope"]))
	}
	return problems
}

// keyProblems lists how the keys a check's --describe declares differ from
// checkKeys.
func keyProblems(name string, got map[string]any) []string {
	declared := declaredLeaves(got["config"])
	if want := checkKeys[strings.TrimPrefix(name, "fitness-check-")]; !reflect.DeepEqual(declared, want) {
		return []string{fmt.Sprintf("%s --describe declares %v, want %v", name, declared, want)}
	}
	return nil
}

// byNameOnly is the check the engine's catalog leaves out, since it runs only
// when named, so `fitness explain` does not answer for it.
const byNameOnly = "go-test-coverage"

// declaredLeaves maps each leaf key in a decoded config list, as --describe
// and `fitness explain --json` print it, to its default; nil for no keys.
func declaredLeaves(config any) map[string]any {
	leaves := map[string]any{}
	list, _ := config.([]any)
	for _, item := range list {
		key, _ := item.(map[string]any)
		if inner, nested := key["keys"]; nested {
			maps.Copy(leaves, declaredLeaves(inner))
		} else if path, _ := key["key"].(string); path != "" {
			leaves[path] = key["default"]
		}
	}
	if len(leaves) == 0 {
		return nil
	}
	return leaves
}

// schemaLists fails each of keys the schema leaves out or gives another
// default.
func schemaLists(t *testing.T, schema map[string]any, keys map[string]any) {
	t.Helper()
	for path, want := range keys {
		if got, ok := schemaDefault(schema, path); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("the schema lists %s with default %v (found %v), want %v", path, got, ok, want)
		}
	}
}

// explainLists fails when `fitness explain --json` lists other keys for
// check than keys.
func explainLists(t *testing.T, repo, check string, keys map[string]any) {
	t.Helper()
	var explained map[string]any
	stdoutJSON(t, repo, &explained, "explain", check, "--json")
	if got := declaredLeaves(explained["config"]); !reflect.DeepEqual(got, keys) {
		t.Errorf("fitness explain %s lists %v, want %v", check, got, keys)
	}
}

// schemaDefault is the default the JSON Schema gives the dotted key path,
// and whether the schema lists the key.
func schemaDefault(schema map[string]any, path string) (any, bool) {
	node := schema
	for _, name := range strings.Split(path, ".") {
		properties, _ := node["properties"].(map[string]any)
		next, ok := properties[name].(map[string]any)
		if !ok {
			return nil, false
		}
		node = next
	}
	return node["default"], true
}

// stdoutJSON runs fitness with args in repo and decodes its stdout into into.
func stdoutJSON(t *testing.T, repo string, into any, args ...string) {
	t.Helper()
	var stdout, stderr strings.Builder
	cmd := started(t, func() *exec.Cmd {
		stdout.Reset()
		stderr.Reset()
		cmd := exec.Command(installer(t), append([]string{"--"}, args...)...)
		cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = repo, userEnv(), &stdout, &stderr
		return cmd
	}, (*exec.Cmd).Run)
	if code := cmd.ProcessState.ExitCode(); code != 0 {
		t.Fatalf("fitness %s exited %d:\n%s%s", strings.Join(args, " "), code, stdout.String(), stderr.String())
	}
	mustDo(t, json.Unmarshal([]byte(stdout.String()), into))
}

// ranOurs reports whether out shows this repo's program for check ran,
// or skipped by its own --describe. For local-branch, the program declares.
func ranOurs(out, check string) bool {
	if check == "local-branch" {
		return strings.Contains(out, "fitness-check-"+check+" declares the "+check+" check, which fitness judges itself")
	}
	return strings.Contains(out, "→ "+check+"\n") || strings.Contains(row(out, check), "skipped")
}

// changedClone copies the sample repo, appends a line to each file, commits,
// and returns the copy with the commit before the change.
func changedClone(t *testing.T, files ...string) (string, string) {
	t.Helper()
	return messageClone(t, "test(change): change files", files...)
}

// messageClone is changedClone with the commit message given.
func messageClone(t *testing.T, message string, files ...string) (string, string) {
	t.Helper()
	clone := sampleCopy(t)
	base := gitOut(t, clone, "rev-parse", "HEAD")
	for _, file := range files {
		f, err := os.OpenFile(filepath.Join(clone, file), os.O_APPEND|os.O_WRONLY, 0)
		mustDo(t, err)
		_, err = f.WriteString("\n// changed\n")
		mustDo(t, errors.Join(err, f.Close()))
	}
	git(t, clone, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", message)
	return clone, base
}

// changedChecks runs this checkout's scripts/changed-checks.sh in clone with
// args and decodes the checks it names.
func changedChecks(t *testing.T, clone string, args ...string) []string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "scripts", "changed-checks.sh"))
	mustDo(t, err)
	cmd := exec.Command(script, args...)
	cmd.Dir = clone
	out, err := cmd.Output()
	mustDo(t, err)
	var checks []string
	mustDo(t, json.Unmarshal(out, &checks))
	return checks
}

// releaseClone changes files in a copy of the sample repo as one commit with
// the message given. When tagged, every check keeps the sample's v1.0.0 tag on
// the commit before the change, as if it had released there.
func releaseClone(t *testing.T, message string, tagged bool, files ...string) string {
	t.Helper()
	clone, _ := messageClone(t, message, files...)
	if !tagged {
		git(t, clone, append([]string{"tag", "-d"}, strings.Fields(gitOut(t, clone, "tag", "-l"))...)...)
	}
	return clone
}

// releasePlan runs this checkout's scripts/release-plan.sh in clone and
// decodes the tags it plans.
func releasePlan(t *testing.T, clone string) []string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "scripts", "release-plan.sh"))
	mustDo(t, err)
	cmd := exec.Command(script)
	cmd.Dir = clone
	out, err := cmd.Output()
	mustDo(t, err)
	var tags []string
	mustDo(t, json.Unmarshal(out, &tags))
	return tags
}

// everyCheck names each check folder's check in the repo at root.
func everyCheck(t *testing.T, root string) []string {
	t.Helper()
	var every []string
	for _, folder := range checkFolders(t, root) {
		every = append(every, strings.TrimPrefix(filepath.Base(folder), "fitness-check-"))
	}
	return every
}

// tagsFor names the tag each check of the repo at root gets at version.
func tagsFor(t *testing.T, root, version string) []string {
	t.Helper()
	var tags []string
	for _, check := range everyCheck(t, root) {
		tags = append(tags, "fitness-check-"+check+"-v"+version)
	}
	return tags
}

// remoteOf gives clone an empty bare remote of its own as origin, so a
// script's push never reaches this checkout.
func remoteOf(t *testing.T, clone string) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "remote.git")
	git(t, clone, "init", "-q", "--bare", bare)
	git(t, bare, "config", "receive.shallowUpdate", "true")
	git(t, clone, "remote", "add", "origin", bare)
	return bare
}

// runScript runs this checkout's script in dir with args and returns its
// standard output.
func runScript(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "scripts", name))
	mustDo(t, err)
	cmd := exec.Command(script, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
	return string(out)
}

// tagCommit returns the commit a tag names in repo, empty when it is missing.
func tagCommit(repo, tag string) string {
	out, _ := exec.Command("git", "-C", repo, "rev-parse", "-q", "--verify", "refs/tags/"+tag+"^{commit}").Output()
	return strings.TrimSpace(string(out))
}

// gitOut runs git in dir and returns its trimmed standard output.
func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	mustDo(t, err)
	return strings.TrimSpace(string(out))
}

// readFolder reads file in folder, or reports why it could not.
func readFolder(t *testing.T, folder, file string) (string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(folder, file))
	if err != nil {
		t.Errorf("%s: %v", folder, err)
		return "", false
	}
	return string(data), true
}

// cspell:ignore trimpath buildvcs

// rootTests lists the top-level tests of the root requirements package.
func rootTests(t *testing.T) []string {
	t.Helper()
	names := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)`)
	files, err := filepath.Glob("*_test.go")
	mustDo(t, err)
	var tests []string
	for _, file := range files {
		for _, m := range names.FindAllStringSubmatch(fiFile(t, file), -1) {
			if m[1] != "TestMain" {
				tests = append(tests, m[1])
			}
		}
	}
	return tests
}

// shareRuns counts, for each of tests, the shares of n whose pattern from
// requirement-shard.sh runs it.
func shareRuns(t *testing.T, tests []string, n int) map[string]int {
	t.Helper()
	runs := map[string]int{}
	for i := 1; i <= n; i++ {
		pattern := regexp.MustCompile(strings.TrimSpace(runScript(t, "..", "requirement-shard.sh", fmt.Sprintf("%d/%d", i, n))))
		for _, test := range tests {
			if pattern.MatchString(test) {
				runs[test]++
			}
		}
	}
	return runs
}

// shareFolders counts, for each requirement folder of the shares of checks,
// the shares that run it.
func shareFolders(t *testing.T, checks string, shares []string) map[string]int {
	t.Helper()
	runs := map[string]int{}
	for _, share := range shares {
		for _, folder := range strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", checks, share)) {
			runs[folder]++
		}
	}
	return runs
}

// wantOnce fails unless runs holds exactly the folders in want, each once.
func wantOnce(t *testing.T, runs map[string]int, want []string) {
	t.Helper()
	for _, folder := range want {
		if runs[folder] != 1 {
			t.Errorf("%s runs in %d shares, want exactly one", folder, runs[folder])
		}
	}
	if len(runs) != len(want) {
		t.Errorf("shares run %d folders, want %d", len(runs), len(want))
	}
}

// largestShare is the CI seconds of the heaviest of the suite's shares. A
// folder with no row weighs the mean, as scripts/requirement-shard.sh weighs it.
func largestShare(t *testing.T, shares []string) float64 {
	t.Helper()
	secs, total := map[string]float64{}, 0.0
	for name, s := range folderSeconds(t) {
		secs[folderOf(name)] = float64(s)
		total += float64(s)
	}
	largest := 0.0
	for _, share := range shares {
		sum := 0.0
		for _, folder := range strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", "", share)) {
			s, ok := secs[folder]
			if !ok {
				s = total / float64(len(secs))
			}
			sum += s
		}
		largest = max(largest, sum)
	}
	return largest
}

// dealtLabels is the shares, as <i>/<n>, that scripts/requirement-shard.sh
// deals the folders of checks into.
func dealtLabels(t *testing.T, checks string) []string {
	t.Helper()
	return strings.Fields(strings.NewReplacer("[", "", "]", "", `"`, "", ",", " ").Replace(runScript(t, "..", "requirement-shard.sh", "shares", checks)))
}

// dealtShares maps each check folder to the share i/n that
// scripts/requirement-shard.sh deals it into.
func dealtShares(t *testing.T, n int) map[string]string {
	t.Helper()
	seen := map[string]string{}
	for i := 1; i <= n; i++ {
		share := fmt.Sprintf("%d/%d", i, n)
		for _, folder := range strings.Fields(runScript(t, "..", "requirement-shard.sh", "checks", "", share)) {
			seen[folder] = share
		}
	}
	return seen
}

// slowestFolders is the requirement folders of the n slowest checks that
// tests/requirement-folder-times.tsv records.
func slowestFolders(t *testing.T, n int) []string {
	t.Helper()
	secs := map[string]int{}
	for name, s := range folderSeconds(t) {
		secs[folderOf(name)] = s
	}
	// Ties go by folder, as scripts/requirement-shard.sh breaks them.
	folders := slices.SortedFunc(maps.Keys(secs), func(a, b string) int {
		if secs[a] != secs[b] {
			return secs[b] - secs[a]
		}
		return strings.Compare(a, b)
	})
	return folders[:min(n, len(folders))]
}

// apart fails unless seen deals folders a and b into two different shares.
func apart(t *testing.T, seen map[string]string, a, b string) {
	t.Helper()
	if seen[a] == "" || seen[a] == seen[b] {
		t.Errorf("%s and %s share a job: %q and %q", a, b, seen[a], seen[b])
	}
}

// folderOf is the requirement folder a row of
// tests/requirement-folder-times.tsv names: a check, or check/subfolder.
func folderOf(name string) string {
	check, sub, _ := strings.Cut(name, "/")
	return strings.TrimSuffix("./cmd/fitness-check-"+check+"/requirements/"+sub, "/")
}

// folderSeconds is the CI seconds tests/requirement-folder-times.tsv gives each check.
func folderSeconds(t *testing.T) map[string]int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "tests", "requirement-folder-times.tsv"))
	mustDo(t, err)
	secs := map[string]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		name, value, _ := strings.Cut(line, "\t")
		if s, err := strconv.Atoi(value); err == nil {
			secs[name] = s
		}
	}
	return secs
}
