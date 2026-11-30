// Package layout reads a Node repo's layout from its own files. Each named
// package.json is a module. The root package.json's workspaces are units,
// one per workspace package. A package with no workspaces gives one unit
// per source folder its tsconfig.json include names, or src without one.
// Edges come from the import, export from and require paths in product
// sources, resolved by relative path, tsconfig.json paths aliases and
// workspace package names.
package layout

// cspell:ignore hujson

import (
	"encoding/json"
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
	"github.com/tailscale/hujson"
)

// TSConfig is the TypeScript project file that names a package's source
// folders and import aliases.
const TSConfig = "tsconfig.json"

// defaultSource is the folder a package without a tsconfig.json keeps its
// code in.
const defaultSource = "src"

// Reader reads Node packages, workspaces and source folders.
var Reader = units.Reader{Language: node.Technology, Read: read}

// manifest is the part of package.json that names a package and its
// workspaces, a list or an object with a packages list.
type manifest struct {
	Name       string          `json:"name"`
	Workspaces json.RawMessage `json:"workspaces"`
}

// tsconfig is the part of tsconfig.json that names source folders and
// import aliases.
type tsconfig struct {
	Include         []string `json:"include"`
	CompilerOptions struct {
		BaseURL string              `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
}

type reader struct {
	units.Layout
	repo      codemodel.Repo
	packages  map[string]manifest
	members   map[string]bool
	tsconfigs map[string]*tsconfig
}

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, packages: map[string]manifest{}, members: map[string]bool{}, tsconfigs: map[string]*tsconfig{}}
	manifests := slices.DeleteFunc(slices.Clone(repo.Files), func(file string) bool { return path.Base(file) != node.Manifest || vendored(file) })
	for _, file := range manifests {
		r.module(file)
	}
	for _, file := range manifests {
		r.workspaces(file)
	}
	for _, file := range manifests {
		r.folders(file)
	}
	r.Edges = units.Edges(r.Units, r.references())
	return r.Layout
}

// vendored reports a file under node_modules, which holds installed
// packages rather than the repo's own.
func vendored(file string) bool {
	return slices.Contains(strings.Split(file, "/"), "node_modules")
}

// module records a package.json, and a named one as a module at its name
// line.
func (r *reader) module(file string) {
	var m manifest
	if err := json.Unmarshal(r.body(file), &m); err != nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": cannot read package.json: "+err.Error())
		return
	}
	r.packages[file] = m
	if m.Name != "" {
		r.Modules = append(r.Modules, units.Module{Name: m.Name, Path: path.Dir(file), At: r.at(file, `"name"`)})
	}
}

// workspaces records each package a package.json's workspaces match as one
// unit, and lists a pattern matching none at its line.
func (r *reader) workspaces(file string) {
	for _, pattern := range patterns(r.packages[file].Workspaces) {
		if !r.workspace(file, pattern) {
			r.Errors = append(r.Errors, r.at(file, `"`+pattern+`"`).String()+": workspaces names "+pattern+", which matches no package.json")
		}
	}
}

// workspace adds every package whose folder pattern matches, beside file,
// and reports whether one did.
func (r *reader) workspace(file, pattern string) bool {
	glob := path.Join(path.Dir(file), pattern)
	found := false
	for member, m := range r.packages {
		if ok, _ := path.Match(glob, path.Dir(member)); ok && member != file {
			r.member(member, m)
			found = true
		}
	}
	return found
}

// member records a workspace package as one unit at its name line.
func (r *reader) member(file string, m manifest) {
	dir := path.Dir(file)
	if r.members[dir] {
		return
	}
	r.members[dir] = true
	r.Units = append(r.Units, units.Unit{Language: node.Technology, Name: nameOr(m, dir), Path: dir, Module: dir, At: r.at(file, `"name"`)})
}

// patterns lists the workspace folder patterns, whether workspaces is a
// list or an object with a packages list.
func patterns(raw json.RawMessage) []string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var object struct {
		Packages []string `json:"packages"`
	}
	_ = json.Unmarshal(raw, &object)
	return object.Packages
}

// folders records the source folders of a package that neither declares
// workspaces nor is one, each as one unit.
func (r *reader) folders(file string) {
	dir := path.Dir(file)
	if len(patterns(r.packages[file].Workspaces)) > 0 || units.Owner(r.Units, dir) != "" {
		return
	}
	for _, folder := range r.sources(dir) {
		if r.holdsFiles(folder.path) && units.Owner(r.Units, folder.path) != folder.path {
			name := nameOr(r.packages[file], dir)
			r.Units = append(r.Units, units.Unit{Language: node.Technology, Name: path.Join(name, strings.TrimPrefix(folder.path, dir)), Path: folder.path, Module: dir, At: folder.at})
		}
	}
}

// folder is one source folder and the line that names it.
type folder struct {
	path string
	at   units.Location
}

// sources lists the folders a package's tsconfig.json include names, or
// its src folder, proved by its package.json, when there is none.
func (r *reader) sources(dir string) []folder {
	file := path.Join(dir, TSConfig)
	config := r.tsconfig(file)
	if config == nil || len(config.Include) == 0 {
		return []folder{{path: path.Join(dir, defaultSource), at: r.at(path.Join(dir, node.Manifest), `"name"`)}}
	}
	var out []folder
	for _, include := range config.Include {
		out = append(out, folder{path: path.Join(dir, staticPrefix(include)), at: r.at(file, `"`+include+`"`)})
	}
	return out
}

// staticPrefix is the folders of a pattern before its first wildcard, or
// the pattern's folder when its last segment names files.
func staticPrefix(pattern string) string {
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.ContainsAny(part, "*?[") {
			return path.Join(parts[:i]...)
		}
	}
	if path.Ext(pattern) != "" {
		return path.Dir(pattern)
	}
	return pattern
}

// holdsFiles reports whether a folder holds a tracked file.
func (r *reader) holdsFiles(dir string) bool {
	return slices.ContainsFunc(r.repo.Files, func(file string) bool { return units.Holds(dir, path.Dir(file)) })
}

func nameOr(m manifest, dir string) string {
	if m.Name != "" {
		return m.Name
	}
	return path.Base(dir)
}

// tsconfig reads a tsconfig.json once, with its comments and trailing
// commas, or nil when it is missing; an unreadable one is listed.
func (r *reader) tsconfig(file string) *tsconfig {
	if config, ok := r.tsconfigs[file]; ok {
		return config
	}
	r.tsconfigs[file] = nil
	if !slices.Contains(r.repo.Files, file) {
		return nil
	}
	config, err := parseTSConfig(r.body(file))
	if err != nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": cannot read tsconfig.json: "+err.Error())
		return nil
	}
	r.tsconfigs[file] = config
	return config
}

func parseTSConfig(body []byte) (*tsconfig, error) {
	standard, err := hujson.Standardize(body)
	if err != nil {
		return nil, err
	}
	var config tsconfig
	return &config, json.Unmarshal(standard, &config)
}

// body is a tracked file's code view as one text.
func (r *reader) body(file string) []byte {
	return []byte(strings.Join(r.repo.Read(file), "\n"))
}

// at is the first line of file holding text, or its first line.
func (r *reader) at(file, text string) units.Location {
	for i, line := range r.repo.Read(file) {
		if strings.Contains(line, text) {
			return units.Location{Path: file, Line: i + 1}
		}
	}
	return units.Location{Path: file, Line: 1}
}
