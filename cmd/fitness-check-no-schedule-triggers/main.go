// cspell:ignore renovaterc hujson

package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
	"github.com/tailscale/hujson"
	"go.yaml.in/yaml/v3"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "no-schedule-triggers",
			Scope: checkkit.ScopeFiles,
			Files: match.Any(workflowRe.String(), dependabotRe.String(), match.Base(append(botConfigs, packageJSON)...)),
		},
		Run: run,
	})
}

// ruleTimer is the rule every finding names.
const ruleTimer = "time-trigger"

var (
	// workflowRe matches a workflow file in any `.github/workflows` folder,
	// so a template under `templates/` counts, or in `workflow-templates`.
	workflowRe = regexp.MustCompile(`(^|/)(\.github/workflows|workflow-templates)/[^/]+\.ya?ml$`)
	// dependabotRe matches a Dependabot config, at the root or in a template.
	dependabotRe = regexp.MustCompile(`(^|/)\.github/dependabot\.ya?ml$`)
)

// botConfigs are the file names of Renovate config, in any folder. Release
// Please has no timer key, so none of its config is read.
var botConfigs = []string{"renovate.json", "renovate.json5", ".renovaterc", ".renovaterc.json", ".renovaterc.json5"}

// packageJSON is the npm manifest, whose `renovate` key holds Renovate config.
const packageJSON = "package.json"

// botTimerKeys are the keys that put a bot on a timer.
var botTimerKeys = []string{"schedule", "automergeSchedule"}

// events are the triggers a finding asks for instead of a timer.
const events = "`push`, `pull_request`, `workflow_run`, `repository_dispatch`, `release` or `check_run`"

// why is the reason every finding gives.
const why = "Nothing runs on a timer: each run follows the change that needs it, so none runs for nothing or waits for its slot"

// kind is one sort of config the check reads: how to find its timers.
type kind struct {
	// timers returns the nodes of doc that start a run on a timer.
	timers func(doc *yaml.Node) []*yaml.Node
	// message says what the timer at a key does.
	message func(key string) string
	// fix says what to use instead.
	fix string
}

var (
	workflowKind = kind{timers: workflowTimers,
		message: func(string) string { return "`on: schedule` runs this workflow on a timer" },
		fix:     "Trigger it on an event instead: " + events + ". `workflow_dispatch` may stay for a run started by hand"}
	dependabotKind = kind{timers: keysNamed([]string{"schedule"}),
		message: func(string) string { return "`schedule` runs Dependabot on a timer" },
		fix: "Dependabot needs a timer, so delete this config and have the dependency's `release` send " +
			"`repository_dispatch` to a workflow that bumps it. Other events: " + events}
	botKind = kind{timers: keysNamed(botTimerKeys),
		message: botMessage,
		fix:     botFix}
	packageKind = kind{timers: func(doc *yaml.Node) []*yaml.Node {
		if r := valueOf(top(doc), "renovate"); r != nil {
			return keysNamed(botTimerKeys)(r)
		}
		return nil
	}, message: botMessage, fix: botFix}
)

// botMessage says what a bot timer key does.
func botMessage(key string) string { return fmt.Sprintf("`%s` runs this bot on a timer", key) }

// botFix is the next step for a bot timer.
const botFix = "Remove the key so the bot acts on each change, or trigger it on an event: " + events

func run(root string, _ []string) (checkkit.Result, error) {
	files := configFiles(root)
	var found []checkkit.Finding
	var skipped []string
	for _, file := range files {
		got, note := judgeFile(root, file)
		found = append(found, got...)
		if note != "" {
			skipped = append(skipped, note)
		}
	}
	res := checkkit.Found(len(files)-len(skipped), render, found...)
	res.Info = skipped
	return res, nil
}

// configFiles is the in-scope workflow, Dependabot and bot config files. In
// a pull request or a staged commit, only the changed files are in scope.
func configFiles(root string) []string {
	var out []string
	for _, f := range walkfs.InScope(walkfs.FilesByExt(root, ".yml", ".yaml", ".json", ".json5", ".renovaterc")) {
		if kindOf(f) != nil {
			out = append(out, f)
		}
	}
	return out
}

