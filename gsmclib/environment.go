package gsmclib

import (
	"slices"
)

type MonoEnvironment struct {
	Loader    Loader    `json:"loader"`
	MCVersion MCVersion `json:"mcversion"`
	Shader    Shader    `json:"shader"`
}

type PolyEnvironment struct {
	Loaders    []Loader    `json:"loaders"`
	MCVersions []MCVersion `json:"mcversions"`
	Shaders    []Shader    `json:"shaders"`
}

func InitMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:    NoLoader,
		MCVersion: LatestMCVersion,
		Shader:    NoShader,
	}
}

func InitPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:    []Loader{NoLoader},
		MCVersions: []MCVersion{LatestMCVersion},
		Shaders:    []Shader{NoShader},
	}
}

func NewUnknownMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:    UnknownLoader,
		MCVersion: UnknownMCVersion,
		Shader:    UnknownShader,
	}
}

func NewUnknownPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:    []Loader{UnknownLoader},
		MCVersions: []MCVersion{UnknownMCVersion},
		Shaders:    []Shader{UnknownShader},
	}
}

func ReinitMonoEnvironment(environment MonoEnvironment) MonoEnvironment {
	if MapStringToLoader(string(environment.Loader)) == UnknownLoader {
		environment.Loader = NoLoader
	}

	if MapStringToMCVersion(string(environment.MCVersion)) == UnknownMCVersion {
		environment.MCVersion = LatestMCVersion
	}

	if MapStringToShader(string(environment.Shader)) == UnknownShader {
		environment.Shader = NoShader
	}

	return environment
}

func ReinitPolyEnvironment(environment PolyEnvironment) PolyEnvironment {
	var loaders []Loader
	for _, loader := range environment.Loaders {
		if MapStringToLoader(string(loader)) != UnknownLoader {
			loaders = append(loaders, loader)
		}
	}
	if len(loaders) > 0 {
		environment.Loaders = loaders
	} else {
		environment.Loaders = []Loader{NoLoader}
	}

	var mcversions []MCVersion
	for _, mcversion := range environment.MCVersions {
		if MapStringToMCVersion(string(mcversion)) != UnknownMCVersion {
			mcversions = append(mcversions, mcversion)
		}
	}
	if len(mcversions) > 0 {
		environment.MCVersions = mcversions
	} else {
		environment.MCVersions = []MCVersion{LatestMCVersion}
	}

	var shaders []Shader
	for _, shader := range environment.Shaders {
		if MapStringToShader(string(shader)) != UnknownShader {
			shaders = append(shaders, shader)
		}
	}
	if len(shaders) > 0 {
		environment.Shaders = shaders
	} else {
		environment.Shaders = []Shader{NoShader}
	}

	return environment
}

func (environment MonoEnvironment) IsCompatibleWithLoaders(loaders []Loader) bool {
	if environment.Loader == UnknownLoader {
		return false
	}

	if slices.Contains(loaders, environment.Loader) {
		return true
	}

	if slices.Contains(loaders, NoLoader) {
		return true
	}

	return false
}

func (environment MonoEnvironment) IsCompatibleWithMCVersions(mcversions []MCVersion) bool {
	if environment.MCVersion == UnknownMCVersion {
		return false
	}

	if slices.Contains(mcversions, environment.MCVersion) {
		return true
	}

	return false
}

func (environment MonoEnvironment) IsCompatibleWithPolyEnvironment(polyenvironment PolyEnvironment) bool {
	if !environment.IsCompatibleWithLoaders(polyenvironment.Loaders) {
		return false
	}

	if !environment.IsCompatibleWithMCVersions(polyenvironment.MCVersions) {
		return false
	}

	if !environment.IsCompatibleWithShaders(polyenvironment.Shaders) {
		return false
	}

	return true
}

func (environment MonoEnvironment) IsCompatibleWithShaders(shaders []Shader) bool {
	if environment.Shader == UnknownShader {
		return false
	}

	if slices.Contains(shaders, environment.Shader) {
		return true
	}

	if slices.Contains(shaders, NoShader) {
		return true
	}

	return false
}

func (environment MonoEnvironment) PopulateUnknowns(fallback MonoEnvironment) MonoEnvironment {
	if environment.Loader == UnknownLoader {
		environment.Loader = fallback.Loader
	}

	if environment.MCVersion == UnknownMCVersion {
		environment.MCVersion = fallback.MCVersion
	}

	if environment.Shader == UnknownShader {
		environment.Shader = fallback.Shader
	}

	return environment
}

func (environment MonoEnvironment) WhichCompatibleLoader(loaders []Loader) Loader {
	if environment.IsCompatibleWithLoaders(loaders) {
		return environment.Loader
	}

	if len(loaders) > 0 {
		return loaders[0]
	}

	return NoLoader
}

func (environment MonoEnvironment) WhichCompatibleMCVersion(mcversions []MCVersion) MCVersion {
	if environment.IsCompatibleWithMCVersions(mcversions) {
		return environment.MCVersion
	}

	if len(mcversions) > 0 {
		return mcversions[0]
	}

	return LatestMCVersion
}

func (environment MonoEnvironment) WhichCompatibleShader(shaders []Shader) Shader {
	if environment.IsCompatibleWithShaders(shaders) {
		return environment.Shader
	}

	if len(shaders) > 0 {
		return shaders[0]
	}

	return NoShader
}
