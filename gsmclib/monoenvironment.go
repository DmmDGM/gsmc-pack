package gsmclib

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type MonoEnvironment struct {
	Loader    Loader    `json:"loader"`
	MCVersion MCVersion `json:"mcversion"`
	Shader    Shader    `json:"shader"`
}

func NewMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:    NoLoader,
		MCVersion: LatestMCVersion,
		Shader:    NoShader,
	}
}

func NewUnknownMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:    UnknownLoader,
		MCVersion: UnknownMCVersion,
		Shader:    UnknownShader,
	}
}

func (monoenvironment MonoEnvironment) IsCompatibleWithLoaders(loaders []Loader) bool {
	if monoenvironment.Loader == UnknownLoader {
		return false
	}

	return slices.Contains(loaders, monoenvironment.Loader) || slices.Contains(loaders, NoLoader)
}

func (monoenvironment MonoEnvironment) IsCompatibleWithMCVersions(mcversions []MCVersion) bool {
	if monoenvironment.MCVersion == UnknownMCVersion {
		return false
	}

	return slices.Contains(mcversions, monoenvironment.MCVersion)
}

func (monoenvironment MonoEnvironment) IsCompatibleWithShaders(shaders []Shader) bool {
	if monoenvironment.Shader == UnknownShader {
		return false
	}

	return slices.Contains(shaders, monoenvironment.Shader) || slices.Contains(shaders, NoShader)
}

func (monoenvironment MonoEnvironment) WhichCompatibleLoader(loaders []Loader) Loader {
	if slices.Contains(loaders, monoenvironment.Loader) {
		return monoenvironment.Loader
	}

	return utility.Ternary(len(loaders) > 0, loaders[0], NoLoader)
}

func (monoenvironment MonoEnvironment) WhichCompatibleMCVersion(mcversions []MCVersion) MCVersion {
	if slices.Contains(mcversions, monoenvironment.MCVersion) {
		return monoenvironment.MCVersion
	}

	return utility.Ternary(len(mcversions) > 0, mcversions[0], LatestMCVersion)
}

func (monoenvironment MonoEnvironment) WhichCompatibleShader(shaders []Shader) Shader {
	if slices.Contains(shaders, monoenvironment.Shader) {
		return monoenvironment.Shader
	}

	return utility.Ternary(len(shaders) > 0, shaders[0], NoShader)
}

func (monoenvironment MonoEnvironment) WithoutUnknown() MonoEnvironment {
	if CoerceLoader(monoenvironment.Loader) == UnknownLoader {
		monoenvironment.Loader = NoLoader
	}

	if CoerceMCVersion(monoenvironment.MCVersion) == UnknownMCVersion {
		monoenvironment.MCVersion = LatestMCVersion
	}

	if CoerceShader(monoenvironment.Shader) == UnknownShader {
		monoenvironment.Shader = NoShader
	}

	return monoenvironment
}
