// cspell:ignore xcworkspace xcshareddata xcschemes xcscheme SDKROOT iphoneos appletvos xros

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// swiftBuild builds an Xcode workspace or project in configuration, else a
// Swift package. It builds for a generic device, so no simulator boots.
func swiftBuild(root, dir, configuration string) []build {
	if container, flag := xcodeContainer(root, dir); container != "" {
		return []build{xcodeBuild(root, dir, container, flag, configuration)}
	}
	if !exists(root, dir, "Package.swift") {
		return nil
	}
	if configuration == "Release" {
		return []build{tool(dir, "swift", "build", "-c", "release")}
	}
	return []build{tool(dir, "swift", "build")}
}

// xcodeBuild builds container with xcodebuild, quietly and without signing.
func xcodeBuild(root, dir, container, flag, configuration string) build {
	argv := []string{"xcodebuild", "-quiet", flag, container}
	scheme := sharedScheme(root, dir, container)
	if scheme == "" && flag == "-workspace" {
		return build{dir: dir, argv: append(argv, "build"), missing: container + " shares no scheme; set compile.debug and compile.release"}
	}
	argv = append(argv, "-configuration", configuration)
	if scheme != "" {
		argv = append(argv, "-scheme", scheme)
		// xcodebuild takes -destination only beside -scheme.
		if destination := genericDestination(root, dir, container); destination != "" {
			argv = append(argv, "-destination", destination)
		}
	}
	return tool(dir, append(argv, "CODE_SIGNING_ALLOWED=NO", "build")...)
}

// xcodeContainer is the folder's workspace, else its project, with the flag
// that names it, or "" when the folder holds neither.
func xcodeContainer(root, dir string) (string, string) {
	for _, kind := range []struct{ ext, flag string }{{".xcworkspace", "-workspace"}, {".xcodeproj", "-project"}} {
		matches, _ := filepath.Glob(filepath.Join(root, dir, "*"+kind.ext))
		if len(matches) > 0 {
			slices.Sort(matches)
			return filepath.Base(matches[0]), kind.flag
		}
	}
	return "", ""
}

// sharedScheme is the shared scheme named after container, else the first
// one it or its projects share, or "" when none is shared.
func sharedScheme(root, dir, container string) string {
	base := filepath.Join(root, dir)
	found, _ := filepath.Glob(filepath.Join(base, container, "xcshareddata", "xcschemes", "*.xcscheme"))
	nested, _ := filepath.Glob(filepath.Join(base, "*.xcodeproj", "xcshareddata", "xcschemes", "*.xcscheme"))
	found = append(found, nested...)
	if len(found) == 0 {
		return ""
	}
	names := make([]string, len(found))
	for i, f := range found {
		names[i] = strings.TrimSuffix(filepath.Base(f), ".xcscheme")
	}
	if own := strings.TrimSuffix(container, filepath.Ext(container)); slices.Contains(names, own) {
		return own
	}
	slices.Sort(names)
	return names[0]
}

// genericDestination is a generic device of the platform the projects
// build for, read from their SDKROOT, or "" when none names one.
func genericDestination(root, dir, container string) string {
	projects, _ := filepath.Glob(filepath.Join(root, dir, "*.xcodeproj", "project.pbxproj"))
	if strings.HasSuffix(container, ".xcodeproj") {
		projects = []string{filepath.Join(root, dir, container, "project.pbxproj")}
	}
	for _, p := range projects {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if i := slices.IndexFunc(sdkDestinations, func(s [2]string) bool {
			return strings.Contains(string(raw), "SDKROOT = "+s[0]+";")
		}); i >= 0 {
			return sdkDestinations[i][1]
		}
	}
	return ""
}

// sdkDestinations pairs each SDKROOT with its generic device, the phone first.
var sdkDestinations = [][2]string{
	{"iphoneos", "generic/platform=iOS"},
	{"macosx", "generic/platform=macOS"},
	{"watchos", "generic/platform=watchOS"},
	{"appletvos", "generic/platform=tvOS"},
	{"xros", "generic/platform=visionOS"},
}
