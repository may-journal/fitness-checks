//cspell:words uncaptioned

package main

import (
	"strings"
	"testing"
)

// page is the website words of a release, from line 9 of the file that holds it.
const page = `"website": {
"title": "Shop 1.3", "description": "Buy a pear.", "line": "Pears.", "text": "Fresh.", "note": "iPhone", "cover": "basket", "black": true,
"sides": {"before": {"label": "1.2", "says": "Shop 1.2"}, "after": {"label": "1.3", "says": "Shop"}},
"kept": {"1.2": "No test takes it again."},
"pictures": {"basket": {"moment": "sold", "alt": "a basket"}, "pear": {"sample": "pear", "cut": [1, 2, 3, 4], "width": 900}},
"hero": {"kind": "typing", "name": "buying", "screen": "basket", "saved": [1, 2, 3, 4], "lines": [{"keys": 4, "box": {"part": "Pear"}}]},
"scenes": [
{"feature": "0101.1-sold", "place": "Shop", "time": "Noon", "before": "basket", "after": "pear",
"animation": {"kind": "regroup", "flights": [{"at": 0.5, "from": [1, 2, 3, 4], "to": {"part": "Pear", "nth": 2, "box": [0, 0]}}], "ink": [{"at": 1, "box": [1, 2, 3, 4]}]},
"closeUps": [{"name": "price", "line": "See it.", "shape": 1.5, "before": {"alt": "none"}, "after": {"alt": "a price", "at": {"part": "Pear"}}}]},
{"headline": "Look.", "place": "Shop", "time": "Noon", "before": "basket", "after": "pear",
"animation": {"kind": "swipe", "closed": "pear", "note": "(swipe)", "up": 2, "parts": {"top": 1, "bottom": 2, "bar": 3, "panel": 4}, "found": {"before": [1, 2, 3, 4], "after": [1, 2, 3, 4]}},
"closeUps": []}
],
"devices": {"headline": "Anywhere.", "place": "Shop", "time": "Noon", "kept": "1.2", "pages": [{"button": "Pay", "name": "pay", "moment": "paid"}]},
"end": {"line": "Fade out.", "text": "Bye."}
}`

// onSite is the release file of the shop, with these website words after its one feature.
func onSite(words string) map[string]string {
	return map[string]string{releaseFile: strings.Replace(shows("0101.1", "sold"), "}]\n", "}],\n"+words+"\n", 1)}
}

// slip is a mistake in the page, and what the check says of it.
type slip struct {
	was, is string
	line    int
	says    string
}

// slips fails t unless each mistake has one finding.
func slips(t *testing.T, all ...slip) {
	t.Helper()
	for _, one := range all {
		if !strings.Contains(page, one.was) {
			t.Fatalf("the page has no %s", one.was)
		}
		fails(t, onSite(strings.Replace(page, one.was, one.is, 1)), releaseFile, one.line, one.says)
	}
}

func Test0002_1(t *testing.T) {
	t.Parallel()
	passes(t, onSite(page), "")
	const loop = `"hero": {"kind": "loop", "name": "buying", "day": "basket", "heading": [1, 2], "open": "pear", "behind": "pear", "taken": "Noon",
"blank": "Add", "caption": ["A pear"], "unsaved": "Unsaved", "save": "Save", "saved": "Saved", "undone": {"captioned": "1", "uncaptioned": "2"}},`
	start, rest, _ := strings.Cut(page, `"hero"`)
	_, rest, _ = strings.Cut(rest, "\n")
	passes(t, onSite(start+loop+"\n"+rest), "")
	// The pictures of the release before come from its tag, or are kept.
	passes(t, onSite(strings.Replace(page, `"kept": "1.2", "pages"`, `"tag": "v1.2.0", "pages"`, 1)), "")
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	slips(t,
		slip{`"title"`, `"Title": "", "title"`, 10, `no key "Title" here`},
		slip{`"alt": "a basket"`, `"alts": "a basket"`, 13, "use one of alt, cut, kept, moment, sample, tag, width"},
		slip{`"at": 0.5`, `"at": 0.5, "flies": true`, 17, `no key "flies" here`},
		slip{`"nth": 2`, `"times": 2`, 17, "use one of box, nth, part"},
	)
}

func Test0002_3(t *testing.T) {
	t.Parallel()
	slips(t,
		slip{`"title": "Shop 1.3", `, "", 9, `"website" has no "title"`},
		slip{`{"alt": "none"}`, "{}", 18, `"before" has no "alt"`},
		slip{`"up": 2, `, "", 20, `"animation" has no "up"`},
	)
}

func Test0002_4(t *testing.T) {
	t.Parallel()
	t.Run("0002.4.1 another kind of value", func(t *testing.T) {
		slips(t,
			slip{`"Shop 1.3"`, "null", 10, `"title" is null here`},
			slip{`"Shop 1.3"`, "1.3", 10, "make it text"},
			slip{"true", `"yes"`, 10, "make it true or false"},
			slip{"[1, 2, 3, 4]", `"1 2 3 4"`, 13, "make it a list"},
			slip{`"cut": [1,`, `"cut": [false,`, 13, `"cut" is true or false here`},
			slip{`{"part": "Pear"}`, `"Pear"`, 14, "make it an object"},
			slip{`"nth": 2`, `"nth": "2"`, 17, "make it a number"},
		)
		fails(t, onSite(`"website": ["Pears."]`), releaseFile, 9, "make it an object")
	})
	t.Run("0002.4.2 an animation that is none of its own", func(t *testing.T) {
		slips(t,
			slip{`"kind": "swipe"`, `"kind": "spin"`, 20, "use one of regroup, swipe"},
			slip{`"kind": "typing", `, "", 14, `"hero" has no animation ""`},
		)
	})
}
