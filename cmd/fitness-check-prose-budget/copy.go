package main

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// fixtureDirs name the folders that hold recorded answers and sample data, which the repo cannot reword.
var fixtureDirs = []string{"tests", "fixtures", "__fixtures__"}

// fixtureDir matches a path under a fixture folder, at any depth.
var fixtureDir = match.Dir(fixtureDirs...)

// fixture compiles fixtureDir once for the walk.
var fixture = regexp.MustCompile(fixtureDir)

// fileErrors judges one text file by every limit: Markdown by its structure, and the copy of any other file by copyErrors.
// A .gitignore is left to gitignore-why, a recorded fixture is data, and a source file with only comments holds no prose to judge.
func fileErrors(f textfile.File, lim limits) ([]string, bool) {
	if path.Base(f.Rel) == ".gitignore" || fixture.MatchString(f.Rel) {
		return nil, false
	}
	if f.Markdown() {
		return check(f.Rel, f.Text, lim), true
	}
	lines := textfile.Lines(f)
	return copyErrors(f.Rel, lines, lim), len(lines) > 0
}

// copyErrors judges copy outside Markdown by the limits a Markdown file meets, each error naming its line.
// A heading line also keeps the sentence limit, since a line of copy may pass for one.
func copyErrors(rel string, lines []textfile.Line, lim limits) []string {
	errs := judge(rel, copyBlocks(lines), lim)
	for _, l := range lines {
		if l.Heading && textfile.Prose(l.Text) {
			errs = append(errs, sentenceErrors(fmt.Sprintf("%s:%d", rel, l.Num), l.Text, lim)...)
		}
	}
	return errs
}

// copyBlocks folds lines of copy into paragraphs, lists and sections, as a Markdown file's lines fold.
// A heading or a new value starts a section, and a gap or a line with no plain word ends a block.
func copyBlocks(lines []textfile.Line) []block {
	b := &builder{}
	var prev textfile.Line
	for _, l := range lines {
		b.copyLine(l, prev)
		prev = l
	}
	b.flush()
	return proseBlocks(b.blocks)
}

// copyLine adds one line of copy, after prev, to the open block or to a new section.
func (b *builder) copyLine(l, prev textfile.Line) {
	if l.Start || l.Heading {
		b.openSection(l)
	}
	if !l.Heading {
		b.addLine(l, prev)
	}
}

// openSection closes the open block and starts a section at l, named by l when it is a heading.
func (b *builder) openSection(l textfile.Line) {
	b.flush()
	b.section++
	b.sectionName, b.sectionLine = "", l.Num
	if l.Heading {
		b.sectionName = l.Text
	}
}

// addLine adds a line that is no heading: it carries on the open item or paragraph, or starts a block.
func (b *builder) addLine(l, prev textfile.Line) {
	if ends(l) {
		b.flush()
	}
	switch {
	case breaks(l):
	case b.carriesItem(l, prev):
		b.items[len(b.items)-1] += " " + l.Text
	case b.carriesPara(l):
		b.para[len(b.para)-1] += join(prev, l)
		b.addPara(l.Text, l.Num)
	default:
		b.addCopy(l)
	}
}

// ends reports a line that ends the open block: one after a gap, or one that breaks.
func ends(l textfile.Line) bool {
	return l.Gap || breaks(l)
}

// breaks reports a line with no plain word, such as a path, which ends the block before it.
func breaks(l textfile.Line) bool {
	return !l.Cont && !textfile.Worded(l.Text)
}

// carriesItem reports a line that carries on the open list item: wrapped text in one element, or a deeper indent.
func (b *builder) carriesItem(l, prev textfile.Line) bool {
	return len(b.items) > 0 && (l.Cont || !l.Item && l.Indent > prev.Indent)
}

// carriesPara reports a line that carries on the open paragraph.
func (b *builder) carriesPara(l textfile.Line) bool {
	return len(b.para) > 0 && !l.Item
}

// addCopy starts a list item or a paragraph line with l.
func (b *builder) addCopy(l textfile.Line) {
	if l.Item {
		b.addItem(l.Text, l.Indent, false, l.Num)
		return
	}
	b.addPara(l.Text, l.Num)
}

// open ends a line whose sentence goes on: a letter, a digit, or a closing mark with no stop.
var open = regexp.MustCompile(`[\p{L}\p{N})\]"'”’]$`)

// join is what ends prev as l carries its paragraph on, since a short line of copy ends its sentence at the break.
// It is a stop when prev closes no sentence and l opens with a capital, and nothing otherwise.
func join(prev, l textfile.Line) string {
	first, _ := firstRune(l.Text)
	if !l.Cont && open.MatchString(prev.Text) && unicode.IsUpper(first) {
		return "."
	}
	return ""
}

// firstRune returns the first rune of s, and false for an empty s.
func firstRune(s string) (rune, bool) {
	for _, r := range s {
		return r, true
	}
	return 0, false
}

// proseBlocks keeps the lists and the paragraphs that read as prose, so a keyword list counts toward no limit.
func proseBlocks(blocks []block) []block {
	var out []block
	for _, bl := range blocks {
		if bl.isList || textfile.Prose(bl.text) {
			out = append(out, bl)
		}
	}
	return out
}

// sentenceErrors reports each sentence of text over the word limit.
func sentenceErrors(name, text string, lim limits) []string {
	var errs []string
	for _, s := range mdx.Sentences(textfile.MaskInline(text)) {
		if n := mdx.WordCount(s); n > lim.sentenceWords {
			errs = append(errs, fmt.Sprintf("%s: a sentence has %d words (max %d): %q",
				name, n, lim.sentenceWords, snippet(strings.TrimSpace(s))))
		}
	}
	return errs
}
