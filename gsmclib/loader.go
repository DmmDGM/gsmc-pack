package gsmclib

import (
	"slices"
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
	switch loader := Loader(strings.ToUpper(string(str))); loader {
	case
		DatapackLoader,
		FabricLoader, ForgeLoader, NeoForgeLoader, QuiltLoader,
		BukkitLoader, FoliaLoader, PaperLoader, PurpurLoader, SpigotLoader,
		VanillaLoader:
		return loader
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
	case FabricLoader, ForgeLoader, NeoForgeLoader, QuiltLoader:
		return true
	default:
		return false
	}
}

func (loader Loader) IsPluginLoader() bool {
	switch loader {
	case BukkitLoader, FoliaLoader, PaperLoader, PurpurLoader, SpigotLoader:
		return true
	default:
		return false
	}
}

func (loader Loader) Or(fallback Loader) Loader {
	if loader != UnknownLoader {
		return loader
	} else {
		return fallback
	}
}

func (loader Loader) Which(loaders []Loader) Loader {
	switch true {
	case loader == UnknownLoader:
		return UnknownLoader
	case slices.Contains(loaders, loader):
		return loader
	default:
		return UnknownLoader
	}
}
