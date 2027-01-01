package gsmclib

type Shader string

const (
	IrisShader     Shader = "IRIS"
	OptifineShader Shader = "OPTIFINE"

	VanillaShader Shader = "VANILLA"

	UnknownShader Shader = "N/A"
)

// func CoerceShader[T ~string](str T) Shader {
// 	switch shader := Shader(strings.ToUpper(string(str))); true {
// 	case shader == VanillaShader, ShaderType(shader) != UnknownType:
// 		return shader
// 	default:
// 		return UnknownShader
// 	}
// }

// func EnsureShader(shaders ...Shader) Shader {
// 	for _, shader := range shaders {
// 		if shader != UnknownShader {
// 			return shader
// 		}
// 	}

// 	return UnknownShader
// }
