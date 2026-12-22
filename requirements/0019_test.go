package requirements

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func Test0019_1(t *testing.T) {
	t.Parallel()
	house := describedAs(t, true)
	repo := example(t, "happyRepo", map[string]string{".fitnessrc.json": "{\"profiles\": [\"universal\"]}\n"})
	out, code := fitness(t, repo, nil)
	sees(t, out, code, 0, profileSkip)
	outside := profiledOut(out)
	for _, check := range catalogRows() {
		if skipped := slices.Contains(outside, check); skipped != slices.Contains(house, check) || row(out, check) == "" {
			t.Errorf("check %s skips for its profile: %v, in a universal run, where only each house style check does, got row %q", check, skipped, row(out, check))
		}
	}
}

func Test0019_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0019.2.1 a Profile section linking the house profile makes --describe name it", func(t *testing.T) {
			t.Parallel()
			readmesMatch(t, describedAs(t, true), houseLink)
		}},
		{"0019.2.2 no Profile section leaves --describe naming no profile", func(t *testing.T) {
			t.Parallel()
			readmesMatch(t, describedAs(t, false), "")
		}},
	})
}

// houseLink is the Profile section's one link, from a check's README to the
// requirement that runs the house style checks apart.
const houseLink = "[House](../../docs/requirements/0019-house-style-checks-run-apart.md)"

// profileSkip opens the line naming the checks a run skips because the
// profiles leave them out.
const profileSkip = "Skipped (its profile, house, is not in profiles): "

// profiledOut names the checks the profileSkip line of out lists.
func profiledOut(out string) []string {
	for line := range strings.Lines(out) {
		if names, ok := strings.CutPrefix(strings.TrimSpace(line), profileSkip); ok {
			return strings.Split(names, ", ")
		}
	}
	return nil
}

// describedAs names each check whose --describe declares the house profile,
// or with house false each that declares none, failing when there is none.
func describedAs(t *testing.T, house bool) []string {
	t.Helper()
	all, err := describedChecks()
	mustDo(t, err)
	want := ""
	if house {
		want = checkkit.ProfileHouse
	}
	var names []string
	for name, d := range all {
		if d.Profile == want {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatalf("no check's --describe declares the profile %q", want)
	}
	return names
}

// readmesMatch fails each of checks whose README's Profile section is not
// want, where "" means it has none.
func readmesMatch(t *testing.T, checks []string, want string) {
	t.Helper()
	for _, name := range checks {
		readme := readText(t, filepath.Join("..", "cmd", "fitness-check-"+name), "README.md")
		if got := profileSection(readme); got != want {
			t.Errorf("%s README.md has the Profile section %q, want %q to match its --describe", name, got, want)
		}
	}
}

// profileSection is the first line under a README's Profile heading, or ""
// when it has none.
func profileSection(readme string) string {
	_, after, found := strings.Cut(readme, "\n## Profile\n")
	if !found {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(after), "\n")
	return line
}
