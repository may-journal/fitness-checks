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
// code span, an image or an escaped character.
var markup = regexp.MustCompile("(?P<code>``(?:[^`]|`[^`])+``|`[^`]+`)" +
	`|\\.` +
	`|!\[` + linkText + `\](?:` + inline + `|\[[^\[\]]*\])?` +
	`|\[(?P<words>` + linkText + `)\](?:(?P<inline>` + inline + `)|(?P<ref>\[[^\[\]]*\]))?` +
	`|<(?P<auto>(?:https?://|mailto:)[^\s<>]*)>`)

// unlinked is doc with each link read as its words alone, so linking or
// unlinking the same words changes no wording. A link's destination and title
// are not words.
func unlinked(doc string) string {
	parts := blocks(comments.WithoutHTMLComments(doc))
	links := newReader(parts)
	for i, b := range parts {
		if b.prose {
			parts[i].text = links.unlink(b.text)
		}
	}
	return links.unused(parts)
}

// newReader is a reader of the labels parts define.
func newReader(parts []block) reader {
	r := reader{defined: map[string]bool{}, used: map[string]bool{}}
	for _, b := range parts {
		r.defined[b.label] = b.label != ""
	}
	return r
}

// unused joins parts without the definitions a link used. One no link uses
// stays as words, so links taken off it still need a test until it goes too.
func (r reader) unused(parts []block) string {
	var out strings.Builder
	for _, b := range parts {
		if !r.used[b.label] {
			out.WriteString(b.text)
		}
	}
	return out.String()
}

// reader reads the links of one doc: the labels it defines, and those a link
// has used.
type reader struct {
	defined, used map[string]bool
}

// unlink replaces each link in text with its words.
func (r reader) unlink(text string) string {
	return markup.ReplaceAllStringFunc(text, func(found string) string {
		return r.read(markup.FindStringSubmatch(found))
	})
}

// read is what one match of markup says: a link's words, else the match as it
// stands.
func (r reader) read(m []string) string {
	group := func(name string) string { return m[markup.SubexpIndex(name)] }
	switch {
	case group("auto") != "":
		return group("auto")
	case strings.HasPrefix(m[0], "["):
		return r.bracketed(group("words"), group("inline"), group("ref"))
	}
	return m[0]
}

// bracketed is what brackets say. With no destination they are a link only
// when the doc defines their reference, else they are words.
func (r reader) bracketed(words, dest, ref string) string {
	name := label(cmp.Or(strings.Trim(ref, "[]"), words))
	words = r.unlink(words)
	switch {
	case dest != "":
		return words
	case r.defined[name]:
		r.used[name] = true
		return words
	}
	return "[" + words + "]" + ref
}

// label is a reference label as Markdown matches it: case and spacing aside.
func label(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}
