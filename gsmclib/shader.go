package gsmclib

import (
	"strings"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type Shader string

const (
	IrisShader     Shader = "IRIS"
	OptifineShader Shader = "OPTIFINE"
)

const (
	NoShader      Shader = "NOSHADER"
	UnknownShader Shader = "UNKNOWNSHADER"
)

func CoerceShader[T ~string](str T) Shader {
	switch strings.ToUpper(string(str)) {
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

func (shader Shader) Or(fallback Shader) Shader {
	return utility.Ternary(shader != UnknownShader, shader, fallback)
}
