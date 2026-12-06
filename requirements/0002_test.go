package requirements

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"describe patterns compile then require only known things for every check", func(t *testing.T) {
			t.Parallel()
			all, err := describedChecks()
			mustDo(t, err)
			if len(all) == 0 {
				t.Fatal("the build made no check programs")
			}
			for name, d := range all {
				if _, err := checkkit.PatternsOf(d); err != nil {
					t.Errorf("%s: %v", name, err)
				}
				if r := checkkit.UnknownRequirement(d); r != "" {
					t.Errorf("%s requires %q, which fitness-runner does not define", name, r)
				}
			}
		}},
		{"file checks reach only their files", func(t *testing.T) {
			t.Parallel()
			patternReaches(t, "gofmt", "pkg/run.go", true)
			patternReaches(t, "gofmt", "vendor/x/run.go", false)
			patternReaches(t, "gofmt", "README.md", false)
			patternReaches(t, "markdown-links", "docs/guide.md", true)
			patternReaches(t, "markdown-links", "pkg/run.go", false)
			patternReaches(t, "workflow-reporting", ".github/workflows/ci.yml", true)
			patternReaches(t, "workflow-reporting", "docs/ci.yml", false)
			patternReaches(t, "workflow-scripts", ".github/workflows/ci.yml", true)
			patternReaches(t, "workflow-scripts", "tools/setup/action.yml", true)
			patternReaches(t, "workflow-scripts", "docs/ci.yml", false)
			eslint := patternsOf(t, "eslint")
			if !eslint.Met([]string{"web/package.json"}) || eslint.Met([]string{"README.md"}) {
				t.Errorf("eslint must need a package.json and nothing else")
			}
		}},
		{"body and message checks reach their paths", func(t *testing.T) {
			t.Parallel()
			for check, path := range map[string]string{
				"pr-structure":       checkkit.PullBodyPath,
				"pr-closes-issue":    checkkit.PullBodyPath,
				"plan-structure":     checkkit.IssueBodyPath("Plan"),
				"epic-structure":     checkkit.IssueBodyPath("Epic"),
				"issue-checklist":    checkkit.IssueBodyPath("Plan"),
				"comment-structure":  checkkit.CommentBodyPath,
				"semantic-commit":    checkkit.CommitMessagePath,
				"plan-trailer":       checkkit.CommitMessagePath,
				"commit-attribution": checkkit.CommitMessagePath,
				"issue-link-once":    checkkit.CommitMessagePath,
			} {
				patternReaches(t, check, path, true)
				patternReaches(t, check, "pkg/run.go", false)
				patternReaches(t, check, checkkit.BlobPath, !strings.HasPrefix(path, ".git/"))
				if all, err := describedChecks(); err == nil && all[check].MinFitness != "1.75.0" {
					t.Errorf("%s needs fitness %q, want 1.75.0, the first with virtual paths", check, all[check].MinFitness)
				}
			}
			patternReaches(t, "issue-checklist", checkkit.IssueBodyPath(""), true)
			patternReaches(t, "pr-structure", checkkit.IssueBodyPath("Plan"), false)
			patternReaches(t, "plan-structure", checkkit.IssueBodyPath("Epic"), false)
			patternReaches(t, "semantic-commit", checkkit.HistoryPath, true)
			patternReaches(t, "semantic-commit", checkkit.PullBodyPath, false)
			patternReaches(t, "comment-structure", checkkit.PullBodyPath, false)
		}},
		{"prose checks reach the right files", func(t *testing.T) {
			t.Parallel()
			for _, check := range []string{"prose-budget", "text-readability", "markdown-no-bold-italic", "mermaid-syntax", "open-questions"} {
				for _, path := range []string{"docs/guide.md", checkkit.PullBodyPath, checkkit.CommentBodyPath, checkkit.BlobPath} {
					patternReaches(t, check, path, true)
				}
			}
			for _, check := range []string{"markdown-no-bold-italic", "mermaid-syntax", "open-questions"} {
				patternReaches(t, check, "web/app.css", false)
			}
			for _, check := range []string{"prose-budget", "text-readability", "no-contrastive-reframing"} {
				patternReaches(t, check, "pkg/run.go", true)
				patternReaches(t, check, "scripts/deploy", true)
				patternReaches(t, check, checkkit.CommitMessagePath, false)
			}
			patternReaches(t, "no-contrastive-reframing", checkkit.PullBodyPath, false)
		}},
		{"prose checks reach every path but copied ones", func(t *testing.T) {
			t.Parallel()
			for _, check := range []string{"prose-budget", "text-readability", "no-certain-characters"} {
				for _, path := range []string{"web/app.css", "fastlane/metadata/en-US/description.txt", "app/Localizable.xcstrings"} {
					patternReaches(t, check, path, true)
				}
				for _, path := range []string{"vendor/lib/README.md", "web/node_modules/lib/notes.txt", "LICENSE"} {
					patternReaches(t, check, path, false)
				}
			}
		}},
		{"release build rejects bad pattern", func(t *testing.T) {
			t.Parallel()
			program := filepath.Join(t.TempDir(), "describe-patterns")
			build := exec.Command("go", "build", "-o", program, "./scripts/describe-patterns")
			build.Dir = ".."
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			out, code := patternsExit(t, program, `{"name":"broken","files":"(oops"}`)
			if code != 1 || !strings.Contains(out, `fitness-check-x-v1.0.0: files pattern "(oops"`) {
				t.Errorf("a broken files pattern exited %d: %s", code, out)
			}
			all, err := describedChecks()
			mustDo(t, err)
			gofmt, err := json.Marshal(all["gofmt"])
			mustDo(t, err)
			if out, code := patternsExit(t, program, string(gofmt)); code != 0 {
				t.Errorf("gofmt's describe line exited %d: %s", code, out)
			}
		}},
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0002.2.1 repo with nothing to judge passes", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", nil)
			out, _ := fitness(t, repo, nil)
			for _, check := range []string{"eslint", "prettier", "swiftlint", "localized-text", "gofmt", "go-test", "requirements", "requirements-changed"} {
				passedWithNoFiles(t, out, check)
			}
			fixtures := example(t, "happyRepo", map[string]string{"tool/testdata/bad.go": "package bad\nfunc  X( ) {}\n"})
			out, _ = fitness(t, fixtures, nil, "gofmt")
			passedWithNoFiles(t, out, "gofmt")
		}},
		{"0002.2.2 an XcodeGen resource entry is no code to judge", func(t *testing.T) {
			t.Parallel()
			m := acceptance.ModelOf(t, "architecture-model-swift", acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
				".fitnessrc.json":            "{}\n",
				"project.yml":                "name: App\ntargets:\n  App:\n    type: application\n    platform: iOS\n    sources: [App, Settings.bundle, Info.plist]\n",
				"App/App.swift":              "import SwiftUI\n\n@main\nstruct App: SwiftUI.App {\n    var body: some Scene { WindowGroup { Text(\"hi\") } }\n}\n",
				"Settings.bundle/Root.plist": "{}\n",
				"Info.plist":                 "x\n",
			}))
			if len(m.Errors) != 0 {
				t.Errorf("errors %q, want none for the resource entries", m.Errors)
			}
		}},
		{"0002.2.1 result rows list every check once", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", nil)
			out, _ := fitness(t, repo, nil)
			cells := rowCells(out)
			want := strings.Fields(catalogRows)
			if len(cells) != len(want) {
				t.Fatalf("fitness printed %d rows, want %d:\n%s", len(cells), len(want), out)
			}
			for i, check := range want {
				if !names(cells[i], check) {
					t.Errorf("row %d is %q, want %s", i+1, cells[i], check)
				}
			}
		}},
	})
}

