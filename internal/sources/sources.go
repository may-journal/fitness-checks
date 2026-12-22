// Package sources names the GitHub repo whose releases hold the checks and
// their release index. It reads the same FITNESS_CHECKS_REPO setting as the
// engine, so an org that serves its own checks names them once.
package sources

import (
	"os"
	"strings"
)

// ChecksEnv is the setting that names the checks repo, as owner/name.
const ChecksEnv = "FITNESS_CHECKS_REPO"

// DefaultChecks is the checks repo when FITNESS_CHECKS_REPO is unset.
const DefaultChecks = "may-journal/fitness-checks"

// ChecksRepo is the repo FITNESS_CHECKS_REPO names, else DefaultChecks.
func ChecksRepo() string {
	if repo := strings.TrimSpace(os.Getenv(ChecksEnv)); repo != "" {
		return repo
	}
	return DefaultChecks
}
