// cspell:ignore swiftc

package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// errorLine matches a line that reports a compile error: Go's file:line:col,
// tsc's error TS code, and the error: of swiftc, clang and xcodebuild.
var errorLine = regexp.MustCompile(`\.go:\d+(:\d+)?: |\berror TS\d+:|(^|[\s:])error: `)

// firstErrors returns the first maxErrors distinct error lines of output, each
// after prefix, and one line naming how many more command prints. A build
// that fails without an error line reports its first lines instead.
func firstErrors(output, prefix, command string) []string {
	found := matching(output, errorLine.MatchString)
	if len(found) == 0 {
		found = matching(output, func(string) bool { return true })
	}
	if len(found) == 0 {
		found = []string{"`" + command + "` failed without output"}
	}
	more := len(found) - maxErrors
	found = found[:min(len(found), maxErrors)]
	lines := make([]string, 0, len(found)+1)
	for _, l := range found {
		lines = append(lines, prefix+l)
	}
	if more > 0 {
		lines = append(lines, fmt.Sprintf("%s%d more errors; run `%s` to see them all", prefix, more, command))
	}
	return lines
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
