// Package requirements proves the architecture-model-swift check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo with a small architecture.
package requirements

import (
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

type goModel = acceptance.Model

const acCheck = "architecture-model-swift"

// TestMain keeps the host's git config out of every repo the tests make.
func TestMain(m *testing.M) { acceptance.Main(m) }

// modelOf runs the check with --model on files over happyRepo, expects a
// pass, and decodes the model it printed.
func modelOf(t *testing.T, files map[string]string) goModel {
	t.Helper()
	return acceptance.ModelOf(t, acCheck, files)
}

// swiftManifest is a package with a library, an executable depending on
// it, a library at its own path, and a test target.
const swiftManifest = `// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "App",
    products: [.executable(name: "tool", targets: ["Tool"]), .plugin(name: "Lint", targets: ["Lint"])],
    targets: [
        .target(name: "Core"),
        .executableTarget(
            name: "Tool",
            dependencies: ["Core", .product(name: "ArgumentParser", package: "swift-argument-parser")]
        ),
        .target(name: "Format", path: "Lib/Format"),
        .testTarget(name: "CoreTests", dependencies: [.target(name: "Core")]),
    ]
)
`

// xcodeGenProject is an XcodeGen app target and its unit tests.
const xcodeGenProject = `name: Viewer
targets:
  Viewer:
    type: application
    platform: iOS
    sources: [Viewer]
  ViewerTests:
    type: bundle.unit-test
    platform: iOS
    sources:
      - path: ViewerTests
  ViewerUITests:
    templates: [UITests]
targetTemplates:
  UITests:
    type: bundle.ui-testing
    sources:
      - ${target_name}
`

// xcodeProject is an Xcode project with an app target and its unit tests.
const xcodeProject = `// !$*UTF8*$!
{
	objects = {
		A1 = {
			isa = PBXNativeTarget;
			name = MacApp;
			productType = "com.apple.product-type.application";
		};
		A2 = {
			isa = PBXNativeTarget;
			name = MacAppTests;
			productType = "com.apple.product-type.bundle.unit-test";
		};
		P1 = {
			isa = PBXProject;
		};
	};
}
`

// swiftRepo is the architecture fixture with a Swift package, an XcodeGen
// app and an Xcode project. The tool and the XcodeGen app both use Core.
func swiftRepo() map[string]string {
	return acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
		".fitnessrc.json":                    "{}\n",
		"Package.swift":                      swiftManifest,
		"Sources/Core/Greeter.swift":         "public struct Greeter {\n    public init() {}\n    public func greet() -> String { \"hi\" }\n}\n",
		"Sources/Tool/main.swift":            "import Core\nimport Format\n\nprint(Greeter().greet())\nprint(Shout.loud(\"x\"))\n",
		"Lib/Format/Shout.swift":             "public enum Shout {\n    public static func loud(_ s: String) -> String { s + \"!\" }\n}\n",
		"Tests/CoreTests/GreeterTests.swift": "import XCTest\n@testable import Core\n\nfinal class GreeterTests: XCTestCase {\n    func testGreet() { XCTAssertEqual(Greeter().greet(), \"hi\") }\n}\n",
		"project.yml":                        xcodeGenProject,
		"Viewer/ViewerApp.swift":             "import SwiftUI\n\n@main\nstruct ViewerApp: App {\n    var body: some Scene { WindowGroup { Text(Greeter().greet()) } }\n}\n",
		"ViewerTests/ViewerTests.swift":      "import XCTest\n\nfinal class ViewerTests: XCTestCase {\n    func testLaunch() { XCTAssertTrue(true) }\n}\n",
		"ViewerUITests/ViewerUITests.swift":  "import XCTest\n\nfinal class ViewerUITests: XCTestCase {\n    func testOpen() { XCTAssertTrue(true) }\n}\n",
		"Mac/Mac.xcodeproj/project.pbxproj":  xcodeProject,
		"Mac/MacApp/MacApp.swift":            "import SwiftUI\n\n@main\nstruct MacApp: App {\n    var body: some Scene { WindowGroup { Text(\"Mac\") } }\n}\n",
		"Mac/MacAppTests/MacAppTests.swift":  "import XCTest\n\nfinal class MacAppTests: XCTestCase {\n    func testLaunch() { XCTAssertTrue(true) }\n}\n",
	})
}

