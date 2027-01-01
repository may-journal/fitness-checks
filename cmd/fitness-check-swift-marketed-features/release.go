package main

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
)

// keys are the keys an object may hold, each with those of the objects in it.
// A nil value holds no object that this check reads.
type keys map[string]keys

// releaseKeys are the keys a release file defines, as in:
//
//	{
//	  "release": "1.3",
//	  "features": [
//	    {"requirement": "0102.1", "moment": "saved", "headline": "Save it in one tap.", "show": ["store"]}
//	  ]
//	}
var releaseKeys = keys{
	"release": nil,
	// website.go judges this one by its shape.
	"website": nil,
	"features": {
		"requirement": nil,
		"moment":      nil,
		"headline":    nil,
		"closeUps":    nil,
		"show":        nil,
		"compare":     {"app": nil, "moment": nil},
	},
}

// node is one JSON value and the line it is on.
type node struct {
	line int
	// token is the value itself, or the bracket that opens it.
	token json.Token
	// opens is the bracket of an object or a list, and text the value of a string.
	opens json.Delim
	text  string
	// fields are the keys of an object, and items the values of a list.
	fields []field
	items  []node
}

// field is one key of an object, the line it is on, and its value.
type field struct {
	name  string
	line  int
	value node
}

// at is the value of key name, or an empty one on the object's own line. The
// last of a repeated key counts, as Go reads it.
func (n node) at(name string) node {
	for _, f := range slices.Backward(n.fields) {
		if f.name == name {
			return f.value
		}
	}
	return node{line: n.line}
}

// has says whether the object holds key name.
func (n node) has(name string) bool {
	return slices.ContainsFunc(n.fields, func(f field) bool { return f.name == name })
}

// parser reads JSON and keeps the line of each value.
type parser struct {
	*json.Decoder
	text string
}

// parse reads text as one JSON value. On an error the node holds the line of
// what is wrong.
func parse(text string) (node, error) {
	var whole json.RawMessage
	if err := json.Unmarshal([]byte(text), &whole); err != nil {
		var syntax *json.SyntaxError
		errors.As(err, &syntax)
		return node{line: lineAt(text, syntax.Offset)}, err
	}
	p := parser{json.NewDecoder(strings.NewReader(text)), text}
	p.UseNumber()
	return p.value(), nil
}

// lineAt is the line that holds the byte before offset.
func lineAt(text string, offset int64) int {
	return strings.Count(text[:max(offset-1, 0)], "\n") + 1
}

// token reads the next token of a text known to be JSON.
func (p parser) token() (json.Token, int) {
	token, _ := p.Token()
	return token, lineAt(p.text, p.InputOffset())
}

// value reads the next value.
func (p parser) value() node {
	token, line := p.token()
	n := node{line: line, token: token}
	n.text, _ = token.(string)
	if n.opens, _ = token.(json.Delim); n.opens == 0 {
		return n
	}
	for p.More() {
		if n.opens == '[' {
			n.items = append(n.items, p.value())
		} else {
			key, line := p.token()
			n.fields = append(n.fields, field{key.(string), line, p.value()})
		}
	}
	p.token()
	return n
}

// stray is a key that nothing defines, and the ones that its object may hold.
type stray struct {
	name, known string
	line        int
}

// unknown lists each key in n, and in the lists and objects it holds, that
// known leaves out.
func unknown(n node, known keys) []stray {
	var out []stray
	for _, f := range n.fields {
		inner, ok := known[f.name]
		if !ok {
			out = append(out, stray{f.name, strings.Join(slices.Sorted(maps.Keys(known)), ", "), f.line})
		}
		if inner != nil {
			out = append(out, unknown(f.value, inner)...)
		}
	}
	for _, item := range n.items {
		out = append(out, unknown(item, known)...)
	}
	return out
}
