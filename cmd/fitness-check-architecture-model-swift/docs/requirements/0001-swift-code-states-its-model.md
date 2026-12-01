# 0001 Swift Code States Its Model

## Why

I get my Swift repo's containers, components and their edges read from its `Package.swift` and Xcode targets, with no claim in any view.

## Measurement

Swift repos whose printed model places every target

-

Swift repos

## Requirements

1. A Swift repo prints its model
   1. GIVEN Developer has a Swift package whose library target names its folder with `path:`
   2. GIVEN the package also builds an executable target plus a test target
   3. GIVEN an XcodeGen app target uses the library
   4. GIVEN an Xcode project has an app target plus a test target
      1. WHEN the check runs with `--model`
         1. THEN each package target prints as one unit at its name line
         2. THEN a target without `path:` prints at `Sources/<target>`
         3. THEN each XcodeGen or Xcode target prints as one unit at its folder
         4. THEN test targets print no unit
      2. WHEN a target depends on another or its code uses another's
         1. THEN a dependency prints as an edge at its line
         2. THEN a use prints as an edge at its line
      3. WHEN the package has an `executableTarget`
         1. THEN it prints as one container beside the app target
         2. THEN a library both reach sits in the shared group
      4. WHEN a target's folder holds no Swift source
         1. THEN the model lists the error at the target's line
      5. WHEN an XcodeGen target lists resources in `sources`
         1. THEN a source that is a file or a bundle lists no error
         2. THEN a catalog or an `.icon` or a privacy manifest lists no error
         3. THEN an entry marked `buildPhase: resources` or `type: file` or `type: folder` lists no error
         4. THEN a code folder with no Swift source still lists its error