func Test0002_3(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"unreadable file is skipped then named as info", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", map[string]string{
				"README.md": readme + "\nSee [the guide](gone.md).\n",
				"locked.md": "# Locked\n",
			})
			mustDo(t, os.Chmod(filepath.Join(repo, "locked.md"), 0o000))
			out, code := fitness(t, repo, nil, "markdown-links")
			sees(t, out, code, 1, "locked.md: skipped, cannot be read (permission denied)", "README.md:9: broken relative link: gone.md")
			if !strings.Contains(row(out, "markdown-links"), "failed") {
				t.Errorf("the readable file's finding must still fail, got row %q", row(out, "markdown-links"))
			}
		}},
		{"text checks skip unreadable files", func(t *testing.T) {
			t.Parallel()
			for _, c := range lockedChecks {
				t.Run(c.check, func(t *testing.T) {
					t.Parallel()
					repo := example(t, "happyRepo", c.files)
					mustDo(t, os.Chmod(filepath.Join(repo, filepath.FromSlash(c.locked)), 0o000))
					out, code := fitness(t, repo, nil, c.check)
					sees(t, out, code, 1, c.locked+": skipped, cannot be read (permission denied)", c.finding)
					if !strings.Contains(row(out, c.check), "failed") {
						t.Errorf("the readable file's finding must still fail, got row %q", row(out, c.check))
					}
				})
			}
		}},
		{"go parse error fails beside unreadable file", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "open.go": "package m\n\nfunc Open( {\n", "locked.go": "package m\n"})
			mustDo(t, os.Chmod(filepath.Join(repo, "locked.go"), 0o000))
			out, code := fitness(t, repo, nil, "go-complexity")
			sees(t, out, code, 1, "locked.go: skipped, cannot be read (permission denied)", "open.go: ")
			if !strings.Contains(row(out, "go-complexity"), "failed") {
				t.Errorf("a file that does not parse must still fail, got row %q", row(out, "go-complexity"))
			}
		}},
		{"unreadable requirement doc is named as info", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", goRepo())
			mustDo(t, os.Chmod(filepath.Join(repo, "docs", "requirements", "0001-adds-numbers.md"), 0o000))
			out, code := fitness(t, repo, nil, "requirements")
			showsInfo(t, out, code, "requirements", "docs/requirements/0001-adds-numbers.md: skipped, cannot be read (permission denied)")
		}},
		{"a git that cannot answer is named as info", func(t *testing.T) {
			t.Parallel()
			env := acceptance.CrashingGit(t, "log -", "fatal: bad object HEAD")
			out, code := fitness(t, example(t, "happyRepo", nil), []string{env}, "plan-trailer")
			showsInfo(t, out, code, "plan-trailer", "bad object HEAD")
		}},
		{"history git cannot replay passes with info", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", goRepo())
			head, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
			mustDo(t, err)
			keep := strings.TrimSpace(string(head))
			mustDo(t, filepath.WalkDir(filepath.Join(repo, ".git", "objects"), func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && filepath.Base(filepath.Dir(p))+filepath.Base(p) != keep {
					err = os.Remove(p)
				}
				return err
			}))
			out, code := fitness(t, repo, nil, "requirements")
			showsInfo(t, out, code, "requirements", "requirement IDs were not checked against git history")
		}},
	})
}

