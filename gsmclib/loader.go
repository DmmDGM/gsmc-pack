package gsmclib

import "strings"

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
	NoLoader      Loader = "NOLOADER"
	UnknownLoader Loader = "UNKNOWNLOADER"
)

func MapStringToLoader(str string) Loader {
	switch strings.ToUpper(str) {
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

func (loader Loader) Otherwise(fallback Loader) Loader {
	if loader == UnknownLoader {
		return fallback
	}

	return loader
}
