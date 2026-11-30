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

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/java"
	"github.com/may-journal/fitness-runner/go/pkg/lang/java/views"
)

// Reader reads Maven and Gradle modules and Java package folders.
var Reader = units.Reader{Language: java.Technology, Read: read}

// mainSources is the source folder Maven and Gradle compile when a build
// sets none.
const mainSources = "src/main/java"

var (
	// parentRe reads the parent block a pom inherits from, whose
	// artifactId names another module.
	parentRe = regexp.MustCompile(`(?s)<parent>.*?</parent>`)
	// artifactRe reads the artifactId a pom names its module by.
	artifactRe = regexp.MustCompile(`<artifactId>\s*([^<\s]+)\s*</artifactId>`)
	// sourceDirRe reads the main source folder a pom sets.
	sourceDirRe = regexp.MustCompile(`<sourceDirectory>\s*([^<]+?)\s*</sourceDirectory>`)
	// rootNameRe reads the name a Gradle settings script gives its root
	// project.
	rootNameRe = regexp.MustCompile(`rootProject\.name\s*=\s*["']([^"']+)["']`)
	// srcDirsRe reads a Gradle source folder call and what follows it. An
	// assignment or setSrcDirs replaces the default folder; srcDir and a
	// srcDirs call add to it.
	srcDirsRe = regexp.MustCompile(`\b(setSrcDirs|srcDirs?)\b\s*(=)?(.*)`)
	// quotedRe reads each quoted folder of a srcDirs value.
	quotedRe = regexp.MustCompile(`["']([^"']+)["']`)
	// mainRe marks a Gradle scope or line that names the main source set.
	mainRe = regexp.MustCompile(`\bmain\b`)
	// importRe reads one import, its static keyword, name and wildcard.
	importRe = regexp.MustCompile(`\bimport\s+(static\s+)?([\w$]+(?:\s*\.\s*[\w$]+)*)(\s*\.\s*\*)?\s*;`)
	// packageRe reads a package declaration's line.
	packageRe = regexp.MustCompile(`^\s*(?:@[\w.]+(?:\([^)]*\))?\s*)*package\s+[\w.\s]+;`)
)

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, seen: map[string]bool{}}
	for _, file := range slices.DeleteFunc(slices.Clone(repo.Files), java.Fixture) {
		r.build(file)
	}
	for _, file := range codemodel.FilesWith(repo.Product, java.Ext) {
		r.unit(file)
	}
	r.Edges = units.Edges(r.Units, r.imports())
	return r.Layout
}

// source is one main source folder of a module.
type source struct {
	dir    string
	module string
}

type reader struct {
	units.Layout
	repo    codemodel.Repo
	sources []source
	seen    map[string]bool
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

// maven records a pom's module, named by its own artifactId, and its main
// source folder.
func (r *reader) maven(file string) {
	own := parentRe.ReplaceAllStringFunc(strings.Join(r.repo.Read(file), "\n"), blank)
	dir := path.Dir(file)
	name, at := path.Base(dir), 1
	if m := artifactRe.FindStringSubmatchIndex(own); m != nil {
		name, at = own[m[2]:m[3]], lineOf(own, m[0])
	}
	r.module(units.Module{Name: name, Path: dir, At: units.Location{Path: file, Line: at}})
	folder := mainSources
	if m := sourceDirRe.FindStringSubmatch(own); m != nil {
		folder = strings.NewReplacer("${project.basedir}/", "", "${basedir}/", "").Replace(m[1])
	}
	r.source(dir, folder)
}

// gradle records a build script's module and the main source folders it
// sets.
func (r *reader) gradle(file string) {
	r.module(r.gradleModule(file))
	folders, replaced := mainFolders(r.repo.Read(file))
	if !replaced {
		folders = append([]string{mainSources}, folders...)
	}
	for _, f := range folders {
		r.source(path.Dir(file), f)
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

// source records folder, relative to the module at dir, as a main source
// folder.
func (r *reader) source(dir, folder string) {
	r.sources = append(r.sources, source{dir: path.Join(dir, folder), module: dir})
}

// mainFolders lists the folders a Gradle script's main source set reads
// Java from, and whether the script replaces the default folder.
func mainFolders(lines []string) (folders []string, replaced bool) {
	var scopes []string
	for _, line := range lines {
		found, replaces := mainCall(scopes, line)
		folders = append(folders, found...)
		replaced = replaced || replaces
		scopes, _ = enter(scopes, line)
	}
	return folders, replaced
}

// mainCall lists the folders a srcDirs call on line gives the main source
// set, and whether it replaces the default. A call counts only when its
// line or an enclosing scope names main.
func mainCall(scopes []string, line string) (folders []string, replaces bool) {
	m := srcDirsRe.FindStringSubmatchIndex(line)
	if m == nil {
		return nil, false
	}
	if open, tail := enter(slices.Clone(scopes), line[:m[0]]); !mainRe.MatchString(strings.Join(append(open, tail), " ")) {
		return nil, false
	}
	for _, q := range quotedRe.FindAllStringSubmatch(line[m[6]:m[7]], -1) {
		folders = append(folders, q[1])
	}
	return folders, m[4] >= 0 || line[m[2]:m[3]] == "setSrcDirs"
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
// unit of that folder's module. The unit is named for the package the
// file declares, at its package line.
func (r *reader) unit(file string) {
	dir := path.Dir(file)
	src, ok := r.sourceOf(dir)
	if !ok {
		return
	}
	r.files = append(r.files, file)
	if r.seen[dir] {
		return
	}
	r.seen[dir] = true
	lines := r.repo.Read(file)
	pkg := strings.ReplaceAll(views.Package(strings.Join(lines, "\n")), "/", ".")
	r.Units = append(r.Units, units.Unit{Language: java.Technology, Name: pkg, Path: dir, Module: src.module, At: units.Location{Path: file, Line: packageAt(lines)}})
}

// sourceOf is the main source folder most closely holding dir.
func (r *reader) sourceOf(dir string) (source, bool) {
	var best source
	found := false
	for _, s := range r.sources {
		if units.Holds(s.dir, dir) && (!found || len(s.dir) > len(best.dir)) {
			best, found = s, true
		}
	}
	return best, found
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
func (r *reader) fileImports(file string, byPackage map[string]string) []codemodel.Reference {
	var refs []codemodel.Reference
	for i, line := range r.repo.Read(file) {
		for _, m := range importRe.FindAllStringSubmatch(line, -1) {
			if to, ok := imported(byPackage, m); ok {
				refs = append(refs, codemodel.Reference{At: codemodel.Location{Path: file, Line: i + 1}, To: to})
			}
		}
	}
	return refs
}

// imported is the unit path of the longest leading part of an import's
// name that is a repo package. Only a plain wildcard import names a
// package outright; any other names a type or member within one.
func imported(byPackage map[string]string, m []string) (string, bool) {
	parts := strings.Split(strings.Join(strings.Fields(m[2]), ""), ".")
	n := len(parts) - 1
	if m[1] == "" && m[3] != "" {
		n = len(parts)
	}
	for ; n > 0; n-- {
		if to, ok := byPackage[strings.Join(parts[:n], ".")]; ok {
			return to, true
		}
	}
	return "", false
}

// packageAt is the line of a file's package declaration, or the first
// line for a file in the default package.
func packageAt(lines []string) int {
	for i, line := range lines {
		if packageRe.MatchString(line) {
			return i + 1
		}
	}
	return 1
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