// wantNoTargetErrors fails for any error about a target or a project.yml,
// since products and test targets are no units.
func wantNoTargetErrors(t *testing.T, errs []string) {
	t.Helper()
	for _, e := range errs {
		if strings.Contains(e, "target") || strings.Contains(e, "project.yml") {
			t.Errorf("error %q, want none, since products and test targets are no units", e)
		}
	}
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 package, XcodeGen and Xcode targets print as units, test targets do not", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, swiftRepo())
		acceptance.WantIn(t, "unit", m.UnitLines(), "Core Sources/Core Package.swift:8", "Tool Sources/Tool Package.swift:10", "Format Lib/Format Package.swift:13", "Viewer Viewer project.yml:3", "MacApp Mac/MacApp Mac/Mac.xcodeproj/project.pbxproj:6")
		for _, u := range m.Units {
			if slices.Contains([]string{"Tests/CoreTests", "ViewerTests", "ViewerUITests", "Mac/MacAppTests"}, u.Path) {
				t.Errorf("test target %s prints as a unit", u.Path)
			}
		}
		wantNoTargetErrors(t, m.Errors)
	})
	t.Run("0001.1.2 dependencies and uses print as edges at their lines", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, swiftRepo())
		acceptance.WantIn(t, "edge", m.EdgeLines(), "Sources/Tool Sources/Core Package.swift:11", "Sources/Tool Lib/Format Sources/Tool/main.swift:5", "Viewer Sources/Core Viewer/ViewerApp.swift:5")
	})
	t.Run("0001.1.3 an executableTarget is a container and a shared library sits in the shared group", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, swiftRepo())
		acceptance.WantIn(t, "container", m.ContainerLines(), "Tool executable target Package.swift:10", "Viewer app target project.yml:3")
		acceptance.WantIn(t, "component", m.ComponentLines(), "Sources/Core Shared Tool,Viewer", "Lib/Format Tool", "Viewer Viewer")
	})
	t.Run("0001.1.4 a target whose folder holds no Swift source is listed", func(t *testing.T) {
		t.Parallel()
		files := swiftRepo()
		delete(files, "Lib/Format/Shout.swift")
		files["Lib/Format/README.md"] = "# Format\n"
		files["Sources/Tool/main.swift"] = "import Core\n\nprint(Greeter().greet())\n"
		m := modelOf(t, files)
		acceptance.WantIn(t, "error", m.Errors, "Package.swift:13: target Format builds from Lib/Format, which holds no product Swift file")
	})
	t.Run("0001.1.5 an XcodeGen target's resource entries list no error but a code folder with no Swift does", func(t *testing.T) {
		t.Parallel()
		files := swiftRepo()
		files["project.yml"] = strings.Replace(xcodeGenProject, "    sources: [Viewer]\n", `    sources:
      - Viewer
      - Settings.bundle
      - Assets.xcassets
      - AppIcon.icon
      - Strings.xcstrings
      - Viewer/PrivacyInfo.xcprivacy
      - Viewer/ViewerApp.swift
      - path: Guides
        buildPhase: resources
      - path: Fixtures
        type: file
      - path: Reference
        type: folder
      - Empty
`, 1)
		for _, f := range []string{"Settings.bundle/Root.plist", "Assets.xcassets/Contents.json", "AppIcon.icon/icon.json", "Strings.xcstrings", "Viewer/PrivacyInfo.xcprivacy", "Guides/guide.json", "Fixtures/data.json", "Reference/notes.json", "Empty/README.md"} {
			files[f] = "x\n"
		}
		m := modelOf(t, files)
		acceptance.WantIn(t, "error", m.Errors, "project.yml:3: target Viewer builds from Empty, which holds no product Swift file")
		if len(m.Errors) != 1 {
			t.Errorf("errors %q, want only the Empty folder", m.Errors)
		}
	})
}

// cspell:ignore xcassets xcprivacy
