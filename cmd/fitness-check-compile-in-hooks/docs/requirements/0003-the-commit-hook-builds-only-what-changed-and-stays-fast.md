# 0003 The Commit Hook Builds Only What Changed And Stays Fast

## Why

I keep the commit hook quick. It builds only the packages a change touches, and it leaves slow builds to the push hook.

## Measurement

commits the commit hook judged within its cap

-

commits the commit hook judged

## Requirements

1. The hooks build only the changed packages
   1. GIVEN Developer has a repo with two packages that each hold a Makefile
      1. WHEN one package's source is staged
         1. THEN the commit hook builds only that package
      2. WHEN `.fitnessrc.json` is staged
         1. THEN the commit hook builds every package
      3. WHEN a push sends a change to one package alone
         1. THEN the push hook builds only that package
      4. WHEN only a file no build reads is staged
         1. THEN the commit hook builds nothing
2. A slow commit build waits for the push
   1. GIVEN Developer sets `compile.commitSeconds` to 1
      1. WHEN the commit hook's build runs past it
         1. THEN the hook stops the build with every process it started
         2. THEN it shows info naming the push hook
      2. WHEN the push hook's slow build fails
         1. THEN the push fails naming the error
3. The push hook builds Xcode projects
   1. GIVEN Developer has a folder holding an Xcode project
      1. WHEN the commit hook runs
         1. THEN it runs no xcodebuild
         2. THEN it shows info saying the push hook builds the project
      2. WHEN the push hook runs
         1. THEN it runs the Xcode Debug build
         2. THEN it runs the Xcode Release build
