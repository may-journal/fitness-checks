package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a file on no page runs the ten mapped tests that run the fewest files", func(t *testing.T) {
		t.Parallel()
		// Each test's row names one file more than the row before it.
		repo := mappedRepo(t, 12, rows(12, loose))
		out, code := commit(t, repo, loose)
		acceptance.ShowsInfo(t, out, code, "requirement-tests", "left 2 of 12 tests to a push")
		ran(t, repo, "all", many(10)...)
	})
	t.Run("0002.1.2 the map adds no test for a file that a page draws", func(t *testing.T) {
		t.Parallel()
		repo := mappedRepo(t, 2, rows(2, dayView))
		out, code := commit(t, repo, dayView)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		ran(t, repo, "all", dayTest)
	})
	t.Run("0002.1.3 without a good map the tests that the code names run", func(t *testing.T) {
		t.Parallel()
		repo := mappedRepo(t, 1, "")
		// The last map is from before test 0009.1 had its number.
		for _, covered := range []string{"", "{", "[]", `{"0009.1": "` + clock + `"}`, `{"0008.1": ["` + clock + `"]}`} {
			acceptance.Write(t, repo, map[string]string{coverage: covered})
			out, code := commit(t, repo, clock)
			acceptance.Sees(t, out, code, 0, "All 1 checks passed")
			ran(t, repo, "all", dayTest)
		}
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	// The changed files need the 59 tests of a test file, two that pages show
	// and one that only the map names. The page of test 0001.2 has fewer words
	// than the one of 0001.3.
	covered := `{"0001.1": ["` + loose + `"]}`
	left := "left 2 of 62 tests to a push, since a commit runs the 60 closest to its files"
	t.Run("0002.2.1 a commit runs the 60 closest tests", func(t *testing.T) {
		t.Parallel()
		repo := mappedRepo(t, 59, covered)
		out, code := commit(t, repo, manyTests, mark, loose)
		acceptance.ShowsInfo(t, out, code, "requirement-tests", left)
		ran(t, repo, "all", append(many(59), nameTest)...)
		commit(t, repo, mark, loose)
		ran(t, repo, "all", dayTest, nameTest, phoneTest)
	})
	t.Run("0002.2.2 --changed runs the same tests", func(t *testing.T) {
		t.Parallel()
		repo := mappedRepo(t, 59, covered)
		change(t, repo, manyTests, mark, loose)
		out, code := acceptance.Fitness(t, repo, nil, "requirement-tests", "--changed")
		acceptance.ShowsInfo(t, out, code, "requirement-tests", left)
		ran(t, repo, "all", append(many(59), nameTest)...)
	})
}