// kindOf is the kind of config file f is, or nil when the check skips it.
func kindOf(f string) *kind {
	switch {
	case workflowRe.MatchString(f):
		return &workflowKind
	case dependabotRe.MatchString(f):
		return &dependabotKind
	case slices.Contains(botConfigs, path.Base(f)):
		return &botKind
	case path.Base(f) == packageJSON:
		return &packageKind
	}
	return nil
}

// judgeFile is the findings in file, or a note when it cannot be read or parsed.
func judgeFile(root, file string) ([]checkkit.Finding, string) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil, walkfs.Unreadable(file, err)
	}
	doc, err := parse(file, data)
	if err != nil {
		return nil, fmt.Sprintf("%s: skipped, it does not parse: %v", file, err)
	}
	k := kindOf(file)
	var out []checkkit.Finding
	for _, n := range k.timers(doc) {
		out = append(out, findings.At(file, n.Line, findings.Problem{Rule: ruleTimer,
			Message: k.message(n.Value), Fix: why + ". " + k.fix}))
	}
	return out, ""
}

// render is a finding's error line: where, what is wrong, and the fix.
func render(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s. %s", f.File, f.Line, f.Message, f.Fix)
}

// workflowTimers is the `schedule` node under a workflow's top `on`, as
// one event, a list, a map or an alias of one. A `schedule` key elsewhere,
// such as a job input, and a comment or string are no timer.
func workflowTimers(doc *yaml.Node) []*yaml.Node {
	on := valueOf(top(doc), "on")
	if on != nil && on.Kind == yaml.AliasNode {
		on = on.Alias
	}
	if on == nil {
		return nil
	}
	if on.Kind == yaml.MappingNode {
		return keysIn(on, []string{"schedule"})
	}
	return scalarsNamed(on, "schedule")
}

// scalarsNamed is n, or each item of the list n, whose value is name.
func scalarsNamed(n *yaml.Node, name string) []*yaml.Node {
	items := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		items = n.Content
	}
	var out []*yaml.Node
	for _, item := range items {
		if item.Kind == yaml.ScalarNode && item.Value == name {
			out = append(out, item)
		}
	}
	return out
}

// keysNamed returns a timers func that finds each key named one of names,
// at any depth of the document.
func keysNamed(names []string) func(*yaml.Node) []*yaml.Node {
	return func(doc *yaml.Node) []*yaml.Node {
		var out []*yaml.Node
		walk(doc, func(n *yaml.Node) {
			if n.Kind == yaml.MappingNode {
				out = append(out, keysIn(n, names)...)
			}
		})
		return out
	}
}

// keysIn is each key of the map m that is one of names.
func keysIn(m *yaml.Node, names []string) []*yaml.Node {
	var out []*yaml.Node
	for i := 0; i+1 < len(m.Content); i += 2 {
		if slices.Contains(names, m.Content[i].Value) {
			out = append(out, m.Content[i])
		}
	}
	return out
}

// walk calls visit on n and every node below it.
func walk(n *yaml.Node, visit func(*yaml.Node)) {
	visit(n)
	for _, c := range n.Content {
		walk(c, visit)
	}
}

// top is the document's root map, or nil when it holds none.
func top(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.MappingNode {
		return doc.Content[0]
	}
	return nil
}

// valueOf is the value of key in the map m, or nil.
func valueOf(m *yaml.Node, key string) *yaml.Node {
	if m == nil {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// parse reads data as YAML, which JSON also is. A JSON5 file's comments and
// trailing commas are blanked in place first, so lines hold.
func parse(file string, data []byte) (*yaml.Node, error) {
	var err error
	if strings.HasSuffix(file, ".json5") {
		if data, err = hujson.Standardize(data); err != nil {
			return nil, err
		}
	}
	var doc yaml.Node
	return &doc, yaml.Unmarshal(data, &doc)
}
