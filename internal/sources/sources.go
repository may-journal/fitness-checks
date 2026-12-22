// Package sources names the GitHub repos whose releases hold the engine
// and the checks. It reads the same FITNESS_RELEASE_REPO and
// FITNESS_CHECKS_REPO settings as the engine, so an org names them once.
package sources

import (
	"os"
	"strings"
)

// ReleaseEnv is the setting that names the engine's release repo, as
// owner/name.
const ReleaseEnv = "FITNESS_RELEASE_REPO"

// DefaultRelease is the engine's release repo when FITNESS_RELEASE_REPO is
// unset.
const DefaultRelease = "may-journal/fitness-runner"

// ChecksEnv is the setting that names the checks repo, as owner/name.
const ChecksEnv = "FITNESS_CHECKS_REPO"

// DefaultChecks is the checks repo when FITNESS_CHECKS_REPO is unset.
const DefaultChecks = "may-journal/fitness-checks"

// ReleaseRepo is the repo FITNESS_RELEASE_REPO names, else DefaultRelease.
func ReleaseRepo() string {
	return setting(ReleaseEnv, DefaultRelease)
}

// ChecksRepo is the repo FITNESS_CHECKS_REPO names, else DefaultChecks.
func ChecksRepo() string {
	return setting(ChecksEnv, DefaultChecks)
}

// setting is the trimmed value of the variable name, else fallback. The
// engine refuses a value that is not owner/name before any check runs.
func setting(name, fallback string) string {
	if repo := strings.TrimSpace(os.Getenv(name)); repo != "" {
		return repo
	}
	return fallback
}
