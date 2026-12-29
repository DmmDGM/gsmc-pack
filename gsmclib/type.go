package gsmclib

import (
	"strings"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type Type string

const (
	DatapackType     Type = "DATAPACK"
	ModType          Type = "MOD"
	PluginType       Type = "PLUGIN"
	ResourcepackType Type = "RESOURCEPACK"
	ShaderpackType   Type = "SHADERPACK"
)

const (
	AnyType     Type = "ANYTYPE"
	UnknownType Type = "UNKNOWNTYPE"
)

func CoerceType[T ~string](str T) Type {
	switch strings.ToUpper(string(str)) {
	case string(DatapackLoader):
		return DatapackType
	case string(ModType):
		return ModType
	case string(PluginType):
		return PluginType
	case string(ResourcepackType):
		return ResourcepackType
	case string(ShaderpackType):
		return ShaderpackType

	case string(AnyType), "*":
		return AnyType
	default:
		return UnknownType
	}
}

func (pkgtype Type) Or(fallback Type) Type {
	return utility.Ternary(pkgtype != UnknownType, pkgtype, fallback)
}
