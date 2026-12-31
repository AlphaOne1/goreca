// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Package version determines the version of the goreca binary.
//
// A plain "go build" inside a git checkout embeds VCS information into the
// binary (the go command also derives the module version from the git tag), so
// no extra build flags are required. Release builds and the GitHub Action
// may still override the version explicitly via
//
//	go build -ldflags "-X github.com/AlphaOne1/goreca/internal/version.Override=v1.2.3"
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Override can be set at link time to force a specific version string.
var Override string //nolint:gochecknoglobals // set via -ldflags -X

// Info describes the build of the running binary.
type Info struct {
	Version   string
	Revision  string
	Time      string
	GoVersion string
	Platform  string
	Modified  bool
}

// Get returns the build information of the running binary.
func Get() Info {
	return get(Override)
}

// get returns the build information, with the version replaced by override
// unless it is empty.
func get(override string) Info {
	info := Info{
		Version:   devel,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}

	if build, ok := debug.ReadBuildInfo(); ok {
		if build.Main.Version != "" {
			info.Version = build.Main.Version
		}

		for _, setting := range build.Settings {
			switch setting.Key {
			case "vcs.revision":
				info.Revision = setting.Value
			case "vcs.time":
				info.Time = setting.Value
			case "vcs.modified":
				info.Modified = setting.Value == "true"
			}
		}
	}

	if override != "" {
		info.Version = override
	}

	return info
}

// devel is the version of builds without version information.
const devel = "(devel)"

// modulePath is the path of the goreca module.
const modulePath = "github.com/AlphaOne1/goreca"

// Module returns the version of the goreca module in the running binary:
// the main module version if the binary is goreca itself, the dependency
// version if goreca is used as a library, or "(devel)" if unknown.
func Module() string {
	build, ok := debug.ReadBuildInfo()
	if !ok {
		return devel
	}

	return moduleVersion(build)
}

// moduleVersion finds the version of the goreca module in build.
func moduleVersion(build *debug.BuildInfo) string {
	if build.Main.Path == modulePath && build.Main.Version != "" {
		return build.Main.Version
	}

	for _, dep := range build.Deps {
		if dep.Path == modulePath && dep.Version != "" {
			return dep.Version
		}
	}

	return devel
}

// String returns the bare version, e.g. "v1.2.3".
func String() string {
	return Get().Version
}

// Long returns a multi-line human readable description of the build.
func Long() string {
	return long(Get())
}

// long describes the build info in multiple lines.
func long(info Info) string {
	var text strings.Builder

	fmt.Fprintf(&text, "goreca %s\n", info.Version)

	if info.Revision != "" {
		rev := info.Revision
		if info.Modified {
			rev += " (modified)"
		}

		fmt.Fprintf(&text, "  revision: %s\n", rev)
	}

	if info.Time != "" {
		fmt.Fprintf(&text, "  built:    %s\n", info.Time)
	}

	fmt.Fprintf(&text, "  go:       %s %s\n", info.GoVersion, info.Platform)

	return text.String()
}