func Test0002_6(t *testing.T) {
	runCases(t, []edgeCase{
		{"0002.6.1 large diff starts git few times", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", with(goRepo(), counters("")))
			write(t, repo, largeDiff())
			git(t, repo, "add", "-A")
			path, calls := loggedGit(t)
			out, code := fitness(t, repo, []string{path}, "--policy=external", "--checks="+strings.Join(largeDiffChecks, ","))
			passesBatched(t, out, code, largeDiffChecks, calls)
			pull := example(t, "happyRepo", with(goRepo(), counters("")))
			git(t, pull, "update-ref", "refs/remotes/origin/main", "HEAD")
			commit(t, pull, largeDiff(), "fix(counters): add an offset")
			path, calls = loggedGit(t)
			out, code = fitness(t, pull, append([]string{path}, prEnv...), "--policy=external", "--checks="+strings.Join(largeDiffChecks[:2], ","))
			passesBatched(t, out, code, largeDiffChecks[:2], calls)
		}},
		{"0002.6.2 a Go check starts go only for its settings on a repo it passed", func(t *testing.T) {
			t.Parallel()
			module := map[string]string{"go.mod": "module m\n\ngo 1.21\n", "m_test.go": "package m\n\nimport \"testing\"\n\nfunc TestFine(t *testing.T) {}\n"}
			for check, sub := range map[string]string{"go-test": "test", "go-vet": "vet"} {
				r := acceptance.NewRerun(t, check, module)
				r.Fitness(t)
				before := r.Calls()
				out, code := r.Fitness(t)
				sees(t, out, code, 0, "All 1 checks passed")
				if started := strings.TrimPrefix(r.Calls(), before); r.Judged(sub) != 1 || !onlySettings(started) {
					t.Errorf("%s started go for more than its settings on a repo it passed:\n%s", check, started)
				}
			}
		}},
		{"0002.6.1 hundreds of docs start git few times", func(t *testing.T) {
			t.Parallel()
			repo := example(t, "happyRepo", proseRepo())
			path, calls := loggedGit(t)
			out, code := fitness(t, repo, []string{path}, "--policy=external", "--checks="+strings.Join(proseChecks, ","), "--all")
			t.Log("\n" + out)
			sees(t, out, code, 0, "All 5 checks passed")
			n := occurrences(calls, "\n")
			t.Logf("git started %d times", n)
			if n > maxProseGitCalls {
				t.Errorf("the prose checks started git %d times on %d files, want at most %d, none per file", n, 2*proseFiles, maxProseGitCalls)
			}
		}},
		{"0002.6.1 long branch needs one git log call", func(t *testing.T) {
			t.Parallel()
			repo, pr := longBranch(t)
			rp := standIn(t, map[string][]response{"gh": {pr, ghIssue(t, 11, planBody("- [x] Write the tests."), "Plan")}})
			defer func() {
				if rp.called("gh", "repo view") {
					t.Errorf("local-branch asked gh for the repo, which the PR answer names: %q", rp.calls("gh"))
				}
			}()
			gitPath, calls := loggedGit(t)
			gitDir, _, _ := strings.Cut(strings.TrimPrefix(gitPath, "PATH="), string(os.PathListSeparator))
			env := append([]string{"PATH=" + gitDir + string(os.PathListSeparator) + strings.TrimPrefix(rp.env[0], "PATH=")}, rp.env[1:]...)
			out, code := fitness(t, repo, env, "--policy=external", "--checks="+strings.Join(commitChecks, ","))
			sees(t, out, code, 0, "All 3 checks passed")
			// The fast total bounds the time. A long branch costs git log calls, one per
			// check at any length.
			if logs := gitLogCalls(t, calls); logs > len(commitChecks) {
				t.Errorf("the commit checks ran git log %d times on a branch of %d commits, want at most one each", logs, longBranchCommits)
			}
		}},
		{"0002.6.1 many package folders start git as often as one", func(t *testing.T) {
			t.Parallel()
			one, many := journeyGitCalls(t, 1), journeyGitCalls(t, manyPackages)
			if one == 0 || many != one {
				t.Errorf("the journey check started git %d times for %d package folders and %d times for one, want the same", many, manyPackages, one)
			}
		}},
		{"0002.6.1 large tree passes with few git calls", func(t *testing.T) {
			// Not parallel: a 50,000-file tree built beside other tests would time their disk load.
			repo := generatedTree(t, largeTree(), largeTreeFiles)
			write(t, repo, map[string]string{"dist/index.js": "export const built = true;\n"})
			path, calls := loggedGit(t)
			out, code := fitness(t, repo, []string{path}, "--all", "--policy=external", "--checks="+strings.Join(largeTreeChecks, ","))
			sees(t, out, code, 0, "All 2 checks passed")
			fewGitCalls(t, calls)
		}},
		{"0002.6.1 nested dist file fails by name", func(t *testing.T) {
			// Not parallel, like the "large tree passes with few git calls" case.
			repo := generatedTree(t, largeTree(), largeTreeFiles)
			write(t, repo, map[string]string{nestedDist: "export const built = true;\n"})
			git(t, repo, "add", "-f", nestedDist)
			git(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "build(tree): track a build")
			path, calls := loggedGit(t)
			out, code := fitness(t, repo, []string{path}, "--all", "--policy=external", "--checks="+largeTreeChecks[0])
			sees(t, out, code, 1, nestedDist)
			fewGitCalls(t, calls)
		}},
	})
}

