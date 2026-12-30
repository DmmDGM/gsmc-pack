package internal

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
)

type Registries map[gsmclib.API]gsmclib.Registry

var AllRegistries Registries = Registries{
	gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
}

func (registires Registries) Pick(api gsmclib.API) Registries {
	if api == gsmclib.AnyAPI {
		return registires
	}

	if registry, ok := registires[api]; ok {
		return map[gsmclib.API]gsmclib.Registry{api: registry}
	}

	return map[gsmclib.API]gsmclib.Registry{}
}
