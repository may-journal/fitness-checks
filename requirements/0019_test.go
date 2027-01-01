package requirements

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/program"
)

func Test0019_1(t *testing.T) {
	t.Parallel()
	repo := example(t, "happyRepo", map[string]string{".fitnessrc.json": "{\"profiles\": [\"universal\"]}\n"})
	out, code := fitness(t, repo, nil)
	sees(t, out, code, 0, profileSkip)
	if !strings.Contains(row(out, "markdown-links"), "passed") {
		t.Errorf("a universal check that fits the repo must pass in a universal run, got row %q", row(out, "markdown-links"))
	}
	outside := profiledOut(out)
	for _, check := range catalogRows() {
		if skipped := slices.Contains(outside, check); skipped != slices.Contains(program.LocalChecks, check) || row(out, check) == "" {
			t.Errorf("check %s skips for its profile: %v, in a universal run, where only a check in the local profile does, got row %q", check, skipped, row(out, check))
		}
	}
}

func Test0019_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0019.2.1 --describe names the local profile for the listed checks alone", func(t *testing.T) {
			t.Parallel()
			all, err := describedChecks()
			mustDo(t, err)
			for name, d := range all {
				if (d.Profile == program.ProfileLocal) != slices.Contains(program.LocalChecks, name) {
					t.Errorf("%s --describe names the profile %q, which does not match program.LocalChecks", name, d.Profile)
				}
			}
		}},
		{"0019.2.2 each listed check has a folder under cmd", func(t *testing.T) {
			t.Parallel()
			installed := installedChecks()
			for _, name := range program.LocalChecks {
				if !slices.Contains(installed, name) {
					t.Errorf("program.LocalChecks lists %s, which has no cmd/fitness-check-%s folder", name, name)
				}
			}
		}},
		{"0019.2.3 the list is sorted with no name twice", func(t *testing.T) {
			t.Parallel()
			if want := slices.Compact(slices.Sorted(slices.Values(program.LocalChecks))); !slices.Equal(program.LocalChecks, want) {
				t.Errorf("program.LocalChecks must be sorted with no name twice, got %q", program.LocalChecks)
			}
		}},
	})
}

func Test0019_3(t *testing.T) {
	t.Parallel()
	out, code := fitness(t, example(t, "happyRepo", nil), nil)
	sees(t, out, code, 0)
	if outside := profiledOut(out); outside != nil {
		t.Errorf("a run with no profiles must skip no check for its profile, got %q", outside)
	}
	for _, check := range []string{"doc-template", "semantic-commit"} {
		if !strings.Contains(row(out, check), "passed") {
			t.Errorf("%s is in the local profile and fits the repo, so it must pass with no profiles, got row %q", check, row(out, check))
		}
	}
}

func Test0019_4(t *testing.T) {
	t.Parallel()
	files := map[string]string{"App/Shop.swift": "struct Shop {}\n", "marketing/releases/spring.json": "{\"campaign\": \"Spring\"}\n"}
	runCases(t, []edgeCase{
		{"0019.4.1 a universal run judges no file of this org's own format", func(t *testing.T) {
			t.Parallel()
			universal := map[string]string{".fitnessrc.json": "{\"profiles\": [\"universal\"]}\n"}
			maps.Copy(universal, files)
			out, code := fitness(t, example(t, "happyRepo", universal), nil)
			sees(t, out, code, 0, profileSkip)
			if !slices.Contains(profiledOut(out), "swift-marketed-features") {
				t.Errorf("a universal run must skip swift-marketed-features for its profile:\n%s", out)
			}
		}},
		{"0019.4.2 a run of both profiles judges it", func(t *testing.T) {
			t.Parallel()
			out, code := fitness(t, example(t, "happyRepo", files), nil, "swift-marketed-features")
			sees(t, out, code, 1, `marketing/releases/spring.json:1: a release file has no key "campaign" here`)
		}},
	})
}

// profileSkip opens the line naming the checks a run skips because the
// profiles leave them out.
const profileSkip = "Skipped (its profile, local, is not in profiles): "

// profiledOut names the checks the profileSkip line of out lists.
func profiledOut(out string) []string {
	for line := range strings.Lines(out) {
		if names, ok := strings.CutPrefix(strings.TrimSpace(line), profileSkip); ok {
			return strings.Split(names, ", ")
		}
	}
	return nil
}
