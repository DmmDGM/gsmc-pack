package gsmclib

import (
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
	switch shader := Shader(strings.ToUpper(string(str))); true {
	case shader == VanillaShader, ShaderType(shader) != UnknownType:
		return shader
	default:
		return UnknownShader
	}
}

func EnsureShader(shaders ...Shader) Shader {
	for _, shader := range shaders {
		if shader != UnknownShader {
			return shader
		}
	}

	return UnknownShader
}
