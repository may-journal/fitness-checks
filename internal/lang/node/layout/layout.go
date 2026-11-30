// Package layout reads a Node repo's layout from its own files. Each named
// package.json is a module, and each workspace package one unit. A package
// with no workspaces gives one unit per source folder its tsconfig.json
// includes name, or src without them.
//
// Edges come from the import, export from and require paths in product
// sources. They resolve by relative path, tsconfig.json alias or repo
// package name.
package layout

// cspell:ignore bmatcuk Unvalidated

import (
	"encoding/json"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
)

// defaultSource is the folder a package without tsconfig.json includes
// keeps its code in.
const defaultSource = "src"

// Reader reads Node packages, workspaces and source folders.
var Reader = units.Reader{Language: node.Technology, Read: read}

// skipped are the folders holding installed packages or fixtures, which
// are not the repo's own packages or code.
var skipped = []string{"node_modules", "testdata", "vendor"}

// manifest is the part of package.json that names a package and its
// workspaces, a list or an object with a packages list.
type manifest struct {
	Name       string          `json:"name"`
	Workspaces json.RawMessage `json:"workspaces"`
	doc        *doc
}

type reader struct {
	units.Layout
	repo      codemodel.Repo
	files     []string
	packages  map[string]manifest
	members   []units.Unit
	tsconfigs map[string]*project
}

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, files: slices.DeleteFunc(slices.Clone(repo.Files), ignored), packages: map[string]manifest{}, tsconfigs: map[string]*project{}}
	manifests := slices.DeleteFunc(slices.Clone(r.files), func(file string) bool { return path.Base(file) != node.Manifest })
	for _, file := range manifests {
		r.module(file)
	}
	for _, file := range manifests {
		r.workspaces(file)
	}
	r.Units = slices.Clone(r.members)
	for _, file := range manifests {
		r.folders(file)
	}
	r.Edges = units.Edges(r.Units, r.references())
	return r.Layout
}

// ignored reports a file under a folder of installed packages or fixtures.
func ignored(file string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(segment string) bool { return slices.Contains(skipped, segment) })
}

// module records a package.json, and a named one as a module at its name.
func (r *reader) module(file string) {
	var m manifest
	d, err := r.parse(file, &m)
	if err != nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": cannot read package.json: "+err.Error())
		return
	}
	m.doc = d
	r.packages[file] = m
	if m.Name != "" {
		r.Modules = append(r.Modules, units.Module{Name: m.Name, Path: path.Dir(file), At: d.at("/name")})
	}
}

// workspaces records each package a package.json's workspace patterns
// match, less those a ! pattern excludes, as one unit, and lists a
// pattern matching none at its line.
func (r *reader) workspaces(file string) {
	list, pointer := patterns(r.packages[file].Workspaces)
	excluded := exclusions(path.Dir(file), list)
	for i, p := range list {
		if !strings.HasPrefix(p, "!") && !r.workspace(file, path.Join(path.Dir(file), p), excluded) {
			r.Errors = append(r.Errors, r.packages[file].doc.at(pointer+strconv.Itoa(i)).String()+": workspaces names "+p+", which matches no package.json")
		}
	}
}

// exclusions are the folder globs, beside dir, of the ! patterns.
func exclusions(dir string, list []string) []string {
	var out []string
	for _, p := range list {
		if rest, ok := strings.CutPrefix(p, "!"); ok {
			out = append(out, path.Join(dir, rest))
		}
	}
	return out
}

// workspace adds every package whose folder glob matches and no excluded
// glob does, and reports whether glob matched one.
func (r *reader) workspace(file, glob string, excluded []string) bool {
	found := false
	for member, m := range r.packages {
		dir := path.Dir(member)
		if member == file || !doublestar.MatchUnvalidated(glob, dir) {
			continue
		}
		found = true
		if !slices.ContainsFunc(excluded, func(x string) bool { return doublestar.MatchUnvalidated(x, dir) }) {
			r.member(member, m)
		}
	}
	return found
}

// member records a workspace package as one unit at its name.
func (r *reader) member(file string, m manifest) {
	dir := path.Dir(file)
	if units.Owner(r.members, dir) == dir {
		return
	}
	r.members = append(r.members, units.Unit{Language: node.Technology, Name: nameOr(m, dir), Path: dir, Module: dir, At: m.doc.at("/name")})
	slices.SortFunc(r.members, func(a, b units.Unit) int { return strings.Compare(a.Path, b.Path) })
}

// patterns lists the workspace folder patterns, from a list or an object's
// packages list. It also gives the JSON pointer prefix of their items.
func patterns(raw json.RawMessage) ([]string, string) {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list, "/workspaces/"
	}
	var object struct {
		Packages []string `json:"packages"`
	}
	_ = json.Unmarshal(raw, &object)
	return object.Packages, "/workspaces/packages/"
}

// folders records the source folders of a package that neither declares
// workspaces nor sits in a workspace package, each as one unit.
func (r *reader) folders(file string) {
	dir := path.Dir(file)
	if list, _ := patterns(r.packages[file].Workspaces); len(list) > 0 || units.Owner(r.members, dir) != "" {
		return
	}
	name := nameOr(r.packages[file], dir)
	for _, f := range outermost(r.sources(dir)) {
		if r.holdsFiles(f.path) {
			r.Units = append(r.Units, units.Unit{Language: node.Technology, Name: path.Join(name, strings.TrimPrefix(f.path, dir)), Path: f.path, Module: dir, At: f.at})
		}
	}
}

// folder is one source folder and the line that names it.
type folder struct {
	path string
	at   units.Location
}

// sources lists the folders a package's tsconfig.json includes name, or
// its src folder, proved by its package.json name, when there are none.
func (r *reader) sources(dir string) []folder {
	if p := r.tsconfig(path.Join(dir, TSConfig)); p != nil && len(p.includes) > 0 {
		return p.includes
	}
	m := r.packages[path.Join(dir, node.Manifest)]
	return []folder{{path: path.Join(dir, defaultSource), at: m.doc.at("/name")}}
}

// outermost drops each folder another folder in the list holds, and each
// repeat, so one package's units never nest.
func outermost(folders []folder) []folder {
	var out []folder
	for _, f := range folders {
		inner := func(g folder) bool { return units.Holds(g.path, f.path) }
		if !slices.ContainsFunc(folders, func(g folder) bool { return g.path != f.path && inner(g) }) && !slices.ContainsFunc(out, inner) {
			out = append(out, f)
		}
	}
	return out
}

// holdsFiles reports whether a folder holds a tracked file.
func (r *reader) holdsFiles(dir string) bool {
	return slices.ContainsFunc(r.files, func(file string) bool { return units.Holds(dir, path.Dir(file)) })
}

func nameOr(m manifest, dir string) string {
	if m.Name != "" {
		return m.Name
	}
	return path.Base(dir)
}

// body is a tracked file's code view as one text.
func (r *reader) body(file string) []byte {
	return []byte(strings.Join(r.repo.Read(file), "\n"))
}
