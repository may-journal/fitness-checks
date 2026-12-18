package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
	"go.yaml.in/yaml/v3"
)

// workflowFile matches a GitHub Actions workflow in any .github/workflows
// folder, so a template's workflows count too.
var workflowFile = regexp.MustCompile(`(^|/)\.github/workflows/[^/]+\.ya?ml$`)

// parseWorkflows parses every workflow file the repo tracks, failing on each
// one that is not valid YAML.
func parseWorkflows(root string) verdict {
	var v verdict
	for _, rel := range walkfs.FilesByExt(root, ".yml", ".yaml") {
		if !workflowFile.MatchString(rel) {
			continue
		}
		v.judged++
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			v.notes = append(v.notes, walkfs.Unreadable(rel, err))
			continue
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			v.errs = append(v.errs, fmt.Sprintf("Workflow parse: %s: %v", rel, err))
		}
	}
	return v
}
