package main

import "regexp"

var (
	// swiftOff is what Swift Testing and XCTest offer to keep a test from failing.
	swiftOff = regexp.MustCompile(`@(?:Test|Suite)\([^{]*?\.(?:disabled|enabled)\(|\bwithKnownIssue\b|\bXCTSkip\w*|\bXCTExpectFailure\b|\bTest\.cancel\b`)
	// swiftNote is a test in a comment. One in a /// comment is a sample.
	swiftNote = regexp.MustCompile(`(?m)^[ \t]*(?://(?:[^/\n].*)?|/?\*.*)@Test\b`)
)

// swift finds what keeps a Swift test from failing.
func swift(_, text string) []off {
	return append(matches(swiftOff, text, switchedOff), matches(swiftNote, text, commentedOut)...)
}

// matches is each place in text that pattern matches, at the match's end.
func matches(pattern *regexp.Regexp, text, says string) []off {
	var found []off
	for _, at := range pattern.FindAllStringIndex(text, -1) {
		found = append(found, off{at[1], says})
	}
	return found
}
