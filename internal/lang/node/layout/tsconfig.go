package layout

// cspell:ignore hujson

import (
	"bytes"
	"encoding/json"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/tailscale/hujson"
)

// TSConfig is the TypeScript project file that names a package's source
// folders and import aliases.
const TSConfig = "tsconfig.json"

// doc is a parsed JSON or JSONC file, kept to find each value's line.
type doc struct {
	file  string
	tree  hujson.Value
	lines codemodel.LineIndex
}

// parse reads a tracked JSON file, with comments and trailing commas, into
// v. Standardizing keeps every byte offset, so lines stay true.
func (r *reader) parse(file string, v any) (*doc, error) {
	standard, err := hujson.Standardize(bytes.Clone(r.body(file)))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(standard, v); err != nil {
		return nil, err
	}
	tree, err := hujson.Parse(standard)
	return &doc{file: file, tree: tree, lines: codemodel.NewLineIndex(string(standard))}, err
}

// at is the line of the value a JSON pointer names, or the first line.
func (d *doc) at(pointer string) units.Location {
	line := 1
	if v := d.tree.Find(pointer); v != nil {
		line = d.lines.Line(v.StartOffset)
	}
	return units.Location{Path: d.file, Line: line}
}

// tsconfig is the part of tsconfig.json that names source folders, import
// aliases and the configs it extends. Extends is a path or a list.
type tsconfig struct {
	Extends         json.RawMessage `json:"extends"`
	Include         []string        `json:"include"`
	CompilerOptions struct {
		BaseURL *string             `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
}

// project is a tsconfig.json with the configs it extends applied, its
// paths resolved against the repo root.
type project struct {
	includes  []folder
	baseURL   string
	aliases   map[string][]string
	aliasBase string
}

// tsconfig reads a tsconfig.json once, with the configs it extends, or nil
// when it is missing; an unreadable one is listed.
func (r *reader) tsconfig(file string) *project {
	if p, ok := r.tsconfigs[file]; ok {
		return p
	}
	r.tsconfigs[file] = nil
	if !slices.Contains(r.files, file) {
		return nil
	}
	var config tsconfig
	d, err := r.parse(file, &config)
	if err != nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": cannot read tsconfig.json: "+err.Error())
		return nil
	}
	p := r.extended(file, config.Extends)
	r.apply(p, d, config)
	r.tsconfigs[file] = p
	return p
}

// extended is the project the repo configs that file extends make, later
// ones overriding earlier ones. A config from an installed package names
// no repo folder, so it adds nothing.
func (r *reader) extended(file string, raw json.RawMessage) *project {
	p := &project{}
	for _, base := range extendsList(raw) {
		if !relative(base) {
			continue
		}
		if path.Ext(base) != ".json" {
			base += ".json"
		}
		if from := r.tsconfig(path.Join(path.Dir(file), base)); from != nil {
			p.merge(from)
		}
	}
	return p
}

func extendsList(raw json.RawMessage) []string {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return []string{one}
	}
	var list []string
	_ = json.Unmarshal(raw, &list)
	return list
}

// merge puts every setting from declares over p's own.
func (p *project) merge(from *project) {
	if from.includes != nil {
		p.includes = from.includes
	}
	if from.baseURL != "" {
		p.baseURL = from.baseURL
	}
	if from.aliases != nil {
		p.aliases, p.aliasBase = from.aliases, from.aliasBase
	}
}

// apply sets the settings config declares over p, each path relative to
// the config's own folder. Paths resolve against baseUrl when one is
// set, else against the config that declares them.
func (r *reader) apply(p *project, d *doc, config tsconfig) {
	dir := path.Dir(d.file)
	if config.Include != nil {
		p.includes = r.includes(d, config.Include)
	}
	if config.CompilerOptions.BaseURL != nil {
		p.baseURL = path.Join(dir, *config.CompilerOptions.BaseURL)
	}
	if config.CompilerOptions.Paths != nil {
		p.aliases, p.aliasBase = config.CompilerOptions.Paths, dir
	}
	if p.baseURL != "" {
		p.aliasBase = p.baseURL
	}
}

// includes lists the folder each include pattern starts in, at its line.
// A pattern naming one tracked file names no source folder.
func (r *reader) includes(d *doc, patterns []string) []folder {
	out := []folder{}
	for i, pattern := range patterns {
		p := path.Join(path.Dir(d.file), staticPrefix(pattern))
		if !slices.Contains(r.files, p) {
			out = append(out, folder{path: p, at: d.at("/include/" + strconv.Itoa(i))})
		}
	}
	return out
}

// staticPrefix is the folders of a pattern before its first wildcard.
func staticPrefix(pattern string) string {
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.ContainsAny(part, "*?[") {
			return path.Join(parts[:i]...)
		}
	}
	return pattern
}
