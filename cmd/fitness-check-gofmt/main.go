package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang/toolchain"
	"github.com/may-journal/fitness-runner/go/pkg/par"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// batch caps the files passed to one gofmt run, keeping argv well under the
// OS limit.
const batch = 200

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:    "gofmt",
			Scope:   checkkit.ScopeFiles,
			Files:   match.Exts(golang.Ext),
			Exclude: match.Dir("testdata", "vendor"),
		},
		Run: run,
	})
}

func run(root string, _ []string) (checkkit.Result, error) {
	files := goFiles(root)
	if len(files) == 0 {
		return checkkit.Pass(0), nil
	}
	bin, err := exec.LookPath("gofmt")
	if err != nil {
		return checkkit.Result{}, toolchain.Missing()
	}
	batches := slices.Collect(slices.Chunk(files, batch))
	// The batches run side by side, and their findings keep the order of the files.
	found, err := par.MapErr(context.Background(), len(batches), 0, func(_ context.Context, i int) ([]checkkit.Finding, error) {
		return unformatted(root, bin, batches[i])
	})
	if err != nil {
		return checkkit.Result{}, err
	}
	return checkkit.Found(len(files), errorLine, slices.Concat(found...)...), nil
}

// rule names what gofmt enforces: Go files stay as gofmt writes them.
const rule = "gofmt-formatted"

// message says what is wrong with a file gofmt would change.
const message = "not gofmt-formatted"

// fixCommand is the command that formats a file, given its path.
const fixCommand = "gofmt -w "

// syntaxRule names a file gofmt cannot parse, so it cannot format it.
const syntaxRule = "go-syntax"

// syntaxError matches the line gofmt prints on stderr for a file it cannot
// parse: path:line:column: message.
var syntaxError = regexp.MustCompile(`^(.+\.go):(\d+):(\d+): (.+)$`)

// errorLine renders a finding as `path: not gofmt-formatted (run: gofmt -w
// path)`, or a syntax error as `path:line:column: message`.
func errorLine(f checkkit.Finding) string {
	if f.Rule == syntaxRule {
		return fmt.Sprintf("%s:%d:%d: %s", f.File, f.Line, f.Column, f.Message)
	}
	return f.File + ": " + f.Message + " (run: " + f.Fix + ")"
}

// goFiles returns the repo's own in-scope .go files, leaving out fixtures.
func goFiles(root string) []string {
	var files []string
	for _, f := range walkfs.InScope(walkfs.FilesByExt(root, golang.Ext)) {
		if !toolchain.Fixture(f) {
			files = append(files, f)
		}
	}
	return files
}

// unformatted runs gofmt -l over files and turns each listed path or syntax
// error into a finding. A run
// that could not start, was killed, or failed with neither is an internal
// error, as gofmt judged nothing.
func unformatted(root, bin string, files []string) ([]checkkit.Finding, error) {
	cmd := exec.Command(bin, append([]string{"-l"}, files...)...)
	cmd.Dir = root
	cmd.Env = toolchain.CleanEnv(os.Environ())
	o := checkkit.Exec(cmd)
	if err := o.EnvErr("gofmt"); err != nil {
		return nil, err
	}
	found := append(listed(o.Stdout), syntaxErrors(o.Stderr)...)
	if o.Code != 0 && len(found) == 0 {
		return nil, checkkit.NoVerdict("gofmt -l", o.Code, o.Stderr+"\n"+o.Stdout)
	}
	return found, nil
}

// listed turns each path gofmt -l printed into an unformatted finding.
func listed(stdout string) []checkkit.Finding {
	var found []checkkit.Finding
	for _, l := range toolchain.Lines(stdout) {
		found = append(found, findings.OnFile(l, "gofmt -l lists files and gives no line", findings.Problem{Rule: rule, Message: message, Fix: fixCommand + l}))
	}
	return found
}

// syntaxErrors turns each parse error gofmt printed on stderr into a
// finding at its file, line and column.
func syntaxErrors(stderr string) []checkkit.Finding {
	var found []checkkit.Finding
	for _, l := range toolchain.Lines(stderr) {
		if m := syntaxError.FindStringSubmatch(l); m != nil {
			line, _ := strconv.Atoi(m[2])
			col, _ := strconv.Atoi(m[3])
			found = append(found, findings.At(m[1], line, findings.Problem{Column: col, Rule: syntaxRule, Message: m[4]}))
		}
	}
	return found
}
