// cspell:ignore testlogfile

package requirements

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func Test0015_3(t *testing.T) {
	t.Parallel()
	read := checkoutPaths(t, scriptTestLog(t))
	runCases(t, []edgeCase{
		{"0015.3.1 the script tests read no doc, so they stay cached", func(t *testing.T) {
			t.Parallel()
			embedded := moduleFiles(t, "EmbedFiles")
			for _, rel := range read {
				if docRead(rel, embedded) {
					t.Errorf("the script tests read %s, so an edit to it runs them again", rel)
				}
			}
		}},
		{"0015.3.2 the script tests read each script and Go file they start", func(t *testing.T) {
			t.Parallel()
			for _, rel := range unread(read, startedFiles(t)) {
				t.Errorf("the script tests start %s unread, so an edit to it keeps a stale pass", rel)
			}
		}},
	})
}

// startedFiles lists, from the checkout's top folder, each script the tests
// start and each Go file a build of what they start reads.
func startedFiles(t *testing.T) []string {
	t.Helper()
	scripts, err := filepath.Glob(filepath.Join(root, "scripts", "*.sh"))
	mustDo(t, err)
	files := slices.Collect(maps.Keys(moduleFiles(t, "GoFiles")))
	for _, script := range scripts {
		files = append(files, filepath.ToSlash(strings.TrimPrefix(script, root+"/")))
	}
	return files
}

// unread lists each of want that read leaves out.
func unread(read, want []string) []string {
	return slices.DeleteFunc(slices.Clone(want), func(rel string) bool {
		return slices.Contains(read, rel)
	})
}

// scriptTestLog builds this package's tests and runs the index cases, which
// open every input the cases share. It returns go test's log of that run.
func scriptTestLog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	program, log := filepath.Join(dir, "scripts.test"), filepath.Join(dir, "reads.log")
	if out, err := exec.Command("go", "test", "-c", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("go test -c: %v\n%s", err, out)
	}
	if out, err := exec.Command(program, "-test.run", "^Test0001_6$", "-test.testlogfile", log).CombinedOutput(); err != nil {
		t.Fatalf("the index cases failed: %v\n%s", err, out)
	}
	text, err := os.ReadFile(log)
	mustDo(t, err)
	return string(text)
}

// checkoutPaths lists, from the checkout's top folder, each path inside the
// checkout that the log opens or reads the details of.
func checkoutPaths(t *testing.T, log string) []string {
	t.Helper()
	top, err := filepath.Abs(root)
	mustDo(t, err)
	here, err := os.Getwd()
	mustDo(t, err)
	var paths []string
	for line := range strings.Lines(log) {
		if rel, ok := inside(top, resolved(here, readPath(line))); ok {
			paths = append(paths, rel)
		}
	}
	if len(paths) == 0 {
		t.Fatal("the log names no path in the checkout, so it proves nothing")
	}
	return paths
}

// readPath is the path a log line opens or reads the details of, or "".
func readPath(line string) string {
	op, path, _ := strings.Cut(strings.TrimSpace(line), " ")
	if op != "open" && op != "stat" {
		return ""
	}
	return path
}

// resolved is path from the folder here when it is relative.
func resolved(here, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(here, path)
}

// inside is path from top with forward slashes, and false outside top.
func inside(top, path string) (string, bool) {
	rel, err := filepath.Rel(top, path)
	return filepath.ToSlash(rel), err == nil && !strings.HasPrefix(rel, "..")
}

// moduleFiles lists each file of a go list field, such as GoFiles, that a
// build of a check program or script reads. Each path starts at the
// checkout's top folder.
func moduleFiles(t *testing.T, field string) map[string]bool {
	t.Helper()
	list := exec.Command("go", "list", "-deps", "-f", `{{if .Module}}{{if .Module.Main}}{{$d := .Dir}}{{range .`+field+`}}{{$d}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}`, "../cmd/...", "./...")
	list.Dir = scriptsDir
	out, err := list.Output()
	mustDo(t, err)
	top, err := filepath.Abs(root)
	mustDo(t, err)
	files := map[string]bool{}
	for _, file := range strings.Fields(string(out)) {
		rel, _ := inside(top, file)
		files[rel] = true
	}
	if len(files) == 0 {
		t.Fatalf("go list names no %s, so the check proves nothing", field)
	}
	return files
}

// docRead reports whether rel is a doc no program embeds, or the top
// folder, whose listing holds the top docs.
func docRead(rel string, embedded map[string]bool) bool {
	return rel == "." || strings.HasSuffix(rel, ".md") && !embedded[rel]
}