// cspell:ignore zorbleflux trimpath

// catalogRows is the result row order: sorted repo-wide checks, then each
// sorted Go, Swift, Node and Java module's checks.
const catalogRows = `
adr-as-issue adr-checks
architecture-actors architecture-code architecture-components
architecture-containers architecture-contract architecture-journey
architecture-model-go architecture-model-java architecture-model-node architecture-model-swift
build-output-untracked changelog changelog-bullets changelog-updated
comment-structure commit-attribution cspell doc-template duplicate-code
epic-structure gitignore-why issue-checklist issue-link-once local-branch
markdown-filename-camel-case
markdown-filename-kebab-case markdown-links
markdown-no-bold-italic mermaid-callout-why mermaid-callouts
mermaid-diagram-prose mermaid-diagram-table-gap mermaid-legend
mermaid-level-bleed mermaid-syntax no-certain-characters no-contrastive-reframing no-fitness-front-matter
no-plans-dir open-questions plan-structure
plan-trailer pr-closes-issue pr-structure prose-budget read-repo-first readme-behavior
release-changelog repeated-string-literals requirements requirements-changed
semantic-commit swift-storybook-requirements text-readability toggle-owned-variants workflow-ref-exists workflow-reporting
workflow-scripts
go-complexity go-test go-vet gofmt
localized-text swiftlint
dependency-currency eslint no-eslint-disable node-version prettier
vitest-coverage-exclude vitest-coverage-full
checkstyle java-test java-version spotless`

