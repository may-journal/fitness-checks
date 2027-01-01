package main

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
	"testing"

	"github.com/may-journal/fitness-runner/go/check"
)

const (
	releaseFile = "marketing/releases/1.3.json"
	useCase     = "docs/requirements/0101-buy-a-pear.md"
	tests       = "Tests/ShopTests.swift"
)

// doc is a requirement doc whose second requirement was removed.
func doc(number, why string) string {
	return "# " + number + " Buy a pear\n\n## Why\n\n" + why + "\n\n## Measurement\n\npears sold\n\n-\n\npears\n\n## Requirements\n\n" +
		"1. A pear is sold\n   1. GIVEN Guest has a basket\n      1. WHEN Guest pays\n         1. THEN the pear is sold\n" +
		"2. Removed in 2026.12.01.0900: pears come alone\n" +
		"3. A pear is weighed\n   1. GIVEN Guest has a scale\n      1. WHEN Guest adds a pear\n         1. THEN its weight shows\n"
}

// shows is a release file with one feature. Its requirement is on line 4 and its moment on line 5.
func shows(requirement, moment string) string {
	return fmt.Sprintf("{\n  \"release\": \"1.3\",\n  \"features\": [{\n    \"requirement\": %q,\n    \"moment\": %q,\n"+
		"    \"headline\": \"Pears.\", \"show\": [\"store\"], \"closeUps\": [\"Pay\"],\n    \"compare\": {\"app\": \"grocer\", \"moment\": \"paid\"}\n  }]\n}\n", requirement, moment)
}

// suite is a Swift suite whose test of 0101.1 runs body.
func suite(body string) string {
	return "@Suite struct ShopTests {\n  @Test func test0101_1() async throws {\n    " + body + "\n  }\n}\n"
}

// shop is a repo whose release file shows a moment its test names, with files over it.
func shop(files map[string]string) map[string]string {
	all := map[string]string{
		releaseFile: shows("0101.1", "sold"),
		useCase:     doc("0101", "I buy a pear."),
		tests:       suite(`try await shutter.moment("sold")`),
	}
	maps.Copy(all, files)
	return all
}

func judged(t *testing.T, files map[string]string) check.Result {
	t.Helper()
	return check.Judge(t, Rule, check.Repo(t, files))
}

// fails fails t unless the shop with files over it has one finding, at line of
// file, that says what is wrong.
func fails(t *testing.T, files map[string]string, file string, line int, says string) {
	t.Helper()
	got := judged(t, shop(files)).Findings
	if len(got) != 1 || got[0].File != file || got[0].Line != line || !strings.Contains(got[0].Message+got[0].Fix, says) {
		t.Errorf("want one finding at %s:%d that says %q, got %+v", file, line, says, got)
	}
}

