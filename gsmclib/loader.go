package gsmclib

type Loader string

const (
	DatapackLoader Loader = "DATAPACK"

	FabricLoader   Loader = "FABRIC"
	ForgeLoader    Loader = "FORGE"
	NeoForgeLoader Loader = "NEOFORGE"
	QuiltLoader    Loader = "QUILT"

	BukkitLoader Loader = "BUKKIT"
	FoliaLoader  Loader = "FOLIA"
	PaperLoader  Loader = "PAPER"
	PurpurLoader Loader = "PURPUR"
	SpigotLoader Loader = "SPIGOT"

	VanillaLoader Loader = "VANILLA"

	UnknownLoader Loader = "N/A"
)