// allPassed is the summary of a run where every installed check passed.
func allPassed() string {
	return fmt.Sprintf("All %d checks passed", len(strings.Fields(catalogRows)))
}

// passedOf is the summary count of a run where all but notPassed installed
// checks passed.
func passedOf(notPassed int) string {
	n := len(strings.Fields(catalogRows))
	return fmt.Sprintf("%d of %d checks passed", n-notPassed, n)
}

// rowCells returns the check cell of each results-table row, top to bottom.
func rowCells(out string) []string {
	var cells []string
	for _, line := range strings.Split(out, "\n") {
		if m := resultRow.FindStringSubmatch(line); m != nil {
			cells = append(cells, m[1])
		}
	}
	return cells
}

// unknownWord is a word no dictionary holds, built so cspell never reads it here.
var unknownWord = strings.Repeat("q", 3) + "xw" + strings.Repeat("v", 3)

// lockedChecks are the file-reading checks, each paired with one readable file
// it must still judge and one it cannot read.
var lockedChecks = []struct {
	check, finding, locked string
	files                  map[string]string
}{
	{"no-eslint-disable", "src/open.ts:1: eslint-disable", "src/locked.ts", map[string]string{
		"src/open.ts": "/* eslint-disable */\n", "src/locked.ts": "export const a = 1;\n"}},
	{"repeated-string-literals", "shared-literal-value", "src/locked.ts", map[string]string{
		"src/a.ts":      "export const a = 'shared-literal-value';\nexport const b = 'shared-literal-value';\n",
		"src/b.ts":      "export const c = 'shared-literal-value';\n",
		"src/locked.ts": "export const d = 1;\n"}},
	{"cspell", "Unknown word (" + unknownWord + ")", "locked.txt", map[string]string{
		"open.txt": unknownWord + "\n", "locked.txt": "hello\n"}},
	{"prose-budget", "docs/open.md", "docs/locked.md", map[string]string{
		"docs/open.md":   "# Open\n\n" + strings.Repeat("This sentence has some words in it. ", 40) + "\n",
		"docs/locked.md": "# Locked\n\nShort.\n"}},
	{"text-readability", "docs/open.md", "docs/locked.md", map[string]string{
		"docs/open.md":   "# Open\n\n" + strings.Repeat("Notwithstanding interdepartmental organizational responsibilities institutional administrators characteristically misunderstand straightforwardly communicated recommendations notwithstanding counterrevolutionary disproportionately uncharacteristically incomprehensible institutionalization. ", 10) + "\n",
		"docs/locked.md": "# Locked\n\nShort.\n"}},
	{"go-complexity", "open.go", "locked.go", map[string]string{
		"go.mod":    "module example.com/m\n\ngo 1.22\n",
		"open.go":   "package m\n\nfunc Open(a int) int {\n\tif a > 1 {\n\t\treturn 1\n\t}\n\tif a > 2 {\n\t\treturn 2\n\t}\n\tif a > 3 {\n\t\treturn 3\n\t}\n\tif a > 4 {\n\t\treturn 4\n\t}\n\tif a > 5 {\n\t\treturn 5\n\t}\n\tif a > 6 {\n\t\treturn 6\n\t}\n\treturn 0\n}\n",
		"locked.go": "package m\n"}},
}

// noFitnessFront writes files over happyRepo and runs
// `fitness no-fitness-front-matter` there.
func noFitnessFront(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return fitness(t, example(t, "happyRepo", files), nil, "no-fitness-front-matter")
}

// frontFix is what the check prints after each file that holds a key.
const frontFix = ": front matter holds fitnessFunctions or relatedConfigurations, which no check reads; run `fitness strip-front-matter`"

