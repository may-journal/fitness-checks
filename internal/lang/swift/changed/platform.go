package changed

import (
	"regexp"
	"slices"
	"strings"
)

// verdict says whether a condition holds. It is unknown when the condition
// asks about something the reader does not know.
type verdict int

const (
	no      verdict = -1
	unknown verdict = 0
	yes     verdict = 1
)

var (
	// directive matches a line that opens, switches or closes conditional code.
	directive = regexp.MustCompile(`(?m)^[ \t]*#(if|elseif|else|endif)\b(.*)$`)
	// osTerm matches a whole os() term, with its negation.
	osTerm = regexp.MustCompile(`^(!?)\s*os\((\w+)\)$`)
	// flagTerm matches a whole build flag such as DEBUG, with its negation.
	flagTerm = regexp.MustCompile(`^(!?)\s*\w+$`)
)

// branch is the part of an open #if that the reader is in.
type branch struct {
	// taken is true once a part surely builds, so no later part does.
	taken bool
	// builds is false when this part surely does not.
	builds bool
}

// builds reports whether the code at offset at may build, given what judge
// says of each term in the conditions around it.
func builds(code string, at int, judge func(term string) verdict) bool {
	var open []branch
	for _, m := range directive.FindAllStringSubmatch(code[:at], -1) {
		open = follow(open, m[1], holds(m[2], judge))
	}
	return !slices.ContainsFunc(open, func(b branch) bool { return !b.builds })
}

// follow returns the open branches after one directive, whose condition is v.
func follow(open []branch, word string, v verdict) []branch {
	last := len(open) - 1
	switch {
	case word == "if":
		return append(open, branch{}.next(v))
	case last < 0:
		return open
	case word == "endif":
		return open[:last]
	}
	open[last] = open[last].next(v)
	return open
}

// next is the part after b, whose condition is v.
func (b branch) next(v verdict) branch {
	return branch{taken: b.taken || v == yes, builds: !b.taken && v != no}
}

// holds judges a condition such as `os(iOS) || os(visionOS)` term by term.
func holds(condition string, judge func(term string) verdict) verdict {
	return joined(strings.Split(condition, "||"), yes, func(either string) verdict {
		return joined(strings.Split(either, "&&"), no, func(term string) verdict { return judge(strings.TrimSpace(term)) })
	})
}

// joined judges parts of which one that is decisive settles the whole. When
// every part is the opposite, so is the whole.
func joined(parts []string, decisive verdict, judge func(string) verdict) verdict {
	whole := -decisive
	for _, part := range parts {
		switch judge(part) {
		case decisive:
			return decisive
		case unknown:
			whole = unknown
		}
	}
	return whole
}

// on judges the os() terms for platform. An empty platform knows none.
func on(platform string) func(term string) verdict {
	return func(term string) verdict {
		m := osTerm.FindStringSubmatch(term)
		if m == nil || platform == "" {
			return unknown
		}
		return settled((m[2] == platform) != (m[1] == "!"))
	}
}

// shipped judges the build flags for the app that people get, which sets none.
// A type behind DEBUG serves previews or tests.
func shipped(term string) verdict {
	m := flagTerm.FindStringSubmatch(term)
	if m == nil {
		return unknown
	}
	return settled(m[1] == "!")
}

func settled(holds bool) verdict {
	if holds {
		return yes
	}
	return no
}
