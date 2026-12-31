package gsmclib

import (
	"strings"
)

type API string

const (
	CurseForgeAPI API = "CURSEFORGE"
	ModrinthAPI   API = "MODRINTH"
)

const UnknownAPI API = "UNKNOWN"

func CoerceAPI[T ~string](str T) API {
	switch api := API(strings.ToUpper(string(str))); api {
	case CurseForgeAPI, ModrinthAPI:
		return api
	default:
		return UnknownAPI
	}
}
