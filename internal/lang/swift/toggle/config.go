package toggle

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"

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
	modifiers []string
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
	o := read.ToggleOwnedVariants
	mods, words := defaults.ToggleOwnedVariants.Modifiers, defaults.ToggleOwnedVariants.Words
	if len(o.Modifiers) > 0 {
		mods = o.Modifiers
	}
	if len(o.Words) > 0 {
		words = o.Words
	}
	cfg := settings{}
	for _, m := range mods {
		cfg.modifiers = append(cfg.modifiers, squash(m))
	}
	for _, w := range words {
		cfg.words = append(cfg.words, regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])`+regexp.QuoteMeta(strings.TrimSpace(w))+`(?:$|[^\p{L}\p{N}])`))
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
	for _, re := range c.allow {
		if re.MatchString(file + ":" + name) {
			return true
		}
	}
	return false
}

// owned reports whether the preview's name holds a toggle-owned word or its
// code calls a toggle-owned modifier.
func (c settings) owned(name, body string) bool {
	for _, re := range c.words {
		if re.MatchString(name) {
			return true
		}
	}
	flat := squash(body)
	for _, m := range c.modifiers {
		if callsModifier(flat, m) {
			return true
		}
	}
	return false
}

// callsModifier reports whether flat, code with no white space, calls the
// squashed modifier after a dot, as a whole name when it ends in one.
func callsModifier(flat, modifier string) bool {
	needle := "." + modifier
	for from := 0; ; {
		i := strings.Index(flat[from:], needle)
		if i < 0 {
			return false
		}
		end := from + i + len(needle)
		if end >= len(flat) || !isNameByte(modifier[len(modifier)-1]) || !isNameByte(flat[end]) {
			return true
		}
		from = end
	}
}

// squash removes all white space, so a modifier matches across line breaks.
func squash(s string) string {
	return strings.Join(strings.Fields(s), "")
}

// isNameByte reports a byte of a Swift name.
func isNameByte(c byte) bool {
	return c == '_' || c >= 0x80 || c >= '0' && c <= '9' || (c|0x20) >= 'a' && (c|0x20) <= 'z'
}
