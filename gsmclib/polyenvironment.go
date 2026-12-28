package gsmclib

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type PolyEnvironment struct {
	Loaders    []Loader    `json:"loaders"`
	MCVersions []MCVersion `json:"mcversions"`
	Shaders    []Shader    `json:"shaders"`
}

func NewPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:    []Loader{NoLoader},
		MCVersions: []MCVersion{LatestMCVersion},
		Shaders:    []Shader{NoShader},
	}
}

func NewUnknownPolyEnvironment() PolyEnvironment {
	return PolyEnvironment{
		Loaders:    []Loader{UnknownLoader},
		MCVersions: []MCVersion{UnknownMCVersion},
		Shaders:    []Shader{UnknownShader},
	}
}

func (polyenvironment PolyEnvironment) WithoutUnknown() PolyEnvironment {
	loaders := utility.FilterSlice(polyenvironment.Loaders, func(_ int, loader Loader) bool {
		return CoerceLoader(loader) != UnknownLoader
	})
	loaders = utility.CompactSlice(loaders)
	loaders = utility.EnsureSlice(loaders, NoLoader)
	polyenvironment.Loaders = loaders

	mcversions := utility.FilterSlice(polyenvironment.MCVersions, func(_ int, mcversion MCVersion) bool {
		return CoerceMCVersion(mcversion) != UnknownMCVersion
	})
	mcversions = utility.CompactSlice(mcversions)
	mcversions = utility.EnsureSlice(mcversions, LatestMCVersion)
	polyenvironment.MCVersions = mcversions

	shaders := utility.FilterSlice(polyenvironment.Shaders, func(_ int, shader Shader) bool {
		return CoerceShader(shader) != UnknownShader
	})
	shaders = utility.CompactSlice(shaders)
	shaders = utility.EnsureSlice(shaders, NoShader)
	polyenvironment.Shaders = shaders

	return polyenvironment
}
