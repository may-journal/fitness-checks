// cspell:ignore GNUmakefile

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// makeBuild runs `make build` when the makefile make reads in the folder
// defines a build target, or is nil when it does not.
func makeBuild(root, dir string) []build {
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		raw, err := os.ReadFile(filepath.Join(root, dir, name))
		if err != nil {
			continue
		}
		if !definesBuild(string(raw)) {
			return nil
		}
		return []build{tool(dir, "make", "build")}
	}
	return nil
}

// definesBuild reports whether a rule line of makefile names the build
// target. Reading the file beats `make -n build`, which calls a build
// folder up to date and runs each $(shell) the file holds.
func definesBuild(makefile string) bool {
	for _, line := range strings.Split(makefile, "\n") {
		if slices.Contains(ruleTargets(line), "build") {
			return true
		}
	}
	return false
}

// ruleTargets is the targets a rule line names. A recipe, special target,
// variable or comment names none.
func ruleTargets(line string) []string {
	targets, rest, ok := strings.Cut(line, ":")
	if !ok || strings.HasPrefix(rest, "=") || strings.ContainsAny(targets, "=#$") || strings.IndexAny(line, "\t.") == 0 {
		return nil
	}
	return strings.Fields(targets)
}
