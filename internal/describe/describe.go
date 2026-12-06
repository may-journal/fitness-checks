// Package describe builds the describe metadata shared by groups of checks.
// It sits apart from package match, so a check that only needs patterns
// links none of the language modules these builders read.
package describe

import (
	"github.com/may-journal/fitness-checks/internal/lang/golang/unchanged"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/java"
)

// RepoCheck describes a files check named name that judges the whole
// tracked tree once a run reaches it.
func RepoCheck(name string) checkkit.Describe {
	return checkkit.Describe{Name: name, Scope: checkkit.ScopeFiles, Requires: []checkkit.Requirement{checkkit.RequiresRepo}}
}

// GoModule describes a test-stage Go toolchain check that reads what a Go
// build reads; go-test and go-vet key embedded files themselves.
func GoModule(name string) checkkit.Describe {
	return checkkit.Describe{
		Name:  name,
		Scope: checkkit.ScopeFiles,
		Stage: checkkit.StageTests,
		Files: unchanged.Reads.String(),
		Needs: match.Base(golang.Manifest),
	}
}

// JavaBuild describes a check that needs a Maven or Gradle build, in the
// stage given, which is empty for the fast stage.
func JavaBuild(name, stage string) checkkit.Describe {
	d := RepoCheck(name)
	d.Stage = stage
	d.Needs = match.Any(match.Base(java.Maven.Files...), match.Base(java.Gradle.Files...))
	return d
}
