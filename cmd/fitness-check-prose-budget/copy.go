package main

import (
	"fmt"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// fileErrors judges one text file: Markdown by every limit, and the copy of any other file by copyErrors.
// It reports whether the file held prose to judge, which a source file with only comments does not.
func fileErrors(f textfile.File, lim limits) ([]string, bool) {
	if f.Markdown() {
		return check(f.Rel, f.Text, lim), true
	}
	lines := textfile.Lines(f)
	return copyErrors(f.Rel, lines, lim), len(lines) > 0
}

// copyErrors judges copy outside Markdown by the two limits that fit it: sentence words and list item words.
// Short lines, any number of bullets and any number of paragraphs pass, since store copy is laid out that way.
func copyErrors(rel string, lines []textfile.Line, lim limits) []string {
	var errs []string
	for _, p := range textfile.Paragraphs(lines) {
		if !textfile.Prose(p.Text) {
			continue
		}
		name := fmt.Sprintf("%s:%d", rel, p.Num)
		if p.Item {
			errs = append(errs, itemError(name, p.Text, lim)...)
			continue
		}
		errs = append(errs, sentenceErrors(name, p.Text, lim)...)
	}
	return errs
}

// itemError reports a list item over the word limit.
func itemError(name, text string, lim limits) []string {
	if n := mdx.WordCount(mdx.MaskInline(text)); n > lim.listItemWords {
		return []string{fmt.Sprintf("%s: a list item has %d words (max %d): %q", name, n, lim.listItemWords, snippet(text))}
	}
	return nil
}

// sentenceErrors reports each sentence of text over the word limit.
func sentenceErrors(name, text string, lim limits) []string {
	var errs []string
	for _, s := range mdx.Sentences(mdx.MaskInline(text)) {
		if n := mdx.WordCount(s); n > lim.sentenceWords {
			errs = append(errs, fmt.Sprintf("%s: a sentence has %d words (max %d): %q",
				name, n, lim.sentenceWords, snippet(strings.TrimSpace(s))))
		}
	}
	return errs
}
