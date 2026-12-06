package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// block is one prose unit, a paragraph with text or a list with items, tagged with its section.
type block struct {
	section     int
	sectionName string
	// sectionLine and line are where the section and the block start, or 0 in Markdown, whose errors name the path alone.
	sectionLine int
	line        int
	isList      bool
	text        string
	items       []string
	// depths holds each item's nesting level, 0 for top-level items.
	depths []int
	// ordered marks each numbered item, such as "2. When".
	ordered []bool
	// lines holds the line each item or paragraph line starts on, when the file numbers its blocks.
	lines []int
	// parts holds each line of a paragraph.
	parts []string
}

// words returns the block's masked prose word count.
func (b block) words() int {
	if !b.isList {
		return mdx.WordCount(textfile.MaskInline(b.text))
	}
	n := 0
	for _, it := range b.items {
		n += mdx.WordCount(textfile.MaskInline(it))
	}
	return n
}

// parse splits markdown into paragraph and list blocks, dropping HTML
// comments and front matter and skipping fenced code, tables, and headings.
func parse(content string) []block {
	content = htmlCommentRe.ReplaceAllString(content, " ")
	b := &builder{}
	for _, ln := range strings.Split(mdx.StripFrontMatter(content), "\n") {
		b.feed(ln)
	}
	b.flush()
	return b.blocks
}

// builder folds markdown lines into blocks, one section at a time.
type builder struct {
	section     int
	sectionName string
	sectionLine int
	blocks      []block
	para        []string
	items       []string
	depths      []int
	ordered     []bool
	lines       []int
	indents     []int
	inFence     bool
}

// feed consumes one raw markdown line.
func (b *builder) feed(raw string) {
	t := strings.TrimSpace(raw)
	if b.fenceToggle(t) || b.inFence {
		return
	}
	if b.breakLine(t) {
		return
	}
	b.item(raw, t)
}

// fenceToggle flips fence state and closes the open block on a ``` line,
// reporting whether the line was a fence marker.
func (b *builder) fenceToggle(t string) bool {
	if strings.HasPrefix(t, "```") {
		b.inFence = !b.inFence
		b.flush()
		return true
	}
	return false
}

// breakLine handles lines that add no prose: headings, blanks and table rows end a block, and dash-only lines are skipped. It reports whether the line was one.
func (b *builder) breakLine(t string) bool {
	switch {
	case mdx.DashOnly(t):
	case strings.HasPrefix(t, "#"):
		b.flush()
		b.section++
		b.sectionName = strings.TrimSpace(strings.TrimLeft(t, "# "))
	case t == "", strings.HasPrefix(t, "|"):
		b.flush()
	default:
		return false
	}
	return true
}

// item adds one content line, extending the list for a list marker and the paragraph otherwise.
func (b *builder) item(raw, t string) {
	if text, ok := mdx.ListItem(t); ok {
		b.addItem(text, len(raw)-len(strings.TrimLeft(raw, " \t")), orderedItem.MatchString(t), 0)
		return
	}
	b.addPara(strings.TrimPrefix(t, "> "), 0)
}

// addItem closes the open paragraph and adds an item at indent to the open list; num is the line it starts on.
func (b *builder) addItem(text string, indent int, ordered bool, num int) {
	b.flushPara()
	b.items = append(b.items, text)
	b.depths = append(b.depths, b.depth(indent))
	b.ordered = append(b.ordered, ordered)
	b.lines = append(b.lines, num)
}

// addPara closes the open list and adds a line to the open paragraph; num is the line it sits on.
func (b *builder) addPara(text string, num int) {
	b.flushList()
	b.para = append(b.para, text)
	b.lines = append(b.lines, num)
}

// depth returns the nesting level of an item at indent, opening a level for a deeper indent and closing levels for a shallower.
func (b *builder) depth(indent int) int {
	for len(b.indents) > 0 && b.indents[len(b.indents)-1] > indent {
		b.indents = b.indents[:len(b.indents)-1]
	}
	if len(b.indents) == 0 || b.indents[len(b.indents)-1] < indent {
		b.indents = append(b.indents, indent)
	}
	return len(b.indents) - 1
}

// flush closes both the open paragraph and the open list.
func (b *builder) flush() {
	b.flushPara()
	b.flushList()
}

// flushPara emits the buffered paragraph, if any.
func (b *builder) flushPara() {
	if len(b.para) == 0 {
		return
	}
	b.blocks = append(b.blocks, block{
		section: b.section, sectionName: b.sectionName, sectionLine: b.sectionLine, line: b.lines[0],
		text: strings.Join(b.para, " "), parts: b.para, lines: b.lines,
	})
	b.para, b.lines = nil, nil
}

// flushList emits the buffered list, if any.
func (b *builder) flushList() {
	if len(b.items) == 0 {
		return
	}
	b.blocks = append(b.blocks, block{
		section: b.section, sectionName: b.sectionName, sectionLine: b.sectionLine, line: b.lines[0],
		isList: true, items: b.items, depths: b.depths, ordered: b.ordered, lines: b.lines,
	})
	b.items, b.depths, b.ordered, b.lines, b.indents = nil, nil, nil, nil, nil
}

// orderedItem is a numbered list item's marker, such as "2. ".
var orderedItem = regexp.MustCompile(`^\d+\.\s`)
