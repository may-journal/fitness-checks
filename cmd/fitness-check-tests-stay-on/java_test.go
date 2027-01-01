package main

import "testing"

// javaTest is a Java test file that holds body from line 3.
func javaTest(body string) string {
	return "import org.junit.jupiter.api.*;\nclass ShopTest {\n" + body + "\n}\n"
}

func Test0003_1(t *testing.T) {
	const file = "src/test/java/ShopTest.java"
	for _, body := range []string{
		`@Disabled("slow") @Test void opens() {}`,
		`@org.junit.Ignore @Test public void opens() {}`,
		`@DisabledOnOs(OS.LINUX) @Test void opens() {}`,
		`@EnabledIf("open") @Test void opens() {}`,
		`@EnabledIfEnvironmentVariable(named = "CI", matches = "1") @Test void opens() {}`,
		`@Test(groups = "a", enabled = false) public void opens() {}`,
		`@Test void opens() { assumeTrue(open()); }`,
		`@Test void opens() { Assumptions.assumingThat(open(), () -> {}); }`,
		`@Test void opens() { Assumptions.abort("later"); }`,
		`@Test public void opens() { throw new SkipException("later"); }`,
	} {
		t.Run(body, func(t *testing.T) { failsIn(t, file, javaTest(body), 3, switchedOff) })
	}
	t.Run("0003.1.1 an annotation with its package", func(t *testing.T) {
		failsIn(t, file, javaTest("@org.junit.jupiter.api.Disabled @Test void opens() {}"), 3, switchedOff)
	})
	t.Run("0003.1.2 a test in a comment", func(t *testing.T) {
		failsIn(t, file, javaTest("  // @Test void opens() {}"), 3, commentedOut)
		failsIn(t, file, javaTest("/*\n  @Test\n  void opens() {}\n*/"), 4, commentedOut)
	})
}

func Test0003_2(t *testing.T) {
	passesIn(t, "src/test/java/ShopTest.java", javaTest("// Opens once @Test runs.\n@Test(enabled = true) void opens() { say(\"@Disabled assumeTrue(\"); }"))
	passesIn(t, "src/main/java/Shop.java", "import org.apache.ignite.*;\nclass Shop { @Ignore int id; }\n")
}
