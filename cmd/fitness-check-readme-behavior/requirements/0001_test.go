// Package requirements proves the readme-behavior check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo.
package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain keeps the host's git config out of the example repos.
func TestMain(m *testing.M) { acceptance.Main(m) }

// link is a Behavior section that names the doc the fixtures write.
const link = "[Requirement 0001](docs/requirements/0001-it-works.md)\n"

// readmeOf is the README text of a check with the given Behavior.
func readmeOf(behavior string) string {
	return "# demo\n\nDoes a thing.\n\n## Behavior\n\n" + behavior
}

// judged runs the check on a repo that holds readme as the README of check
// name, with a requirement doc beside it.
func judged(t *testing.T, name, readme string) (string, int) {
	t.Helper()
	folder := "cmd/fitness-check-" + name + "/"
	repo := acceptance.Example(t, "happyRepo", map[string]string{
		folder + "README.md":                          readme,
		folder + "docs/requirements/0001-it-works.md": "# 0001 It Works\n",
		"other/README.md":                             "# other\n",
	})
	return acceptance.Fitness(t, repo, nil, "readme-behavior")
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 one link passes", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf(link))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.2 more than the link fails naming the line", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf(link+"\nIt formats code.\n"))
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:9: the Behavior section holds more than its one link")
	})
	t.Run("0001.1.3 no link fails naming the heading", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf(""))
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:5: the Behavior section holds no link")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a doc in its own requirements passes", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf("[Requirements](docs/requirements)\n"))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.2 a link to another folder or to nothing fails naming the line", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf("[Requirements](../fitness-check-gofmt/README.md)\n"))
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:7: the link ../fitness-check-gofmt/README.md is not this folder's docs/requirements")
		out, code = judged(t, "gofmt", readmeOf("[Requirement 0002](docs/requirements/0002-gone.md)\n"))
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:7: the link docs/requirements/0002-gone.md names nothing that exists")
	})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	t.Run("0001.6.1 a step item in any case fails naming the line", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf(link)+"\n## Notes\n\n- When it runs\n")
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:11: the README holds a WHEN step")
		out, code = judged(t, "gofmt", readmeOf(link)+"\n## Notes\n\n1. then it passes\n")
		acceptance.Sees(t, out, code, 1, "cmd/fitness-check-gofmt/README.md:11: the README holds a THEN step")
	})
	t.Run("0001.6.2 the words in a fence or a plain sentence pass", func(t *testing.T) {
		t.Parallel()
		out, code := judged(t, "gofmt", readmeOf(link)+"\n## Notes\n\nWhen it runs it formats.\n\n```\n- When it runs\n```\n\n~~~\n- When it runs\n~~~\n\n````\n```\n- When it runs\n```\n- Then it passes\n````\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}
