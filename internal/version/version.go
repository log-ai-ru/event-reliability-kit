package version

import "runtime/debug"

const (
	Development = "dev"
)

var Binary = Development

func init() {
	if Binary == Development {
		Binary = detectBinaryVersion()
	}
}

func detectBinaryVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}

	return Development
}
