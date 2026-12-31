package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0012_2(t *testing.T) {
	t.Parallel()
	out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", acceptance.PairedRepo()), nil, "explain", "requirements")
	acceptance.Sees(t, out, code, 0, "`requirements.testFolders` (array)", "Each entry has folders, a command for the tests in $TESTS, and an optional platform such as iOS.")
}
