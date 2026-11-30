package layout

import (
	"cmp"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node/javascript"
)

// jsxExts are the endings whose closing tags the lexer must read as tags.
var jsxExts = []string{".jsx", ".tsx"}

// references lists each module path a product source imports, exports
// from or requires, resolved to the repo path it reaches. A path that
// leaves the repo, such as an installed package, reaches nothing.
func (r *reader) references() []codemodel.Reference {
	var refs []codemodel.Reference
	for _, file := range codemodel.FilesWith(r.repo.Product, node.ScriptExts...) {
		if node.ScriptTest(file) || ignored(file) {
			continue
		}
		refs = append(refs, r.fileReferences(file)...)
	}
	return refs
}

func (r *reader) fileReferences(file string) []codemodel.Reference {
	src := strings.Join(r.repo.Read(file), "\n")
	lines := codemodel.NewLineIndex(src)
	var refs []codemodel.Reference
	for _, spec := range specifiers(lex(file, src)) {
		if to := r.resolve(file, spec.Text); to != "" {
			refs = append(refs, codemodel.Reference{At: codemodel.Location{Path: file, Line: lines.Line(spec.Pos)}, To: to})
		}
	}
	return refs
}

func lex(file, src string) []javascript.Token {
	if slices.Contains(jsxExts, path.Ext(file)) {
		return javascript.LexJSX(src)
	}
	return javascript.Lex(src)
}

// specifiers are the module path literals of import and export from
// clauses, side-effect imports, and require or dynamic import calls.
func specifiers(tokens []javascript.Token) []javascript.Token {
	var out []javascript.Token
	for i, t := range tokens {
		if literal(t) && (follows(tokens, i, "from", "import") || called(tokens, i)) {
			out = append(out, t)
		}
	}
	return out
}

// literal reports a string with no template expression.
func literal(t javascript.Token) bool { return t.Kind == javascript.String && t.Lit }

// follows reports whether the token before i is one of the keywords.
func follows(tokens []javascript.Token, i int, keywords ...string) bool {
	return i > 0 && tokens[i-1].Kind == javascript.Ident && slices.Contains(keywords, tokens[i-1].Text)
}

// called reports whether token i is the one argument of require(...) or
// import(...).
func called(tokens []javascript.Token, i int) bool {
	return i > 1 && i+1 < len(tokens) && tokens[i-1].Text == "(" && tokens[i+1].Text == ")" && follows(tokens, i-1, "require", "import")
}

// resolve is the repo path a module path in file reaches. It reads a
// relative path, a tsconfig.json alias or a repo package, and "" for any
// other package.
func (r *reader) resolve(file, spec string) string {
	if relative(spec) {
		return path.Join(path.Dir(file), spec)
	}
	if to := r.alias(file, spec); to != "" {
		return to
	}
	return r.packagePath(spec)
}

func relative(spec string) bool {
	return spec == "." || spec == ".." || strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../")
}

// alias resolves spec through the paths of the nearest tsconfig.json
// above file, as TypeScript does. The pattern with the longest text
// before its star wins, and of its targets the first the repo holds.
func (r *reader) alias(file, spec string) string {
	p := r.nearestTSConfig(path.Dir(file))
	if p == nil {
		return ""
	}
	for _, pattern := range byPrefix(slices.Collect(maps.Keys(p.aliases))) {
		if star, ok := match(pattern, spec); ok {
			return r.firstHeld(p.aliasBase, p.aliases[pattern], star)
		}
	}
	return ""
}

// byPrefix sorts paths patterns by the text before the star, longest
// first. Ties sort by pattern, so they resolve the same way every run.
func byPrefix(patterns []string) []string {
	slices.SortFunc(patterns, func(a, b string) int {
		before := func(p string) int { prefix, _, _ := strings.Cut(p, "*"); return len(prefix) }
		return cmp.Or(before(b)-before(a), strings.Compare(a, b))
	})
	return patterns
}

// firstHeld is the first target, with star put in, that names a tracked
// file or folder. A file may be named without its extension.
func (r *reader) firstHeld(base string, targets []string, star string) string {
	for _, target := range targets {
		to := path.Join(base, strings.Replace(target, "*", star, 1))
		if slices.ContainsFunc(r.files, func(file string) bool { return held(to, file) }) {
			return to
		}
	}
	return ""
}

// held reports whether file is p, sits under folder p, or is p with an
// extension.
func held(p, file string) bool {
	return file == p || strings.HasPrefix(file, p+"/") || strings.TrimSuffix(file, path.Ext(file)) == p
}

// match reports whether spec matches a paths pattern with at most one
// star, and the text the star stands for.
func match(pattern, spec string) (string, bool) {
	prefix, suffix, starred := strings.Cut(pattern, "*")
	if !starred {
		return "", pattern == spec
	}
	if len(spec) < len(prefix)+len(suffix) || !strings.HasPrefix(spec, prefix) || !strings.HasSuffix(spec, suffix) {
		return "", false
	}
	return spec[len(prefix) : len(spec)-len(suffix)], true
}

// nearestTSConfig is the tsconfig.json in dir or the closest folder above
// it, with the configs it extends applied.
func (r *reader) nearestTSConfig(dir string) *project {
	for ; ; dir = path.Dir(dir) {
		if p := r.tsconfig(path.Join(dir, TSConfig)); p != nil {
			return p
		}
		if dir == "." {
			return nil
		}
	}
}

// packagePath is where the repo package spec names sits, the longest name
// first, or "". A package whose folder is no unit is reached at its one
// source folder unit.
func (r *reader) packagePath(spec string) string {
	best := units.Module{}
	for _, m := range r.Modules {
		if (spec == m.Name || strings.HasPrefix(spec, m.Name+"/")) && len(m.Name) > len(best.Name) {
			best = m
		}
	}
	return r.packageUnit(best.Path)
}

// packageUnit is the unit holding a package folder, or else the one unit
// of that package; the folder itself when neither is known.
func (r *reader) packageUnit(dir string) string {
	if dir == "" || units.Owner(r.Units, dir) != "" {
		return dir
	}
	own := slices.DeleteFunc(slices.Clone(r.Units), func(u units.Unit) bool { return u.Module != dir })
	if len(own) == 1 {
		return own[0].Path
	}
	return dir
}
