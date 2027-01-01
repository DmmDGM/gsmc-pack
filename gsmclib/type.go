package gsmclib

type Type string

const (
	DatapackType     Type = "DATAPACK"
	ModType          Type = "MOD"
	PluginType       Type = "PLUGIN"
	ResourcepackType Type = "RESOURCEPACK"
	ShaderpackType   Type = "SHADERPACK"
	VanillaType      Type = "VANILLA"

	UnknownType Type = "N/A"
)

func LoaderType(loader Loader) Type {
	switch loader {
	case DatapackLoader:
		return DatapackType
	case FabricLoader, ForgeLoader, NeoForgeLoader, QuiltLoader:
		return ModType
	case BukkitLoader, FoliaLoader, PaperLoader, PurpurLoader, SpigotLoader:
		return PluginType
	case VanillaLoader:
		return VanillaType
	default:
		return UnknownType
	}
}

func ShaderType(shader Shader) Type {
	switch shader {
	case IrisShader, OptifineShader:
		return ShaderpackType
	case VanillaShader:
		return VanillaType
	default:
		return UnknownType
	}
}
