// Package requirements proves the architecture-model-java check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo with a small architecture.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

type goModel = acceptance.Model

const acCheck = "architecture-model-java"

// TestMain keeps the host's git config out of every repo the tests make.
func TestMain(m *testing.M) { acceptance.Main(m) }

// modelOf runs the check with --model on files over happyRepo, expects a
// pass, and decodes the model it printed.
func modelOf(t *testing.T, files map[string]string) goModel {
	t.Helper()
	return acceptance.ModelOf(t, acCheck, files)
}

// javaRepo adds a Maven project in shop to the architecture fixture, and a
// Gradle project in notes that gradle builds from custom folders. Each has
// a test importing its code.
func javaRepo(gradle map[string]string) map[string]string {
	files := acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
		"shop/pom.xml":                                 "<project>\n  <modelVersion>4.0.0</modelVersion>\n  <parent>\n    <artifactId>base</artifactId>\n  </parent>\n  <artifactId>shop</artifactId>\n  <build>\n    <sourceDirectory>${project.basedir}/src/main/java</sourceDirectory>\n    <plugins><plugin><configuration><sourceDirectory>src/main/grammar</sourceDirectory></configuration></plugin></plugins>\n  </build>\n</project>\n",
		"shop/src/main/java/com/shop/App.java":         "package com.shop;\n\nimport com.shop.store.Store;\nimport static com.shop.text.Format.money;\nimport java.util.List;\n\npublic class App {\n  public static void main(String[] args) { Store.save(money(List.of())); }\n}\n",
		"shop/src/main/java/com/shop/store/Store.java": "package com.shop.store;\n\nimport com.shop.text.*;\n\npublic class Store {\n  public static void save(String s) { Format.money(null); }\n}\n",
		"shop/src/main/java/com/shop/text/Format.java": "package com.shop.text;\n\n// import com.shop.store.Store;\n\npublic class Format {\n  public static String money(Object o) { return \"\"; }\n}\n",
		"shop/src/test/java/com/shop/AppTest.java":     "package com.shop;\n\nimport com.shop.text.Format;\n\nclass AppTest {}\n",
		"notes/settings.gradle":                        "rootProject.name = 'notes'\n",
		"notes/src/org/notes/Main.java":                "package org.notes;\n\nimport org.notes.data.Note;\n\npublic class Main {\n  public static void main(String[] args) { new Note(); }\n}\n",
		"notes/src/org/notes/data/Note.java":           "package org.notes.data;\n\nimport org.notes.lib.Client;\n\npublic class Note {}\n",
		"notes/tst/org/notes/MainTest.java":            "package org.notes;\n\nimport org.notes.data.Note;\n\nclass MainTest {}\n",
		"notes/src/test/java/org/notes/MainIT.java":    "package org.notes;\n\nclass MainIT {}\n",
		"shop/src/main/java/module-info.java":          "module com.shop {\n  requires java.base;\n}\n",
	})
	return acceptance.With(files, gradle)
}

// gradleScripts set the main and test source folders, in Groovy with an
// assignment and in Kotlin with setSrcDirs.
var gradleScripts = []map[string]string{
	{"notes/build.gradle": "plugins { id 'application' }\n\nsourceSets {\n    main {\n        java {\n            srcDirs = [\n                'src',\n            ]\n        }\n        resources { srcDirs = ['res'] }\n    }\n    test {\n        java { srcDirs = ['tst'] }\n    }\n}\n"},
	{"notes/build.gradle.kts": "plugins { application }\n\nsourceSets.main {\n    java.setSrcDirs(listOf(\"src\"))\n}\nsourceSets.test { java.setSrcDirs(listOf(\"tst\")) }\n"},
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 --model prints each main package as a unit and each main class as a container", func(t *testing.T) {
		t.Parallel()
		for _, gradle := range gradleScripts {
			m := modelOf(t, javaRepo(gradle))
			acceptance.WantIn(t, "unit", m.UnitLines(),
				"com.shop shop/src/main/java/com/shop shop/src/main/java/com/shop/App.java:1",
				"com.shop.store shop/src/main/java/com/shop/store shop/src/main/java/com/shop/store/Store.java:1",
				"com.shop.text shop/src/main/java/com/shop/text shop/src/main/java/com/shop/text/Format.java:1",
				"org.notes notes/src/org/notes notes/src/org/notes/Main.java:1",
				"org.notes.data notes/src/org/notes/data notes/src/org/notes/data/Note.java:1")
			acceptance.WantIn(t, "container", m.ContainerLines(),
				"shop Java application shop/src/main/java/com/shop/App.java:8",
				"notes Java application notes/src/org/notes/Main.java:6")
			if stray := strayJavaUnits(m); len(stray) > 0 {
				t.Errorf("test, unnamed or module folders printed as units: %q", stray)
			}
		}
	})
	t.Run("0001.1.2 imports of repo packages print as edges, and components sit in the container reaching them", func(t *testing.T) {
		t.Parallel()
		for _, gradle := range gradleScripts {
			m := modelOf(t, javaRepo(gradle))
			want := []string{
				"shop/src/main/java/com/shop shop/src/main/java/com/shop/store shop/src/main/java/com/shop/App.java:3",
				"shop/src/main/java/com/shop shop/src/main/java/com/shop/text shop/src/main/java/com/shop/App.java:4",
				"shop/src/main/java/com/shop/store shop/src/main/java/com/shop/text shop/src/main/java/com/shop/store/Store.java:3",
				"notes/src/org/notes notes/src/org/notes/data notes/src/org/notes/Main.java:3",
			}
			acceptance.WantIn(t, "edge", m.EdgeLines(), want...)
			if java := javaEdgeLines(m); len(java) != len(want) {
				t.Errorf("Java edges = %q, want only %q", java, want)
			}
			acceptance.WantIn(t, "component", m.ComponentLines(),
				"shop/src/main/java/com/shop/store shop",
				"shop/src/main/java/com/shop/text shop",
				"notes/src/org/notes/data notes")
		}
	})
}

// javaEdgeLines are the edge lines of the fixture's Java projects.
func javaEdgeLines(m goModel) (lines []string) {
	for _, e := range m.EdgeLines() {
		if strings.HasPrefix(e, "shop/") || strings.HasPrefix(e, "notes/") {
			lines = append(lines, e)
		}
	}
	return lines
}

// strayJavaUnits are the units of a test folder, and the unnamed units a
// module-info.java would make.
func strayJavaUnits(m goModel) (paths []string) {
	for _, u := range m.Units {
		if strings.Contains(u.Path, "/test/") || strings.HasPrefix(u.Path, "notes/tst") || u.Name == "" {
			paths = append(paths, u.Path)
		}
	}
	return paths
}
