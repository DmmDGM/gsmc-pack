package main

type Loader string

const (
	// Plugin Loaders
	LoaderBukkit Loader = "BUKKIT"
	LoaderPaper  Loader = "PAPER"
	LoaderPurpur Loader = "PURPUR"
	LoaderSpigot Loader = "SPIGOT"

	// Mod Loaders
	LoaderFabric   Loader = "FABRIC"
	LoaderForge    Loader = "FORGE"
	LoaderNeoForge Loader = "NEOFORGE"
	LoaderQuilt    Loader = "QUILT"

	// Special Loaders
	LoaderDatapack Loader = "DATAPACK"
)

func IsPluginLoader(loader Loader) bool {
	switch loader {
	case
		LoaderBukkit,
		LoaderPaper,
		LoaderPurpur,
		LoaderSpigot:
		return true
	default:
		return false
	}
}

func IsModLoader(loader Loader) bool {
	switch loader {
	case
		LoaderFabric,
		LoaderForge,
		LoaderNeoForge,
		LoaderQuilt:
		return true
	default:
		return false
	}
}
