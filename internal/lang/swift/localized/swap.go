package localized

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// Swaps recognizes the edit localized-text asks a test for: a catalog
// entry's words replaced by a reference to that catalog.
type Swaps struct {
	known entries
	// reference matches an entry read through the repo's reference type.
	reference string
}

// memberCall matches an entry's name, with the arguments of a call that
// holds no other call.
const memberCall = `(?:\.\w+)+(?:\([^()]*\))?`

// ReadSwaps reads root's catalogs and reference. Without a catalog or a
// named reference, no edit is such a swap.
func ReadSwaps(root string) (Swaps, error) {
	file, err := section.Load(root)
	if err != nil || file == nil {
		return Swaps{}, err
	}
	name := strings.TrimSpace(file.LocalizedText.Reference)
	if name == "" {
		return Swaps{}, nil
	}
	known, err := readCatalogs(root, walkfs.FilesByExt(root, catalogExt))
	return Swaps{known, regexp.QuoteMeta(name) + memberCall}, err
}

// Only reports whether after is before with nothing else changed than
// catalog words swapped for references, comments, and spacing outside
// literals.
func (s Swaps) Only(before, after string) bool {
	if len(s.known) == 0 {
		return false
	}
	var allowed, now strings.Builder
	for _, p := range parts(before) {
		allowed.WriteString(s.allowed(p))
	}
	for _, p := range parts(after) {
		now.WriteString(p.source)
	}
	pattern, err := regexp.Compile(`^` + allowed.String() + `$`)
	return err == nil && pattern.MatchString(now.String())
}

// part is a piece of Swift source: code without its spacing, or a literal
// as written, whose words are text.
type part struct{ source, text string }

// allowed is the pattern of what part p may become.
func (s Swaps) allowed(p part) string {
	same := regexp.QuoteMeta(p.source)
	if _, ok := s.known[p.text]; ok {
		return `(?:` + same + `|` + s.reference + `)`
	}
	return same
}

// parts splits src into code and literals, in order. Comments go first,
// since a line break ends one and code here drops its line breaks.
func parts(src string) []part {
	src = string(comments.CodeView("test"+swift.Ext, []byte(src)))
	_, literals := swift.Literals(src)
	var out []part
	at := 0
	for _, lit := range literals {
		if lit.Start < at {
			continue // it stands in the interpolation of the one before
		}
		out = append(out, part{source: compact(src[at:lit.Start])}, part{lit.Source, lit.Text})
		at = lit.End
	}
	return append(out, part{source: compact(src[at:])})
}

// compact is code with its spaces and line breaks dropped.
func compact(code string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, code)
}
