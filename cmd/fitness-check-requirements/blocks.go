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
	itemLine  = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s{1,4}`)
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

// place is where a doc's next line sits. It knows the open code fence, the
// column each open list item's text starts at, and whether a block may open.
type place struct {
	fence string
	items []int
	open  bool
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
	if item := itemLine.FindString(line); item != "" {
		p.items = append(p.items, width(item))
	}
	p.open = strings.TrimSpace(line) == "" || ownLine.MatchString(line)
}

// code reports whether line is code, which is text as written.
func (p *place) code(line string) bool {
	if p.fence != "" {
		p.close(line)
		return true
	}
	indented := p.indented(line)
	if m := fenceLine.FindStringSubmatch(line); m != nil {
		p.fence, p.open = m[1], false
		return true
	}
	return indented
}

// indented reports whether line is an indented code block: four or more
// columns past the text of the list item it is in.
func (p *place) indented(line string) bool {
	text := strings.TrimLeft(line, " \t")
	if strings.TrimSpace(text) == "" || p.carriesOn(line) {
		return false
	}
	deep := p.leave(width(line[:len(line)-len(text)]))
	return p.open && deep
}

// leave closes each list item whose text starts past column at. It reports
// whether code may start there in the item left open.
func (p *place) leave(at int) bool {
	for len(p.items) > 0 && p.items[len(p.items)-1] > at {
		p.items = p.items[:len(p.items)-1]
	}
	base := 0
	if len(p.items) > 0 {
		base = p.items[len(p.items)-1]
	}
	return at >= base+4
}

// width is how many columns text takes, a tab as four.
func width(text string) int {
	return len(strings.ReplaceAll(text, "\t", "    "))
}

// close ends the open fence when line is its mark, at least as long, alone.
func (p *place) close(line string) {
	m := fenceLine.FindStringSubmatch(line)
	if m != nil && strings.HasPrefix(m[1], p.fence) && strings.TrimSpace(m[2]) == "" {
		p.fence, p.open = "", true
	}
}
