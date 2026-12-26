package gsmclib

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
	PaperLoader  Loader = "PAPER"
	PurpurLoader Loader = "PURPUR"
	SpigotLoader Loader = "SPIGOT"
)

const (
	NoLoader      Loader = "NOLOADER"
	UnknownLoader Loader = "UNKNOWNLOADER"
)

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
		PaperLoader,
		PurpurLoader,
		SpigotLoader:
		return true
	default:
		return false
	}
}
