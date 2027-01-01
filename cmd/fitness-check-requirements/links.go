package main

import (
	"cmp"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
)

// The parts of a Markdown link: its text, which may hold one pair of brackets,
// and a destination with an optional title.
const (
	linkText  = `(?:\\.|\[(?:\\.|[^\\\[\]])*\]|[^\\\[\]])*`
	linkDest  = `(?:<[^<>\n]*>|(?:\\.|\([^\s()]*\)|[^\\\s()])*)`
	linkTitle = `(?:\s+(?:"(?:\\.|[^\\"])*"|'(?:\\.|[^\\'])*'|\((?:\\.|[^\\()])*\)))?`
	inline    = `\(\s*` + linkDest + linkTitle + `\s*\)`
)

// markup matches a link. It also matches what holds brackets that are none: a
// code block, a code span, an image or an escaped character.
var markup = regexp.MustCompile("(?ms)" +
	"(?P<code>^[ \t]*```.*?^[ \t]*```|^[ \t]*~~~.*?^[ \t]*~~~|``(?:[^`\n]|`[^`\n]|\n[^`\n])+``|`(?:[^`\n]|\n[^`\n])+`)" +
	`|\\.` +
	`|!\[` + linkText + `\](?:` + inline + `|\[[^\[\]]*\])?` +
	`|\[(?P<words>` + linkText + `)\](?:(?P<inline>` + inline + `)|(?P<ref>\[[^\[\]]*\]))?` +
	`|<(?P<auto>(?:https?://|mailto:)[^\s<>]*)>`)

// definition is a line that gives a reference-style link its destination.
var definition = regexp.MustCompile(`^ {0,3}\[([^\]^][^\]]*)\]:[ \t]*(?:<[^<>]*>|\S+)` + linkTitle + `[ \t]*$`)

// unlinked is doc with each link read as its words alone, so linking or
// unlinking the same words changes no wording. A link's destination and title
// are not words.
func unlinked(doc string) string {
	body, labels := definitions(comments.WithoutHTMLComments(doc))
	return unlink(body, labels)
}

// definitions is doc without its link definitions, and the labels they define.
func definitions(doc string) (string, map[string]bool) {
	labels := map[string]bool{}
	var kept []string
	at := place{open: true}
	for _, line := range strings.SplitAfter(doc, "\n") {
		if name, ok := at.defines(line); ok {
			labels[name] = true
			continue
		}
		at.pass(strings.TrimSpace(line))
		kept = append(kept, line)
	}
	return strings.Join(kept, ""), labels
}

// place is where a doc's next line sits: the code fence open there, and
// whether a definition may open there.
type place struct {
	fence string
	open  bool
}

// defines is the label line defines, when it is a definition. One continues no
// paragraph, and one in a code block is text.
func (p place) defines(line string) (string, bool) {
	m := definition.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
	if !p.open || m == nil {
		return "", false
	}
	return label(m[1]), true
}

// pass moves past a line of text.
func (p *place) pass(text string) {
	p.fence = fenceAfter(p.fence, text)
	p.open = p.fence == "" && text == ""
}

// fenceAfter is the code fence still open past a line of text, from the one
// open before it.
func fenceAfter(fence, text string) string {
	for _, mark := range []string{"```", "~~~"} {
		switch {
		case !strings.HasPrefix(text, mark):
		case fence == "":
			return mark
		case fence == mark:
			return ""
		}
	}
	return fence
}

// label is a reference label as Markdown matches it: case and spacing aside.
func label(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// unlink replaces each link in text with its words.
func unlink(text string, labels map[string]bool) string {
	return markup.ReplaceAllStringFunc(text, func(found string) string {
		return read(markup.FindStringSubmatch(found), labels)
	})
}

// read is what one match of markup says: a link's words, else the match as it
// stands.
func read(m []string, labels map[string]bool) string {
	group := func(name string) string { return m[markup.SubexpIndex(name)] }
	switch {
	case group("auto") != "":
		return group("auto")
	case strings.HasPrefix(m[0], "["):
		return bracketed(group("words"), group("inline"), group("ref"), labels)
	}
	return m[0]
}

// bracketed is what brackets say. With no destination they are a link only
// when labels define their reference, else they are words.
func bracketed(words, dest, ref string, labels map[string]bool) string {
	name := label(cmp.Or(strings.Trim(ref, "[]"), words))
	words = unlink(words, labels)
	if dest != "" || labels[name] {
		return words
	}
	return "[" + words + "]" + ref
}