// byteOrderMark is the UTF-8 BOM some editors put before a file's first line.
const byteOrderMark = string(rune(0xFEFF))

// fitnessBlock is a plain block holding both fitness keys.
const fitnessBlock = "---\nfitnessFunctions:\n  - prose-budget\nrelatedConfigurations: ['../.fitnessrc.json']\n---\n\n"

// flagged asserts out names each file once with the fix.
func flagged(t *testing.T, out string, files ...string) {
	t.Helper()
	for _, f := range files {
		if n := strings.Count(read(out), read(f+frontFix)); n != 1 {
			t.Errorf("%s is named %d times, want once:\n%s", f, n, out)
		}
	}
}

// largeDiffFiles is how many product files the large diff edits, so with its
// test, doc and changelog entry it changes 266 files.
const largeDiffFiles = 263

// largeDiffChecks are the checks a large staged diff must keep fast.
var largeDiffChecks = []string{"requirements-changed", "requirements", "changelog-updated"}

// counter is product file i of the large diff, returning i plus step.
func counter(i int, step string) string {
	return fmt.Sprintf("package counters\n\n// Counter%03d returns its number.\nfunc Counter%03d() int {\n\treturn %d%s\n}\n", i, i, i, step)
}

// counters lists the large diff's product files, each returning its number
// plus step.
func counters(step string) map[string]string {
	files := map[string]string{}
	for i := range largeDiffFiles {
		files[fmt.Sprintf("counters/counter%03d.go", i)] = counter(i, step)
	}
	return files
}

// largeDiff is every counter's code changed, with goRepo's test, doc and a
// changelog entry that names the change.
func largeDiff() map[string]string {
	return with(counters(" + 1 // counter offset"), map[string]string{
		"adder_test.go": edited(goRepo()["adder_test.go"]),
		pairedDoc:       reworded(goRepo()[pairedDoc]),
		"changelog/2026-11-08-1400-counter-offset.md": bareEntryText("2026.11.08.1400", "Fix: every counter will return its number plus an offset, by hand."),
	})
}

// manyPackages is enough package folders to show a git call made for each.
const manyPackages = 24

// journeyGitCalls counts the times git starts while the journey check
// passes a full scan of a monorepo of n package folders.
func journeyGitCalls(t *testing.T, n int) int {
	t.Helper()
	repo := example(t, "happyRepo", acceptance.AjPackages(n))
	path, calls := loggedGit(t)
	out, code := fitness(t, repo, []string{path}, "--all", "--policy=external", "--checks=architecture-journey")
	sees(t, out, code, 0, "All 1 checks passed")
	return occurrences(calls, "\n")
}

// maxLargeDiffGitCalls bounds the git calls of a whole run on the large diff,
// runner included, far below one per changed file.
const maxLargeDiffGitCalls = 40

// passesBatched asserts checks passed the large diff, and the run started git
// a few times in all, not once per file.
func passesBatched(t *testing.T, out string, code int, checks []string, calls string) {
	t.Helper()
	sees(t, out, code, 0, fmt.Sprintf("All %d checks passed", len(checks)))
	n := occurrences(calls, "\n")
	t.Logf("git started %d times", n)
	if n == 0 || n > maxLargeDiffGitCalls {
		t.Errorf("the run started git %d times on a %d-file diff, want 1 to %d, none per file", n, len(largeDiff()), maxLargeDiffGitCalls)
	}
}

// proseChecks are the checks that read every doc and comment.
var proseChecks = []string{"text-readability", "prose-budget", "cspell", "mermaid-callouts", "repeated-string-literals"}

// proseFiles is how many docs, and how many commented Go files, proseRepo
// holds.
const proseFiles = 150

// maxProseGitCalls bounds the git calls of the whole run, runner included,
// far below one per file; a run makes about seven.
const maxProseGitCalls = 20

// proseRepo is goRepo with proseFiles short docs and as many commented Go
// files, each with its own string literal.
func proseRepo() map[string]string {
	files := goRepo()
	for i := range proseFiles {
		files[fmt.Sprintf("docs/notes/note%03d.md", i)] = fmt.Sprintf("# Note %d\n\nThis note keeps the plan for the garden. We water the plants each morning.\n", i)
		files[fmt.Sprintf("garden/plant%03d.go", i)] = fmt.Sprintf("package garden\n\n// Plant%03d names one plant in the garden.\nconst Plant%03d = \"plant %d\"\n", i, i, i)
	}
	return files
}

