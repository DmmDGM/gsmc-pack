package gsmclib

import (
	"slices"
	"strings"
)

type Shader string

const (
	IrisShader     Shader = "IRIS"
	OptifineShader Shader = "OPTIFINE"
)

const (
	AnyShader     Shader = "ANYSHADER"
	NoShader      Shader = "NOSHADER"
	UnknownShader Shader = "UNKNOWNSHADER"
)

func CoerceShader[T ~string](str T) Shader {
	switch shader := Shader(strings.ToUpper(string(str))); shader {
	case IrisShader, OptifineShader:
		return shader
	case AnyShader, "*":
		return AnyShader
	case NoShader:
		return NoShader
	default:
		return UnknownShader
	}
}

func (shader Shader) Or(fallback Shader) Shader {
	if shader != UnknownShader {
		return shader
	} else {
		return fallback
	}
}

func (shader Shader) Which(shaders []Shader) Shader {
	switch true {
	case shader == UnknownShader:
		return UnknownShader
	case shader == AnyShader, slices.Contains(shaders, AnyShader):
		return AnyShader
	case slices.Contains(shaders, shader):
		return shader
	default:
		return UnknownShader
	}
}
