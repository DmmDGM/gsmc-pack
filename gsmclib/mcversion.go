package gsmclib

import (
	"slices"
	"strings"
)

type MCVersion string

const (
	AnyMCVersion     MCVersion = "ANYMCVERSION"
	LatestMCVersion  MCVersion = "26.4.1"
	UnknownMCVersion MCVersion = "UNKNOWNMCVERSION"
)

func CoerceMCVersion[T ~string](str T) MCVersion {
	switch mcversion := MCVersion(strings.ToUpper(string(str))); mcversion {
	case LatestMCVersion, "MCLATEST":
		return LatestMCVersion
	case AnyMCVersion, "*":
		return AnyMCVersion
	case UnknownMCVersion, "":
		return UnknownMCVersion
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
	case mcversion == AnyMCVersion, slices.Contains(mcversions, AnyMCVersion):
		return AnyMCVersion
	case slices.Contains(mcversions, mcversion):
		return mcversion
	default:
		return UnknownMCVersion
	}
}
