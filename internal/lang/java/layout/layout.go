// Package layout reads a Java repo's layout from its own files. Each pom.xml
// and Gradle build script is a module whose main source set is
// src/main/java, or the folders its sourceDirectory or srcDirs name. Each
// folder of Java files in a main source set is one unit, named for its
// package.
//
// Edges come from import and import static lines naming a package of the
// repo.
package layout

// cspell:ignore basedir

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/java"
	"github.com/may-journal/fitness-runner/go/pkg/lang/java/views"
)

// Reader reads Maven and Gradle modules and Java package folders.
var Reader = units.Reader{Language: java.Technology, Read: read}

// mainSources and testSources are the source folders Maven and Gradle
// compile when a build sets none.
const (
	mainSources = "src/main/java"
	testSources = "src/test/java"
)

var (
	// pomBlocks are the pom blocks whose artifactId or sourceDirectory
	// belong to a parent, plugin, profile or dependency, not the module.
	pomBlocks = blocks("pluginManagement", "profiles", "plugins", "dependencyManagement", "dependencies", "reporting", "parent")
	// artifactRe reads the artifactId a pom names its module by.
	artifactRe = regexp.MustCompile(`<artifactId>\s*([^<\s]+)\s*</artifactId>`)
	// sourceDirRe and testDirRe read the source folders a pom's build sets.
	sourceDirRe = regexp.MustCompile(`<sourceDirectory>\s*([^<]+?)\s*</sourceDirectory>`)
	testDirRe   = regexp.MustCompile(`<testSourceDirectory>\s*([^<]+?)\s*</testSourceDirectory>`)
	// basedirRe reads the project folder a pom path may start from.
	basedirRe = regexp.MustCompile(`^\$\{(?:project\.)?basedir\}/?`)
	// rootNameRe reads the name a Gradle settings script gives its root
	// project.
	rootNameRe = regexp.MustCompile(`rootProject\.name\s*=\s*["']([^"']+)["']`)
	// srcDirsRe reads a Gradle source folder call and what follows it. An
	// assignment or setSrcDirs replaces the default folder; srcDir and a
	// srcDirs call add to it.
	srcDirsRe = regexp.MustCompile(`\b(setSrcDirs|srcDirs?)\b\s*(=)?(.*)`)
	// quotedRe reads each quoted folder of a srcDirs value.
	quotedRe = regexp.MustCompile(`["']([^"']+)["']`)
	// mainRe and javaRe mark a Gradle scope naming the main source set and
	// its Java folders.
	mainRe = regexp.MustCompile(`\bmain\b`)
	javaRe = regexp.MustCompile(`\bjava\b`)
	// importRe reads one import, its static keyword, name and wildcard.
	importRe = regexp.MustCompile(`\bimport\s+(static\s+)?([\w$]+(?:\s*\.\s*[\w$]+)*)(\s*\.\s*\*)?\s*;`)
	// packageRe reads a package declaration's line.
	packageRe = regexp.MustCompile(`^\s*(?:@[\w.]+(?:\([^)]*\))?\s*)*package\s+[\w.\s]+;`)
)

// blocks matches each named XML block, outermost names first.
func blocks(names ...string) []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, n := range names {
		out = append(out, regexp.MustCompile(`(?s)<`+n+`>.*?</`+n+`>`))
	}
	return out
}

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, index: map[string]int{}}
	for _, file := range slices.DeleteFunc(slices.Clone(repo.Files), java.Fixture) {
		r.build(file)
	}
	for _, file := range codemodel.FilesWith(repo.Product, java.Ext) {
		r.unit(file)
	}
	r.Edges = units.Edges(r.Units, r.imports())
	return r.Layout
}

// source is one Java source folder of a module, main or not.
type source struct {
	dir    string
	module string
	main   bool
}

type reader struct {
	units.Layout
	repo    codemodel.Repo
	sources []source
	// index is each unit's place in Units, by path.
	index map[string]int
	// files lists the Java files of every unit, in path order.
	files []string
}

// build reads file when it is a Maven or Gradle build script.
func (r *reader) build(file string) {
	switch path.Base(file) {
	case "pom.xml":
		r.maven(file)
	case "build.gradle", "build.gradle.kts":
		r.gradle(file)
	}
}

// maven records a pom's module, named by its own artifactId, and the
// source folders its build sets.
func (r *reader) maven(file string) {
	own := strings.Join(r.repo.Read(file), "\n")
	for _, b := range pomBlocks {
		own = b.ReplaceAllStringFunc(own, blank)
	}
	dir := path.Dir(file)
	name, at := path.Base(dir), 1
	if m := artifactRe.FindStringSubmatchIndex(own); m != nil {
		name, at = own[m[2]:m[3]], lineOf(own, m[0])
	}
	r.module(units.Module{Name: name, Path: dir, At: units.Location{Path: file, Line: at}})
	r.source(dir, pomFolder(own, sourceDirRe, mainSources), true)
	r.source(dir, pomFolder(own, testDirRe, testSources), false)
}

