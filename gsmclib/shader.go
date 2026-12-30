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
	switch strings.ToUpper(string(str)) {
	case string(IrisShader):
		return IrisShader
	case string(OptifineShader):
		return OptifineShader

	case string(AnyShader), "*":
		return AnyShader
	case string(NoShader):
		return NoShader
	default:
		return UnknownShader
	}
}

func (shader Shader) Or(fallback Shader) Shader {
	if shader != UnknownShader {
		return shader
	}

	return fallback
}

func (shader Shader) Which(shaders []Shader) Shader {
	if shader == UnknownShader {
		return UnknownShader
	}

	if shader == AnyShader || slices.Contains(shaders, AnyShader) {
		return AnyShader
	}

	if slices.Contains(shaders, shader) {
		return shader
	}

	return UnknownShader
}
