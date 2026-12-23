// Package program runs one check as its own program. It answers
// --describe with the check's summary, its keys and the protocol number.
// It hands every other run to checkkit.
package program

import (
	"cmp"
	"encoding/json"
	"fmt"
	"go/doc"
	"io"
	"os"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// Protocol is the check protocol version these programs speak. The engine
// fails a run whose check reports another one.
const Protocol = 1

// described is what --describe prints: the check's metadata and protocol.
type described struct {
	checkkit.Describe
	Protocol int `json:"protocol"`
}

// Main runs c, given its README.md source.
func Main(source string, c checkkit.Check) {
	Configured(source, nil, c)
}

// Configured runs c as Main does, and its --describe also lists the
// .fitnessrc.json keys that keys returns. Only --describe calls keys, so
// other runs skip the work.
func Configured(source string, keys func() ([]checkkit.ConfigKey, error), c checkkit.Check) {
	if slices.Contains(os.Args[1:], "--describe") {
		os.Exit(describe(os.Stdout, source, keys, c.Describe))
	}
	collectLess()
	checkkit.Main(c)
}

// collectPercent is how far a check's heap may grow past its live data before the collector runs.
const collectPercent = 400

// collectLess lets the heap grow further between collections than Go's default, unless GOGC sets the pace.
// A check runs for a moment and exits, so most of what a collection frees it would never reuse.
func collectLess() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(collectPercent)
	}
}

// describe prints d with its summary, keys and the protocol, and returns
// the exit code.
func describe(out io.Writer, source string, keys func() ([]checkkit.ConfigKey, error), d checkkit.Describe) int {
	d.Summary = cmp.Or(d.Summary, Summary(source))
	profile, err := Profile(source)
	if err != nil {
		fmt.Fprintln(os.Stderr, "--describe:", err)
		return checkkit.ExitInternal
	}
	d.Profile = cmp.Or(d.Profile, profile)
	if keys != nil {
		config, err := keys()
		if err != nil {
			fmt.Fprintln(os.Stderr, "--describe:", err)
			return checkkit.ExitInternal
		}
		d.Config = config
	}
	if err := json.NewEncoder(out).Encode(described{d, Protocol}); err != nil {
		return checkkit.ExitInternal
	}
	return 0
}

// Summary is the first sentence of the paragraph after the title of a check's
// README.md. A first block that is not prose, such as
// a list, fence, quote, table or HTML, gives no summary.
func Summary(source string) string {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	_, body, _ := strings.Cut(strings.TrimSpace(source), "\n")
	paragraph, _, _ := strings.Cut(strings.TrimSpace(body), "\n\n")
	if !markdownProse.MatchString(paragraph) {
		return ""
	}
	return new(doc.Package).Synopsis(markdownLink.ReplaceAllString(paragraph, "$1"))
}

// Profile is the lower-case link text under README.md's Profile heading, before
// any code fence, and "" for universal. Text naming no profile is an error.
func Profile(source string) (string, error) {
	prose, _, _ := strings.Cut(strings.ReplaceAll(source, "\r\n", "\n"), "\n```")
	at := profileHeading.FindStringIndex(prose)
	if at == nil {
		return "", nil
	}
	line, _, _ := strings.Cut(strings.TrimSpace(prose[at[1]:]), "\n")
	m := markdownLink.FindStringSubmatch(line)
	if m == nil || !slices.Contains(knownProfiles, strings.ToLower(m[1])) {
		return "", fmt.Errorf("the Profile section must hold one link whose text is %s or %s, not %q", ProfileLocal, checkkit.ProfileUniversal, line)
	}
	return strings.ToLower(m[1]), nil
}

// profileHeading matches the Profile heading in any case, with or without trailing space.
var profileHeading = regexp.MustCompile(`(?mi)^## profile[ \t]*$`)

// ProfileLocal is the profile of the checks that judge one org's own conventions.
const ProfileLocal = "local"

// knownProfiles are the profiles a README may name.
var knownProfiles = []string{checkkit.ProfileUniversal, ProfileLocal}

// markdownProse matches a block that starts as plain prose: not a heading,
// list item, code fence, quote, table, HTML or indented code.
var markdownProse = regexp.MustCompile(`^[^\s#>|<` + "`~" + `*+\-\d]|^\d+[^.)\d]|^[*+\-][^\s]`)

// markdownLink matches an inline Markdown link, whose text is group 1. Its URL
// may hold one level of balanced parentheses.
var markdownLink = regexp.MustCompile(`\[([^\]]*)\]\((?:[^()]|\([^()]*\))*\)`)
