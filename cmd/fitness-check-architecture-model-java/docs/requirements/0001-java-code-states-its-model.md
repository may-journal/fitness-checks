# 0001 Java Code States Its Model

## Why

I get my Java project's packages and imports read from its Maven or Gradle main source sets, so its components get edges.

## Measurement

Java repos whose printed model places every main package

-

Java repos

## Requirements

1. A Java repo prints its model
   1. GIVEN Developer has a Maven project with its sources in `src/main/java`
   2. GIVEN Developer has a Gradle project whose `srcDirs` set a custom main folder
   3. GIVEN each project has tests in a test source set
      1. WHEN the check runs with `--model`
         1. THEN each package folder of a main source set prints as one unit at its package line
         2. THEN each project's main class prints as one container
         3. THEN no folder of a test source set prints as a unit
      2. WHEN a source imports a package of the repo
         1. THEN an `import` of a class or a whole package prints as an edge at its line
         2. THEN an `import static` of a member prints as an edge at its line
         3. THEN an import from outside the repo prints no edge
         4. THEN components sit in the container whose main class reaches them
