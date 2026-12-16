package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// ignores is a .gitignore of eight patterns, each under its own comment.
var ignores = strings.Repeat("# Build output the tools write\ndist\n", 8)

func Test0005_1(t *testing.T) {
	t.Parallel()
	t.Run("0005.1.1 eight patterns under their own comments pass prose-budget", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{".gitignore": ignores})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0005.1.2 eight patterns under their own comments pass gitignore-why counting the file", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", map[string]string{".gitignore": ignores}), nil, "gitignore-why")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "gitignore-why", "1")
	})
}

func Test0005_2(t *testing.T) {
	t.Parallel()
	t.Run("0005.2 a pattern with no comment fails gitignore-why", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", map[string]string{".gitignore": ignores + "coverage\n"}), nil, "gitignore-why")
		acceptance.Sees(t, out, code, 1, `.gitignore:17: pattern "coverage"`)
	})
}
