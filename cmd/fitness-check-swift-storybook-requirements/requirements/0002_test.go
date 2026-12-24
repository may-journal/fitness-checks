package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 one page for each WHEN passes counting through every GIVEN", func(t *testing.T) {
		t.Parallel()
		out, code := nestedCheck(t, colorsDoc, "0001.1.1 Plain", "0001.1.2 Warning", "0001.1.3")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// GIVENs that share their WHENs share the IDs too.
		shared := strings.Replace(colorsDoc, "      1. WHEN", "   2. GIVEN I read it\n      1. WHEN", 1)
		out, code = nestedCheck(t, shared, "0001.1.1 Plain", "0001.1.2 Warning", "0001.1.3 Danger")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// GIVENs with WHENs of their own still give no ID twice.
		split := strings.Replace(colorsDoc, "      3. WHEN", "   2. GIVEN I read an alert\n      1. WHEN", 1)
		out, code = nestedCheck(t, split, "0001.1.1 Plain", "0001.1.2 Warning", "0001.1.3 Danger")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// A lone WHEN is place 1.
		out, code = storybookCheck(t, map[string]string{storybookShown: storybookPages, "App/BadgeView.swift": storybookView("#Preview(\"0001.1.1 day\") { BadgeView() }\n")})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0002.1.2 a page for a WHEN the doc lacks fails", func(t *testing.T) {
		t.Parallel()
		out, code := nestedCheck(t, colorsDoc, "0001.1.1 Plain", "0001.1.2 Warning", "0001.1.3 Danger", "0001.1.4 Notice")
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:6 - page "0001.1.4 Notice" names 0001.1.4, but 0001.1 has 3 WHENs, counted from 1 through all its GIVENs; name the page by one of them`)
	})
	t.Run("0002.1.3 two pages for one WHEN fail at any setting", func(t *testing.T) {
		t.Parallel()
		pages := nestedPages("0001.1.1 Plain", "0001.1.2 Warning", "0001.1.2 Late", "0001.1.3 Danger")
		for _, limit := range []string{"1", "6"} {
			out, code := storybookCheck(t, map[string]string{
				".fitnessrc.json":                 `{"swiftStorybookRequirements": {"maxPagesPerAcceptance": ` + limit + "}}\n",
				"docs/requirements/0001-badge.md": colorsDoc, storybookShown: "", "App/Colors.swift": pages,
			})
			acceptance.Sees(t, out, code, 1, `App/Colors.swift:5 - page "0001.1.2 Late" repeats WHEN 0001.1.2 from line 4; draw each variant as a labeled row on one page`)
		}
	})
	t.Run("0002.1.4 a WHEN without its page beside nested ones fails", func(t *testing.T) {
		t.Parallel()
		out, code := nestedCheck(t, colorsDoc, "0001.1.2 Warning")
		acceptance.Sees(t, out, code, 1, `docs/requirements/0001-badge.md:19 - WHEN 0001.1.1 has no Storybook page; add one named "0001.1.1 <label>"`,
			`docs/requirements/0001-badge.md:23 - WHEN 0001.1.3 has no Storybook page; add one named "0001.1.3 <label>"`)
	})
	t.Run("0002.1.5 an acceptance with its own page beside nested ones fails", func(t *testing.T) {
		t.Parallel()
		out, code := nestedCheck(t, colorsDoc, "0001.1 Colors", "0001.1.1 Plain", "0001.1.2 Warning", "0001.1.3 Danger")
		acceptance.Sees(t, out, code, 1, `App/Colors.swift:3 - page "0001.1 Colors" shows all of 0001.1 beside page "0001.1.1 Plain" at App/Colors.swift:4; keep one page for the acceptance or one for each WHEN, never both`)
	})
	t.Run("0002.1.6 light and dark WHENs have pages whose labels name no mode", func(t *testing.T) {
		t.Parallel()
		modes := strings.NewReplacer("it is plain", "my Mac is in light mode", "it warns me", "my Mac is in dark mode").Replace(colorsDoc)
		out, code := nestedCheck(t, modes, "0001.1.1 Page", "0001.1.2 Page", "0001.1.3 Danger")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		// Storybook's header switches between light and dark, so another check fails a label with either word.
		for label, want := range map[string]int{"Page": 0, "Light page": 1, "Dark page": 1} {
			files := map[string]string{"App/Colors.swift": nestedPages("0001.1.1 Page", "0001.1.2 "+label)}
			out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "toggle-owned-variants")
			acceptance.Sees(t, out, code, want)
		}
	})
}

// colorsDoc is a requirement doc whose one acceptance holds three WHENs.
const colorsDoc = `# 0001 Colors

## Why

I see what text means by its color.

## Measurement

texts in the right color

-

texts

## Requirements

1. Color shows meaning
   1. GIVEN I am a Writer
      1. WHEN it is plain
         1. THEN it is black
      2. WHEN it warns me
         1. THEN it is amber
      3. WHEN it shows danger
         1. THEN it is red
`

// nestedPages is a Swift file with one preview for each name, from line 3.
func nestedPages(names ...string) string {
	body := "import Storybook\n\n"
	for _, name := range names {
		body += "#Preview(\"" + name + "\") { BadgeView() }\n"
	}
	return body
}

// nestedCheck runs the check on an app whose only pages have names, against
// doc.
func nestedCheck(t *testing.T, doc string, names ...string) (string, int) {
	t.Helper()
	return storybookCheck(t, map[string]string{
		"docs/requirements/0001-badge.md": doc, storybookShown: "", "App/Colors.swift": nestedPages(names...),
	})
}
