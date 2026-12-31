package gsmclib

import (
	"slices"
	"strings"
)

type MCVersion string

const LatestMCVersion MCVersion = "26.4.1"

const UnknownMCVersion MCVersion = "UNKNOWN"

func CoerceMCVersion[T ~string](str T) MCVersion {
	switch mcversion := MCVersion(strings.ToUpper(string(str))); mcversion {
	case "":
		return UnknownMCVersion
	case UnknownMCVersion:
		return mcversion
	default:
		return MCVersion(str)
	}
}

func (mcversion MCVersion) Or(fallback MCVersion) MCVersion {
	if mcversion != UnknownMCVersion {
		return mcversion
	} else {
		return fallback
	}
}

func (mcversion MCVersion) Which(mcversions []MCVersion) MCVersion {
	switch true {
	case mcversion == UnknownMCVersion:
		return UnknownMCVersion
	case slices.Contains(mcversions, mcversion):
		return mcversion
	default:
		return UnknownMCVersion
	}
}
