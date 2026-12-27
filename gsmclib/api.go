package gsmclib

import "strings"

type API string

const (
	CurseForgeAPI API = "CURSEFORGE"
	ModrinthAPI   API = "MODRINTH"
)

const (
	AnyAPI     API = "ANYAPI"
	UnknownAPI API = "UNKNOWNAPI"
)

func MapStringToAPI(str string) API {
	switch strings.ToUpper(str) {
	case string(CurseForgeAPI):
		return CurseForgeAPI
	case string(ModrinthAPI):
		return ModrinthAPI

	case string(AnyAPI), "*":
		return AnyAPI
	default:
		return UnknownAPI
	}
}

func (api API) Otherwise(fallback API) API {
	if api == UnknownAPI {
		return fallback
	}

	return api
}