// pomFolder is the folder a pom's tag sets, from the project folder, or
// fallback when it sets none.
func pomFolder(pom string, tag *regexp.Regexp, fallback string) string {
	if m := tag.FindStringSubmatch(pom); m != nil {
		return basedirRe.ReplaceAllString(m[1], "")
	}
	return fallback
}

// gradle records a build script's module and the Java source folders it
// sets.
func (r *reader) gradle(file string) {
	r.module(r.gradleModule(file))
	dir := path.Dir(file)
	calls := srcCalls(r.repo.Read(file))
	if !slices.ContainsFunc(calls, func(c srcCall) bool { return c.main && c.replaces }) {
		r.source(dir, mainSources, true)
	}
	r.source(dir, testSources, false)
	for _, c := range calls {
		for _, f := range c.folders {
			r.source(dir, f, c.main)
		}
	}
}

// gradleModule names a build script's module by the rootProject.name of a
// settings script beside it, or else by its folder.
func (r *reader) gradleModule(file string) units.Module {
	dir := path.Dir(file)
	mod := units.Module{Name: path.Base(dir), Path: dir, At: units.Location{Path: file, Line: 1}}
	for _, settings := range []string{path.Join(dir, "settings.gradle"), path.Join(dir, "settings.gradle.kts")} {
		for i, line := range r.repo.Read(settings) {
			if m := rootNameRe.FindStringSubmatch(line); m != nil {
				mod = units.Module{Name: m[1], Path: dir, At: units.Location{Path: settings, Line: i + 1}}
			}
		}
	}
	return mod
}

// module records mod unless a build script of the other tool already
// made its folder a module.
func (r *reader) module(mod units.Module) {
	if !slices.ContainsFunc(r.Modules, func(m units.Module) bool { return m.Path == mod.Path }) {
		r.Modules = append(r.Modules, mod)
	}
}

// source records folder, relative to the module at dir, as a Java source
// folder. A folder outside the repo, such as an absolute one, holds no
// unit.
func (r *reader) source(dir, folder string, main bool) {
	if strings.HasPrefix(folder, "/") || strings.Contains(folder, "${") {
		return
	}
	r.sources = append(r.sources, source{dir: path.Join(dir, folder), module: dir, main: main})
}

// srcCall is one Gradle srcDirs call. It holds its folders, whether it
// is the main set's, and whether it replaces the default folder.
type srcCall struct {
	folders  []string
	main     bool
	replaces bool
}

// srcCalls lists the Java srcDirs calls of a Gradle script.
func srcCalls(lines []string) []srcCall {
	var scopes []string
	var calls []srcCall
	for i, line := range lines {
		if c, ok := callAt(scopes, lines[i:]); ok {
			calls = append(calls, c)
		}
		scopes, _ = enter(scopes, line)
	}
	return calls
}

// callAt reads a srcDirs call on the first of lines, whose value may run
// on below. A call counts only in a scope naming java; it is the main
// set's when its line or an enclosing scope names main.
func callAt(scopes []string, lines []string) (srcCall, bool) {
	line := lines[0]
	m := srcDirsRe.FindStringSubmatchIndex(line)
	if m == nil {
		return srcCall{}, false
	}
	open, tail := enter(slices.Clone(scopes), line[:m[0]])
	where := strings.Join(append(open, tail), " ")
	if !javaRe.MatchString(where) {
		return srcCall{}, false
	}
	c := srcCall{main: mainRe.MatchString(where), replaces: m[4] >= 0 || line[m[2]:m[3]] == "setSrcDirs"}
	for _, q := range quotedRe.FindAllStringSubmatch(value(line[m[6]:m[7]], lines[1:]), -1) {
		c.folders = append(c.folders, q[1])
	}
	return c, true
}

// value is a call's value: rest up to where its brackets close, joined
// with the lines below while they stay open.
func value(rest string, below []string) string {
	text := strings.Join(append([]string{rest}, below...), "\n")
	depth := 0
	for i, c := range text {
		depth += nesting(c)
		if depth <= 0 && (c == '\n' || nesting(c) < 0) {
			return text[:i]
		}
	}
	return text
}

// nesting is how far c opens a bracket, or closes one when negative.
func nesting(c rune) int {
	return strings.Count("([", string(c)) - strings.Count(")]", string(c))
}

