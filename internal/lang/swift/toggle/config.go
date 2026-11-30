package toggle

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/conf"
)

// fileConfig is the check's key in .fitnessrc.json, which --describe lists.
type fileConfig struct {
	// ToggleOwnedVariants holds options for this check.
	ToggleOwnedVariants options `json:"toggleOwnedVariants"`
}

// options holds what a repo sets under toggleOwnedVariants.
type options struct {
	// Modifiers lists the calls a preview may not make, each written as the
	// code reads after its dot, such as preferredColorScheme. A non-empty
	// list replaces the default: preferredColorScheme, dynamicTypeSize,
	// previewDevice, previewInterfaceOrientation, previewLayout(.fixed,
	// environment(\.colorScheme and environment(\.sizeCategory.
	Modifiers []string `json:"modifiers"`
	// Words lists the phrases a preview name may not hold, whole and ignoring
	// case, such as dark. A non-empty list replaces the default: dark, light,
	// large, largest, text size, landscape and portrait.
	Words []string `json:"words"`
	// Allow lists previews the check passes, each with its reason.
	Allow []struct {
		// Pattern is a regular expression that a preview's file, a colon and
		// its name must match whole, such as App/Badge.swift:0010.2 dark.
		Pattern string `json:"pattern"`
		// Reason says why the preview stays.
		Reason string `json:"reason"`
	} `json:"allow"`
}

// defaults are the modifiers and words a toggle owns.
var defaults = fileConfig{ToggleOwnedVariants: options{
	Modifiers: []string{
		"preferredColorScheme", "dynamicTypeSize", "previewDevice", "previewInterfaceOrientation",
		"previewLayout(.fixed", `environment(\.colorScheme`, `environment(\.sizeCategory`,
	},
	Words: []string{"dark", "light", "large", "largest", "text size", "landscape", "portrait"},
}}

// Source is config.go, whose doc comments describe each key.
//
//go:embed config.go
var Source []byte

// Keys lists the toggleOwnedVariants keys for --describe.
func Keys() ([]checkkit.ConfigKey, error) {
	return conf.KeysOf(fileConfig{}, Source)
}

// settings is the loaded check config.
type settings struct {
	modifiers []*regexp.Regexp
	words     []*regexp.Regexp
	allow     []*regexp.Regexp
}

// loadConfig reads toggleOwnedVariants from root's config file. A pattern
// with no reason, or one that is no regular expression, is a problem the
// check fails with.
func loadConfig(root string) (settings, []string, error) {
	var read fileConfig
	if err := config.Read(root, &read); err != nil {
		return settings{}, nil, err
	}
	o, d := read.ToggleOwnedVariants, defaults.ToggleOwnedVariants
	cfg := settings{
		modifiers: compileAll(pick(o.Modifiers, d.Modifiers), modifierPattern),
		words:     compileAll(pick(o.Words, d.Words), wordPattern),
	}
	var problems []string
	for _, a := range o.Allow {
		re, problem := compileAllow(a.Pattern, a.Reason)
		if problem != "" {
			problems = append(problems, problem)
			continue
		}
		cfg.allow = append(cfg.allow, re)
	}
	return cfg, problems, nil
}

// pick is the repo's list when it sets one, else the default.
func pick(set, fallback []string) []string {
	if len(set) > 0 {
		return set
	}
	return fallback
}

// compileAll compiles the pattern each entry makes.
func compileAll(entries []string, pattern func(string) string) []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, e := range entries {
		if strings.TrimSpace(e) == "" {
			continue
		}
		out = append(out, regexp.MustCompile(pattern(e)))
	}
	return out
}

// wordPattern matches a phrase whole in a name, ignoring case. A space in
// the phrase also matches runs of white space, underscores and hyphens.
func wordPattern(word string) string {
	var parts []string
	for _, w := range strings.Fields(word) {
		parts = append(parts, regexp.QuoteMeta(w))
	}
	return `(?i)(?:^|[^\p{L}\p{N}])` + strings.Join(parts, `[\s_-]+`) + `(?:$|[^\p{L}\p{N}])`
}

// modifierPattern matches a call after a dot in code with no white space.
// It ends at a name boundary when the modifier ends in a name.
func modifierPattern(modifier string) string {
	flat := squash(modifier)
	pattern := `\.` + regexp.QuoteMeta(flat)
	if last := rune(flat[len(flat)-1]); last == '_' || unicode.IsLetter(last) || unicode.IsDigit(last) {
		pattern += `(?:$|[^\p{L}\p{N}_])`
	}
	return pattern
}

// compileAllow compiles one allow pattern to match a whole `file:name`, or
// returns the problem with it.
func compileAllow(pattern, reason string) (*regexp.Regexp, string) {
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil {
		return nil, fmt.Sprintf("toggleOwnedVariants.allow pattern %q is not a regular expression: %v", pattern, err)
	}
	if strings.TrimSpace(reason) == "" {
		return nil, fmt.Sprintf("toggleOwnedVariants.allow pattern %q needs a reason", pattern)
	}
	return re, ""
}

// allowed reports whether an allow pattern matches the whole file:name.
func (c settings) allowed(file, name string) bool {
	return anyMatch(c.allow, file+":"+name)
}

// owned reports whether the preview's name holds a toggle-owned word or its
// code calls a toggle-owned modifier.
func (c settings) owned(name, body string) bool {
	return anyMatch(c.words, name) || anyMatch(c.modifiers, squash(body))
}

// anyMatch reports whether some pattern matches text.
func anyMatch(patterns []*regexp.Regexp, text string) bool {
	for _, re := range patterns {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

// squash removes all white space, so a modifier matches across line breaks.
func squash(s string) string {
	return strings.Join(strings.Fields(s), "")
}
