# 0004 Swift Code States Its Model

## Why

I get my Swift repo's containers, components and their edges read from its `Package.swift` and Xcode targets, with no claim in any view.

## Measurement

Swift repos whose printed model places every target

-

Swift repos

## Requirements

1. A Swift repo prints its model
   1. GIVEN Developer has a Swift package with a library, an executable and a test target
   2. GIVEN an XcodeGen app target uses the library
   3. GIVEN an Xcode project has an app target and its tests
   4. GIVEN a target may name its folder with `path:`
      1. WHEN the check runs with `--model`
         1. THEN each package target prints as one unit at its name line
         2. THEN a target without `path:` prints at `Sources/<target>`
         3. THEN each XcodeGen target's source folder prints as one unit
         4. THEN each Xcode target prints at the folder beside the project named as it
         5. THEN test targets print no unit
      2. WHEN a target depends on another or its code uses another's
         1. THEN a dependency prints as an edge at its line
         2. THEN a use prints as an edge at its line
      3. WHEN the package has an `executableTarget`
         1. THEN it prints as one container beside the app target
         2. THEN a library both reach sits in the shared group
      4. WHEN a target's folder holds no Swift source
         1. THEN the model lists the error at the target's line
