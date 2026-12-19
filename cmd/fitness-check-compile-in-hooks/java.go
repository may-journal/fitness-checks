// cspell:ignore gradlew

package main

// javaBuild compiles Java and Kotlin with the Gradle wrapper's classes task,
// which compileJava would not, else with Maven offline and then online.
func javaBuild(root, dir string) []build {
	if exists(root, dir, "gradlew") {
		return []build{{dir: dir, argv: []string{"./gradlew", "classes"}}}
	}
	if !exists(root, dir, "pom.xml") {
		return nil
	}
	b := tool(dir, "mvn", "-q", "-o", "compile")
	online := tool(dir, "mvn", "-q", "compile")
	b.retry, b.retryOn = &online, "offline mode"
	return []build{b}
}
