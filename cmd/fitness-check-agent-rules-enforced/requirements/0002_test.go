package requirements

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// moveIt is the next step a CLAUDE.md finding names.
const moveIt = "Next: move its content into AGENTS.md, then delete "

func Test0002_1(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": agents}
	t.Run("0002.1.1 a CLAUDE.md file at any depth fails naming the path and the move", func(t *testing.T) {
		t.Parallel()
		out, code := scanned(t, acceptance.With(given, map[string]string{"CLAUDE.md": "# Claude\n", "web/CLAUDE.md": "# Web\n"}), nil)
		acceptance.Sees(t, out, code, 1, "CLAUDE.md: a CLAUDE.md file or symlink", moveIt+"CLAUDE.md.", "web/CLAUDE.md: a CLAUDE.md file or symlink", moveIt+"web/CLAUDE.md.")
		out, code = staged(t, given, map[string]string{"app/CLAUDE.md": "# App\n"}, nil)
		acceptance.Sees(t, out, code, 1, "app/CLAUDE.md: a CLAUDE.md file or symlink", moveIt+"app/CLAUDE.md.")
	})
	t.Run("0002.1.2 a CLAUDE.md symlink to AGENTS.md fails too", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", given)
		acceptance.MustDo(t, os.Symlink("AGENTS.md", filepath.Join(repo, "CLAUDE.md")))
		acceptance.Git(t, repo, "add", "-A")
		out, code := acceptance.Fitness(t, repo, nil, check)
		acceptance.Sees(t, out, code, 1, "CLAUDE.md: a CLAUDE.md file or symlink", moveIt+"CLAUDE.md.")
	})
	t.Run("0002.1.3 deleting the CLAUDE.md passes", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, acceptance.With(given, map[string]string{"CLAUDE.md": "# Claude\n"}), map[string]string{"CLAUDE.md": ""}, nil)
		acceptance.Sees(t, out, code, 0, passed)
	})
}
