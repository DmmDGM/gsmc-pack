package gp

type Loader string

const (
	// Plugin Loaders
	BukkitLoader Loader = "BUKKIT"
	PaperLoader  Loader = "PAPER"
	PurpurLoader Loader = "PURPUR"
	SpigotLoader Loader = "SPIGOT"

	// Mod Loaders
	FabricLoader   Loader = "FABRIC"
	ForgeLoader    Loader = "FORGE"
	NeoForgeLoader Loader = "NEOFORGE"
	QuiltLoader    Loader = "QUILT"

	// Miscellaneous Loaders
	DatapackLoader Loader = "DATAPACK"
	DefaultLoader  Loader = "DEFAULT"
)

func IsPluginLoader(loader Loader) bool {
	switch loader {
	case
		BukkitLoader,
		PaperLoader,
		PurpurLoader,
		SpigotLoader:
		return true
	default:
		return false
	}
}

func IsModLoader(loader Loader) bool {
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
