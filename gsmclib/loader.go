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

// func CoerceLoader[T ~string](str T) Loader {
// 	switch loader := Loader(strings.ToUpper(string(str))); true {
// 	case loader == VanillaLoader, LoaderType(loader) != UnknownType:
// 		return loader
// 	default:
// 		return UnknownLoader
// 	}
// }

// func EnsureLoader(loaders ...Loader) Loader {
// 	for _, loader := range loaders {
// 		if loader != UnknownLoader {
// 			return loader
// 		}
// 	}

// 	return UnknownLoader
// }
