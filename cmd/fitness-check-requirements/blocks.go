package main

import (
	"regexp"
	"strings"
)

// definition is a line that gives a reference-style link its destination.
var definition = regexp.MustCompile(`^ {0,3}\[([^\]^][^\]]*)\]:[ \t]*(?:<[^<>]*>|\S+)` + linkTitle + `[ \t]*\r?\n?$`)

// The lines that shape a doc's blocks: a code fence and a list item. A heading
// and a table row each start a block of their own.
var (
	fenceLine = regexp.MustCompile("^\\s*(`{3,}|~{3,})(.*)")
	itemLine  = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s`)
	ownLine   = regexp.MustCompile(`^\s*(?:#|\|)`)
)

// block is a run of a doc's lines that no link or code span leaves. Only prose
// holds links, and a definition has its label.
type block struct {
	text  string
	prose bool
	label string
}

// blocks divides doc, so a stray mark in one block pairs with none in the next.
func blocks(doc string) []block {
	at := place{open: true}
	var out []block
	for _, line := range strings.SplitAfter(doc, "\n") {
		joins := at.carriesOn(line)
		next := at.read(line)
		if joins && next.prose && len(out) > 0 {
			out[len(out)-1].text += next.text
			continue
		}
		out = append(out, next)
	}
	return out
}

// place is where a doc's next line sits. It knows the open code fence, whether
// a list is open, and whether a new block may open.
type place struct {
	fence      string
	open, list bool
}

// carriesOn reports whether line is more of the paragraph before it.
func (p *place) carriesOn(line string) bool {
	return !p.open && strings.TrimSpace(line) != "" && !itemLine.MatchString(line) && !ownLine.MatchString(line)
}

// read is line as a block, moving past it.
func (p *place) read(line string) block {
	if p.code(line) {
		return block{text: line}
	}
	if m := definition.FindStringSubmatch(line); m != nil && p.open {
		return block{text: line, label: label(m[1])}
	}
	p.prose(line)
	return block{text: line, prose: true}
}

// prose moves past a line of prose.
func (p *place) prose(line string) {
	blank := strings.TrimSpace(line) == ""
	p.list = itemLine.MatchString(line) || p.list && (blank || strings.HasPrefix(line, " "))
	p.open = blank || ownLine.MatchString(line)
}

// code reports whether line is code, which is text as written.
func (p *place) code(line string) bool {
	if p.fence != "" {
		p.close(line)
		return true
	}
	if m := fenceLine.FindStringSubmatch(line); m != nil {
		p.fence, p.open = m[1], false
		return true
	}
	return p.open && !p.list && indented(line)
}

// close ends the open fence when line is its mark, at least as long, alone.
func (p *place) close(line string) {
	m := fenceLine.FindStringSubmatch(line)
	if m != nil && strings.HasPrefix(m[1], p.fence) && strings.TrimSpace(m[2]) == "" {
		p.fence, p.open = "", true
	}
}

// indented reports whether line is indented as a code block is.
func indented(line string) bool {
	return strings.TrimSpace(line) != "" && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t"))
}
