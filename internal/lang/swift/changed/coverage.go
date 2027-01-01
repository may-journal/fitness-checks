package changed

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

// coverageMap is where Storybook's coverage tool writes its map.
const coverageMap = requirement.Dir + "coverage.json"

// MostMapped is how many tests the map alone picks for one file. Most tests
// of an app open its whole window, so a shared file is in nearly every row.
const MostMapped = 10

// coverage is the coverage map: the files that the test of each acceptance ran.
type coverage map[string][]string

// readCoverage reads the coverage map at root. A missing or damaged one is
// empty, since git does not track it.
func readCoverage(root string) coverage {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(coverageMap)))
	// An old map is still good for the files it names, since a test rarely stops
	// running one. It lacks newer files, whose tests the code still picks.
	var c coverage
	if err != nil || json.Unmarshal(raw, &c) != nil {
		return nil
	}
	return c
}

// running lists the acceptances whose tests ran file. All but those that ran
// the fewest files are spare.
func (c coverage) running(file string) near[string] {
	var ids []string
	for id, files := range c {
		if slices.Contains(files, file) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(c[a]), len(c[b])), cmp.Compare(a, b))
	})
	found := near[string]{}
	for i, id := range ids {
		found[id] = closeness{kind: mapped, size: len(c[id])}
		if i >= MostMapped {
			found[id] = closeness{kind: spare}
		}
	}
	return found
}
