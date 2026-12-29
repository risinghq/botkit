package cli

import (
	"cmp"
	"runtime/debug"
)

// kitPath is the module whose version stands for a bot that is built elsewhere.
const kitPath = "github.com/risinghq/botkit"

// linked is the version that the image build sets with -ldflags -X.
var linked string //nolint:gochecknoglobals // the linker can only set a global.

// version names the build that runs, for the record.
func version() string {
	const unknown = "unknown"

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return cmp.Or(linked, unknown)
	}

	revision, kit := "", ""

	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			revision = setting.Value
		}
	}

	for _, dependency := range info.Deps {
		if dependency.Path == kitPath {
			kit = dependency.Version
		}
	}

	return cmp.Or(linked, revision, kit, unknown)
}
