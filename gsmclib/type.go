package gsmclib

import "strings"

type Type string

const (
	DatapackType     Type = "DATAPACK"
	ModType          Type = "MOD"
	PluginType       Type = "PLUGIN"
	ResourcepackType Type = "RESOURCEPACK"
	ShaderType       Type = "SHADER"
)

const (
	AnyType     Type = "ANYTYPE"
	UnknownType Type = "UNKNOWNTYPE"
)

func MapStringToType(str string) Type {
	switch strings.ToUpper(str) {
	case string(DatapackLoader):
		return DatapackType
	case string(ModType):
		return ModType
	case string(PluginType):
		return PluginType
	case string(ResourcepackType):
		return ResourcepackType
	case string(ShaderType):
		return ShaderType

	case string(AnyType), "*":
		return AnyType
	default:
		return UnknownType
	}
}

func (pkgtype Type) Otherwise(fallback Type) Type {
	if pkgtype == UnknownType {
		return fallback
	}

	return pkgtype
}
