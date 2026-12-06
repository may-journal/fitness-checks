// Package requirements proves the toggle-owned-variants check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo with Swift previews.
package requirements

import (
	"fmt"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// toggleOwned runs `fitness-install -- toggle-owned-variants` on the example
// repo with files written over it.
func toggleOwned(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "toggle-owned-variants")
}

// previewFile is a Swift file holding one preview from its name and body.
func previewFile(name, body string) map[string]string {
	return map[string]string{"App/BadgeView.swift": fmt.Sprintf("import SwiftUI\n\n#Preview(%q) {\n    BadgeView()%s\n}\n", name, body)}
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a preview calling a default toggle-owned modifier fails naming the file with its line then the preview", func(t *testing.T) {
		t.Parallel()
		for _, call := range []string{
			".preferredColorScheme(.dark)", ".dynamicTypeSize(.xxxLarge)", ".previewDevice(\"iPhone 15\")",
			".previewInterfaceOrientation(.landscapeLeft)", ".previewLayout(.fixed(width: 10, height: 10))",
			".environment(\\.colorScheme, .dark)", ".environment(\\.sizeCategory, .large)",
			"\n        .preferredColorScheme(.light)",
		} {
			out, code := toggleOwned(t, previewFile("0010.2 badge", call))
			acceptance.Sees(t, out, code, 1,
				`App/BadgeView.swift:3 - preview "0010.2 badge" sets what a toggle shows; delete it and use the toggle`)
		}
	})
	t.Run("0001.1.2 a preview name holding a default toggle-owned word fails alike", func(t *testing.T) {
		t.Parallel()
		for _, name := range []string{"0010.2 dark", "0010.2 Light mode", "0010.2 large", "0010.2 largest", "0010.2 text size", "0010.2 Text-Size", "0010.2 text  size", "0010.2 landscape", "0010.2 portrait"} {
			out, code := toggleOwned(t, previewFile(name, ""))
			acceptance.Sees(t, out, code, 1,
				fmt.Sprintf(`App/BadgeView.swift:3 - preview %q sets what a toggle shows; delete it and use the toggle`, name))
		}
		out, code := toggleOwned(t, previewFile("0010.2 darkroom highlight", ""))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.3 a preview with no toggle-owned modifier or word passes", func(t *testing.T) {
		t.Parallel()
		out, code := toggleOwned(t, previewFile("0010.2 saved", ".environment(\\.locale, .init(identifier: \"fr\"))"))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		out, code = toggleOwned(t, map[string]string{"App/BadgeView.swift": "import SwiftUI\n\n#Preview(\"0010.2 saved\") {\n    BadgeView()\n"})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	const config = ".fitnessrc.json"
	t.Run("0001.2.1 a configured list replaces the default", func(t *testing.T) {
		t.Parallel()
		files := previewFile("0010.2 dark", ".redacted(reason: .placeholder)")
		files[config] = `{"toggleOwnedVariants": {"words": ["night"], "modifiers": ["redacted"]}}` + "\n"
		out, code := toggleOwned(t, files)
		acceptance.Sees(t, out, code, 1, `App/BadgeView.swift:3 - preview "0010.2 dark" sets what a toggle shows`)
		files = previewFile("0010.2 dark", ".preferredColorScheme(.dark)")
		files[config] = `{"toggleOwnedVariants": {"words": ["night"], "modifiers": ["redacted"]}}` + "\n"
		out, code = toggleOwned(t, files)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.2 an allow pattern with a reason passes a matching preview", func(t *testing.T) {
		t.Parallel()
		files := previewFile("0010.2 dark", ".preferredColorScheme(.dark)")
		files[config] = `{"toggleOwnedVariants": {"allow": [
  {"pattern": "App/BadgeView\\.swift:0010\\.2 dark", "reason": "the lock screen always draws dark"}
]}}` + "\n"
		out, code := toggleOwned(t, files)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.3 an allow pattern without a reason fails", func(t *testing.T) {
		t.Parallel()
		files := previewFile("0010.2 saved", "")
		files[config] = `{"toggleOwnedVariants": {"allow": [
  {"pattern": "App/.*"},
  {"pattern": "(App", "reason": "the lock screen always draws dark"}
]}}` + "\n"
		out, code := toggleOwned(t, files)
		acceptance.Sees(t, out, code, 1,
			`toggleOwnedVariants.allow pattern "App/.*" needs a reason`,
			`toggleOwnedVariants.allow pattern "(App" is not a regular expression`)
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	acceptance.ReadsOnly(t, "toggle-owned-variants", "App/View.swift", "README.md")
}
