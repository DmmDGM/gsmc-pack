package gsmclib

type API string

const (
	CurseForgeAPI API = "CURSEFORGE"
	ModrinthAPI   API = "MODRINTH"

	UnknownAPI API = "N/A"
)

// func CoerceAPI[T ~string](str T) API {
// 	switch api := API(strings.ToUpper(string(str))); api {
// 	case CurseForgeAPI, ModrinthAPI:
// 		return api
// 	default:
// 		return UnknownAPI
// 	}
// }
