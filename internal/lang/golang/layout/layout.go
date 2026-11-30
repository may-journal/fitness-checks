// Package layout reads a Go repo's layout from its own files. Each go.mod
// is a module, and go.work must use only modules. Each folder holding a
// module's product Go files is one unit. Edges come from the import
// references the fitness-runner Go views reader reads.
package layout

// cspell:ignore modfile

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang/views"
	"github.com/may-journal/fitness-runner/go/pkg/runtimes"
	"golang.org/x/mod/modfile"
)

// Work is the workspace file that lists the modules built together.
const Work = "go.work"

// Reader reads Go modules and package folders.
var Reader = units.Reader{Language: golang.Technology, Read: read}

var (
	packageLine = regexp.MustCompile(`^package\s+\w+`)
	buildIgnore = regexp.MustCompile(`^//\s*(go:build|\+build)\s+ignore\b`)
)

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, modules: map[string]units.Module{}, seen: map[string]bool{}}
	for _, file := range slices.DeleteFunc(slices.Clone(repo.Files), ignored) {
		switch path.Base(file) {
		case golang.Manifest:
			r.module(file)
		case Work:
			r.work(file)
		}
	}
	for _, file := range codemodel.FilesWith(repo.Product, golang.Ext) {
		r.unit(file)
	}
	refs, errs := views.Reader.References(repo)
	r.Errors = append(r.Errors, errs...)
	r.Edges = units.Edges(r.Units, refs)
	return r.Layout
}

// ignored reports a file under a testdata or vendor folder, which the go
// command builds no module from.
func ignored(file string) bool {
	for _, segment := range strings.Split(path.Dir(file), "/") {
		if segment == "testdata" || segment == "vendor" {
			return true
		}
	}
	return false
}

type reader struct {
	units.Layout
	repo    codemodel.Repo
	modules map[string]units.Module
	seen    map[string]bool
}

// module records a go.mod's module path at the line that declares it.
func (r *reader) module(file string) {
	parsed, err := modfile.ParseLax(file, r.body(file), nil)
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
		return
	}
	if parsed.Module == nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": go.mod declares no module path")
		return
	}
	mod := units.Module{Name: parsed.Module.Mod.Path, Path: path.Dir(file), At: units.Location{Path: file, Line: parsed.Module.Syntax.Start.Line}}
	r.modules[mod.Path] = mod
	r.Modules = append(r.Modules, mod)
}

// work checks that each folder a go.work uses holds a go.mod.
func (r *reader) work(file string) {
	parsed, err := modfile.ParseWork(file, r.body(file), nil)
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
		return
	}
	for _, use := range parsed.Use {
		if !slices.Contains(r.repo.Files, path.Join(runtimes.Beside(file, use.Path), golang.Manifest)) {
			r.Errors = append(r.Errors, units.Location{Path: file, Line: use.Syntax.Start.Line}.String()+": go.work uses "+use.Path+", which holds no go.mod")
		}
	}
}

// body is a tracked file's code view as one text.
func (r *reader) body(file string) []byte {
	return []byte(strings.Join(r.repo.Read(file), "\n"))
}

// unit records the folder of a product Go file as one unit of its nearest
// module, proved by the file's package clause. A folder outside every
// module builds nothing go can import.
func (r *reader) unit(file string) {
	dir := path.Dir(file)
	if r.seen[dir] {
		return
	}
	line := packageAt(r.repo.Read(file))
	if line == 0 {
		return
	}
	r.seen[dir] = true
	mod, ok := r.nearest(dir)
	if !ok {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: line}.String()+": no go.mod holds this package")
		return
	}
	r.Units = append(r.Units, units.Unit{Language: golang.Technology, Name: importPath(mod, dir), Path: dir, Module: mod.Path, At: units.Location{Path: file, Line: line}})
}

func (r *reader) nearest(dir string) (units.Module, bool) {
	for ; ; dir = path.Dir(dir) {
		if mod, ok := r.modules[dir]; ok {
			return mod, true
		}
		if dir == "." {
			return units.Module{}, false
		}
	}
}

// importPath is the path code imports the folder dir of mod by.
func importPath(mod units.Module, dir string) string {
	switch mod.Path {
	case dir:
		return mod.Name
	case ".":
		return mod.Name + "/" + dir
	}
	return mod.Name + "/" + strings.TrimPrefix(dir, mod.Path+"/")
}

// packageAt is the line of a file's package clause, or 0 without one or
// under a go:build ignore constraint, which marks a generator.
func packageAt(lines []string) int {
	for i, line := range lines {
		if buildIgnore.MatchString(line) {
			return 0
		}
		if packageLine.MatchString(line) {
			return i + 1
		}
	}
	return 0
}
