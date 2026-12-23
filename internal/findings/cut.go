package findings

import (
	"regexp"
	"sort"
	"strings"
)

// Cut is a text with parts replaced, such as its code blocks, that still
// knows where each kept byte sits in the original.
type Cut struct {
	// Text is the text after every replacement.
	Text string
	// original is the text before any.
	original string
	// passes holds each Replace call's gaps, in call order.
	passes [][]gap
}

// gap says that from byte at of a pass's output on, the pass's input is by
// bytes ahead. It is behind when by is negative.
type gap struct{ at, by int }

// NewCut is text with nothing replaced yet.
func NewCut(text string) *Cut { return &Cut{Text: text, original: text} }

// Replace puts with, taken literally, in place of each match of re in Text.
func (c *Cut) Replace(re *regexp.Regexp, with string) {
	matches := re.FindAllStringIndex(c.Text, -1)
	if len(matches) == 0 {
		return
	}
	var b strings.Builder
	gaps := make([]gap, 0, len(matches))
	kept := 0
	for _, m := range matches {
		b.WriteString(c.Text[kept:m[0]])
		b.WriteString(with)
		kept = m[1]
		gaps = append(gaps, gap{b.Len(), kept - b.Len()})
	}
	b.WriteString(c.Text[kept:])
	c.Text = b.String()
	c.passes = append(c.passes, gaps)
}

// Line is the 1-based line in the original of the kept byte at offset in Text.
func (c *Cut) Line(offset int) int {
	for i := len(c.passes) - 1; i >= 0; i-- {
		gaps := c.passes[i]
		if n := sort.Search(len(gaps), func(j int) bool { return gaps[j].at > offset }); n > 0 {
			offset += gaps[n-1].by
		}
	}
	return 1 + strings.Count(c.original[:offset], "\n")
}
