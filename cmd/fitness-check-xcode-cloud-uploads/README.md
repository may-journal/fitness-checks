# xcode-cloud-uploads

Fails a tracked fastlane lane or script that uploads an app build to TestFlight.

## Behavior

[Requirement 0001](docs/requirements/0001-only-xcode-cloud-uploads-builds.md)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

## Example

```
fitness xcode-cloud-uploads
```

```json
{
  "xcodeCloudUploads": {
    "uploadCommands": ["upload_to_testflight", "testflight", "pilot", "altool --upload-app", "altool --upload-package"]
  }
}
```

<!-- cspell:ignore testflight altool notarytool -->
