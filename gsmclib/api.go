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
	switch api := API(strings.ToUpper(string(str))); api {
	case CurseForgeAPI, ModrinthAPI:
		return api
	case AnyAPI, "*":
		return AnyAPI
	case NoAPI:
		return NoAPI
	default:
		return UnknownAPI
	}
}

func (api API) Or(fallback API) API {
	if api != UnknownAPI {
		return api
	} else {
		return fallback
	}
}

func (api API) Which(apis []API) API {
	switch true {
	case api == UnknownAPI:
		return UnknownAPI
	case api == AnyAPI, slices.Contains(apis, AnyAPI):
		return AnyAPI
	case slices.Contains(apis, api):
		return api
	default:
		return UnknownAPI
	}
}
