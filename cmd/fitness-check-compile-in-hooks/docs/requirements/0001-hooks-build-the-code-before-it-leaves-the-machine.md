# 0001 Hooks Build The Code Before It Leaves The Machine

## Why

I build the code in the hooks. A change that breaks the build, a Release build or a workflow file never reaches main.

## Measurement

commits and pushes whose broken build the hooks stopped

-

commits and pushes with a broken build

## Requirements

1. The commit hook builds Debug
   1. GIVEN Developer commits Go code
      1. WHEN the code does not compile
         1. THEN the commit is blocked naming the first compile errors
      2. WHEN the code compiles
         1. THEN the commit goes through
         2. THEN the build leaves no program in the repo
      3. WHEN a change to it sits unstaged
         1. THEN the hook says the build read unstaged changes
2. The push hook adds a Release build
   1. GIVEN Developer sets `compile.release` to a command that fails
      1. WHEN the commit hook runs
         1. THEN it does not run the Release build
      2. WHEN the push hook runs
         1. THEN it fails naming the Release build
3. The push hook parses the workflows
   1. GIVEN Developer has a workflow file that is not valid YAML
      1. WHEN the push hook runs
         1. THEN it fails naming the file
      2. WHEN the commit hook runs
         1. THEN it passes
4. A repo picks its build commands
   1. GIVEN Developer sets `compile.debug` in `.fitnessrc.json`
      1. WHEN the check runs
         1. THEN it runs that command instead of the default
5. Only the first errors block
   1. GIVEN Developer has a build that fails printing fourteen lines
      1. WHEN each line is an error
         1. THEN it names the first ten
         2. THEN it names the command that shows the rest
      2. WHEN no line is an error
         1. THEN it names the last ten
6. GitHub Actions builds nothing
   1. GIVEN Developer runs the check in GitHub Actions
      1. WHEN the check runs
         1. THEN it says the builds did not run
         2. THEN it still parses the workflow files
