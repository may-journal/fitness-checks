### 2026.12.08.0100

> An app build reaches TestFlight only through Xcode Cloud, so no Mac uploads one by hand.

- Feat: `xcode-cloud-uploads` fails a tracked fastlane lane or script that uploads a build to TestFlight, naming the file and line.
- Feat: its failure says why Xcode Cloud is the only uploader, and to ship by merging the PR to main.
- Feat: it reads a dotted call through `other_action` and a command split with a backslash, and passes a trailing comment.
- Feat: `xcodeCloudUploads.uploadCommands` sets which fastlane actions and shell commands count as an upload.
- Docs: its README keeps the summary and links; its other facts live in the Go doc comments of `main.go`.