// longBranchCommits is how many commits longBranch adds to the branch.
const longBranchCommits = 1000

// commitChecks are the checks that read a branch's commits.
var commitChecks = []string{"commit-attribution", "semantic-commit", "local-branch"}

// longBranch is branchRepo with longBranchCommits commits that one
// fast-import call writes, each with a conventional subject and AI trailers.
// Its open PR is based before them and names its base repo, as GitHub does.
func longBranch(t *testing.T) (string, response) {
	t.Helper()
	repo := branchRepo(t, nil)
	pr := branchAnswer(t, repo, "test(app): add one file", prClosing(11))
	var answer map[string]any
	mustDo(t, json.Unmarshal([]byte(pr.Stdout), &answer))
	answer["repo"] = exampleRepo
	data, err := json.Marshal(answer)
	mustDo(t, err)
	pr.Stdout = string(data) + "\n"
	var stream strings.Builder
	for i := range longBranchCommits {
		msg := fmt.Sprintf("test(app): add step %d\n\nAI-Tools: Claude Code\nAI-Models: Claude\n", i)
		fmt.Fprintf(&stream, "commit refs/heads/work\ncommitter t <t@t> %d +0000\ndata %d\n%s\n", 1700000000+i, len(msg), msg)
		if i == 0 {
			stream.WriteString("from refs/remotes/origin/main\n\n")
		}
	}
	gitInput(t, repo, stream.String(), "fast-import", "--quiet")
	return repo, pr
}

// gitLogCalls counts the git log calls loggedGit kept. None fails the test,
// since then nothing read the branch.
func gitLogCalls(t *testing.T, calls string) int {
	t.Helper()
	raw, _ := os.ReadFile(calls)
	n := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if slices.Contains(strings.Fields(line), "log") {
			n++
		}
	}
	if n == 0 {
		t.Fatalf("no check ran git log through the logged git:\n%s", raw)
	}
	return n
}

// largeTreeFiles is how many generated files the large tree adds beside a
// Java project and a components view.
const largeTreeFiles = 50000

// largeTreeChecks are the repo-state checks a large tree must keep fast.
var largeTreeChecks = []string{"build-output-untracked", "architecture-components"}

// nestedDist is a build output file deep in the large tree.
const nestedDist = "tree/0049/dist/app.js"

// largeTree is aoFixture with a Java project, a TypeScript source the store
// owns and an ignored dist folder.
func largeTree() map[string]string {
	return with(aoFixture(), map[string]string{
		"pom.xml":            javaPom(""),
		".gitignore":         "dist/\n",
		"src/store/index.ts": "import { save } from './save';\n\nexport const ready = save;\n",
		"src/store/save.ts":  "export const save = true;\n",
	})
}

// maxLargeTreeGitCalls bounds the git calls of a whole run on the large tree,
// runner included, far below one per tracked file.
const maxLargeTreeGitCalls = 20

// fewGitCalls asserts the run started git a few times in all, with one
// `git ls-files` for build-output-untracked, not one per file.
func fewGitCalls(t *testing.T, calls string) {
	t.Helper()
	n := occurrences(calls, "\n")
	t.Logf("git started %d times", n)
	if n == 0 || n > maxLargeTreeGitCalls {
		t.Errorf("the run started git %d times on %d tracked files, want 1 to %d, none per file", n, largeTreeFiles, maxLargeTreeGitCalls)
	}
}

// describedChecks holds each check program's --describe metadata, built once.
var describedChecks = sync.OnceValues(func() (map[string]checkkit.Describe, error) {
	lines, err := describeLines()
	all := map[string]checkkit.Describe{}
	for name, line := range lines {
		var d checkkit.Describe
		if err == nil {
			err = json.Unmarshal(line, &d)
		}
		all[strings.TrimPrefix(name, checkkit.BinPrefix)] = d
	}
	return all, err
})

