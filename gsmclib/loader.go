package gsmclib

import (
	"strings"
)

type Loader string

const DatapackLoader Loader = "DATAPACK"

const (
	FabricLoader   Loader = "FABRIC"
	ForgeLoader    Loader = "FORGE"
	NeoForgeLoader Loader = "NEOFORGE"
	QuiltLoader    Loader = "QUILT"
)

const (
	BukkitLoader Loader = "BUKKIT"
	FoliaLoader  Loader = "FOLIA"
	PaperLoader  Loader = "PAPER"
	PurpurLoader Loader = "PURPUR"
	SpigotLoader Loader = "SPIGOT"
)

const VanillaLoader Loader = "VANILLA"

const UnknownLoader Loader = "UNKNOWN"

func CoerceLoader[T ~string](str T) Loader {
	switch loader := Loader(strings.ToUpper(string(str))); true {
	case loader == VanillaLoader, LoaderType(loader) != UnknownType:
		return loader
	default:
		return UnknownLoader
	}
}

func EnsureLoader(loaders ...Loader) Loader {
	for _, loader := range loaders {
		if loader != UnknownLoader {
			return loader
		}
	}

	return UnknownLoader
}
