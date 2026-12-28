package gsmclib

import (
	"slices"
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
	switch true {
	case monoenvironment.Loader == UnknownLoader:
		return false
	case
		slices.Contains(loaders, monoenvironment.Loader),
		slices.Contains(loaders, NoLoader):
		return true
	default:
		return false
	}
}

func (monoenvironment MonoEnvironment) IsCompatibleWithMCVersions(mcversions []MCVersion) bool {
	switch true {
	case monoenvironment.MCVersion == UnknownMCVersion:
		return false
	case slices.Contains(mcversions, monoenvironment.MCVersion):
		return true
	default:
		return false
	}
}

func (monoenvironment MonoEnvironment) IsCompatibleWithShaders(shaders []Shader) bool {
	switch true {
	case monoenvironment.Shader == UnknownShader:
		return false
	case
		slices.Contains(shaders, monoenvironment.Shader),
		slices.Contains(shaders, NoShader):
		return true
	default:
		return false
	}
}

func (monoenvironment MonoEnvironment) WhichCompatibleLoader(loaders []Loader) Loader {
	switch true {
	case slices.Contains(loaders, monoenvironment.Loader):
		return monoenvironment.Loader
	case len(loaders) > 0:
		return loaders[0]
	default:
		return NoLoader
	}
}

func (monoenvironment MonoEnvironment) WhichCompatibleMCVersion(mcversions []MCVersion) MCVersion {
	switch true {
	case slices.Contains(mcversions, monoenvironment.MCVersion):
		return monoenvironment.MCVersion
	case len(mcversions) > 0:
		return mcversions[0]
	default:
		return LatestMCVersion
	}
}

func (monoenvironment MonoEnvironment) WhichCompatibleShader(shaders []Shader) Shader {
	switch true {
	case slices.Contains(shaders, monoenvironment.Shader):
		return monoenvironment.Shader
	case len(shaders) > 0:
		return shaders[0]
	default:
		return NoShader
	}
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
