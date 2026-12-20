// cspell:ignore swiftc

package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// errorLine matches a compile error: Go's file:line:col, a TS code, an
// error:, a Maven [ERROR] on a source, or Kotlin's e:.
var errorLine = regexp.MustCompile(`\.go:\d+(:\d+)?: |\berror TS\d+:|(^|[\s:])error: |^\[ERROR\] \S+\.(java|kt)\b|^e: `)

// firstErrors returns the first maxErrors distinct error lines of output, each
// after prefix, and one line naming how many more command prints.
func firstErrors(output, prefix, command string) []string {
	found, kind := matching(output, errorLine.MatchString), "errors"
	shown := found[:min(len(found), maxErrors)]
	if len(found) == 0 {
		found, kind = lastLines(output, command), "lines"
		shown = found[max(0, len(found)-maxErrors):]
	}
	lines := make([]string, 0, len(shown)+1)
	for _, l := range shown {
		lines = append(lines, prefix+l)
	}
	if more := len(found) - len(shown); more > 0 {
		lines = append(lines, fmt.Sprintf("%s%d more %s; run `%s` to see them all", prefix, more, kind, command))
	}
	return lines
}

// lastLines is every line of a build that printed no error line. Its cause
// sits at the end, which firstErrors shows.
func lastLines(output, command string) []string {
	all := matching(output, func(string) bool { return true })
	if len(all) == 0 {
		return []string{"`" + command + "` failed without output"}
	}
	return all
}

// matching returns each distinct non-blank line of output that keep accepts,
// trimmed and in order.
func matching(output string, keep func(string) bool) []string {
	var found []string
	for _, l := range strings.Split(output, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && keep(l) && !slices.Contains(found, l) {
			found = append(found, l)
		}
	}
	return found
}
