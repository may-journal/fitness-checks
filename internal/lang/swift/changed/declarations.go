package changed

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// declares matches a type or an extension, up to the brace that opens its
	// body.
	declares = regexp.MustCompile(`\b(struct|class|enum|actor|extension)\s+([A-Za-z_][\w.]*)[^{};]*\{`)
	// member matches the keyword of a member that is no type.
	member = regexp.MustCompile(`\b(?:case|func|var|let|init|subscript)\b`)
	// enumCase matches the keyword of an enum's case.
	enumCase = regexp.MustCompile(`\bcase\b`)
	// innerBraces matches a pair of braces with none inside.
	innerBraces = regexp.MustCompile(`\{[^{}]*\}`)
)

// members follow class as a modifier, so they name no type.
var members = []string{"func", "var", "let", "subscript"}

// declaration is one type or extension and where it sits in its file.
type declaration struct {
	kind, name string
	// start is its keyword, open the brace of its body, and end the offset
	// past that body.
	start, open, end int
	// outer is the declaration around it, nil for none.
	outer *declaration
	// topLevel is true when no brace is open around it.
	topLevel bool
}

// declarations lists the types and extensions of code, a view with comments
// and strings blanked, in source order.
func declarations(code string) []*declaration {
	var out []*declaration
	opens := map[int]*declaration{}
	for _, m := range declares.FindAllStringSubmatchIndex(code, -1) {
		d := &declaration{kind: code[m[2]:m[3]], name: code[m[4]:m[5]], start: m[0], open: m[1] - 1, end: len(code)}
		if !slices.Contains(members, d.name) {
			opens[d.open] = d
			out = append(out, d)
		}
	}
	nest(code, opens)
	return out
}

// nest sets where each declaration ends and what is around it. The key of
// opens is the brace that opens its body.
func nest(code string, opens map[int]*declaration) {
	var stack []*declaration
	for i := range len(code) {
		switch code[i] {
		case '{':
			stack = append(stack, opens[i].within(stack))
		case '}':
			stack = closed(stack, i+1)
		}
	}
}

// within records the open braces around d, and returns d. A plain brace is a
// nil declaration.
func (d *declaration) within(stack []*declaration) *declaration {
	if d == nil {
		return nil
	}
	d.topLevel = len(stack) == 0
	for _, around := range stack {
		if around != nil {
			d.outer = around
		}
	}
	return d
}

// closed drops the innermost open brace, whose declaration ends at end.
func closed(stack []*declaration, end int) []*declaration {
	if len(stack) == 0 {
		return nil
	}
	last := len(stack) - 1
	if stack[last] != nil {
		stack[last].end = end
	}
	return stack[:last]
}

// around returns the innermost of declared that holds offset at, or nil.
func around(declared []*declaration, at int) *declaration {
	var inner *declaration
	for _, d := range declared {
		if d.open < at && at < d.end {
			inner = d
		}
	}
	return inner
}

// namespace reports whether d is an enum without cases, which only groups
// other declarations.
func (d *declaration) namespace(code string) bool {
	return d.kind == "enum" && !enumCase.MatchString(d.own(code))
}

// addsMembers reports whether d holds more than types.
func (d *declaration) addsMembers(code string) bool {
	return member.MatchString(d.own(code))
}

// own is d's body without what the braces in it hold.
func (d *declaration) own(code string) string {
	body := strings.TrimSuffix(code[d.open+1:d.end], "}")
	for innerBraces.MatchString(body) {
		body = innerBraces.ReplaceAllString(body, "")
	}
	return body
}