// passes fails t unless the shop with files over it passes. Its notes hold
// note, or there are none when that is empty.
func passes(t *testing.T, files map[string]string, note string) {
	t.Helper()
	got := judged(t, shop(files))
	notes := strings.Join(got.Info, "\n")
	if !got.Ok || got.FilesChecked == 0 || (note == "") != (notes == "") || !strings.Contains(notes, note) {
		t.Errorf("want a pass with the note %q, got %+v", note, got)
	}
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	for name, id := range map[string]string{
		"missing": "0109.1", "removed": "0101.2", "a whole doc": "0101", "left out": "",
	} {
		t.Run(name, func(t *testing.T) {
			fails(t, map[string]string{releaseFile: shows(id, "sold")}, releaseFile, 4, fmt.Sprintf("no requirement doc defines %q", id))
		})
	}
	t.Run("without a test", func(t *testing.T) {
		fails(t, map[string]string{releaseFile: shows("0101.3", "sold")}, releaseFile, 4, "0101.3 has no Swift test")
	})
	t.Run("with a test in another language", func(t *testing.T) {
		test := "package shop\n\nimport \"testing\"\n\nfunc Test0101_3(t *testing.T) { moment(\"sold\") }\n"
		fails(t, map[string]string{releaseFile: shows("0101.3", "sold"), "shop_test.go": test}, releaseFile, 4, "0101.3 has no Swift test")
	})
	t.Run("in the last of a repeated key", func(t *testing.T) {
		twice := strings.Replace(shows("0109.1", "sold"), "[{", `[{"requirement": "0101.1",`, 1)
		fails(t, map[string]string{releaseFile: twice}, releaseFile, 4, `defines "0109.1"`)
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	const cases = "enum Moment: String {\n  case basket, sold\n  case soldOut = \"sold-out\"\n}\n"
	const till = "struct Till {\n  let place = 1\n  init(at place: Int, then: () -> Void = {}) { shoot(\"a\") }\n" +
		"  func open() async throws { try await paysAndShoots() }\n}\n\n" +
		"func shoot(_ name: String) { shutter.moment(name) }\nfunc paysAndShoots() async throws { shoot(\"b\") }\n" +
		"func weighs(on scale: Scale = .init()) { shoot(\"c\") }\nlet pay = Step(run: { shoot(\"d\") })\nlet basket = Basket.init(size: 2)\n"
	t.Run("0001.2.1 a moment the test never names", func(t *testing.T) {
		for _, body := range []string{
			`try await shutter.moment("basket")`, `pays()`, `basket.empties()`, `// moment("sold")`, `let words = "moment(sold)"`, `try await shutter.moment(.basket)`,
		} {
			fails(t, map[string]string{tests: suite(body), "Tests/Moment.swift": cases, "Tests/Till.swift": till}, releaseFile, 5, `never names the moment "sold"`)
		}
		another := suite("pays()") + "extension ShopTests {\n  @Test func test0101_3() async throws { try await shutter.moment(\"sold\") }\n}\n"
		fails(t, map[string]string{tests: another}, releaseFile, 5, `never names the moment "sold"`)
		fails(t, map[string]string{releaseFile: shows("0101.1", ""), tests: suite("shutter.moment(name)")}, releaseFile, 5, `never names the moment ""`)
	})
	t.Run("0001.2.2 a moment named as text or an enum case", func(t *testing.T) {
		passes(t, nil, "")
		passes(t, map[string]string{tests: suite("try await shutter.moment(\n      \"sold\", step: \"1.1\")")}, "")
		for _, given := range []string{".soldOut", "Moment.soldOut, .first", ".soldOut.rawValue"} {
			body := "try await shutter.moment(" + given + ")"
			passes(t, map[string]string{releaseFile: shows("0101.1", "sold-out"), tests: suite(body), "Tests/Moment.swift": cases}, "")
		}
		// Each platform can have a test of its own.
		passes(t, map[string]string{"Tests/MacTests.swift": suite("pays()")}, "")
	})
	t.Run("0001.2.3 a moment named through other code", func(t *testing.T) {
		const note = `1.3.json:5: the test of 0101.1 names a moment through other code, so only a capture can tell that it names "sold"`
		for _, body := range []string{
			`for row in Row.allCases { try await shutter.moment(row.rawValue) }`, `try await shutter.moment("\(row)-out")`,
			`try await shutter.moment(.unheardOf)`, `try await paysAndShoots()`, `try await till.open()`, `_ = Till(at: 1)`, `weighs()`, `pay.run()`,
		} {
			passes(t, map[string]string{tests: suite(body), "Tests/Till.swift": till}, note)
		}
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a key that is none of its own", func(t *testing.T) {
		good := shows("0101.1", "sold")
		for _, one := range []struct {
			was, is string
			line    int
			says    string
		}{
			{`"release"`, `"version": "1.3", "release"`, 2, `no key "version" here`},
			{`"headline"`, `"Headline"`, 6, "use one of closeUps, compare, headline, moment, requirement, show"},
			{`"app"`, `"apps"`, 7, "use one of app, moment"},
		} {
			fails(t, map[string]string{releaseFile: strings.Replace(good, one.was, one.is, 1)}, releaseFile, one.line, one.says)
		}
	})
	t.Run("0001.3.2 no JSON or no list of features", func(t *testing.T) {
		for text, line := range map[string]int{"": 1, "{\n  \"release\": 1.3,\n\n  features\n}": 4, "{\"features\": [\n{\"show\": [": 2,
			"{\"features\": []}\n }} more": 2, "{\n\"features\": {\"moment\": \"sold\"}}": 2, "\n[]": 2, "{\"release\": 1e999}": 1} {
			got := judged(t, shop(map[string]string{releaseFile: text})).Findings
			if len(got) != 1 || got[0].Line != line || got[0].Rule != "release-file" {
				t.Errorf("want %q to fail on line %d, got %+v", text, line, got)
			}
		}
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	with := func(line string) map[string]string {
		return map[string]string{
			useCase:                            doc("0101", "I buy a pear.\n\n"+line),
			"docs/requirements/0002-button.md": doc("0002", "I tap."),
			"docs/requirements/0011-field.md":  doc("0011", "I type."),
		}
	}
	t.Run("0001.4.1 a number that no doc has", func(t *testing.T) {
		for line, id := range map[string]string{
			"Parts: 0002, 0099": "0099", "Parts: 0002, 0011.1": "0011.1", "Parts: 0002 0011": "0002 0011", "Parts:": "", "Parts: 0002,": "", "<!-- Parts: 0099 -->": "0099",
		} {
			fails(t, with(line), useCase, 7, fmt.Sprintf("numbered %q", id))
		}
	})
	t.Run("0001.4.2 numbers that all have docs", func(t *testing.T) {
		passes(t, with("Parts: 0002, 0011"), "")
		passes(t, with("<!-- Parts: 0002, 0011 -->"), "")
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5.1 a repo without a release file", func(t *testing.T) {
		files := shop(map[string]string{useCase: doc("0101", "I buy a pear.\n\nParts: 0099")})
		delete(files, releaseFile)
		files["docs/marketing/releases/1.3.json"] = "{}"
		files["marketing/releases/1.3/list.json"] = "{}"
		if got := judged(t, files); !got.Ok || got.FilesChecked != 0 || len(got.Info) > 0 {
			t.Errorf("want a pass that judged nothing, got %+v", got)
		}
	})
	t.Run("0001.5.2 a repo without a Swift file", func(t *testing.T) {
		needs := regexp.MustCompile(program().Describe.Needs)
		for file, want := range map[string]bool{tests: true, releaseFile: false, useCase: false, "web/shop.ts": false} {
			if needs.MatchString(file) != want {
				t.Errorf("want a repo with only %s to need the check: %v", file, want)
			}
		}
	})
}
