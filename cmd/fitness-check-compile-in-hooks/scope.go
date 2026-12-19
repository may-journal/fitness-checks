// cspell:ignore gradlew GNUmakefile

package main

import (
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// manifests are the files that make a folder a package the check builds.
var manifests = []string{"go.mod", "package.json", "GNUmakefile", "makefile", "Makefile", "Package.swift", "project.yml", "gradlew", "pom.xml"}

// buildFolders are the folders a run builds: in a hook, the package of each
// changed file it builds, else every package root.
func buildFolders(root string) []string {
	changed := hookChanges(root)
	if changed == nil {
		return checkkit.PackageRoots()
	}
	return changedFolders(root, changed)
}

// hookChanges are the files a hook run changes: the staged files the engine
// lists, or the push's commits. It is nil outside a hook, or when the run
// lists no change, so every package builds.
func hookChanges(root string) []string {
	hook := os.Getenv("FITNESS_INTERNAL_HOOK")
	if hook == "" {
		return nil
	}
	if changed := checkkit.ChangedFiles(); changed != nil || hook != "pre-push" {
		return changed
	}
	return pushChanges(root)
}

// pushChanges are the files the commits a push sends change: those past the
// branch's upstream, else past the remote's default branch. It is nil when
// neither resolves.
func pushChanges(root string) []string {
	for _, base := range []string{"@{upstream}", "origin/HEAD"} {
		if changed, err := git.Lines(root, "diff", "--name-only", base+"...HEAD"); err == nil {
			return changed
		}
	}
	return nil
}

// changedFolders is the nearest package folder of each changed file a build
// reads, sorted. A file at the repo root, such as .fitnessrc.json, builds
// every package root.
func changedFolders(root string, changed []string) []string {
	re := regexp.MustCompile(sourceFiles)
	folders := []string{}
	for _, f := range changed {
		dir, everything := changedFolder(root, f, re)
		if everything {
			return checkkit.PackageRoots()
		}
		if dir != "" && !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
	}
	slices.Sort(folders)
	return folders
}

// changedFolder is the package folder changed file f builds, or "". It
// also says whether f sits at the root and so builds everything.
func changedFolder(root, f string, builds *regexp.Regexp) (string, bool) {
	if !builds.MatchString(f) {
		return "", false
	}
	if !strings.Contains(f, "/") {
		return "", true
	}
	return packageFolder(root, path.Dir(f)), false
}

// packageFolder is dir or the nearest folder above it that holds a
// manifest or an Xcode project, or "" when none does.
func packageFolder(root, dir string) string {
	for ; ; dir = path.Dir(dir) {
		if holdsManifest(root, dir) {
			return dir
		}
		if dir == "." {
			return ""
		}
	}
}

// holdsManifest reports whether dir holds a manifest, workspace or project.
func holdsManifest(root, dir string) bool {
	container, _ := xcodeContainer(root, dir)
	return container != "" || slices.ContainsFunc(manifests, func(m string) bool { return exists(root, dir, m) })
}
