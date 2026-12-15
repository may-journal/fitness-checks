package architecture

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/mermaid"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

var views = map[string]string{
	"01-system-context.md": "context", "02-containers.md": "containers",
	"03-components.md": "components", "04-code.md": "code", "05-user-journey.md": "journey",
}

var heading = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*#*$`)

// Load reads every view and its connected sources, returning an empty model
// for a scoped run Unmoved decides cannot move them.
func Load(root string) (Model, error) {
	if Unmoved(root) {
		return Model{}, nil
	}
	return loadModel(root, packages.Root, walkfs.FilesByExt(root, ""), requirement.MaxSteps(root))
}

// LoadPackage reads the views and requirement docs of the package root dir
// under their repo paths, as Load reads the repo root's. A package without
// views gives an empty model.
func LoadPackage(root, dir string) (Model, error) {
	if dir == packages.Root {
		return Load(root)
	}
	if Untouched(dir) {
		return Model{}, nil
	}
	return loadModel(root, dir, packageFiles(root, dir), listed(root).maxSteps)
}

// loadModel reads the requirement docs and views among files, then the
// actors and source inventory when there are views.
func loadModel(root, dir string, files []string, maxSteps int) (Model, error) {
	m := Model{repo: newRepository(root, files), dir: dir}
	if err := m.readRequirements(root, files, maxSteps); err != nil {
		return m, err
	}
	present, err := m.readViews(root, files)
	if err != nil || len(m.Files) == 0 {
		return Model{}, err
	}
	m.missingViews(present)
	m.actors()
	m.inventory(root, files)
	return m, nil
}

// LoadJourney reads what the journey check judges in the package root dir: its journey view and requirement docs, under their repo paths.
// The repo root moves as Load decides and leaves out every package's files, and no root reads the source inventory.
func LoadJourney(root, dir string) (Model, error) {
	if dir == packages.Root && Unmoved(root) || dir != packages.Root && Untouched(dir) {
		return Model{}, nil
	}
	return readJourney(root, dir)
}

// readJourney reads the requirement docs and journey view of the package
// root dir, or an empty model when it has no view.
func readJourney(root, dir string) (Model, error) {
	files := packageFiles(root, dir)
	m := Model{repo: newRepository(root, files), dir: dir}
	if err := m.readRequirements(root, files, listed(root).maxSteps); err != nil {
		return m, err
	}
	if _, err := m.readViews(root, files); err != nil || len(m.Files) == 0 {
		return Model{}, err
	}
	return m, nil
}

// Untouched reports a scoped run that changes no file of the package root
// dir, so its journey cannot move.
func Untouched(dir string) bool {
	changed := checkkit.ChangedFiles()
	return changed != nil && len(packages.Owned(packages.Roots(), dir, changed)) == 0
}

// packageFiles lists the tracked files the package root dir owns, by their
// repo paths, leaving out those of a package nested inside it.
func packageFiles(root, dir string) []string {
	list := listed(root)
	if dir == packages.Root || dir == "" {
		return list.all
	}
	return list.owned[dir]
}

// listing is a repo's tracked files, those each package root owns, and the
// step limit its requirement docs parse with.
type listing struct {
	all      []string
	owned    map[string][]string
	maxSteps int
}

// listings holds each repo root's listing, read once for a run that judges
// many package roots.
var listings sync.Map

// listed is root's listing, read on first use. Its lists are shared, so a caller only reads them.
func listed(root string) listing {
	once, _ := listings.LoadOrStore(root, sync.OnceValue(func() listing {
		list := listing{all: walkfs.FilesByExt(root, ""), owned: map[string][]string{}, maxSteps: requirement.MaxSteps(root)}
		roots := packages.Roots()
		for _, file := range list.all {
			owner := packages.Of(roots, file)
			list.owned[owner] = append(list.owned[owner], file)
		}
		return list
	}))
	return once.(func() listing)()
}

func (m *Model) readViews(root string, files []string) (map[string]bool, error) {
	present := map[string]bool{}
	for _, file := range files {
		view := viewFile(packages.Rel(m.dir, file))
		if view == "" {
			continue
		}
		present[view] = true
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return present, err
		}
		m.Files = append(m.Files, file)
		m.readView(file, view, string(body))
	}
	return present, nil
}

func viewFile(file string) string {
	dir := path.Dir(file)
	if dir == "architecture" || dir == "docs/architecture" {
		return views[path.Base(file)]
	}
	return ""
}

func (m *Model) missingViews(present map[string]bool) {
	for _, file := range sortedKeys(views) {
		if !present[views[file]] {
			m.fail(Location{m.Files[0], 1}, "missing architecture view %s", file)
		}
	}
}

func (m *Model) readRequirements(root string, files []string, maxSteps int) error {
	var paths []string
	for _, file := range files {
		if requirementFile(packages.Rel(m.dir, file)) {
			paths = append(paths, file)
		}
	}
	// The requirements check owns doc shape errors; this check only resolves
	// references against the parsed docs.
	docs, _, skipped := requirement.LoadWith(root, paths, maxSteps)
	m.Requirements = docs
	if len(skipped) > 0 {
		return errors.New(skipped[0])
	}
	return nil
}

// viewReader pairs each model diagram with the callout table after it.
// Unnumbered legends are invisible, as in the mermaid checks; a numbered
// legend keeps its own table out of the model.
type viewReader struct {
	m             *Model
	file, view    string
	lines         []string
	pending       *diagram
	skipTable     bool
	diagramsCount int
}

func (m *Model) readView(file, view, body string) {
	r := &viewReader{m: m, file: file, view: view, lines: strings.Split(body, "\n")}
	for _, block := range mermaid.ParseDoc(body) {
		r.block(block)
	}
	r.flush()
	if r.diagramsCount == 0 {
		m.fail(Location{file, 1}, "view has no diagram outside its legends")
	}
	if view == journeyView {
		m.journeyStart(Location{file, 1})
	}
}

func (r *viewReader) block(block mermaid.DocBlock) {
	switch b := block.(type) {
	case *mermaid.DiagramBlock:
		r.diagram(b)
	case *mermaid.CalloutTableBlock:
		r.table(b)
	}
}

func (r *viewReader) diagram(b *mermaid.DiagramBlock) {
	if !b.HasCallouts() {
		return
	}
	r.flush()
	if r.legend(b) {
		r.skipTable = true
		return
	}
	r.pending = r.m.readDiagram(r.file, r.view, b)
	r.diagramsCount++
}

func (r *viewReader) table(b *mermaid.CalloutTableBlock) {
	if r.skipTable {
		r.skipTable = false
		return
	}
	if r.pending != nil {
		r.pending.bindRows(b)
		r.flush()
	}
}

func (r *viewReader) flush() {
	if r.pending != nil {
		r.m.addDiagram(r.pending)
	}
	r.pending, r.skipTable = nil, false
}

// legend reports a diagram titled Legend or placed under a Legend heading.
func (r *viewReader) legend(b *mermaid.DiagramBlock) bool {
	for _, line := range strings.Split(b.Body, "\n") {
		if strings.EqualFold(strings.TrimSpace(line), "title Legend") {
			return true
		}
	}
	return strings.EqualFold(r.headingBefore(b.Line), "Legend")
}

func (r *viewReader) headingBefore(line int) string {
	for i := line - 2; i >= 0; i-- {
		if match := heading.FindStringSubmatch(r.lines[i]); match != nil {
			return match[1]
		}
	}
	return ""
}

// IsView reports whether file, a path inside its package root, is one of the
// numbered architecture pages the architecture checks own.
func IsView(file string) bool {
	return viewFile(file) != ""
}
