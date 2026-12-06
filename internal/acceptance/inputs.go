package acceptance

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// buildInputs prints each file a build of the module's own packages reads,
// one a line. These are the sources, embedded files and tests, each package
// after its module's go.mod.
const buildInputs = `{{if .Module}}{{if .Module.Main}}{{$d := .Dir}}{{.Module.GoMod}}{{"\n"}}` +
	`{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .CgoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}` +
	`{{range .EmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}` +
	`{{range .XTestGoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .TestEmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}` +
	`{{range .XTestEmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}`

// ReadBuildInputs opens each file a build of patterns in dir reads, so an
// edit to one runs the test again. A `go build` a test
// starts reads them out of that cache's sight.
func ReadBuildInputs(dir string, patterns ...string) error {
	list := exec.Command("go", append([]string{"list", "-deps", "-f", buildInputs}, patterns...)...)
	list.Dir = dir
	out, err := list.Output()
	if err != nil {
		return fmt.Errorf("go list %s: %w", strings.Join(patterns, " "), err)
	}
	files := strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' })
	if len(files) == 0 {
		return fmt.Errorf("go list %s found no file of this module", strings.Join(patterns, " "))
	}
	// The first line is a go.mod, and go.sum beside it pins every other module.
	return ReadFiles(append(files, filepath.Join(filepath.Dir(files[0]), "go.sum"))...)
}

// ReadFiles opens each file in this test process, so go test's cache keys
// what it holds.
func ReadFiles(paths ...string) error {
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}