// enter opens a scope, labeled by the text before it, for each opening
// brace of a line, and closes one per closing brace. Tail is the text
// after the line's last brace.
func enter(scopes []string, line string) (open []string, tail string) {
	start := 0
	for i, c := range line {
		switch c {
		case '{':
			scopes = append(scopes, line[start:i])
			start = i + 1
		case '}':
			if len(scopes) > 0 {
				scopes = scopes[:len(scopes)-1]
			}
			start = i + 1
		}
	}
	return scopes, line[start:]
}

// unit records the folder of a Java file in a main source folder as one
// unit of that folder's module. The unit is named for the first package a
// file there declares, at its package line.
func (r *reader) unit(file string) {
	dir := path.Dir(file)
	src, ok := r.sourceOf(dir)
	if !ok || path.Base(file) == "module-info.java" {
		return
	}
	r.files = append(r.files, file)
	i, seen := r.index[dir]
	if !seen {
		i = len(r.Units)
		r.index[dir] = i
		r.Units = append(r.Units, units.Unit{Language: java.Technology, Path: dir, Module: src.module, At: units.Location{Path: file, Line: 1}})
	}
	r.name(&r.Units[i], file)
}

// name names an unnamed unit for the package file declares, at its line.
func (r *reader) name(u *units.Unit, file string) {
	if u.Name != "" {
		return
	}
	lines := r.repo.Read(file)
	if line := packageAt(lines); line > 0 {
		u.Name, u.At = strings.ReplaceAll(views.Package(strings.Join(lines, "\n")), "/", "."), units.Location{Path: file, Line: line}
	}
}

// sourceOf is the main source folder most closely holding dir, unless a
// test or other source folder holds it more closely.
func (r *reader) sourceOf(dir string) (source, bool) {
	var best source
	found := false
	for _, s := range r.sources {
		if closer(s, best, dir, found) {
			best, found = s, true
		}
	}
	return best, found && best.main
}

// closer reports whether s holds dir more closely than best, the closest
// so far when found.
func closer(s, best source, dir string, found bool) bool {
	return units.Holds(s.dir, dir) && (!found || len(s.dir) > len(best.dir))
}

// imports lists a reference to a package's unit for each import of a
// unit's file that names a package of the repo.
func (r *reader) imports() []codemodel.Reference {
	byPackage := r.packages()
	var refs []codemodel.Reference
	for _, file := range r.files {
		refs = append(refs, r.fileImports(file, byPackage)...)
	}
	return refs
}

// packages maps each named package to the path of its first unit.
func (r *reader) packages() map[string]string {
	byPackage := map[string]string{}
	for _, u := range r.Units {
		if _, ok := byPackage[u.Name]; !ok && u.Name != "" {
			byPackage[u.Name] = u.Path
		}
	}
	return byPackage
}

// fileImports lists the references a file's imports of repo packages make.
// Imports end where the first type's body opens; the code view has no
// comments.
func (r *reader) fileImports(file string, byPackage map[string]string) []codemodel.Reference {
	var refs []codemodel.Reference
	for i, line := range r.repo.Read(file) {
		head, _, body := strings.Cut(line, "{")
		for _, m := range importRe.FindAllStringSubmatch(head, -1) {
			if to, ok := imported(byPackage, m); ok {
				refs = append(refs, codemodel.Reference{At: codemodel.Location{Path: file, Line: i + 1}, To: to})
			}
		}
		if body {
			break
		}
	}
	return refs
}

// importDepth is how many leading parts of an import may name its
// package. A plain wildcard allows all, any other all but the last.
func importDepth(parts, m []string) int {
	if m[1] == "" && m[3] != "" {
		return len(parts)
	}
	return len(parts) - 1
}

// imported is the unit path of the repo package an import names. A plain
// wildcard names the package, and any other import walks capital-named
// types back to it.
func imported(byPackage map[string]string, m []string) (string, bool) {
	parts := strings.Split(strings.Join(strings.Fields(m[2]), ""), ".")
	for n := importDepth(parts, m); n > 0; n-- {
		if to, ok := byPackage[strings.Join(parts[:n], ".")]; ok {
			return to, true
		}
		if !unicode.IsUpper([]rune(parts[n-1])[0]) {
			return "", false
		}
	}
	return "", false
}

// packageAt is the line of a file's package declaration, or 0 for a file
// in the default package.
func packageAt(lines []string) int {
	for i, line := range lines {
		if packageRe.MatchString(line) {
			return i + 1
		}
	}
	return 0
}

// lineOf is the one-based line holding offset in text.
func lineOf(text string, offset int) int {
	return strings.Count(text[:offset], "\n") + 1
}

// blank turns text into spaces and newlines, so offsets keep their lines.
func blank(text string) string {
	return strings.Map(func(c rune) rune {
		if c == '\n' {
			return c
		}
		return ' '
	}, text)
}
