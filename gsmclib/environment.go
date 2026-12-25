package gsmclib

import "slices"

type MonoEnvironment struct {
	Loader  Loader `json:"loader"`
	Shader  Shader `json:"shader"`
	Version string `json:"version"`
}

type PolyEnvironment struct {
	Loaders  []Loader `json:"loaders"`
	Shaders  []Shader `json:"shaders"`
	Versions []string `json:"versions"`
}

const (
	LatestMinecraftVersion string = "26.4"
)

func (environment MonoEnvironment) IsCompatibleWithLoaders(loaders []Loader) bool {
	if slices.Contains(loaders, environment.Loader) {
		return true
	}

	if len(loaders) == 0 {
		return true
	}

	return false
}

func (environment MonoEnvironment) IsCompatibleWithPolyEnvironment(polyenvironment PolyEnvironment) bool {
	if !environment.IsCompatibleWithLoaders(polyenvironment.Loaders) {
		return false
	}

	if !environment.IsCompatibleWithShaders(polyenvironment.Shaders) {
		return false
	}

	if !environment.IsCompatibleWithVersions(polyenvironment.Versions) {
		return false
	}

	return true
}

func (environment MonoEnvironment) IsCompatibleWithShaders(shaders []Shader) bool {
	if slices.Contains(shaders, environment.Shader) {
		return true
	}

	if len(shaders) == 0 {
		return true
	}

	return false
}

func (environment MonoEnvironment) IsCompatibleWithVersions(versions []string) bool {
	return slices.Contains(versions, environment.Version)
}

func (environment MonoEnvironment) WhichCompatibleLoader(loaders []Loader) Loader {
	if slices.Contains(loaders, environment.Loader) {
		return environment.Loader
	}

	if len(loaders) > 0 {
		return loaders[0]
	}

	return NoLoader
}

func (environment MonoEnvironment) WhichCompatibleShader(shaders []Shader) Shader {
	if slices.Contains(shaders, environment.Shader) {
		return environment.Shader
	}

	if len(shaders) > 0 {
		return shaders[0]
	}

	return NoShader
}

func (environment MonoEnvironment) WhichCompatibleVersion(versions []string) string {
	if slices.Contains(versions, environment.Version) {
		return environment.Version
	}

	if len(versions) > 0 {
		return versions[0]
	}

	return LatestMinecraftVersion
}
