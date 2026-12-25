package version

import (
	"runtime/debug"
	"strings"
)

// Version information set via ldflags
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func init() {
	if Version == "dev" {
		// Built without the Makefile, e.g. go install ...@latest
		if info, ok := debug.ReadBuildInfo(); ok {
			fromBuildInfo(info)
		}
	}
	Version = strings.TrimPrefix(Version, "v")
}

// fromBuildInfo fills in what Go recorded about the build
func fromBuildInfo(info *debug.BuildInfo) {
	if v := info.Main.Version; v != "" && v != "(devel)" {
		Version = v
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			Commit = setting.Value[:min(7, len(setting.Value))]
		case "vcs.time":
			BuildDate = setting.Value
		}
	}
}

// Info returns a formatted version string
func Info() string {
	return Version
}

// Full returns complete version information
func Full() string {
	return Version + " (" + Commit + ") built " + BuildDate
}
