# 0001 Only Xcode Cloud Uploads Builds

## Why

Every build my testers get comes from Xcode Cloud, which builds each merge to main, so they test only reviewed code.

## Measurement

Tracked lanes and scripts that upload no build to TestFlight

-

Tracked lanes and scripts

## Requirements

1. Fails a TestFlight upload
   1. GIVEN Developer has a tracked lane or script that uploads a build to TestFlight
      1. WHEN the check runs
         1. THEN it fails naming the line of the upload
         2. THEN it says why Xcode Cloud is the only uploader
         3. THEN it says to ship by merging to main
         4. THEN a call through `other_action` or a line split with a backslash fails
      2. WHEN GitHub Actions runs the check
         1. THEN GitHub gets the annotation at the upload's line
2. Passes a lane that uploads nothing
   1. GIVEN Developer has a tracked lane or script that builds or notarizes
      1. WHEN the check runs
         1. THEN it passes
         2. THEN an upload in a comment passes
         3. THEN prose that names TestFlight passes
         4. THEN a lane or a key named after TestFlight passes
3. Reads its settings from `.fitnessrc.json`
   1. GIVEN Developer has `xcodeCloudUploads.uploadCommands` in `.fitnessrc.json`
      1. WHEN the check runs
         1. THEN the listed commands decide what counts as an upload
         2. THEN a key of the wrong type keeps the defaults
