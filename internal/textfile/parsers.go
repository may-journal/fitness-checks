// cspell:ignore hujson

package textfile

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/tailscale/hujson"
	"go.yaml.in/yaml/v3"
	"golang.org/x/net/html"
)

// lineStarts holds the byte offset where each line of a text starts.
type lineStarts []int

// startsOf indexes the lines of text.
func startsOf(text string) lineStarts {
	starts := lineStarts{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// line is the 1-based line that holds the byte before offset.
func (s lineStarts) line(offset int64) int {
	return sort.Search(len(s), func(i int) bool { return int64(s[i]) >= offset })
}

// jsonLines returns the string values of a JSON document, with comments and trailing commas allowed, or false for other text.
// A string catalog gives only each `value`, so no key or translator comment is copy.
func jsonLines(text string, catalog bool) (lines []Line, ok bool) {
	if !jsonLead.MatchString(text) {
		return nil, false
	}
	standard, err := hujson.Standardize([]byte(text))
	if err != nil {
		return nil, false
	}
	w := jsonWalk{dec: json.NewDecoder(bytes.NewReader(standard)), starts: startsOf(text), catalog: catalog}
	if w.value("") != nil {
		return nil, false
	}
	return w.lines, true
}

// jsonWalk reads a JSON document token by token, so each value keeps its line.
type jsonWalk struct {
	dec     *json.Decoder
	starts  lineStarts
	catalog bool
	lines   []Line
}

// value reads the next value, which sits under key, and keeps its strings.
func (w *jsonWalk) value(key string) error {
	tok, err := w.dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); ok {
		return w.members(delim == '{', key)
	}
	if text, ok := tok.(string); ok && w.holdsCopy(key) {
		w.lines = append(w.lines, valueLines(w.starts.line(w.dec.InputOffset()), text)...)
	}
	return nil
}

// holdsCopy reports whether a string under key is copy, which in a string catalog only a `value` is.
func (w *jsonWalk) holdsCopy(key string) bool {
	return !w.catalog || key == "value"
}

// members reads an object's or an array's members up to its closing bracket.
// An array's members sit under the array's own key.
func (w *jsonWalk) members(object bool, key string) error {
	for w.dec.More() {
		if object {
			name, err := w.dec.Token()
			if err != nil {
				return err
			}
			key, _ = name.(string)
		}
		if err := w.value(key); err != nil {
			return err
		}
	}
	_, err := w.dec.Token()
	return err
}

// yamlLines returns the string values of each document of a YAML file and never its keys, or false when one does not parse.
func yamlLines(text string) (lines []Line, ok bool) {
	dec := yaml.NewDecoder(strings.NewReader(text))
	for {
		var doc yaml.Node
		if err := dec.Decode(&doc); err != nil {
			return lines, errors.Is(err, io.EOF)
		}
		lines = append(lines, yamlValues(&doc)...)
	}
}

// yamlValues returns the lines of each string under n, leaving out every mapping key.
func yamlValues(n *yaml.Node) []Line {
	var lines []Line
	for i, child := range n.Content {
		if !yamlKey(n, i) {
			lines = append(lines, yamlValues(child)...)
		}
	}
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" {
		lines = append(lines, scalarLines(n)...)
	}
	return lines
}

// yamlKey reports whether child i of n is a mapping key, as every other child of a mapping is.
func yamlKey(n *yaml.Node, i int) bool {
	return n.Kind == yaml.MappingNode && i%2 == 0
}

// scalarLines returns the lines of one YAML string, numbered as the file numbers them.
// A literal block starts on the line after its marker, and any other string sits on the line it opens on.
func scalarLines(n *yaml.Node) []Line {
	if n.Style&yaml.LiteralStyle == 0 {
		return valueLines(n.Line, n.Value)
	}
	return values(split(n.Value, func(i int) int { return n.Line + 1 + i }))
}

// tabLines returns each cell of a tab-separated file, which quotes nothing.
func tabLines(text string) ([]Line, bool) {
	var lines []Line
	for i, row := range strings.Split(text, "\n") {
		for _, cell := range strings.Split(row, "\t") {
			lines = append(lines, valueLines(i+1, cell)...)
		}
	}
	return lines, true
}

// commaLines returns each cell of a comma-separated file; ok is false when it does not parse.
func commaLines(text string) (lines []Line, ok bool) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	for {
		record, err := r.Read()
		if err != nil {
			return lines, errors.Is(err, io.EOF)
		}
		for i, cell := range record {
			num, _ := r.FieldPos(i)
			lines = append(lines, valueLines(num, cell)...)
		}
	}
}

