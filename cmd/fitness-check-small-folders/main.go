// Command small-folders fails when one source folder holds too many files of one
// language side by side.
//
// Nothing in a long folder says which files belong together. A folder for
// each feature says so. Tests are left out, since they follow their docs.
package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/check"
)

//go:embed main.go
var configSource []byte

// fileConfig is the check's settings in .fitnessrc.json.
type fileConfig struct {
	SmallFolders struct {
		// MaxFiles is the most files of one language a folder may hold side by side.
		MaxFiles int `json:"maxFiles"`
	} `json:"smallFolders"`
}

// defaults is the settings of a repo that names none.
func defaults() fileConfig {
	var c fileConfig
	c.SmallFolders.MaxFiles = 20
	return c
}

// Rule is the check.
var Rule = check.Check{Run: run}

func main() {
	program.Configured(docSource, config.WithSourceFolders(defaults(), configSource), Rule.Shared())
}

// group is the files of one language in one folder.
type group struct{ folder, language string }

// run counts the files of each source folder in the whole repo, since a
// commit may add only one of them.
func run(ctx *check.Context) (check.Result, error) {
	sources, err := config.ReadSourceFolders(ctx.Root)
	if err != nil {
		return check.Result{}, err
	}
	settings := defaults()
	if _, err := ctx.Settings(&settings); err != nil {
		return check.Result{}, err
	}
	files := sources.Own(ctx.Files())
	return check.Found(len(files), tooLong(files, settings.SmallFolders.MaxFiles)...), nil
}

// tooLong names each folder that holds more than most files of one language.
func tooLong(files []string, most int) []check.Finding {
	held := map[group]int{}
	for _, file := range files {
		held[group{path.Dir(file), config.Language(file)}]++
	}
	var found []check.Finding
	for _, g := range slices.SortedFunc(maps.Keys(held), inOrder) {
		if held[g] > most {
			found = append(found, check.Finding{
				File:    g.folder,
				Rule:    "small-folders",
				Message: fmt.Sprintf("holds %d %s files", held[g], g.language),
				Fix:     fmt.Sprintf("group them by feature, %d at most", most),
			})
		}
	}
	return found
}

// inOrder sorts groups by folder, then by language.
func inOrder(x, y group) int {
	return cmp.Or(cmp.Compare(x.folder, y.folder), cmp.Compare(x.language, y.language))
}
