package gsmclib

type MCVersion string

const (
	LatestMCVersion  MCVersion = "26.4.1"
	UnknownMCVersion MCVersion = "UNKNOWNMCVERSION"
)

func MapStringToMCVersion(str string) MCVersion {
	if str == "" {
		return UnknownMCVersion
	}

	return MCVersion(str)
}

func (mcversion MCVersion) Otherwise(fallback MCVersion) MCVersion {
	if mcversion == UnknownMCVersion {
		return fallback
	}

	return mcversion
}