// The elements a markup reader treats apart, and the attributes whose value a person reads.
var (
	// inline elements carry a paragraph on.
	inline = set("a", "abbr", "b", "bdi", "bdo", "cite", "em", "i", "img", "mark", "q", "s", "small", "span", "strong", "sub", "sup", "time", "u", "wbr")
	// unread elements hold code.
	unread    = set("script", "style", "pre", "code", "kbd", "samp", "var", "textarea", "template")
	copyAttrs = set("alt", "title", "placeholder", "aria-label")
)

// headingTag names a heading element, h1 to h6.
var headingTag = regexp.MustCompile(`^h[1-6]$`)

// set is the set of names.
func set(names ...string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// markup folds the tokens of an HTML or XML document into lines of copy.
type markup struct {
	lines []Line
	// labels holds the attribute values a person reads, kept apart so none splits a paragraph.
	labels []Line
	// line is the line the next token starts on.
	line int
	// unread counts the open elements whose text is code.
	unread int
	// item and open say the text sits in a list item, and carries on an open paragraph.
	item, open bool
	// heading says the text sits in a heading element.
	heading bool
}

// markupLines returns the text a reader of an HTML or XML document sees, with the attributes read aloud or shown.
// Text in one block joins into a paragraph, and code, scripts and styles are left out.
func markupLines(text string) []Line {
	m := &markup{line: 1}
	z := html.NewTokenizer(strings.NewReader(text))
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			return append(headings(m.lines), m.labels...)
		}
		raw := string(z.Raw())
		m.token(z, kind, raw)
		m.line += strings.Count(raw, "\n")
	}
}

// token follows one token: text adds lines, and a tag changes where the next text sits.
func (m *markup) token(z *html.Tokenizer, kind html.TokenType, raw string) {
	switch kind {
	case html.TextToken:
		m.text(raw)
	case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
		m.tag(z, kind)
	}
}

// text adds each line of a text node that holds a word.
func (m *markup) text(raw string) {
	if m.unread > 0 {
		return
	}
	for i, part := range strings.Split(html.UnescapeString(raw), "\n") {
		line, ok := copyLine(m.line+i, part)
		if !ok {
			continue
		}
		m.lines, m.open = append(m.lines, m.place(line)), true
	}
}

// place marks where line sits: in a list item or a heading, and whether it carries on the open paragraph.
// A line opens a block unless it carries one on, though an item stays in its list.
func (m *markup) place(line Line) Line {
	line.Item, line.Cont, line.Heading = line.Item || m.item, m.open, m.heading
	line.Gap, line.Start = !m.open && !line.Item, len(m.lines) == 0
	return line
}

// tag follows one tag, then adds the copy its attributes hold.
func (m *markup) tag(z *html.Tokenizer, kind html.TokenType) {
	raw, hasAttr := z.TagName()
	name := string(raw)
	m.nest(name, depthStep(kind))
	if kind != html.EndTagToken && hasAttr {
		m.attrs(z, name)
	}
}

// depthStep is how a tag changes its element's depth: one in, one out, or none for a tag that closes itself.
func depthStep(kind html.TokenType) int {
	switch kind {
	case html.StartTagToken:
		return 1
	case html.EndTagToken:
		return -1
	}
	return 0
}

// nest tracks the unread elements and list items a tag opens or closes.
// Any tag but an inline or unread one ends the open paragraph.
func (m *markup) nest(name string, step int) {
	switch {
	case unread[name]:
		m.unread = max(0, m.unread+step)
	case name == "li":
		m.item, m.open = step >= 0, false
	case headingTag.MatchString(name):
		m.heading, m.open = step > 0, false
	case !inline[name]:
		m.open = false
	}
}

// attrs adds the value of each attribute of the tag name that a person reads.
func (m *markup) attrs(z *html.Tokenizer, name string) {
	for more := true; more; {
		var key, val []byte
		key, val, more = z.TagAttr()
		if readAttr(name, string(key)) {
			m.labels = append(m.labels, valueLines(m.line, string(val))...)
		}
	}
}

// readAttr reports an attribute a person reads: a label on any tag, or a meta tag's content.
func readAttr(tag, key string) bool {
	return copyAttrs[key] || tag == "meta" && key == "content"
}
