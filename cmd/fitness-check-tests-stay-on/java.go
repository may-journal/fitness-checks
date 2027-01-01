package main

// cspell:ignore assum testng

import (
	"regexp"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
)

var (
	// javaTests is an import of a test library. Another library may name its
	// own annotation Ignore.
	javaTests = regexp.MustCompile(`\borg\.(?:junit|testng)\b`)
	// javaOff is what JUnit and TestNG offer to keep a test from failing.
	javaOff = regexp.MustCompile(`@(?:\w+\.)*(?:Ignore|Disabled|(?:Disabled|Enabled)(?:On|For|If|In)\w*)\b` +
		`|\bassum(?:e(?:True|False|That|NotNull|NoException)|ingThat)\s*\(|\bAssumptions\.abort\b|\bnew\s+SkipException\b` +
		`|@Test\s*\([^)]*?\benabled\s*=\s*false\b`)
	// javaNote is a test in a comment.
	javaNote = regexp.MustCompile(`(?m)^[ \t/*]*@(?:Test|ParameterizedTest|RepeatedTest|TestFactory)\b`)
)

// java finds what keeps a Java test from failing.
func java(_, text string) []off {
	if !javaTests.MatchString(text) {
		return nil
	}
	code, notes := split(text, comments.Lexer{})
	return append(matches(javaOff, code, switchedOff), matches(javaNote, notes, commentedOut)...)
}
