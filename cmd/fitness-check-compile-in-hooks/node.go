package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// scriptBuild runs a package.json's typecheck script, else its build
// script, with the package manager its lockfile names. It is nil when the
// folder holds no package.json or neither script.
func scriptBuild(root, dir string) []build {
	raw, err := os.ReadFile(filepath.Join(root, dir, "package.json"))
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(raw, &pkg) != nil {
		return nil
	}
	for _, script := range []string{"typecheck", "build"} {
		if _, ok := pkg.Scripts[script]; ok {
			return []build{tool(dir, packageManager(root, dir), "run", script)}
		}
	}
	return nil
}

// packageManager is the package manager whose lockfile sits in dir or the
// nearest folder above it in the repo, npm when none does.
func packageManager(root, dir string) string {
	for ; ; dir = filepath.Dir(dir) {
		if manager := lockfileManager(root, dir); manager != "" {
			return manager
		}
		if dir == "." {
			return "npm"
		}
	}
}

// lockfileManager is the package manager whose lockfile sits in dir, or ""
// when none does.
func lockfileManager(root, dir string) string {
	for _, lock := range [][2]string{{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"package-lock.json", "npm"}} {
		if exists(root, dir, lock[0]) {
			return lock[1]
		}
	}
	return ""
}
