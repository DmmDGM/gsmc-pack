package gsmclib

type MCVersion string

const (
	LatestMCVersion MCVersion = "26.4.1"

	UnknownMCVersion MCVersion = "N/A"
)

// func CoerceMCVersion[T ~string](str T) MCVersion {
// 	switch mcversion := MCVersion(strings.ToUpper(string(str))); true {
// 	case mcversion != "" && mcversion != UnknownMCVersion:
// 		return mcversion
// 	default:
// 		return UnknownMCVersion
// 	}
// }

// func EnsureMCVersion(mcversions ...MCVersion) MCVersion {
// 	for _, mcversion := range mcversions {
// 		if mcversion != UnknownMCVersion {
// 			return mcversion
// 		}
// 	}

// 	return UnknownMCVersion
// }
