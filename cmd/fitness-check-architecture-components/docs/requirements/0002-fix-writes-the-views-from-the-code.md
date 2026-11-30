# 0002 Fix Writes The Views From The Code

## Why

I get my containers and components views written from my code, so they always draw what my repo builds.

## Measurement

repos whose generated views match their code

-

repos with generated views

## Requirements

1. Fix writes the views
   1. GIVEN Developer has a Go module with two commands that import one package
   2. GIVEN its containers view draws a person with an arrow
   3. GIVEN both have a row in the table
      1. WHEN the check runs with `--fix`
         1. THEN both views start with the marker line
         2. THEN each command is a container
         3. THEN each package is a component
         4. THEN each generated row's Why links its proving line
      2. WHEN the view had a person with an arrow
         1. THEN they are kept as written
         2. THEN nodes are numbered again in the order written
         3. THEN arrows are lettered again
      3. WHEN the code changes after `--fix`
         1. THEN a stale components view fails naming `--fix`
         2. THEN a stale containers view fails the same way
      4. WHEN a generated row is edited by hand
         1. THEN it fails naming `--fix`
         2. THEN an edit to a kept row passes
      5. WHEN a view has no marker line
         1. THEN it keeps today's verdict
      6. WHEN the `architecture` key groups both commands
         1. THEN the group is one container
         2. THEN the package sits inside it
