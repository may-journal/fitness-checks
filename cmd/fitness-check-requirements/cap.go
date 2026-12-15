package main

import (
	"fmt"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// caps resolves maxAcceptances, else its default, and maxDocs, else 0 for no
// cap, failing on a config file that does not parse.
func caps(root string) (acceptances, docs int, err error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return 0, 0, err
	}
	acceptances = defaults.Requirements.MaxAcceptances
	if c.Requirements.MaxAcceptances > 0 {
		acceptances = c.Requirements.MaxAcceptances
	}
	return acceptances, max(c.Requirements.MaxDocs, 0), nil
}

// docsOnly judges a repo with no test in a known language by its doc cap
// alone.
func docsOnly(root string, paths []string, err error) (checkkit.Result, error) {
	if err != nil {
		return checkkit.Pass(0), err
	}
	_, limit, err := caps(root)
	if errs := docCountErrors(paths, limit); err == nil && len(errs) > 0 {
		return checkkit.Fail(len(paths), errs...), nil
	}
	return checkkit.Pass(0), err
}

// docCountErrors fails a repo holding more than limit requirement docs, at
// the first doc past the cap, naming every doc. A limit of 0 caps nothing.
func docCountErrors(paths []string, limit int) []string {
	if limit == 0 || len(paths) <= limit {
		return nil
	}
	msg := fmt.Sprintf("the repo holds %d requirement docs, at most %d; merge docs that share a goal, or delete one: %s", len(paths), limit, strings.Join(paths, ", "))
	return []string{requirement.At(paths[limit], 1, msg)}
}

// capErrors fails each doc holding more than limit acceptances, at the first
// acceptance past the cap.
func capErrors(docs []requirement.Document, limit int) []string {
	var errs []string
	for _, d := range docs {
		if n := len(d.Acceptances); n > limit {
			msg := fmt.Sprintf("%s holds %d acceptances, at most %d; fold cases into table rows of one acceptance, or move a separate goal to its own doc", d.ID, n, limit)
			errs = append(errs, requirement.At(d.Path, d.Acceptances[limit].Line, msg))
		}
	}
	return errs
}
