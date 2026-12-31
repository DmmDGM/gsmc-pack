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

const VanillaShader Shader = "VANILLA"

const UnknownShader Shader = "UNKNOWN"

func CoerceShader[T ~string](str T) Shader {
	switch shader := Shader(strings.ToUpper(string(str))); shader {
	case IrisShader, OptifineShader, VanillaShader:
		return shader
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
	case slices.Contains(shaders, shader):
		return shader
	default:
		return UnknownShader
	}
}
