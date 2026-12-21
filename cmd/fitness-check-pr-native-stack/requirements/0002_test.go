package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// plainBody says nothing of stacks.
const plainBody = "> Adds the export.\n\nMoves the export button.\n"

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a PR into another branch that no native stack holds fails naming both branches and the fix", func(t *testing.T) {
		t.Parallel()
		want := []string{"this PR merges into `feat/store`, not the default branch `main`, but GitHub holds it in no native stack",
			"join a native stack with `gh stack link`, or change its base to `main`"}
		out, code, _ := stacked(t, plainBody, "--pr", "may-journal/app#60")
		acceptance.Sees(t, out, code, 1, want...)
		out, code = fromEvent(t, plainBody, event(60, "feat/store", "main"))
		acceptance.Sees(t, out, code, 1, want...)
		out, code, _ = stacked(t, plainBody, "--pr", "may-journal/app#62")
		acceptance.Sees(t, out, code, 1, "merges into `main`, not the default branch `trunk`")
	})
	t.Run("0002.1.2 a PR into another branch that a native stack holds passes", func(t *testing.T) {
		t.Parallel()
		out, code, rp := stacked(t, plainBody, "--pr", "may-journal/app#300")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "repos/may-journal/app/stacks") {
			t.Errorf("want the stacks list read, got calls %q", rp.Calls("gh"))
		}
	})
	t.Run("0002.1.2 a PR into the default branch of any name passes", func(t *testing.T) {
		t.Parallel()
		out, code, rp := stacked(t, plainBody, "--pr", "may-journal/app#61")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "repos/may-journal/app/pulls/61") || rp.Called("gh", "repos/may-journal/app/stacks") {
			t.Errorf("want the base read and no stacks list, got calls %q", rp.Calls("gh"))
		}
		out, code = fromEvent(t, plainBody, event(99, "trunk", "trunk"))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0002.1.3 a rerun event whose PR GitHub moved to the default branch passes", func(t *testing.T) {
		t.Parallel()
		out, code := fromEvent(t, plainBody, event(41, "feat/store", "main"))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	out, code, _ := answered(t, []acceptance.Response{stacksAnswer, down("repos/may-journal/app/pulls/41")}, plainBody, "--pr", "may-journal/app#41")
	acceptance.Sees(t, out, code, 1, "could not read the base branch of may-journal/app#41 from GitHub", "HTTP 502")
}
