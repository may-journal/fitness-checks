package changed

import (
	"cmp"
	"maps"
	"slices"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

// Most is how many tests a commit runs, however much it touches. A UI test
// takes about three seconds and four run side by side, so 60 take under a
// minute.
const Most = 60

// kind is how a test comes to cover a change, the most specific first.
type kind int

const (
	// own is a test in the changed file.
	own kind = iota
	// drawn is a test whose page draws the file.
	drawn
	// mapped is a test that ran the file, by the coverage map.
	mapped
	// nearby is a test whose page draws a file that uses this one.
	nearby
	// spare is a mapped test that ran too much else, so a commit leaves it.
	spare
)

// closeness says how much a test tells about a change, where less is closer.
type closeness struct {
	kind kind
	// size is what else the test covers: its page's words or its row's files.
	size int
}

func (c closeness) compare(other closeness) int {
	return cmp.Or(cmp.Compare(c.kind, other.kind), cmp.Compare(c.size, other.size))
}

// near holds how close each acceptance, or each pick, is to the changed files.
type near[K comparable] map[K]closeness

// add keeps the closest that key has been.
func (n near[K]) add(key K, c closeness) {
	if was, ok := n[key]; !ok || c.compare(was) < 0 {
		n[key] = c
	}
}

// pick is one test, run by the command at that place in the config.
type pick struct {
	command int
	test    string
}

// closest lists the picks that a commit runs, the closest first.
func closest(picks near[pick]) []pick {
	all := slices.SortedFunc(maps.Keys(picks), func(a, b pick) int {
		return cmp.Or(picks[a].compare(picks[b]), cmp.Compare(a.test, b.test), cmp.Compare(a.command, b.command))
	})
	all = slices.DeleteFunc(all, func(p pick) bool { return picks[p].kind == spare })
	return all[:min(len(all), Most)]
}

// runs groups picks by their command, each with its tests by name.
func runs(folders []requirement.TestFolders, picks []pick) []Run {
	tests := make([][]string, len(folders))
	for _, p := range picks {
		tests[p.command] = append(tests[p.command], p.test)
	}
	var out []Run
	for i, names := range tests {
		if len(names) > 0 {
			slices.Sort(names)
			out = append(out, Run{Command: folders[i].Command, Tests: names})
		}
	}
	return out
}
