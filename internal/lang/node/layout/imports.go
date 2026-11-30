package layout

import (
	"maps"
	"path"
	"slices"
	"sort"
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
		if node.ScriptTest(file) || vendored(file) {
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
		if t.Kind == javascript.String && t.Lit && (follows(tokens, i, "from", "import") || called(tokens, i)) {
			out = append(out, t)
		}
	}
	return out
}

// follows reports whether the token before i is one of the keywords.
func follows(tokens []javascript.Token, i int, keywords ...string) bool {
	return i > 0 && tokens[i-1].Kind == javascript.Ident && slices.Contains(keywords, tokens[i-1].Text)
}

// called reports whether token i is the one argument of require(...) or
// import(...).
func called(tokens []javascript.Token, i int) bool {
	return i > 1 && i+1 < len(tokens) && tokens[i-1].Text == "(" && tokens[i+1].Text == ")" && follows(tokens, i-1, "require", "import")
}

// resolve is the repo path a module path in file reaches: a relative
// path, a tsconfig.json paths alias, or a package of the repo; "" for
// any other package.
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
// above file, the longest matching pattern first, against its baseUrl.
func (r *reader) alias(file, spec string) string {
	configFile, config := r.nearestTSConfig(path.Dir(file))
	if config == nil {
		return ""
	}
	base := path.Join(path.Dir(configFile), config.CompilerOptions.BaseURL)
	keys := slices.Collect(maps.Keys(config.CompilerOptions.Paths))
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, pattern := range keys {
		targets := config.CompilerOptions.Paths[pattern]
		if star, ok := match(pattern, spec); ok && len(targets) > 0 {
			return path.Join(base, strings.Replace(targets[0], "*", star, 1))
		}
	}
	return ""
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
// it, with its path.
func (r *reader) nearestTSConfig(dir string) (string, *tsconfig) {
	for ; ; dir = path.Dir(dir) {
		file := path.Join(dir, TSConfig)
		if config := r.tsconfig(file); config != nil {
			return file, config
		}
		if dir == "." {
			return "", nil
		}
	}
}

// packagePath is the folder of the repo package spec names, the longest
// name first, or "".
func (r *reader) packagePath(spec string) string {
	best := units.Module{}
	for _, m := range r.Modules {
		if (spec == m.Name || strings.HasPrefix(spec, m.Name+"/")) && len(m.Name) > len(best.Name) {
			best = m
		}
	}
	return best.Path
}
