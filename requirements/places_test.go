package requirements

// cspell:ignore Elts

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The packages a finding comes from: the engine's type and this repo's helper.
const (
	checkkitPath = "github.com/may-journal/fitness-runner/go/pkg/checkkit"
	helperPath   = "github.com/may-journal/fitness-checks/internal/findings"
)

// secondLine gives the reason a message may hold `line %d` past its start, by
// check or internal package and opening words.
var secondLine = map[string]string{
	"comment-structure: (comment): line %d":     "a comment is no file, so no annotation can point into it",
	"requirement: this THEN repeats the THEN":   "the finding sits on the repeat, and this names the first THEN",
	"workflow-reporting: job %s writes $%s":     "the finding sits on the job, and this names the step in it",
	"workflow-reporting: add `if: ${{ always()": "the finding sits on the job, and this names the step in it",
}

// checkSources are the Go files of every check program and of the internal
// packages they share, tests and the helper itself left out.
func checkSources(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("../cmd/*/*.go")
	mustDo(t, err)
	mustDo(t, filepath.WalkDir("../internal", func(p string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(p, ".go") {
			paths = append(paths, p)
		}
		return err
	}))
	paths = slices.DeleteFunc(paths, func(p string) bool {
		return strings.HasSuffix(p, "_test.go") || filepath.Dir(p) == "../internal/findings"
	})
	if len(paths) == 0 {
		t.Fatal("no check source found")
	}
	return paths
}

// scan reads one Go file of a check for findings built with no place.
type scan struct {
	fset *token.FileSet
	// check names the program the file belongs to.
	check string
	// kit and helper are the names the file gives checkkit and the helper.
	kit, helper string
	// faults are the places that fail, one line each.
	faults []string
	// used marks each secondLine entry a message needs.
	used map[string]bool
}

// scanSource scans src, the text of the Go file at path in check.
func scanSource(t *testing.T, check, path, src string) *scan {
	t.Helper()
	s := &scan{fset: token.NewFileSet(), check: check, used: map[string]bool{}}
	file, err := parser.ParseFile(s.fset, path, src, 0)
	mustDo(t, err)
	s.kit, s.helper = importName(file, checkkitPath), importName(file, helperPath)
	ast.Inspect(file, s.visit)
	return s
}

// scanCheck scans the Go file at path in a check's folder.
func scanCheck(t *testing.T, path string) *scan {
	t.Helper()
	src, err := os.ReadFile(path)
	mustDo(t, err)
	return scanSource(t, strings.TrimPrefix(filepath.Base(filepath.Dir(path)), "fitness-check-"), path, string(src))
}

// visit judges one node and keeps the walk going.
func (s *scan) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.CompositeLit:
		s.judgeLiteral(n)
	case *ast.CallExpr:
		s.judgeCall(n)
	case *ast.BinaryExpr:
		s.judgeJoined(n)
	case *ast.BasicLit:
		s.judgeMessage(n)
	}
	return true
}

// judgeLiteral fails a checkkit.Finding built by hand.
func (s *scan) judgeLiteral(lit *ast.CompositeLit) {
	if s.byHand(lit) {
		s.fail(lit, "a checkkit.Finding built by hand; use findings.At or findings.OnFile")
	}
}

// judgeJoined fails a sum whose right side opens with a line, since that side
// starts no message.
func (s *scan) judgeJoined(sum *ast.BinaryExpr) {
	right := sum.Y
	if call, ok := right.(*ast.CallExpr); ok && len(call.Args) > 0 {
		right = call.Args[0]
	}
	if opening, ok := text(right); ok && strings.HasPrefix(opening, "line %d") {
		s.fail(sum.Y, hidden)
	}
}

// namesLine matches the words that name a line, not `baseline %d`.
var namesLine = regexp.MustCompile(`\bline %d`)

// hides reports whether message names a line past its start.
func hides(message string) bool {
	at := namesLine.FindStringIndex(message)
	return at != nil && at[0] > 0
}

// judgeMessage fails a message that holds a line past its start, unless
// secondLine lists it.
func (s *scan) judgeMessage(lit *ast.BasicLit) {
	if message, ok := text(lit); ok && hides(message) && !s.excepted(message) {
		s.fail(lit, hidden)
	}
}

// hidden is the fault of a message that names a line the runner cannot read.
const hidden = "a message holds `line %d` past its start; open it with findings.Place"

// fail records a fault at n.
func (s *scan) fail(n ast.Node, why string) {
	s.faults = append(s.faults, s.fset.Position(n.Pos()).String()+": "+why)
}

// byHand reports whether lit builds a checkkit.Finding, on its own or as an
// element of a list that leaves out the type.
func (s *scan) byHand(lit *ast.CompositeLit) bool {
	if selects(lit.Type, s.kit, "Finding") {
		return true
	}
	return selects(element(lit.Type), s.kit, "Finding") && slices.ContainsFunc(lit.Elts, untyped)
}

// element is the type of what a list or map type holds, its pointer dropped,
// or nil for any other type.
func element(list ast.Expr) ast.Expr {
	var held ast.Expr
	switch list := list.(type) {
	case *ast.ArrayType:
		held = list.Elt
	case *ast.MapType:
		held = list.Value
	}
	if pointer, ok := held.(*ast.StarExpr); ok {
		return pointer.X
	}
	return held
}

// untyped reports whether e, or the value of its key, is a composite literal
// that leaves out its type.
func untyped(e ast.Expr) bool {
	if pair, ok := e.(*ast.KeyValueExpr); ok {
		e = pair.Value
	}
	lit, ok := e.(*ast.CompositeLit)
	return ok && lit.Type == nil
}

// judgeCall fails a helper call that gives no place: OnFile with an empty
// reason, or At on line 0.
func (s *scan) judgeCall(call *ast.CallExpr) {
	for name, bad := range map[string]struct{ second, why string }{
		"OnFile": {`""`, "findings.OnFile has no reason; say why no line fits"},
		"At":     {"0", "findings.At names line 0; use findings.OnFile with a reason"},
	} {
		if selects(call.Fun, s.helper, name) && argument(call, 1) == bad.second {
			s.fail(call, bad.why)
		}
	}
}

// argument is the source text of call's literal argument i, or "".
func argument(call *ast.CallExpr, i int) string {
	if i >= len(call.Args) {
		return ""
	}
	if lit, ok := call.Args[i].(*ast.BasicLit); ok {
		return lit.Value
	}
	return ""
}

// text is the value of e when it is a string literal.
func text(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

// excepted reports whether secondLine lists message, and marks the entry used.
func (s *scan) excepted(message string) bool {
	for entry := range secondLine {
		if strings.HasPrefix(s.check+": "+message, entry) {
			s.used[entry] = true
			return true
		}
	}
	return false
}

// importName is the name file gives the package at path, or "" when it does
// not import it.
func importName(file *ast.File, path string) string {
	for _, i := range file.Imports {
		if i.Path.Value != strconv.Quote(path) {
			continue
		}
		if i.Name != nil {
			return i.Name.Name
		}
		return path[strings.LastIndex(path, "/")+1:]
	}
	return ""
}

// selects reports whether e is pkg.name.
func selects(e ast.Expr, pkg, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || pkg == "" || s.Sel.Name != name {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == pkg
}
