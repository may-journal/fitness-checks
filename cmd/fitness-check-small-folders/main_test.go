package main

import (
	"fmt"
	"maps"
	"testing"

	"github.com/may-journal/fitness-runner/go/check"
)

// many is n files in folder, each named by pattern, such as M%d.swift.
func many(folder, pattern string, n int) map[string]string {
	files := map[string]string{}
	for i := range n {
		files[folder+"/"+fmt.Sprintf(pattern, i)] = ""
	}
	return files
}

// judged is the folders that fail in a repo of these files.
func judged(t *testing.T, sets ...map[string]string) []string {
	t.Helper()
	files := map[string]string{"src/Deep/One.swift": "", "src/notes.md": "# Notes\n"}
	for _, set := range sets {
		maps.Copy(files, set)
	}
	var folders []string
	for _, f := range check.Judge(t, Rule, check.Repo(t, files)).Findings {
		folders = append(folders, f.File)
	}
	return folders
}

func Test0001_1(t *testing.T) {
	for _, ext := range []string{"swift", "go", "ts", "tsx", "js", "java", "kt", "py", "rb", "rs", "cs", "php", "sh"} {
		if got := judged(t, many("lib/shop", "m%d."+ext, 21)); len(got) != 1 || got[0] != "lib/shop" {
			t.Errorf("21 .%s files must fail lib/shop, got %v", ext, got)
		}
	}
}

func Test0001_2(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"20 files":       many("src/Models", "M%d.swift", 20),
		"a test folder":  many("Tests/Shop", "M%d.swift", 40),
		"a test target":  many("ShopTests", "M%d.swift", 40),
		"tests by name":  many("shop", "m%d_test.go", 40),
		"copied code":    many("vendor/lib", "m%d.go", 40),
		"docs":           many("docs/guides", "m%d.md", 40),
		"data in a list": many("src/words", "m%d.json", 40),
	} {
		if got := judged(t, files); len(got) != 0 {
			t.Errorf("%s must pass, got %v", name, got)
		}
	}
	if got := judged(t, many("src/ui", "m%d.tsx", 15), many("src/ui", "m%d.css", 15)); len(got) != 0 {
		t.Errorf("15 files each of two languages must pass, got %v", got)
	}
}

func Test0001_3(t *testing.T) {
	settings := map[string]string{".fitnessrc.json": `{"sourceFolders":["App"]}`}
	if got := judged(t, settings, many("App", "M%d.swift", 21), many("src", "M%d.swift", 21)); len(got) != 1 || got[0] != "App" {
		t.Errorf("want only the folder the setting names to fail, got %v", got)
	}
}

func Test0001_4(t *testing.T) {
	files := many("src", "M%d.swift", 6)
	files[".fitnessrc.json"] = `{"smallFolders":{"maxFiles":5}}`
	got := check.Judge(t, Rule, check.Repo(t, files)).Findings
	if len(got) != 1 || got[0].File != "src" || got[0].Fix != "group them by feature, 5 at most" {
		t.Errorf("want src to fail a limit of 5, got %v", got)
	}
	files[".fitnessrc.json"] = `{"smallFolders":{"maxFiles":6}}`
	if got := judged(t, files); len(got) != 0 {
		t.Errorf("want 6 files to pass a limit of 6, got %v", got)
	}
}
