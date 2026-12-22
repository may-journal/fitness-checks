package main

import (
	"fmt"
	"path"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// key is the first minWords words of a run, which the index looks a
// sentence up by.
type key [minWords]string

// spot is where a run of words starts: a source, a unit in it and a word.
type spot struct{ src, unit, at int }

// index finds each run of minWords words in the sources.
type index struct {
	sources []source
	starts  map[key][]spot
}

// newIndex indexes every run of minWords words in sources.
func newIndex(sources []source) index {
	idx := index{sources: sources, starts: map[key][]spot{}}
	for s, src := range sources {
		for u, words := range src.units {
			for at := 0; at+minWords <= len(words); at++ {
				k := keyOf(words[at:])
				idx.starts[k] = append(idx.starts[k], spot{s, u, at})
			}
		}
	}
	return idx
}

// keyOf is the key of the run that opens words.
func keyOf(words unit) key {
	var k key
	for i := range k {
		k[i] = words[i].text
	}
	return k
}

// copies lists a finding for each sentence of readme that a nearer source
// holds, once per README line and source.
func (idx index) copies(readme source) []checkkit.Finding {
	var found []checkkit.Finding
	type seenAt struct {
		line int
		src  string
	}
	seen := map[seenAt]bool{}
	for _, u := range readme.units {
		for _, s := range sentences(u) {
			src, at, ok := idx.nearer(readme.path, s)
			if !ok || seen[seenAt{s[0].line, src}] {
				continue
			}
			seen[seenAt{s[0].line, src}] = true
			found = append(found, findings.At(readme.path, s[0].line, findings.Problem{
				Rule:    rule,
				Message: fmt.Sprintf("restates %s:%d", src, at),
				Fix:     nextFix + src,
			}))
		}
	}
	return found
}

// nearer finds sentence in a source nearer the code than readme, and returns
// that source's path and line.
func (idx index) nearer(readme string, sentence unit) (string, int, bool) {
	for _, sp := range idx.starts[keyOf(sentence)] {
		src := idx.sources[sp.src]
		u := src.units[sp.unit]
		if closer(readme, src.path) && whole(u, sp.at, sentence) {
			return src.path, u[sp.at].line, true
		}
	}
	return "", 0, false
}

// closer reports whether file is nearer the code than readme. That is a Go
// file or requirement doc in its folder or below, or a README in a folder below.
func closer(readme, file string) bool {
	dir := path.Dir(readme)
	if isReadme(file) {
		return file != readme && path.Dir(file) != dir && under(dir, file)
	}
	return under(dir, file)
}

// whole reports whether u holds sentence at word at as a sentence of its own.
// A short sentence then never matches inside a longer one.
func whole(u unit, at int, sentence unit) bool {
	if !bounded(u, at, at+len(sentence)) {
		return false
	}
	words := u[at:]
	for i, w := range sentence {
		if words[i].text != w.text {
			return false
		}
	}
	return true
}

// bounded reports whether u[at:end] fits in u and starts and ends a sentence.
func bounded(u unit, at, end int) bool {
	if end > len(u) {
		return false
	}
	starts := at == 0 || u[at-1].end
	return starts && (end == len(u) || u[end-1].end)
}
