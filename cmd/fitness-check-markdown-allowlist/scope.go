package main

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/golang"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// rulesFiles decide where a text file may live, so a change to one can make
// any text file fail.
var rulesFiles = []string{config.FileName, ".gitattributes", ".gitignore"}

// inScope keeps the text files a scoped run, such as a pull request, gives
// the check. A change to a file that decides where text may live judges
// every text file, as a full scan does.
func inScope(texts []string) []string {
	if slices.ContainsFunc(checkkit.ChangedFiles(), widens) {
		return texts
	}
	return walkfs.InScope(texts)
}

// widens reports whether changing f can move what the allowlist allows.
func widens(f string) bool {
	return slices.Contains(rulesFiles, path.Base(f)) || strings.HasSuffix(f, golang.Ext)
}
