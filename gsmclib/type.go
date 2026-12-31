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
	switch pkgtype := Type(strings.ToUpper(string(str))); pkgtype {
	case DatapackType, ModType, PluginType, ResourcepackType, ShaderpackType:
		return pkgtype
	case AnyType, "*":
		return AnyType
	case NoType:
		return NoType
	default:
		return UnknownType
	}
}

func (pkgtype Type) Or(fallback Type) Type {
	if pkgtype != UnknownType {
		return pkgtype
	} else {
		return fallback
	}
}

func (pkgtype Type) Which(pkgtypes []Type) Type {
	switch true {
	case pkgtype == UnknownType:
		return UnknownType
	case pkgtype == AnyType, slices.Contains(pkgtypes, AnyType):
		return AnyType
	case slices.Contains(pkgtypes, pkgtype):
		return pkgtype
	default:
		return UnknownType
	}
}
