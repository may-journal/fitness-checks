package localized

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// Swaps recognizes the edits localized-text and repeated-string-literals ask
// a test for. Typed words become a reference to their catalog entry, or to a
// constant holding the same text.
type Swaps struct {
	known entries
	// reference matches an entry read through the repo's reference type.
	reference string
	constants constants
}

// memberCall matches an entry's name, with the arguments of a call that
// holds no other call.
const memberCall = `(?:\.\w+)+(?:\([^()]*\))?`

// ReadSwaps reads root's constants, and its catalogs when the repo names a
// reference to them.
func ReadSwaps(root string) (Swaps, error) {
	held, err := readConstants(root)
	if err != nil {
		return Swaps{}, err
	}
	name, err := catalogReference(root)
	if err != nil || name == "" {
		return Swaps{constants: held}, err
	}
	known, err := readCatalogs(root, walkfs.FilesByExt(root, catalogExt))
	return Swaps{known, regexp.QuoteMeta(name) + memberCall, held}, err
}

// catalogReference is the reference type the repo names, or "".
func catalogReference(root string) (string, error) {
	file, err := section.Load(root)
	if err != nil || file == nil {
		return "", err
	}
	return strings.TrimSpace(file.LocalizedText.Reference), nil
}

// Only reports whether after is before with nothing else changed than
// typed words swapped for references, comments, and spacing outside
// literals.
func (s Swaps) Only(before, after string) bool {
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
	forms := []string{regexp.QuoteMeta(p.source)}
	if _, ok := s.known[p.text]; ok {
		forms = append(forms, s.reference)
	}
	if names := s.constants[p.source]; len(names) > 0 {
		forms = append(forms, `(?:\w*\.)*(?:`+strings.Join(names, `|`)+`)`)
	}
	return `(?:` + strings.Join(forms, `|`) + `)`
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
