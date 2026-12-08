# xcode-cloud-uploads

Fails a tracked fastlane lane or script that uploads an app build to TestFlight. Xcode Cloud is each app's only TestFlight uploader, so every build testers get comes from a reviewed merge to main. The failure says why and to ship by merging the PR to main instead.

## What it reads

Each tracked `Fastfile` and each Ruby or shell script, by the extensions `.rb`, `.sh`, `.bash` and `.zsh`. In a pull request, or a staged commit, it reads only the changed files, and it never runs them.

## What fails

A line that holds an upload command's words in order, such as `upload_to_testflight`, `pilot upload` or `xcrun altool --upload-app`. A command of more words also counts inside quotes, as in `sh("xcrun altool --upload-app ...")`. A one-word action counts only outside quotes, so prose or a path that names TestFlight passes.

A comment passes, as does a build-only lane and a script that notarizes with `xcrun notarytool`. A Ruby symbol such as `lane :testflight` names a lane and passes, and so does a key such as `testflight: false`. A line that ends in a backslash is read with the next.

## Behavior

[Requirement 0001](docs/requirements/0001-only-xcode-cloud-uploads-builds.md)

## Errors

```
fastlane/Fastfile:4: `upload_to_testflight` uploads a build to TestFlight from this machine. Xcode Cloud is each app's only TestFlight uploader: ...
```

## Example

```
fitness xcode-cloud-uploads
```

Run `fitness explain xcode-cloud-uploads` for what each key does. Each key a repo leaves out keeps its default, and this sets each key to its default:

```json
{
  "xcodeCloudUploads": {
    "uploadCommands": ["upload_to_testflight", "testflight", "pilot", "altool --upload-app", "altool --upload-package"]
  }
}
```

<!-- cspell:ignore testflight altool notarytool -->
