package main

import (
	"fmt"
	"regexp"
	"strings"
)

// partsLine matches the line of a use case's Why that names its parts, such as `Parts: 0002, 0011`. A
// comment can hold it, since the `requirements` check wants no test change for one.
var partsLine = regexp.MustCompile(`^(?:<!--\s*)?Parts:(.*?)(?:-->)?\s*$`)

// parts judges the line under a doc's Why that names the docs it is built
// from. A doc without one is no use case, or has not named its parts.
func (j *judge) parts(a app, file, text string) {
	section := ""
	for i, line := range strings.Split(text, "\n") {
		if name, ok := strings.CutPrefix(line, "## "); ok {
			section = strings.TrimSpace(name)
		}
		if m := partsLine.FindStringSubmatch(line); m != nil && section == "Why" {
			j.partIDs(a, file, i+1, m[1])
		}
	}
}

// partIDs fails each of ids that is not the number of one of a's docs.
func (j *judge) partIDs(a app, file string, line int, ids string) {
	for part := range strings.SplitSeq(ids, ",") {
		if id := strings.TrimSpace(part); !a.numbers[id] {
			j.fails(file, line, "unknown-part", fmt.Sprintf("no requirement doc is numbered %q", id),
				"name each part by the number of its doc, as in `Parts: 0002, 0011`")
		}
	}
}
