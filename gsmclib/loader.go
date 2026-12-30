package gsmclib

import (
	"slices"
	"strings"
)

type Loader string

const (
	DatapackLoader Loader = "DATAPACK"
)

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

const (
	AnyLoader     Loader = "ANYLOADER"
	NoLoader      Loader = "NOLOADER"
	UnknownLoader Loader = "UNKNOWNLOADER"
)

func CoerceLoader[T ~string](str T) Loader {
	switch strings.ToUpper(string(str)) {
	case string(DatapackLoader):
		return DatapackLoader

	case string(FabricLoader):
		return FabricLoader
	case string(ForgeLoader):
		return ForgeLoader
	case string(NeoForgeLoader):
		return NeoForgeLoader
	case string(QuiltLoader):
		return QuiltLoader

	case string(BukkitLoader):
		return BukkitLoader
	case string(FoliaLoader):
		return FoliaLoader
	case string(PaperLoader):
		return PaperLoader
	case string(PurpurLoader):
		return PurpurLoader
	case string(SpigotLoader):
		return SpigotLoader

	case string(AnyLoader), "*":
		return AnyLoader
	case string(NoLoader):
		return NoLoader
	default:
		return UnknownLoader
	}
}

func (loader Loader) IsDatapackLoader() bool {
	switch loader {
	case DatapackLoader:
		return true
	default:
		return false
	}
}

func (loader Loader) IsModLoader() bool {
	switch loader {
	case
		FabricLoader,
		ForgeLoader,
		NeoForgeLoader,
		QuiltLoader:
		return true
	default:
		return false
	}
}

func (loader Loader) IsPluginLoader() bool {
	switch loader {
	case
		BukkitLoader,
		FoliaLoader,
		PaperLoader,
		PurpurLoader,
		SpigotLoader:
		return true
	default:
		return false
	}
}

func (loader Loader) Or(fallback Loader) Loader {
	if loader != UnknownLoader {
		return loader
	}

	return fallback
}

func (loader Loader) Which(loaders []Loader) Loader {
	if loader == UnknownLoader {
		return UnknownLoader
	}

	if loader == AnyLoader || slices.Contains(loaders, AnyLoader) {
		return AnyLoader
	}

	if slices.Contains(loaders, loader) {
		return loader
	}

	return UnknownLoader
}
