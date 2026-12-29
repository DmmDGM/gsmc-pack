package gsmclib

import "github.com/dmmdgm/gsmc-pack/utility"

type MCVersion string

const (
	LatestMCVersion  MCVersion = "26.4.1"
	UnknownMCVersion MCVersion = "UNKNOWNMCVERSION"
)

func CoerceMCVersion[T ~string](str T) MCVersion {
	switch true {
	case len(str) > 0:
		return MCVersion(str)
	default:
		return UnknownMCVersion
	}
}

func (mcversion MCVersion) Or(fallback MCVersion) MCVersion {
	return utility.Ternary(mcversion != UnknownMCVersion, mcversion, fallback)
}
