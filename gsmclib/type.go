package gsmclib

import (
	"slices"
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

const (
	AnyType     Type = "ANYTYPE"
	NoType      Type = "NOTYPE"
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
	case string(NoType):
		return NoType
	default:
		return UnknownType
	}
}

func (pkgtype Type) Or(fallback Type) Type {
	if pkgtype != UnknownType {
		return pkgtype
	}

	return fallback
}

func (pkgtype Type) Which(pkgtypes []Type) Type {
	if pkgtype == UnknownType {
		return UnknownType
	}

	if pkgtype == AnyType || slices.Contains(pkgtypes, AnyType) {
		return AnyType
	}

	if slices.Contains(pkgtypes, pkgtype) {
		return pkgtype
	}

	return UnknownType
}
