package requirements

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/program"
)

func Test0019_1(t *testing.T) {
	t.Parallel()
	local := describedAs(t, true)
	repo := example(t, "happyRepo", map[string]string{".fitnessrc.json": "{\"profiles\": [\"universal\"]}\n"})
	out, code := fitness(t, repo, nil)
	sees(t, out, code, 0, profileSkip)
	if !strings.Contains(row(out, "markdown-links"), "passed") {
		t.Errorf("a universal check that fits the repo must pass in a universal run, got row %q", row(out, "markdown-links"))
	}
	outside := profiledOut(out)
	for _, check := range catalogRows() {
		if skipped := slices.Contains(outside, check); skipped != slices.Contains(local, check) || row(out, check) == "" {
			t.Errorf("check %s skips for its profile: %v, in a universal run, where only a check in the local profile does, got row %q", check, skipped, row(out, check))
		}
	}
}

func Test0019_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0019.2.1 a Profile section linking the local profile makes --describe name it", func(t *testing.T) {
			t.Parallel()
			readmesMatch(t, describedAs(t, true), localLink)
		}},
		{"0019.2.2 no Profile section leaves --describe naming no profile", func(t *testing.T) {
			t.Parallel()
			readmesMatch(t, describedAs(t, false), "")
		}},
		{"0019.2.3 a Profile link that names no profile fails", func(t *testing.T) {
			t.Parallel()
			_, err := program.Profile("# demo\n\nFails a file.\n\n## Profile\n\n[Local style](x.md)\n")
			if err == nil || !strings.Contains(err.Error(), "[Local style](x.md)") {
				t.Errorf("a Profile link to no profile must fail naming it, got %v", err)
			}
			namesProfile(t, "# demo\n\nFails a file.\n\n## profile \n\n[Local](x.md)\n", program.ProfileLocal)
			namesProfile(t, "# demo\n\nFails a file.\n\n## Example\n\n```\n## Profile\n\n[Local](x.md)\n```\n", "")
		}},
	})
}

// namesProfile asserts readme names the profile want, or none for "".
func namesProfile(t *testing.T, readme, want string) {
	t.Helper()
	if got, err := program.Profile(readme); got != want || err != nil {
		t.Errorf("README %q names the profile %q, %v, want %q", readme, got, err, want)
	}
}

// localLink is the Profile section's one link, from a check's README to the
// requirement that runs the local profile apart.
const localLink = "[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)"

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

// describedAs names each check whose --describe declares the local profile,
// or with local false each that declares none, failing when there is none.
func describedAs(t *testing.T, local bool) []string {
	t.Helper()
	all, err := describedChecks()
	mustDo(t, err)
	want := ""
	if local {
		want = program.ProfileLocal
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
	_, after, found := strings.Cut(strings.ReplaceAll(readme, "\r\n", "\n"), "\n## Profile\n")
	if !found {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(after), "\n")
	return line
}
