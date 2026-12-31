package main

// cspell:ignore xtest xdescribe xcontext fdescribe fcontext

import "testing"

func Test0004_1(t *testing.T) {
	const file = "src/shop.test.ts"
	for _, code := range []string{
		`it.skip("opens", () => {})`,
		`test.only("opens", () => {})`,
		`test.todo("opens")`,
		`describe.skip("shop", () => {})`,
		`test.concurrent.skip("opens", () => {})`,
		`it.skip.each([1])("opens %d", () => {})`,
		`it.fails("opens", () => {})`,
		`test.failing("opens", () => {})`,
		`test.skipIf(slow)("opens", () => {})`,
		`test.runIf(fast)("opens", () => {})`,
		`xit("opens", () => {})`,
		`fit("opens", () => {})`,
		`fdescribe("shop", () => {})`,
		`xit.each([1])("opens %d", () => {})`,
		`test("opens", { skip: true }, () => {})`,
		`test("opens", { timeout: 5, todo: "later" }, () => {})`,
		`test.each([1])("opens %d", { only: true }, () => {})`,
		`test("opens", (t) => { t.skip("later") })`,
		`it("opens", function () { this.skip() })`,
	} {
		t.Run("0004.1.1 "+code, func(t *testing.T) { failsIn(t, file, "\n"+code+"\n", 2, switchedOff) })
	}
	t.Run("0004.1.1 every kind of test file", func(t *testing.T) {
		for _, name := range []string{"a.spec.js", "a.test.jsx", "a.test.tsx", "a.test.mjs", "a.test.cts", "__tests__/a.js"} {
			failsIn(t, name, "it.skip('opens', () => {})\n", 1, switchedOff)
		}
	})
	t.Run("0004.1.2 a test in a comment", func(t *testing.T) {
		failsIn(t, file, "// it(\"opens\", () => {})\n", 1, commentedOut)
		failsIn(t, file, "/*\n * test.each([1])\n * describe('shop', () => {})\n */\n", 3, commentedOut)
	})
}

func Test0004_2(t *testing.T) {
	for name, code := range map[string]string{
		"a string":                `it("says it.skip( and xit(", () => { say("test.only('a')") })`,
		"a plain comment":         "// it (the shop) opens, so skip nothing\nit('opens', () => {})",
		"an option set to false":  `test("opens", { skip: false }, () => {})`,
		"an object in a callback": `it("opens", () => { list({ skip: true }); page.skip(3) })`,
		"rows of a table":         `test.each([{ skip: true }])("opens", ({ skip }) => {})`,
		"a function of the repo":  "import { fit } from './layout'\nit('fits', () => { fit('text', 20) })",
	} {
		t.Run(name, func(t *testing.T) { passesIn(t, "src/shop.test.ts", code+"\n") })
	}
	t.Run("a file without tests", func(t *testing.T) { passesIn(t, "src/list.ts", "it.skip('a')\nfit('text')\n") })
}
