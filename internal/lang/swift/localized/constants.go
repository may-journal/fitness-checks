package localized

import (
	"regexp"
	"slices"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// constantName ends the code before a constant's literal: its name, and its
// type when it states one.
var constantName = regexp.MustCompile(`\blet\s+(\w+)\s*(?::\s*String\s*)?=\s*$`)

// constantEnd follows a literal that is the constant's whole value.
var constantEnd = regexp.MustCompile(`^[ \t]*(?:[\n;}]|$)`)

// constants maps a literal, as written, to the names of the Swift constants
// that hold it.
type constants map[string][]string

// readConstants reads the string constants of root's Swift files.
func readConstants(root string) (constants, error) {
	all := constants{}
	for _, file := range walkfs.FilesByExt(root, swift.Ext) {
		src, err := comments.CodeFile(root, file)
		if err != nil {
			return nil, err
		}
		all.addFrom(string(src))
	}
	return all, nil
}

// addFrom adds the constants src declares.
func (all constants) addFrom(src string) {
	code, literals := swift.Literals(src)
	for _, lit := range literals {
		name := constantName.FindStringSubmatch(code[:lit.Start])
		if name == nil || !constantEnd.MatchString(src[lit.End:]) || slices.Contains(all[lit.Source], name[1]) {
			continue
		}
		all[lit.Source] = append(all[lit.Source], name[1])
	}
}
