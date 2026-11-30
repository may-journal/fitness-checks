// Package toggle judges the toggle-owned-variants check. A Storybook catalog
// keeps one page per requirement state. A `#Preview` that sets what the
// header toggles show, or is named for it, is a page to delete.
package toggle

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// Name is the check's name.
const Name = "toggle-owned-variants"

// previewStart matches the `#Preview` macro in a code view.
var previewStart = regexp.MustCompile(`#Preview\b`)

// Run judges every Swift file under root with the repo's config.
func Run(root string, _ []string) (checkkit.Result, error) {
	cfg, problems, err := loadConfig(root)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	files := walkfs.InScope(walkfs.FilesByExt(root, swift.Ext))
	findings := problems
	for _, file := range files {
		src, err := comments.CodeFile(root, file)
		if err != nil {
			return checkkit.Result{}, err
		}
		findings = append(findings, judge(file, string(src), cfg)...)
	}
	if len(findings) > 0 {
		return checkkit.Fail(len(files), findings...), nil
	}
	return checkkit.Pass(len(files)), nil
}

// judge returns one file's findings: a preview that calls a toggle-owned
// modifier or whose name holds a toggle-owned word.
func judge(file, src string, cfg settings) []string {
	code, literals := swift.Literals(src)
	starts := map[int]swift.Literal{}
	for _, lit := range literals {
		starts[lit.Start] = lit
	}
	var out []string
	for _, m := range previewStart.FindAllStringIndex(code, -1) {
		name, body := preview(src, code, m[1], starts)
		if cfg.allowed(file, name) || !cfg.owned(name, body) {
			continue
		}
		line := strings.Count(code[:m[0]], "\n") + 1
		out = append(out, fmt.Sprintf("%s:%d - %s sets what a toggle shows; delete it and use the toggle", file, line, label(name)))
	}
	return out
}

// label names a preview in a failure.
func label(name string) string {
	if name == "" {
		return "preview"
	}
	return fmt.Sprintf("preview %q", name)
}

// preview returns the name a `#Preview` ending at i passes first, read from
// src since the code view blanks it. It also returns the call arguments plus
// trailing closure as one code view.
func preview(src, code string, i int, starts map[int]swift.Literal) (string, string) {
	i = skipSpace(code, i)
	name, end := "", i
	if i < len(code) && code[i] == '(' {
		if lit, ok := starts[skipSpace(src, i+1)]; ok {
			name = lit.Text
		}
		end = closing(code, i+1)
		if end < len(code) {
			end++
		}
	}
	return name, code[i:closure(code, end)]
}

// closure returns where the trailing closure starting at or after i ends,
// or i when none follows.
func closure(code string, i int) int {
	at := skipSpace(code, i)
	if at >= len(code) || code[at] != '{' {
		return i
	}
	return min(closing(code, at+1)+1, len(code))
}

// closing returns the index of the bracket that closes the one opened just
// before i, or the end of code.
func closing(code string, i int) int {
	depth := 1
	for ; i < len(code); i++ {
		switch code[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(code)
}

// skipSpace returns the first index at or after i that is not white space.
func skipSpace(code string, i int) int {
	for i < len(code) && strings.IndexByte(" \t\r\n", code[i]) >= 0 {
		i++
	}
	return i
}
