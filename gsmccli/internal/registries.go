package internal

import (
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
)

var (
	Registries map[gsmclib.API]gsmclib.Registry = map[gsmclib.API]gsmclib.Registry{
		gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
	}
)

func PickRegistries(apis []gsmclib.API) map[gsmclib.API]gsmclib.Registry {
	registries := map[gsmclib.API]gsmclib.Registry{}

	for _, api := range apis {
		if api == gsmclib.AnyAPI {
			return Registries
		}

		if registry, ok := Registries[api]; ok {
			registries[api] = registry
		}
	}

	fmt.Println(apis, registries)

	return registries
}
