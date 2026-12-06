package requirements

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// edgeCase is one case of an acceptance's table test: an edge case the
// acceptance covers, with the test that proves it.
type edgeCase struct {
	name string
	run  func(t *testing.T)
}

// runCases runs each case under its own name, inside the acceptance test.
func runCases(t *testing.T, cases []edgeCase) {
	t.Helper()
	mustDo(t, declaredInputs())
	for _, c := range cases {
		t.Run(c.name, c.run)
	}
}

// declaredInputs opens, once, every file the check programs and scripts
// these tests build and start read. Those children read them out of go
// test's sight, so an edit to one runs the tests again.
var declaredInputs = sync.OnceValue(func() error {
	err := acceptance.ReadBuildInputs("..", "./cmd/...", "./scripts/...")
	scripts, globErr := filepath.Glob(filepath.Join("..", "scripts", "*"))
	return errors.Join(err, globErr, acceptance.ReadFiles(scripts...))
})
