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
	LatestMinecraftVersion  string = "26.4"
	UnknownMinecraftVersion string = "UNKNOWNVERSION"
)

func InitMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:  NoLoader,
		Shader:  NoShader,
		Version: LatestMinecraftVersion,
	}
}

func InitPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:  []Loader{NoLoader},
		Shaders:  []Shader{NoShader},
		Versions: []string{LatestMinecraftVersion},
	}
}

func InitUnknownMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:  UnknownLoader,
		Shader:  UnknownShader,
		Version: UnknownMinecraftVersion,
	}
}

func InitUnknownPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:  []Loader{UnknownLoader},
		Shaders:  []Shader{UnknownShader},
		Versions: []string{UnknownMinecraftVersion},
	}
}

func MapStringToVersion(str string) string {
	if str == "" {
		return UnknownMinecraftVersion
	}

	return str
}

func ReinitMonoEnvironment(environment MonoEnvironment) MonoEnvironment {
	if MapStringToLoader(string(environment.Loader)) == UnknownLoader {
		environment.Loader = NoLoader
	}

	if MapStringToShader(string(environment.Shader)) == UnknownShader {
		environment.Shader = NoShader
	}

	if MapStringToVersion(environment.Version) == UnknownMinecraftVersion {
		environment.Version = LatestMinecraftVersion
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

	var versions []string
	for _, version := range environment.Versions {
		if MapStringToVersion(version) != UnknownMinecraftVersion {
			versions = append(versions, version)
		}
	}
	if len(versions) > 0 {
		environment.Versions = versions
	} else {
		environment.Versions = []string{LatestMinecraftVersion}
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

func (environment MonoEnvironment) IsCompatibleWithVersions(versions []string) bool {
	if environment.Version == UnknownMinecraftVersion {
		return false
	}

	if slices.Contains(versions, environment.Version) {
		return true
	}

	return false
}

func (environment MonoEnvironment) PopulateUnknowns(fallback MonoEnvironment) MonoEnvironment {
	if environment.Loader == UnknownLoader {
		environment.Loader = fallback.Loader
	}

	if environment.Shader == UnknownShader {
		environment.Shader = fallback.Shader
	}

	if environment.Version == UnknownMinecraftVersion {
		environment.Version = fallback.Version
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

func (environment MonoEnvironment) WhichCompatibleShader(shaders []Shader) Shader {
	if environment.IsCompatibleWithShaders(shaders) {
		return environment.Shader
	}

	if len(shaders) > 0 {
		return shaders[0]
	}

	return NoShader
}

func (environment MonoEnvironment) WhichCompatibleVersion(versions []string) string {
	if environment.IsCompatibleWithVersions(versions) {
		return environment.Version
	}

	if len(versions) > 0 {
		return versions[0]
	}

	return LatestMinecraftVersion
}
