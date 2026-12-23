// cspell:ignore testflight altool notarytool

// Package requirements proves the xcode-cloud-uploads check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// uploadLane is a Fastfile whose beta lane builds, then uploads on line 4.
const uploadLane = "default_platform(:ios)\nlane :beta do\n  build_app(scheme: \"App\")\n  upload_to_testflight(skip_waiting_for_build_processing: true)\nend\n"

// buildLane is a Fastfile whose lanes build, test and notarize, and upload nothing.
const buildLane = "default_platform(:ios)\nlane :build do\n  build_app(scheme: \"App\")\n  run_tests(scheme: \"App\")\nend\n" +
	"lane :testflight do\n  # upload_to_testflight is Xcode Cloud's job\n  UI.message(\"Xcode Cloud sends this to testflight; see fastlane/testflight/notes.txt\")\n  build_app(scheme: \"App\") # then upload_to_testflight runs on Xcode Cloud\n  setup_ci(testflight: false)\nend\n"

// notarizeScript builds and notarizes with xcrun, and uploads nothing.
const notarizeScript = "#!/bin/sh\nset -eu\nxcodebuild -scheme App archive\nxcrun notarytool submit App.zip --wait\n# xcrun altool --upload-app -f App.ipa\n"

// why and ship are the parts of the failure that say why and what to do.
const (
	why  = "Xcode Cloud is each app's only TestFlight uploader"
	ship = "ship by merging the PR to main, where Xcode Cloud uploads the build"
)

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 an upload lane or script fails naming file and line with why and how to ship", func(t *testing.T) {
		t.Parallel()
		script := "#!/bin/sh\nset -eu\nxcrun altool --upload-app -f App.ipa --type ios\nbundle exec fastlane pilot upload\nxcrun altool \\\n  --upload-package App.pkg\n"
		out, code := uploadCheck(t, map[string]string{"fastlane/Fastfile": uploadLane, "scripts/ship.sh": script,
			"fastlane/actions/ship.rb": "def ship\n  sh(\"xcrun altool --upload-app -f App.ipa\")\n  other_action.upload_to_testflight\nend\n"})
		acceptance.Sees(t, out, code, 1,
			"fastlane/Fastfile:4: `upload_to_testflight` uploads a build to TestFlight from this machine",
			"scripts/ship.sh:3: `altool --upload-app` uploads a build to TestFlight",
			"scripts/ship.sh:4: `pilot` uploads a build to TestFlight",
			"scripts/ship.sh:5: `altool --upload-package` uploads a build to TestFlight",
			"fastlane/actions/ship.rb:3: `upload_to_testflight` uploads a build to TestFlight",
			"fastlane/actions/ship.rb:2: `altool --upload-app` uploads a build to TestFlight", why, ship)
	})
	t.Run("0001.1.2 an upload under GitHub Actions gets its annotation at its line", func(t *testing.T) {
		t.Parallel()
		acceptance.AnnotatedAt(t, "xcode-cloud-uploads", map[string]string{"fastlane/Fastfile": uploadLane}, "file=fastlane/Fastfile,line=4")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("a build-only lane, a notarizing script and a lane named after TestFlight pass", func(t *testing.T) {
		t.Parallel()
		out, code := uploadCheck(t, map[string]string{"fastlane/Fastfile": buildLane, "scripts/notarize.sh": notarizeScript,
			"fastlane/OldFastfile": uploadLane})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "xcode-cloud-uploads", "2")
		if strings.Contains(out, "uploads a build") {
			t.Errorf("want no upload found in a build-only lane:\n%s", out)
		}
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("the listed commands decide what counts as an upload", func(t *testing.T) {
		t.Parallel()
		config := `{"xcodeCloudUploads": {"uploadCommands": ["build_app", "xcrun notarytool"]}}` + "\n"
		out, code := uploadCheck(t, map[string]string{".fitnessrc.json": config, "fastlane/Fastfile": uploadLane, "scripts/notarize.sh": notarizeScript})
		acceptance.Sees(t, out, code, 1, "fastlane/Fastfile:3: `build_app` uploads", "scripts/notarize.sh:4: `xcrun notarytool` uploads")
		if strings.Contains(out, "upload_to_testflight") {
			t.Errorf("want the listed commands to replace the defaults:\n%s", out)
		}
	})
	t.Run("a key of the wrong type keeps the defaults", func(t *testing.T) {
		t.Parallel()
		config := `{"xcodeCloudUploads": {"uploadCommands": "build_app"}}` + "\n"
		out, code := uploadCheck(t, map[string]string{".fitnessrc.json": config, "fastlane/Fastfile": uploadLane})
		acceptance.Sees(t, out, code, 1, "fastlane/Fastfile:4: `upload_to_testflight` uploads")
	})
}

// uploadCheck runs xcode-cloud-uploads on happyRepo with files written over it.
func uploadCheck(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "xcode-cloud-uploads")
}
