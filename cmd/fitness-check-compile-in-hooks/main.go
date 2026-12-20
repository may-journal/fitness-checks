// cspell:ignore xcconfig xcscheme xcdatamodel xcassets gradlew GNUmakefile

package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main builds the repo in the hooks. A build takes longer than the fast
// stage's 60 s total allows a cold cache, so the check sits in the tests stage.
func main() {
	d := describe.RepoCheck("compile-in-hooks")
	d.Stage = checkkit.StageTests
	d.Files = sourceFiles
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{Describe: d, Run: run})
}

// sourceFiles matches the files a build or a workflow parse reads. They are
// the sources a default or a repo's own build compiles, their manifests and
// projects, the workflows, and the config.
const sourceFiles = `\.(go|[cm]?[jt]sx?|swift|m|mm|h|hpp|c|cc|cpp|java|kt|kts|rs|pbxproj|xcconfig|xcscheme|` +
	`xcdatamodel|storyboard|xib|plist|entitlements|strings|xcstrings|gradle|ya?ml)$|` +
	`\.xcdatamodel/contents$|\.xcassets/.*Contents\.json$|` +
	`(^|/)(go\.mod|go\.sum|package\.json|package-lock\.json|yarn\.lock|tsconfig[^/]*\.json|Package\.resolved|pom\.xml|` +
	`gradlew|GNUmakefile|makefile|Makefile|Cargo\.toml|Cargo\.lock|\.fitnessrc\.json)$`

// run builds Debug in the commit hook. Any other run, such as the push
// hook's, adds the Release build and the workflow parse.
func run(root string, _ []string) (checkkit.Result, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return checkkit.Result{}, err
	}
	commit := os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit"
	v, err := judge(root, c.Compile, commit)
	if err != nil {
		return checkkit.Result{}, err
	}
	res := checkkit.Pass(v.judged)
	if len(v.errs) > 0 {
		res = checkkit.Fail(v.judged, v.errs...)
	}
	res.Info = v.notes
	return res, nil
}

// judge runs the builds and the workflow parse a run calls for.
func judge(root string, c compileConfig, commit bool) (verdict, error) {
	var v verdict
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		v.notes = append(v.notes, "builds did not run (GitHub Actions builds in the repo's own workflows)")
	} else if built, err := runPlanned(root, c, commit); err != nil {
		return verdict{}, err
	} else {
		v.add(built)
	}
	if !commit {
		v.add(parseWorkflows(root))
	}
	return v, nil
}

// noDebugBuild is the note when the repo set no Debug build and no default
// fits it. The check never passes silently having built nothing.
const noDebugBuild = "no Debug build ran: no default fits this repo; set compile.debug in .fitnessrc.json to the command that builds it"

// runPlanned runs the builds a run calls for, the commit hook's within its
// cap, and none when a hook's change touches no build. It notes when the
// folders it builds hold no Debug build.
func runPlanned(root string, c compileConfig, commit bool) (verdict, error) {
	folders := buildFolders(root)
	if len(folders) == 0 {
		return verdict{}, nil
	}
	builds := planned(root, c, folders, commit)
	v, err := runBuilds(root, builds, commitLimit(c, commit))
	if missesDebug(root, folders, builds) {
		v.notes = append(v.notes, noDebugBuild)
	}
	if commit && v.judged > 0 {
		v.notes = append(v.notes, unstagedNote(root)...)
	}
	return v, err
}

// configOnly matches the source files no build compiles: the config and the
// workflows, which a repo with no code holds too.
var configOnly = regexp.MustCompile(`(^|/)\.fitnessrc\.json$|\.ya?ml$`)

// missesDebug says whether folders hold code that no planned Debug build
// compiles.
func missesDebug(root string, folders []string, builds []build) bool {
	return !slices.ContainsFunc(builds, func(b build) bool { return b.label == debugLabel }) && holdsCode(root, folders)
}

// holdsCode says whether folders track a file a build compiles. A repo of
// docs and config has nothing to build.
func holdsCode(root string, folders []string) bool {
	files, err := git.Lines(root, append([]string{"ls-files", "--"}, folders...)...)
	if err != nil {
		return true
	}
	re := regexp.MustCompile(sourceFiles)
	return slices.ContainsFunc(files, func(f string) bool { return re.MatchString(f) && !configOnly.MatchString(f) })
}

// unstagedNote says when the commit hook built sources the commit leaves
// out, changed or untracked. A build reads the working tree, where such a
// file can hide or cause an error the commit does not hold.
func unstagedNote(root string) []string {
	changed, err := git.Lines(root, "ls-files", "--modified", "--others", "--exclude-standard")
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(sourceFiles)
	changed = slices.DeleteFunc(changed, func(f string) bool { return !re.MatchString(f) })
	if len(changed) == 0 {
		return nil
	}
	more := ""
	if len(changed) > 3 {
		more = fmt.Sprintf(" and %d more", len(changed)-3)
	}
	return []string{fmt.Sprintf("the Debug build read unstaged changes to %s%s; stage or stash them to build what the commit holds",
		strings.Join(changed[:min(len(changed), 3)], ", "), more)}
}

// planned are the builds a run calls for: Debug, and Release too outside the
// commit hook.
func planned(root string, c compileConfig, folders []string, commit bool) []build {
	builds := labeled(debugLabel, debugBuilds(root, c.Debug, folders, commit))
	if commit {
		return builds
	}
	return append(builds, labeled(releaseLabel, releaseBuilds(root, c.Release, folders))...)
}

// verdict gathers what each step found.
type verdict struct {
	// errs are the lines that block the commit or push.
	errs []string
	// notes say what did not run, and why.
	notes []string
	// judged counts the builds run and workflow files parsed.
	judged int
}

// add folds one step's verdict into v.
func (v *verdict) add(step verdict) {
	v.errs = append(v.errs, step.errs...)
	v.notes = append(v.notes, step.notes...)
	v.judged += step.judged
}
