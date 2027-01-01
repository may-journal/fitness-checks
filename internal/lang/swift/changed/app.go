package changed

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/lang/swift/storybook"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

// storybookFolder is the folder name that holds an app's Storybook code.
const storybookFolder = "Storybook"

// steps is how many files up from a changed one a page may be.
const steps = 4

var word = regexp.MustCompile(`\w+`)

// set is a set of words or names.
type set map[string]bool

// add puts all of more in s.
func (s set) add(more set) { maps.Copy(s, more) }

// meets reports whether s and other share a member.
func (s set) meets(other set) bool {
	for name := range s {
		if other[name] {
			return true
		}
	}
	return false
}

// wordsOf is the set of words in code, with those in its strings, since an
// interpolation there holds code too.
func wordsOf(code string) set {
	words := set{}
	for _, w := range word.FindAllString(code, -1) {
		words[w] = true
	}
	return words
}

// text is one app file: as written, and with its comments blanked.
type text struct {
	raw, code string
}

// source is one app file: the types it belongs to and the words it uses. A
// comment counts, since a type it names goes with the file.
type source struct {
	types, words set
	// extended holds each type the file extends, true when it adds more to
	// it than types.
	extended set
}

// page is one Storybook page: the acceptance it shows and the words of its
// code. The code of the Storybook helpers it uses counts too.
type page struct {
	acceptance string
	words      set
}

// app is an app's code, as far as picking tests needs it.
type app struct {
	sources map[string]source
	pages   []page
}

// inStorybook reports whether file is Storybook code.
func inStorybook(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), storybookFolder)
}

// readApp reads the app code in files, by path, and the pages drawn from it.
func readApp(files map[string]text, drawings []storybook.Drawing) app {
	a := app{sources: map[string]source{}}
	helpers, namespaces, aliases := map[string]set{}, set{}, map[string]map[string]string{}
	for file, t := range files {
		view, _ := swift.Literals(t.code)
		aliases[file] = aliasesOn("", view)
		if inStorybook(file) {
			for _, d := range topLevel(view) {
				addHelper(helpers, d, t.code[d.start:d.end])
			}
		} else {
			a.sources[file] = readSource(view, namespaces)
			a.sources[file].words.add(wordsOf(t.raw))
		}
	}
	a.addExtended(namespaces)
	for _, d := range drawings {
		words := withAliased(wordsOf(d.Code), aliases[d.File])
		a.pages = append(a.pages, page{acceptance: d.Acceptance, words: withHelpers(words, helpers)})
	}
	return a
}

// withAliased adds the type behind each alias that words names, since each file
// of previews can call its own made-up data Sample.
func withAliased(words set, aliases map[string]string) set {
	more := set{}
	for name, whole := range aliases {
		if words[name] {
			more.add(wordsOf(whole))
		}
	}
	words.add(more)
	return words
}

// topLevel lists the declarations of view with none around them.
func topLevel(view string) []*declaration {
	return slices.DeleteFunc(declarations(view), func(d *declaration) bool { return !d.topLevel })
}

// readSource reads the types of one app file's view, adding those that are
// namespaces to namespaces. Made-up data behind DEBUG counts as a type too,
// since a preview draws the app through it.
func readSource(view string, namespaces set) source {
	s := source{types: set{}, words: set{}, extended: set{}}
	for _, d := range topLevel(view) {
		if d.kind == "extension" {
			s.extended[d.name] = s.extended[d.name] || d.addsMembers(view)
			continue
		}
		s.types[d.name] = true
		namespaces[d.name] = d.namespace(view)
	}
	return s
}

// addHelper adds the words of d, a declaration in Storybook code, to those of
// its type. A type that holds pages helps no other page, so it gets a nil set.
func addHelper(helpers map[string]set, d *declaration, code string) {
	words, seen := helpers[d.name]
	switch {
	case storybook.HoldsPage(code):
		helpers[d.name] = nil
	case !seen:
		helpers[d.name] = wordsOf(code)
	case words != nil:
		words.add(wordsOf(code))
	}
}

// withHelpers adds the words of each helper that words names, and of the
// helpers those name.
func withHelpers(words set, helpers map[string]set) set {
	waiting := slices.Collect(maps.Keys(words))
	for len(waiting) > 0 {
		last := len(waiting) - 1
		more := helpers[waiting[last]]
		waiting = waiting[:last]
		for w := range more {
			if !words[w] {
				words[w] = true
				waiting = append(waiting, w)
			}
		}
	}
	return words
}

// addExtended gives each file named such as Day+Photos.swift the type it
// extends. A file that only groups more types in a namespace does not count,
// since an app may use its namespace everywhere.
func (a app) addExtended(namespaces set) {
	for file, s := range a.sources {
		name, _, ok := strings.Cut(strings.TrimSuffix(path.Base(file), swift.Ext), "+")
		if ok && !(namespaces[name] && s.onlyGroups(name)) {
			s.types[name] = true
		}
	}
}

// onlyGroups reports whether the file extends the type name with types alone.
func (s source) onlyGroups(name string) bool {
	members, extends := s.extended[name]
	return extends && !members
}

// drawing lists the acceptances whose pages draw file.
func (a app) drawing(file string) near[string] {
	return a.drawnWith(a.sources[file].types, drawn)
}

// drawingNear lists the acceptances whose pages draw the nearest files that
// use file.
func (a app) drawingNear(file string) near[string] {
	files := set{file: true}
	for range steps {
		types := a.typesIn(files)
		if shown := a.drawnWith(types, nearby); len(shown) > 0 {
			return shown
		}
		files.add(a.using(types))
	}
	return nil
}

// typesIn lists the types that files belong to.
func (a app) typesIn(files set) set {
	types := set{}
	for file := range files {
		types.add(a.sources[file].types)
	}
	return types
}

// using lists the files that use one of types.
func (a app) using(types set) set {
	files := set{}
	for file, s := range a.sources {
		if types.meets(s.words) {
			files[file] = true
		}
	}
	return files
}

// drawnWith lists the acceptances whose pages use one of types, as k. A page
// with fewer words says more about each.
func (a app) drawnWith(types set, k kind) near[string] {
	shown := near[string]{}
	for _, p := range a.pages {
		if types.meets(p.words) {
			shown.add(p.acceptance, closeness{kind: k, size: len(p.words)})
		}
	}
	return shown
}