// describeLines holds the line each check program prints for --describe,
// by program name, from one build of every check.
var describeLines = sync.OnceValues(func() (map[string][]byte, error) {
	dir, err := builtChecks()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	lines := map[string][]byte{}
	var errs []error
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), checkkit.BinPrefix) {
			continue
		}
		wg.Go(func() {
			out, err := exec.Command(filepath.Join(dir, e.Name()), "--describe").Output()
			mu.Lock()
			defer mu.Unlock()
			lines[e.Name()] = out
			if err != nil {
				errs = append(errs, fmt.Errorf("%s --describe: %w", e.Name(), err))
			}
		})
	}
	wg.Wait()
	return lines, errors.Join(errs...)
})

// pruneGone removes each program in dir whose check folder is gone, so no
// stale program is described as a check.
func pruneGone(dir string) error {
	kept, err := filepath.Glob(filepath.Join(dir, checkkit.BinPrefix+"*"))
	for _, program := range kept {
		if _, statErr := os.Stat(filepath.Join("..", "cmd", filepath.Base(program))); errors.Is(statErr, fs.ErrNotExist) {
			err = errors.Join(err, os.Remove(program))
		}
	}
	return err
}

// builtChecks builds every check program once, into a kept folder, and
// returns that folder.
var builtChecks = sync.OnceValues(func() (string, error) {
	dir, err := keptDir("checks")
	if err != nil {
		return "", err
	}
	if err := pruneGone(dir); err != nil {
		return "", err
	}
	// Stripped programs describe themselves the same and take less room.
	build := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", dir+string(filepath.Separator), "./cmd/...")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		return "", errors.New("go build ./cmd/...: " + string(out))
	}
	return dir, nil
})

// patternsOf returns check's compiled patterns, failing the test when it
// is missing or its patterns do not compile.
func patternsOf(t *testing.T, check string) checkkit.Patterns {
	t.Helper()
	all, err := describedChecks()
	mustDo(t, err)
	d, ok := all[check]
	if !ok {
		t.Fatalf("no check program describes %s", check)
	}
	p, err := checkkit.PatternsOf(d)
	mustDo(t, err)
	return p
}

// patternReaches asserts whether check's patterns reach path.
func patternReaches(t *testing.T, check, path string, want bool) {
	t.Helper()
	if got := patternsOf(t, check).Matches(path); got != want {
		t.Errorf("%s reaches %s = %v, want %v", check, path, got, want)
	}
}

// patternsExit pipes line to the describe-patterns program and returns
// what it printed and its exit code.
func patternsExit(t *testing.T, program, line string) (string, int) {
	t.Helper()
	return execute(t, func() *exec.Cmd {
		cmd := exec.Command(program, "fitness-check-x-v1.0.0")
		cmd.Stdin = strings.NewReader(line)
		return cmd
	})
}

func Test0002_8(t *testing.T) {
	t.Parallel()
	files := architectedRepo()
	head, _, found := strings.Cut(files[acDoc], "1. Starts")
	if !found {
		t.Fatalf("the fixture doc no longer opens its acceptance with 1. Starts:\n%s", files[acDoc])
	}
	// A chained bullet acceptance whose second step the journey cites.
	files[acDoc] = head + "- 0001.1\n  - Given User opens the app\n    1. When it starts\n       - Then it opens\n    2. When it opens\n       - Then it shows the record\n"
	files["src/store/store_test.go"] = acceptance.CaseFile("store", "Test0001_1", "0001.1.1 starts", "0001.1.2 opens")
	files[acJourney] = strings.Replace(files[acJourney], "Opens it, `0001.1`.", "Opens it, `0001.1.2`.", 1)
	out, code := fitness(t, example(t, "happyRepo", files), nil)
	sees(t, out, code, 1, acDoc+":15: this is the bullet acceptance form")
	if failed := failedChecks(out); !slices.Equal(failed, []string{"requirements"}) {
		t.Errorf("only requirements may fail a bullet doc, got %v:\n%s", failed, out)
	}
}

// onlySettings reports whether every go call in calls, one a line, is a
// `go env`, and there is one at least.
func onlySettings(calls string) bool {
	lines := strings.Split(strings.TrimSpace(calls), "\n")
	return calls != "" && !slices.ContainsFunc(lines, func(line string) bool { return !strings.HasPrefix(line, "env ") })
}

// failedChecks returns the check cell of each failed results-table row.
func failedChecks(out string) []string {
	var failed []string
	for _, line := range strings.Split(out, "\n") {
		if m := resultRow.FindStringSubmatch(line); m != nil && m[2] == "failed" {
			failed = append(failed, m[1])
		}
	}
	return failed
}
