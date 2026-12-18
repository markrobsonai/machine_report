package version

import "runtime/debug"

// Number is the report generator version. Override at build time with
// -ldflags "-X github.com/markrobsonai/machine_report/internal/version.Number=1.2.3"
var Number = "0.1.0"

// String returns the generator version, preferring the build-time Number
// and falling back to module build info when Number is empty.
func String() string {
	if Number != "" {
		return Number
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
