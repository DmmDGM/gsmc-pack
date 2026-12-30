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
	switch strings.ToUpper(string(str)) {
	case string(LatestMCVersion), "MCLATEST":
		return LatestMCVersion

	case string(AnyMCVersion), "*":
		return AnyMCVersion
	case string(UnknownMCVersion), "":
		return UnknownMCVersion

	default:
		return MCVersion(str)
	}
}

func (mcversion MCVersion) Or(fallback MCVersion) MCVersion {
	if mcversion != UnknownMCVersion {
		return mcversion
	}

	return fallback
}

func (mcversion MCVersion) Which(mcversions []MCVersion) MCVersion {
	if mcversion == UnknownMCVersion {
		return UnknownMCVersion
	}

	if mcversion == AnyMCVersion || slices.Contains(mcversions, AnyMCVersion) {
		return AnyMCVersion
	}

	if slices.Contains(mcversions, mcversion) {
		return mcversion
	}

	return UnknownMCVersion
}
