package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// groupedChecked runs the requirements check on scriptRepo with a second doc
// and a test file holding body.
func groupedChecked(t *testing.T, body string) (string, int) {
	t.Helper()
	files := map[string]string{
		"docs/requirements/0002-subtracts-numbers.md": strings.Replace(acceptance.DocWith(acceptance.Acceptances("0002.1")), "0001 Adds Numbers", "0002 Subtracts Numbers", 1),
		"tests/adder.test.ts":                         "import { describe, test } from \"vitest\";\n\n" + body + "\n",
	}
	return checked(t, acceptance.With(scriptRepo(), files))
}

func Test0011_1(t *testing.T) {
	t.Parallel()
	one := `test("0001.1 adds two numbers", () => {});`
	two := `test("0002.1 subtracts two numbers", () => {});`
	adds := `describe("0001 Adds Numbers", () => { ` + one + ` });`
	subtracts := `describe("0002 Subtracts Numbers", () => { ` + two + ` });`
	t.Run("0011.1.1 a test outside a describe or in a nested one fails naming the describe", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, one+"\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `tests/adder.test.ts:3: test("0001.1 adds two numbers") sits outside any describe; put it in describe('0001 Adds Numbers')`)
		out, code = groupedChecked(t, `describe("0001 Adds Numbers", () => { describe("inner", () => { `+one+" }); });\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `test("0001.1 adds two numbers") sits in nested groups ("0001 Adds Numbers" > "inner"); keep it in the one describe('0001 Adds Numbers')`)
	})
	t.Run("0011.1.2 a describe that is no doc heading fails naming the heading", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, `describe("adder", () => { `+one+" });\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `describe("adder") is no doc's heading; title it describe('0001 Adds Numbers')`)
	})
	t.Run("0011.1.3 a second describe repeating a heading fails naming the first", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, adds+"\n"+`describe("0001 Adds Numbers", () => { test("0001.1 adds again", () => {}); });`+"\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `a second describe("0001 Adds Numbers"), after tests/adder.test.ts:3; keep one describe per doc`)
	})
	t.Run("0011.1.4 a test in another doc's describe fails naming its own describe", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, `describe("0001 Adds Numbers", () => { `+one+" "+two+" });")
		acceptance.Sees(t, out, code, 1, `test("0002.1 subtracts two numbers") sits in describe("0001 Adds Numbers"), which is doc 0001; move it to describe('0002 Subtracts Numbers')`)
	})
	t.Run("0011.1.5 a table test or describe carrying an ID fails as repeating it", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, `describe("0001 Adds Numbers", () => { it.each([1, 2])("0001.1 adds %i", () => {}); });`+"\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `is a table test, so its rows repeat 0001.1`)
		out, code = groupedChecked(t, `describe.each([1, 2])("0001 Adds Numbers", () => { `+one+" });\n"+subtracts)
		acceptance.Sees(t, out, code, 1, `is a table; write describe('0001 Adds Numbers')`)
	})
	t.Run("0011.1.6 one describe per doc passes", func(t *testing.T) {
		t.Parallel()
		out, code := groupedChecked(t, adds+"\n"+subtracts)
		acceptance.Sees(t, out, code, 0)
		acceptance.PassedWith(t, out, "requirements", "3")
	})
}
