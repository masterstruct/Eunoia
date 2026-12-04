package uci

import "runtime/debug"

// empty for dev builds and only set by the release workflow
var versionTag string

func Version() string {
	if versionTag != "" {
		return versionTag
	}
	return devVersion()
}

func devVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}

	var hash string
	var dirty bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			hash = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}

	if hash == "" {
		return "dev"
	}

	version := "dev-" + hash[:min(len(hash), 7)]
	if dirty {
		version += "-dirty"
	}
	return version
}
