// cspell:ignore gradlew

package main

import (
	"os"
	"path/filepath"
)

// javaBuild compiles Java and Kotlin with the Gradle wrapper's classes task,
// which compileJava would not, else with Maven offline and then online.
func javaBuild(root, dir string) []build {
	if exists(root, dir, "gradlew") {
		return []build{wrapper(root, dir)}
	}
	if !exists(root, dir, "pom.xml") {
		return nil
	}
	b := tool(dir, "mvn", "-q", "-o", "compile")
	online := tool(dir, "mvn", "-q", "compile")
	b.retry, b.retryOn = &online, "offline mode"
	return []build{b}
}

// wrapper runs the Gradle wrapper's classes task, or says to make it
// executable when git checked it out without the bit.
func wrapper(root, dir string) build {
	b := build{dir: dir, argv: []string{"./gradlew", "classes"}}
	if info, err := os.Stat(filepath.Join(root, dir, "gradlew")); err == nil && info.Mode()&0o111 == 0 {
		b.missing = "gradlew is not executable; run chmod +x gradlew"
	}
	return b
}
