package gmr

import "runtime/debug"

// version is the release version. The release build sets it with
// `-ldflags "-X github.com/zparmley/GetMostRecent/internal/gmr.version=..."`
// (see `.goreleaser.yaml`).
var version = ""

// Version returns the version of this build: the release version, or the
// module version for a `go install <module>@<version>` build, or "dev".
func Version() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
