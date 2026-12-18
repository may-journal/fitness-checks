package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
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
// language's default in each package root.
func debugBuilds(root, shell string) []build {
	if b := configured(shell); b != nil {
		return b
	}
	return eachRoot(root, func(dir string) []build {
		return slices.Concat(goBuild(root, dir), tscBuild(root, dir), swiftBuild(root, dir, "Debug"))
	})
}

// releaseBuilds are the repo's Release builds: its own command, else each
// language's default in each package root. Go builds one way, so it has none.
func releaseBuilds(root, shell string) []build {
	if b := configured(shell); b != nil {
		return b
	}
	return eachRoot(root, func(dir string) []build {
		return slices.Concat(npmBuild(root, dir), swiftBuild(root, dir, "Release"))
	})
}

// eachRoot gathers the builds of each package root the run names.
func eachRoot(root string, builds func(dir string) []build) []build {
	var out []build
	for _, dir := range checkkit.PackageRoots() {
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

// goBuild builds a Go module.
func goBuild(root, dir string) []build {
	if !exists(root, dir, "go.mod") {
		return nil
	}
	return []build{tool(dir, "go", "build", "./...")}
}

// tscBuild type-checks a TypeScript project with the tsc its packages install.
func tscBuild(root, dir string) []build {
	if !exists(root, dir, "tsconfig.json") {
		return nil
	}
	tsc := filepath.Join("node_modules", ".bin", "tsc")
	b := build{dir: dir, argv: []string{tsc, "--noEmit"}}
	if !exists(root, dir, tsc) {
		b.missing = "tsc is not installed; run npm install"
	}
	return []build{b}
}

// npmBuild runs a Node package's build script, when it has one.
func npmBuild(root, dir string) []build {
	raw, err := os.ReadFile(filepath.Join(root, dir, "package.json"))
	if err != nil {
		return nil
	}
	var manifest struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(raw, &manifest) != nil || manifest.Scripts["build"] == "" {
		return nil
	}
	return []build{tool(dir, "npm", "run", "build")}
}

// runBuilds runs each build and fails on the first errors each prints.
func runBuilds(root string, builds []build) (verdict, error) {
	var v verdict
	for _, b := range builds {
		if b.missing != "" {
			v.notes = append(v.notes, fmt.Sprintf("%s did not run (%s): %s", b.label, b.missing, b.command()))
			continue
		}
		errs, err := runBuild(root, b)
		if err != nil {
			return verdict{}, err
		}
		v.errs = append(v.errs, errs...)
		v.judged++
	}
	return v, nil
}

// runBuild runs b and returns the lines that report its errors. A relative
// program, such as the tsc packages install, resolves in b's folder.
func runBuild(root string, b build) ([]string, error) {
	cmd := exec.Command("sh", "-c", b.shell)
	if b.argv != nil {
		cmd = exec.Command(b.argv[0], b.argv[1:]...)
	}
	cmd.Dir = filepath.Join(root, b.dir)
	out := checkkit.ExecCombined(cmd)
	if err := out.EnvErr(b.command()); err != nil {
		return nil, err
	}
	if out.Code == 0 {
		return nil, nil
	}
	return firstErrors(out.Stdout, b.prefix(), b.command()), nil
}

// prefix opens each line b reports with its label, and its folder when that
// is not the repo root.
func (b build) prefix() string {
	if b.dir == "." {
		return b.label + ": "
	}
	return b.label + ": " + b.dir + ": "
}
