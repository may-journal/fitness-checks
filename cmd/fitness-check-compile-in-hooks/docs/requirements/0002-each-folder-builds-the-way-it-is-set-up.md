# 0002 Each Folder Builds The Way It Is Set Up

## Why

I build each folder with the command it already names. A usual repo needs no config, and no hook passes having built nothing.

## Measurement

repos the hooks build with no `compile.debug`

-

repos the hooks build

## Requirements

1. A folder's own build runs before the language defaults
   1. GIVEN Developer sets no `compile.debug`
      1. WHEN a folder's package.json has a typecheck script beside a build script
         1. THEN the commit hook runs the typecheck script with npm
      2. WHEN a folder's package.json has a build script beside a yarn lockfile
         1. THEN the hook says yarn is not installed where yarn is missing
      3. WHEN a folder's package.json has neither script beside a tsconfig.json
         1. THEN the hook runs the tsc its packages install
      4. WHEN a folder's Makefile has a build target
         1. THEN the hook runs `make build` instead of the language defaults
2. Each language picks its default build
   1. GIVEN Developer sets no `compile.debug`
      1. WHEN a folder holds a project.yml with no tracked Xcode project
         1. THEN the hook runs `xcodegen generate` once before the Xcode builds
      2. WHEN that folder's machine has no xcodegen
         1. THEN the push hook says xcodegen is not installed
      3. WHEN a folder holds a Gradle wrapper
         1. THEN the hook runs the wrapper's classes task
      4. WHEN a folder holds a pom.xml
         1. THEN the hook runs `mvn -q -o compile`
      5. WHEN Maven's offline mode finds no cached dependency
         1. THEN the hook runs `mvn -q compile`
      6. WHEN no default fits code the repo holds
         1. THEN the check shows info naming `compile.debug`
      7. WHEN the repo holds docs with no code
         1. THEN the check passes with no note
