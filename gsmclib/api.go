package gsmclib

import (
	"strings"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type API string

const (
	CurseForgeAPI API = "CURSEFORGE"
	ModrinthAPI   API = "MODRINTH"
)

const (
	AnyAPI     API = "ANYAPI"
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
	default:
		return UnknownAPI
	}
}

func (api API) Or(fallback API) API {
	return utility.Ternary(api != UnknownAPI, api, fallback)
}
