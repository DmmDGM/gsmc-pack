package auxiliary

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
)

var Registries map[gsmclib.API]gsmclib.Registry = map[gsmclib.API]gsmclib.Registry{
	gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
}

func Registry(api gsmclib.API) map[gsmclib.API]gsmclib.Registry {
	if registry, ok := Registries[api]; ok {
		return map[gsmclib.API]gsmclib.Registry{api: registry}
	}

	return Registries
}
