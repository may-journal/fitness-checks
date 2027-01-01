//cspell:words uncaptioned

package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// shape is what a value under `website` may be. The zero shape is text.
type shape struct {
	// is names the kind of the value, as a finding says it.
	is string
	// fields are the keys of an object. One whose name ends in ? may be left out.
	fields map[string]shape
	// each is the shape of every item of a list, or of every value of an object that names its own keys.
	each *shape
	// kinds are the shapes an object may have, by what its `kind` says.
	kinds map[string]shape
	// or is the other shape that the value may have.
	or *shape
}

const (
	anObject = "an object"
	aList    = "a list"
	aNumber  = "a number"
	aText    = "text"
	aFlag    = "true or false"
)

func object(fields map[string]shape) shape { return shape{is: anObject, fields: fields} }
func named(each shape) shape               { return shape{is: anObject, each: &each} }
func list(each shape) shape                { return shape{is: aList, each: &each} }
func byKind(kinds map[string]shape) shape  { return shape{is: anObject, kinds: kinds} }

var (
	text    = shape{is: aText}
	number  = shape{is: aNumber}
	flag    = shape{is: aFlag}
	numbers = list(number)
	// place is where something is on a screen: a box in percent, or a part of the screen by its label.
	place = shape{is: anObject, fields: map[string]shape{"part": text, "nth?": number, "box?": numbers}, or: &numbers}
	marks = list(object(map[string]shape{"at": number, "box": place}))
	side  = object(map[string]shape{"label": text, "says": text})
	half  = object(map[string]shape{"alt": text, "at?": place, "of?": text})
)

// website is the page of a release.
var website = object(map[string]shape{
	"title": text, "description": text, "line": text, "text": text, "note": text, "cover": text, "black?": flag,
	"sides": object(map[string]shape{"before": side, "after": side}),
	"kept":  named(text),
	"pictures": named(object(map[string]shape{
		"alt?": text, "moment?": text, "kept?": text, "sample?": text, "tag?": text, "cut?": numbers, "width?": number,
	})),
	"hero": byKind(map[string]shape{"loop": loop, "typing": typing}),
	"scenes": list(object(map[string]shape{
		"feature?": text, "headline?": text, "place": text, "time": text, "before": text, "after": text,
		"animation": byKind(map[string]shape{"regroup": regroup, "swipe": swipe}),
		"closeUps":  list(object(map[string]shape{"name": text, "line": text, "shape?": number, "before": half, "after": half})),
	})),
	"devices?": object(map[string]shape{
		"headline": text, "place": text, "time": text, "kept?": text, "tag?": text,
		"pages": list(object(map[string]shape{"button": text, "name": text, "moment": text})),
	}),
	"end": object(map[string]shape{"line": text, "text": text}),
})

// The animations of a hero and of a scene.
var (
	loop = object(map[string]shape{
		"kind": text, "name": text, "day": text, "heading": place, "open": text, "behind": text, "taken": text,
		"blank": text, "caption": list(text), "unsaved": text, "save": text, "saved": text,
		"undone": object(map[string]shape{"captioned": text, "uncaptioned": text}),
	})
	typing = object(map[string]shape{
		"kind": text, "name": text, "screen": text, "saved": place,
		"lines": list(object(map[string]shape{"keys": number, "box": place})),
	})
	regroup = object(map[string]shape{
		"kind": text, "black?": flag, "card?": flag, "ink?": marks,
		"flights": list(object(map[string]shape{
			"at": number, "words?": number, "photo?": text, "below?": flag, "melts?": flag, "from": place, "to": place, "whole?": place,
		})),
		"unwritten?": object(map[string]shape{"at": number, "box": place, "photo": text}),
	})
	swipe = object(map[string]shape{
		"kind": text, "closed": text, "note": text, "up": number,
		"parts": object(map[string]shape{"top": number, "bottom": number, "bar": number, "panel": number}),
		"found": object(map[string]shape{"before": place, "after": place}),
	})
)

// kind names what a value is, as a shape does.
func (n node) kind() string {
	switch n.token.(type) {
	case json.Number:
		return aNumber
	case string:
		return aText
	case bool:
		return aFlag
	}
	return map[json.Delim]string{'{': anObject, '[': aList, 0: "null"}[n.opens]
}

// fit is the one of its two shapes that n has the kind of, or the first.
func (s shape) fit(n node) shape {
	if s.or != nil && n.kind() == s.or.is {
		return *s.or
	}
	return s
}

// website judges the value of key name, and all it holds, by its shape.
func (j *judge) website(file, name string, n node, s shape) {
	s = s.fit(n)
	switch {
	case n.kind() != s.is:
		j.fails(file, n.line, "wrong-kind", fmt.Sprintf("%q is %s here", name, n.kind()), "make it "+s.is)
	case s.kinds != nil:
		j.animation(file, name, n, s.kinds)
	case s.fields != nil:
		j.fields(file, name, n, s.fields)
	default:
		j.held(file, name, n, s.each)
	}
}

// animation judges an object by the one of kinds that it names.
func (j *judge) animation(file, name string, n node, kinds map[string]shape) {
	kind := n.at("kind")
	if known, ok := kinds[kind.text]; ok {
		j.website(file, name, n, known)
		return
	}
	j.fails(file, kind.line, "unknown-animation", fmt.Sprintf("%q has no animation %q", name, kind.text),
		"use one of "+strings.Join(slices.Sorted(maps.Keys(kinds)), ", "))
}

// held judges the items of a list, or the values of an object that names its own keys.
func (j *judge) held(file, name string, n node, each *shape) {
	for _, item := range n.items {
		j.website(file, name, item, *each)
	}
	for _, f := range n.fields {
		j.website(file, f.name, f.value, *each)
	}
}

// fields judges each key of an object, and finds the ones it lacks.
func (j *judge) fields(file, name string, n node, fields map[string]shape) {
	known := keys{}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		bare := strings.TrimSuffix(key, "?")
		known[bare] = nil
		if n.has(bare) {
			j.website(file, bare, n.at(bare), fields[key])
		} else if bare == key {
			j.fails(file, n.line, "missing-key", fmt.Sprintf("%q has no %q", name, bare), "add it")
		}
	}
	j.strays(file, unknown(node{fields: n.fields}, known))
}
