package requirements

import (
	"strings"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// pressing is a Swift test whose body is lines.
func pressing(lines ...string) string {
	return strings.Replace(swiftTestingFile("test0001_1"), "{}", "{\n    "+strings.Join(lines, "\n    ")+"\n  }", 1)
}

// catalogRepo is swiftRepo with a String Catalog, whose test types its words.
func catalogRepo() map[string]string {
	return acceptance.With(swiftRepo(), map[string]string{
		".fitnessrc.json": `{"localizedText": {"reference": "Words"}}` + "\n",
		"Sources/Adder/Localizable.xcstrings": `{"sourceLanguage": "en", "strings": {"cancel": {"localizations": {"en": {"stringUnit": {"state": "translated", "value": "Cancel"}}}},` +
			` "one": {"localizations": {"en": {"stringUnit": {"state": "translated", "value": "1 event"}}}}}, "version": "1.0"}` + "\n",
		swiftTest: pressing(`press("Cancel")`, `see("1 event", in: "Total")`, "// Then it closes.", "close()"),
	})
}

// The two steps of catalogRepo's test with their typed words swapped, the
// second wrapped as a formatter would.
const (
	cancelRef = "press(Words.Details.cancel)"
	oneRef    = "see(Words.Page.events(1),\n        in: \"Total\")"
)

// swapped is catalogRepo's test reading its words from the catalog.
var swapped = map[string]string{swiftTest: pressing(cancelRef, oneRef, "// Then it closes.", "close()")}

// notOnlySwaps each change more than a swap. In order: a new step, words no
// catalog holds, another type's reference, other words, and a step hidden in
// a comment.
var notOnlySwaps = [][]string{
	{cancelRef, oneRef, "// Then it closes.", "close()", "close()"},
	{cancelRef, `see(Words.Page.events(1), in: Words.Page.total)`, "// Then it closes.", "close()"},
	{`press(Other.cancel)`, oneRef, "// Then it closes.", "close()"},
	{`press("Close")`, oneRef, "// Then it closes.", "close()"},
	{cancelRef, oneRef, "// Then it closes. close()"},
}
