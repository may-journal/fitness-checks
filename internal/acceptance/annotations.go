package acceptance

import (
	"regexp"
	"slices"
	"testing"
)

// annotationPlace matches an error annotation's file and line.
var annotationPlace = regexp.MustCompile(`(?m)^::error (file=[^,:\n]+(?:,line=\d+)?)`)

// AnnotatedAt runs check under GitHub Actions on happyRepo with files written
// over it. It asserts the check fails and annotates exactly the places in
// want, in order, each as `file=<path>` or `file=<path>,line=<n>`.
func AnnotatedAt(t *testing.T, check string, files map[string]string, want ...string) {
	t.Helper()
	out, code := Fitness(t, Example(t, "happyRepo", files), []string{"GITHUB_ACTIONS=true"}, check)
	Sees(t, out, code, 1)
	var got []string
	for _, m := range annotationPlace.FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: annotations = %q, want %q:\n%s", check, got, want, out)
	}
}
