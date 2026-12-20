package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The labels that open each line a build prints.
const (
	debugLabel   = "Debug build"
	releaseLabel = "Release build"
)

// maxErrors caps the error lines one build reports. The first errors fit the
// block message an agent reads, and the rest are one command away.
const maxErrors = 10

// build is one command the check runs.
type build struct {
	// label opens each line the build reports, such as Debug build.
	label string
	// dir is the folder it runs in, relative to the repo root.
	dir string
	// argv is the program and its arguments; nil runs shell through sh -c.
	argv []string
	// shell is the command a repo set in .fitnessrc.json.
	shell string
	// missing says why the build cannot run here, or "" when it can.
	missing string
	// retry runs instead when the build fails printing retryOn.
	retry   *build
	retryOn string
	// chained plans the builds that run once this one passes, such as the
	// Xcode build of a project XcodeGen generates.
	chained func() []build
	// once runs the build at most once a run, such as a project generation
	// the Debug and Release builds share.
	once bool
}

// command is the build as a person types it.
func (b build) command() string {
	if b.argv == nil {
		return b.shell
	}
	return strings.Join(b.argv, " ")
}

// labeled is builds, each labeled label.
func labeled(label string, builds []build) []build {
	for i := range builds {
		builds[i].label = label
	}
	return builds
}

// configured is the build a repo set, or nil when it set none.
func configured(shell string) []build {
	if strings.TrimSpace(shell) == "" {
		return nil
	}
	return []build{{dir: ".", shell: shell}}
}

// debugBuilds are the repo's Debug builds: its own command, else each
// folder's own build, else each language's default there. The commit hook
// leaves Xcode projects to the push hook.
func debugBuilds(root, shell string, folders []string, commit bool) []build {
	if b := configured(shell); b != nil {
		return b
	}
	return eachFolder(folders, func(dir string) []build {
		if own := folderBuild(root, dir); own != nil {
			return own
		}
		return slices.Concat(goBuild(root, dir), tscBuild(root, dir), swiftBuild(root, dir, "Debug", commit), javaBuild(root, dir))
	})
}

// folderBuild is the build a folder names itself: its package.json's
// typecheck or build script, else its makefile's build target.
func folderBuild(root, dir string) []build {
	if b := scriptBuild(root, dir); b != nil {
		return b
	}
	return makeBuild(root, dir)
}

// releaseBuilds are the repo's Release builds: its own command, else each
// Swift default in each package root. Go and Java build one way, and a
// Node build script writes its output into the tree, so none has a default.
func releaseBuilds(root, shell string, folders []string) []build {
	if b := configured(shell); b != nil {
		return b
	}
	return eachFolder(folders, func(dir string) []build {
		return swiftBuild(root, dir, "Release", false)
	})
}

// eachFolder gathers the builds of each folder.
func eachFolder(folders []string, builds func(dir string) []build) []build {
	var out []build
	for _, dir := range folders {
		out = append(out, builds(dir)...)
	}
	return out
}

// exists reports whether rel names a file or folder in dir under root.
func exists(root, dir, rel string) bool {
	_, err := os.Stat(filepath.Join(root, dir, rel))
	return err == nil
}

// tool is argv when its program is installed, or a build saying it is not.
func tool(dir string, argv ...string) build {
	b := build{dir: dir, argv: argv}
	if _, err := exec.LookPath(argv[0]); err != nil {
		b.missing = argv[0] + " is not installed"
	}
	return b
}

// goBuild builds a Go module and discards its programs, since `go build`
// writes a module's one program into the module otherwise.
func goBuild(root, dir string) []build {
	if !exists(root, dir, "go.mod") {
		return nil
	}
	return []build{tool(dir, "go", "build", "-o", os.DevNull, "./...")}
}

