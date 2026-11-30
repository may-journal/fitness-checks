package main

import (
	"github.com/may-journal/fitness-checks/internal/lang/swift/toggle"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/conf"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

func main() {
	program.Configured(docSource, toggle.Keys, checkkit.Check{
		Describe: checkkit.Describe{
			Name:     toggle.Name,
			Scope:    checkkit.ScopeFiles,
			Files:    match.Any(match.Exts(swift.Ext), match.Base(conf.FileName)),
			Requires: []checkkit.Requirement{checkkit.RequiresRepo},
		},
		Run: toggle.Run,
	})
}
