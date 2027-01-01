package config

import (
	_ "embed"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

//go:embed source_folders.go
var sourceFoldersDoc []byte

// SourceFolders is the key every check of a repo's own source reads.
type SourceFolders struct {
	// SourceFolders names the folders, at any depth, that hold a repo's own
	// source. Without it, every folder outside tests and copied code counts.
	SourceFolders []string `json:"sourceFolders"`
}

// WithSourceFolders lists a check's own keys as Keys does, then the
// sourceFolders key.
func WithSourceFolders(defaults any, source []byte) func() ([]checkkit.ConfigKey, error) {
	return func() ([]checkkit.ConfigKey, error) {
		own, err := Keys(defaults, source)()
		if err != nil {
			return nil, err
		}
		shared, err := Keys(SourceFolders{}, sourceFoldersDoc)()
		return append(own, shared...), err
	}
}

// ReadSourceFolders reads the sourceFolders key of the repo at root.
func ReadSourceFolders(root string) (SourceFolders, error) {
	var read SourceFolders
	return read, Read(root, &read)
}

// languages names the language of each extension that holds source.
var languages = map[string]string{
	".swift": "Swift", ".go": "Go", ".java": "Java", ".kt": "Kotlin", ".groovy": "Groovy", ".scala": "Scala",
	".ts": "TypeScript", ".tsx": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript",
	".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".c": "C", ".cc": "C++", ".cpp": "C++", ".m": "Objective-C", ".mm": "Objective-C", ".cs": "C#",
	".rs": "Rust", ".dart": "Dart", ".php": "PHP", ".py": "Python", ".rb": "Ruby", ".pl": "Perl",
	".ex": "Elixir", ".lua": "Lua", ".r": "R", ".sh": "shell", ".css": "CSS", ".scss": "SCSS", ".less": "Less",
}

// Language names the language of a source file, or nothing for another file.
func Language(file string) string { return languages[strings.ToLower(path.Ext(file))] }

var (
	// notOwn finds a folder of tests, copied code or numbered migrations.
	notOwn = regexp.MustCompile(`(?:^|/)(?:(?i:tests?|requirements|__tests__|specs?|testdata|fixtures|vendor|node_modules|third_party|pods|migrations?|migrate)|\w*Tests)/`)
	// testFile finds a test by its name, as each language's runner does.
	testFile = regexp.MustCompile(`(?:_test|_spec|\.test|\.spec|Tests?)\.\w+$|(?:^|/)test_[^/]*\.py$`)
)

// Own keeps the source files that a repo's authors wrote, leaving out tests.
func (s SourceFolders) Own(files []string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return Language(file) == "" || testFile.MatchString(file) || notOwn.MatchString(file) || !s.names(file)
	})
}

// names reports whether file sits in a named folder, or no folder is named.
func (s SourceFolders) names(file string) bool {
	return len(s.SourceFolders) == 0 || slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(folder string) bool {
		return slices.Contains(s.SourceFolders, folder)
	})
}