// tscBuild type-checks a TypeScript project with the tsc its packages
// install, in its folder or, hoisted by a workspace, in one above it.
func tscBuild(root, dir string) []build {
	if !exists(root, dir, "tsconfig.json") {
		return nil
	}
	tsc := filepath.Join("node_modules", ".bin", "tsc")
	b := build{dir: dir, argv: []string{tsc, "--noEmit"}}
	if at := upward(root, dir, tsc); at == "" {
		b.missing = "tsc is not installed; run " + packageManager(root, dir) + " install"
	} else if up, err := filepath.Rel(dir, at); err == nil {
		b.argv[0] = filepath.Join(up, tsc)
	}
	return []build{b}
}

// upward is dir or the nearest folder above it in the repo that holds rel,
// or "" when none does.
func upward(root, dir, rel string) string {
	for ; ; dir = filepath.Dir(dir) {
		if exists(root, dir, rel) {
			return dir
		}
		if dir == "." {
			return ""
		}
	}
}

// runner runs builds, each step that need run once a run only once.
type runner struct {
	root string
	// ran holds whether each step that ran this run passed, by folder and
	// command.
	ran map[string]bool
	// limit caps each build, or is 0 for none.
	limit time.Duration
}

// runBuilds runs each build within limit and fails on the first errors each
// prints.
func runBuilds(root string, builds []build, limit time.Duration) (verdict, error) {
	return (&runner{root: root, ran: map[string]bool{}, limit: limit}).runAll(builds)
}

// runAll runs each build in turn.
func (r *runner) runAll(builds []build) (verdict, error) {
	var v verdict
	for _, b := range builds {
		one, err := r.runOne(b)
		if err != nil {
			return verdict{}, err
		}
		v.add(one)
	}
	return v, nil
}

// runOne runs b, and the builds it chains once it passes, or notes why it
// cannot run here.
func (r *runner) runOne(b build) (verdict, error) {
	if b.missing != "" {
		return verdict{notes: []string{fmt.Sprintf("%s did not run (%s): %s", b.label, b.missing, b.command())}}, nil
	}
	v, passed, err := r.runStep(b)
	if err != nil || !passed || b.chained == nil {
		return v, err
	}
	next, err := r.runAll(labeled(b.label, b.chained()))
	v.add(next)
	return v, err
}

// runStep runs b itself, unless it need run once and ran already, and
// reports whether it passed.
func (r *runner) runStep(b build) (verdict, bool, error) {
	key := b.dir + "\x00" + b.command()
	if passed, ran := r.ran[key]; b.once && ran {
		return verdict{}, passed, nil
	}
	errs, err := runBuild(r.root, b, deadline(r.limit))
	if errors.Is(err, errOverLimit) {
		return verdict{notes: []string{overLimitNote(b, r.limit)}}, false, nil
	}
	r.ran[key] = err == nil && len(errs) == 0
	return verdict{errs: errs, judged: 1}, r.ran[key], err
}

// runBuild runs b by end, when it is set, and returns the lines that report
// its errors. Its retry runs instead when its output calls for one.
func runBuild(root string, b build, end time.Time) ([]string, error) {
	out, err := execute(root, b, end)
	if err != nil {
		return nil, err
	}
	if out.Code == 0 {
		return nil, nil
	}
	if b.retry != nil && strings.Contains(out.Stdout, b.retryOn) {
		retry := *b.retry
		retry.label = b.label
		return runBuild(root, retry, end)
	}
	return firstErrors(out.Stdout, b.prefix(), b.command()), nil
}

// cmd is the process that runs b in its folder. A relative program, such as
// the tsc packages install, resolves there.
func (b build) cmd(ctx context.Context, root string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "sh", "-c", b.shell)
	if b.argv != nil {
		cmd = exec.CommandContext(ctx, b.argv[0], b.argv[1:]...)
	}
	cmd.Dir = filepath.Join(root, b.dir)
	return cmd
}

// prefix opens each line b reports with its label, and its folder when that
// is not the repo root.
func (b build) prefix() string {
	if b.dir == "." {
		return b.label + ": "
	}
	return b.label + ": " + b.dir + ": "
}
