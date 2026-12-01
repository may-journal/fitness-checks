// Package requirements proves the architecture-model-node check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo with a small architecture.
package requirements

import (
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

type goModel = acceptance.Model

const acCheck = "architecture-model-node"

// TestMain keeps the host's git config out of every repo the tests make.
func TestMain(m *testing.M) { acceptance.Main(m) }

// modelOf runs the check with --model on files over happyRepo, expects a
// pass, and decodes the model it printed.
func modelOf(t *testing.T, files map[string]string) goModel {
	t.Helper()
	return acceptance.ModelOf(t, acCheck, files)
}

// nodeRepo is the architecture fixture plus a Node workspace whose
// packages import by name, alias, relative path and registry.
func nodeRepo() map[string]string {
	return acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
		"go.mod":                           "module example.com/app\n\ngo 1.26\n",
		"package.json":                     "{\n  \"name\": \"app\",\n  \"private\": true,\n  \"workspaces\": [\n    \"packages/**\",\n    \"!packages/legacy\"\n  ]\n}\n",
		"packages/server/package.json":     "{\n  \"name\": \"@app/server\",\n  \"private\": true,\n  \"scripts\": {\n    \"start\": \"node dist/main.js\"\n  }\n}\n",
		"packages/server/tsconfig.json":    "{\n  // Takes the aliases the packages share.\n  \"extends\": \"../../tsconfig.base\",\n}\n",
		"tsconfig.base.json":               "{\n  \"compilerOptions\": {\n    \"baseUrl\": \".\",\n    \"paths\": {\n      \"@shared/*\": [\"packages/shared/src/*\"],\n      \"*\": [\"types/*\"]\n    }\n  }\n}\n",
		"packages/legacy/package.json":     "{\n  \"name\": \"@app/legacy\"\n}\n",
		"packages/server/src/main.ts":      "import express from \"express\";\nimport { save } from \"@app/store\";\nimport { wrap } from \"@shared/text\";\nimport { route } from \"./route\";\n\nexpress().get(\"/\", () => save(wrap(route)));\n",
		"packages/server/src/route.ts":     "export const route = \"/\";\n",
		"packages/store/package.json":      "{\n  \"name\": \"@app/store\",\n  \"private\": true\n}\n",
		"packages/store/src/index.ts":      "const fs = require(\"node:fs\");\n\nexport { wrap } from \"../../shared/src/text\";\nexport const save = (s: string) => fs.writeFileSync(\"out\", s);\n",
		"packages/shared/package.json":     "{\n  \"name\": \"@app/shared\",\n  \"private\": true\n}\n",
		"packages/shared/src/text.ts":      "export const wrap = (s: string) => s;\n",
		"packages/shared/src/text.test.ts": "import { wrap } from \"@app/store\";\n\nwrap(\"\");\n",
	})
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 --model prints workspace units, their edges and the service", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, nodeRepo())
		acceptance.WantIn(t, "unit", m.UnitLines(), "@app/server packages/server packages/server/package.json:2", "@app/store packages/store packages/store/package.json:2", "@app/shared packages/shared packages/shared/package.json:2")
		acceptance.WantIn(t, "edge", m.EdgeLines(), "packages/server packages/store packages/server/src/main.ts:2", "packages/server packages/shared packages/server/src/main.ts:3", "packages/store packages/shared packages/store/src/index.ts:3")
		if len(m.Edges) != 3 {
			t.Errorf("edges = %v, want only the three; express, node:fs and tests reach none", m.EdgeLines())
		}
		acceptance.WantIn(t, "container", m.ContainerLines(), "@app/server Node service packages/server/package.json:5")
		if hasUnit(m, "packages/legacy") {
			t.Errorf("units = %v, want none for the package a ! pattern excludes", m.UnitLines())
		}
	})
	t.Run("0001.1.2 a package without workspaces gives a unit per source folder", func(t *testing.T) {
		t.Parallel()
		files := acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
			"web/package.json":             "{\n  \"name\": \"web\",\n  \"private\": true\n}\n",
			"web/tsconfig.json":            "{\n  \"include\": [\n    \"next-env.d.ts\",\n    \"app/**/*\",\n    \"lib\"\n  ]\n}\n",
			"web/next-env.d.ts":            "/// <reference types=\"next\" />\n",
			"testdata/broken/package.json": "{\n",
			"web/app/page.ts":              "import { format } from \"../lib/format\";\nimport { run } from \"cli\";\n\nrun(format());\n",
			"web/lib/format.ts":            "export const format = () => \"\";\n",
			"cli/package.json":             "{\n  \"name\": \"cli\",\n  \"private\": true\n}\n",
			"cli/src/index.js":             "require(\"../../web/lib/format\");\n",
			"cli/scripts/release.js":       "\n",
		})
		m := modelOf(t, files)
		acceptance.WantIn(t, "unit", m.UnitLines(), "web/app web/app web/tsconfig.json:4", "web/lib web/lib web/tsconfig.json:5", "cli/src cli/src cli/package.json:2")
		acceptance.WantIn(t, "edge", m.EdgeLines(), "web/app web/lib web/app/page.ts:1", "cli/src web/lib cli/src/index.js:1", "web/app cli/src web/app/page.ts:2")
		if hasUnit(m, "cli/scripts") || hasUnit(m, "web") {
			t.Errorf("units = %v, want none for a folder outside src or an included file", m.UnitLines())
		}
		if slices.ContainsFunc(m.Errors, func(e string) bool { return strings.Contains(e, "testdata") }) {
			t.Errorf("errors = %q, want none from a testdata fixture", m.Errors)
		}
	})
	t.Run("0001.1.3 a workspace pattern naming nothing is listed", func(t *testing.T) {
		t.Parallel()
		files := nodeRepo()
		files["package.json"] = "{\n  \"name\": \"app\",\n  \"workspaces\": {\n    \"packages\": [\n      \"packages/*\",\n      \"tools/*\"\n    ]\n  }\n}\n"
		m := modelOf(t, files)
		acceptance.WantIn(t, "error", m.Errors, "package.json:6: workspaces names tools/*, which matches no package.json")
		if len(m.Errors) != 1 {
			t.Errorf("errors = %q, want only the one", m.Errors)
		}
	})
}

// hasUnit reports whether the model prints a unit at the folder.
func hasUnit(m goModel, folder string) bool {
	return slices.ContainsFunc(m.Units, func(u struct{ Name, Path, At string }) bool { return u.Path == folder })
}
