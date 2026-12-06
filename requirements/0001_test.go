package requirements

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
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
		{"engine-free go dependencies for every check", func(t *testing.T) {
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
