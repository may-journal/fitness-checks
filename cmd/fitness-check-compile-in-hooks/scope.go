// cspell:ignore gradlew GNUmakefile

package main

import (
	"encoding/json"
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

// hookChanges are the files a hook run changes: at commit the staged files
// the engine lists, at push the pushed commits. It is nil, so every package
// builds, outside a hook or when the change is unknown.
func hookChanges(root string) []string {
	switch os.Getenv("FITNESS_INTERNAL_HOOK") {
	case "pre-commit":
		return checkkit.ChangedFiles()
	case "pre-push":
		return pushChanges(root)
	}
	return nil
}

// pushed is one branch the push sends, as the engine lists it.
type pushed struct {
	Name string `json:"name"`
	Tip  string `json:"tip"`
}

// pushChanges are the files the pushed commits change, read from each
// branch the engine says the push sends, else from HEAD. It is nil when a
// base does not resolve or a pushed tip is not HEAD, the tree the build reads.
func pushChanges(root string) []string {
	changed := []string{}
	for _, p := range pushedBranches() {
		files := branchChanges(root, p)
		if files == nil {
			return nil
		}
		changed = append(changed, files...)
	}
	return changed
}

// pushedBranches are the branches the engine says the push sends, else
// HEAD alone.
func pushedBranches() []pushed {
	var branches []pushed
	if json.Unmarshal([]byte(os.Getenv("FITNESS_PUSH_BRANCHES")), &branches) != nil || len(branches) == 0 {
		return []pushed{{Tip: "HEAD"}}
	}
	return branches
}

// branchChanges are the files p's commits change past its remote branch,
// else past HEAD's upstream or the remote's default branch, or nil.
func branchChanges(root string, p pushed) []string {
	if !isHead(root, p.Tip) {
		return nil
	}
	bases := []string{"@{upstream}", "origin/HEAD"}
	if p.Name != "" {
		bases = append([]string{"origin/" + p.Name}, bases...)
	}
	return diffFrom(root, p.Tip, bases)
}

// isHead reports whether tip names the commit HEAD does.
func isHead(root, tip string) bool {
	head, err := git.Output(root, "rev-parse", "HEAD")
	sha, tipErr := git.Output(root, "rev-parse", tip)
	return err == nil && tipErr == nil && head == sha
}

// diffFrom is the files tip changes past the first base that resolves, or
// nil when none does.
func diffFrom(root, tip string, bases []string) []string {
	for _, base := range bases {
		if changed, err := git.Lines(root, "diff", "--name-only", base+"..."+tip); err == nil {
			return append([]string{}, changed...)
		}
	}
	return nil
}

// changedFolders is the nearest package folder of each changed file a build
// reads, sorted. A root file, such as .fitnessrc.json, builds every package.
func changedFolders(root string, changed []string) []string {
	re := regexp.MustCompile(sourceFiles)
	folders := []string{}
	for _, f := range changed {
		if !builtFrom(re, f) {
			continue
		}
		if !strings.Contains(f, "/") {
			return checkkit.PackageRoots()
		}
		if dir := packageFolder(root, path.Dir(f)); !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
	}
	slices.Sort(folders)
	return folders
}

// builtFrom reports whether a build reads changed file f. The push hook
// parses workflows apart, and no build reads a root YAML file but project.yml.
func builtFrom(sources *regexp.Regexp, f string) bool {
	rootYAML := !strings.Contains(f, "/") && strings.HasPrefix(path.Ext(f), ".y") && f != "project.yml"
	return sources.MatchString(f) && !strings.HasPrefix(f, ".github/") && !rootYAML
}

// packageFolder is dir or the nearest folder above it that holds a
// manifest or an Xcode project, else the repo root.
func packageFolder(root, dir string) string {
	for ; dir != "."; dir = path.Dir(dir) {
		if holdsManifest(root, dir) {
			return dir
		}
	}
	return "."
}

// holdsManifest reports whether dir holds a manifest, workspace or project.
func holdsManifest(root, dir string) bool {
	container, _ := xcodeContainer(root, dir)
	return container != "" || slices.ContainsFunc(manifests, func(m string) bool { return exists(root, dir, m) })
}
