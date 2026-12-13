package main

import (
	"os"
	"path/filepath"
	"strings"
)

// fixFlag makes the check apply each structural cut before it judges, so
// `fitness readme-dedupe --fix` trims a repo's READMEs to their links.
const fixFlag = "--fix"

// applyCuts rewrites the README at rel with its cuts. Deleted lines go, a
// summary keeps its first sentence, and a blank line a cut leaves doubled goes.
func applyCuts(root, rel, text string, cuts []cut) error {
	byLine := map[int]cut{}
	for _, c := range cuts {
		byLine[c.line] = c
	}
	e := editor{}
	for i, line := range strings.Split(text, "\n") {
		c, ok := byLine[i+1]
		e.add(line, c, ok)
	}
	out := strings.TrimRight(strings.Join(e.out, "\n"), "\n") + "\n"
	return os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(out), 0o644)
}

// editor builds the lines a fix keeps.
type editor struct {
	out []string
	// cutSinceBlank is whether a cut came since the last kept blank line.
	cutSinceBlank bool
}

// add keeps, shortens or drops one line, given its cut if it has one.
func (e *editor) add(line string, c cut, cutHere bool) {
	switch {
	case cutHere && c.first == "":
		e.cutSinceBlank = true
	case cutHere:
		e.out = append(e.out, c.first)
	case strings.TrimSpace(line) == "":
		e.blank(line)
	default:
		e.out = append(e.out, line)
	}
}

// blank keeps a blank line unless a cut left it next to another blank one.
func (e *editor) blank(line string) {
	last := len(e.out) - 1
	doubled := last < 0 || strings.TrimSpace(e.out[last]) == ""
	if !(e.cutSinceBlank && doubled) {
		e.out = append(e.out, line)
	}
	e.cutSinceBlank = false
}
