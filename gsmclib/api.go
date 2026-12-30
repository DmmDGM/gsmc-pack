package gsmclib

import (
	"slices"
	"strings"
)

type API string

const (
	CurseForgeAPI API = "CURSEFORGE"
	ModrinthAPI   API = "MODRINTH"
)

const (
	AnyAPI     API = "ANYAPI"
	NoAPI      API = "NOAPI"
	UnknownAPI API = "UNKNOWNAPI"
)

func CoerceAPI[T ~string](str T) API {
	switch strings.ToUpper(string(str)) {
	case string(CurseForgeAPI):
		return CurseForgeAPI
	case string(ModrinthAPI):
		return ModrinthAPI

	case string(AnyAPI), "*":
		return AnyAPI
	case string(NoAPI):
		return NoAPI
	default:
		return UnknownAPI
	}
}

func (api API) Or(fallback API) API {
	if api != UnknownAPI {
		return api
	}

	return fallback
}

func (api API) Which(apis []API) API {
	if api == UnknownAPI {
		return UnknownAPI
	}

	if api == AnyAPI || slices.Contains(apis, AnyAPI) {
		return AnyAPI
	}

	if slices.Contains(apis, api) {
		return api
	}

	return UnknownAPI
}
