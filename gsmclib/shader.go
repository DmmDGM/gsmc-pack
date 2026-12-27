package gsmclib

import "strings"

type Shader string

const (
	IrisShader     Shader = "IRIS"
	OptifineShader Shader = "OPTIFINE"
)

const (
	NoShader      Shader = "NOSHADER"
	UnknownShader Shader = "UNKNOWNSHADER"
)

func MapStringToShader(str string) Shader {
	switch strings.ToUpper(str) {
	case string(IrisShader):
		return IrisShader
	case string(OptifineShader):
		return OptifineShader

	case string(NoShader):
		return NoShader
	default:
		return UnknownShader
	}
}

func (shader Shader) Otherwise(fallback Shader) Shader {
	if shader == UnknownShader {
		return fallback
	}

	return shader
}
