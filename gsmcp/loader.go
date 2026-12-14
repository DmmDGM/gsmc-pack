package gsmcp

type Loader string

// Plugin Loaders

const (
	BukkitLoader Loader = "BUKKIT"
	PaperLoader  Loader = "PAPER"
	PurpurLoader Loader = "PURPUR"
	SpigotLoader Loader = "SPIGOT"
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

// Mod Loaders

const (
	FabricLoader   Loader = "FABRIC"
	ForgeLoader    Loader = "FORGE"
	NeoForgeLoader Loader = "NEOFORGE"
	QuiltLoader    Loader = "QUILT"
)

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

// Miscellaneous Loaders

const (
	DatapackLoader Loader = "DATAPACK"
	DefaultLoader  Loader = "DEFAULT"
)
