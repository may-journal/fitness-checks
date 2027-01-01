package main

import "testing"

// goTest is a Go test file whose one test holds body on line 6.
func goTest(body string) string {
	return "package shop\n\nimport \"testing\"\n\nfunc TestOpens(t *testing.T) {\n" + body + "\n}\n"
}

func Test0002_1(t *testing.T) {
	const file = "shop/shop_test.go"
	for name, body := range map[string]string{
		"a skip":                    `t.Skip("later")`,
		"a skip with a format":      `t.Skipf("later %d", 1)`,
		"a fixed condition":         `if true { t.Skip("later") }`,
		"a fixed comparison":        `if 1 == 1 { t.Skip("later") }`,
		"a condition, no reason":    `if testing.Short() { t.SkipNow() }`,
		"a condition, empty reason": `if testing.Short() { t.Skip("") }`,
		"a test inside a test":      `if ok() { t.Run("a", func(t *testing.T) { t.Skip("later") }) }`,
	} {
		t.Run("0002.1.1 "+name, func(t *testing.T) { failsIn(t, file, goTest(body), 6, switchedOff) })
	}
	t.Run("0002.1.1 a helper outside the test files", func(t *testing.T) {
		failsIn(t, "shop/help.go", "package shop\n\nimport check \"testing\"\n\ntype shop struct{ t check.TB }\n\nfunc (s shop) off() { s.t.Skip(\"later\") }\n", 7, switchedOff)
	})
	t.Run("0002.1.1 a file left out of every build", func(t *testing.T) {
		failsIn(t, file, "//go:build ignore\n\n"+goTest(""), 1, "left out of every build")
	})
	t.Run("0002.1.2 a test in a comment", func(t *testing.T) {
		failsIn(t, file, "package shop\n\n// func TestOpens(t *testing.T) {}\n", 3, commentedOut)
		failsIn(t, file, "package shop\n\n/*\nfunc TestOpens(t *testing.T) {}\n*/\n", 4, commentedOut)
	})
}

func Test0002_2(t *testing.T) {
	for name, body := range map[string]string{
		"a condition with a reason": `if runtime.GOOS != "darwin" { t.Skip("only a Mac draws it") }`,
		"a case with a reason":      `switch runtime.GOOS { case "linux": t.Skip("only a Mac draws it") }`,
		"a return before it":        `if bound() { return }; t.Skip("this Mac has no address")`,
		"another value's skip":      `r.Skip(3); actions.Skip("later")`,
		"a string":                  "_ = `\n// func TestOld(t *testing.T) {}\nt.Skip()\n`",
	} {
		t.Run(name, func(t *testing.T) { passesIn(t, "shop/shop_test.go", goTest(body)) })
	}
	t.Run("a sample in a comment outside the test files", func(t *testing.T) {
		passesIn(t, "shop/shop.go", "package shop\n\n// func TestOpens(t *testing.T) {}\n")
	})
	t.Run("a tool left out of the build", func(t *testing.T) { passesIn(t, "gen.go", "//go:build ignore\n\npackage main\n") })
}
