package gsmclib

import (
	"strings"
)

type Type string

const (
	DatapackType     Type = "DATAPACK"
	ModType          Type = "MOD"
	PluginType       Type = "PLUGIN"
	ResourcepackType Type = "RESOURCEPACK"
	ShaderpackType   Type = "SHADERPACK"
)

const UnknownType Type = "UNKNOWN"

func CoerceType[T ~string](str T) Type {
	switch pkgtype := Type(strings.ToUpper(string(str))); pkgtype {
	case DatapackType, ModType, PluginType, ResourcepackType, ShaderpackType:
		return pkgtype
	default:
		return UnknownType
	}
}

func LoaderType(loader Loader) Type {
	switch loader {
	case DatapackLoader:
		return DatapackType
	case FabricLoader, ForgeLoader, NeoForgeLoader, QuiltLoader:
		return ModType
	case BukkitLoader, FoliaLoader, PaperLoader, PurpurLoader, SpigotLoader:
		return PluginType
	default:
		return UnknownType
	}
}

func ShaderType(shader Shader) Type {
	switch shader {
	case IrisShader, OptifineShader:
		return ShaderpackType
	default:
		return UnknownType
	}
}
