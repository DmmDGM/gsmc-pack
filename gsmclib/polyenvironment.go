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
	loaderFilter := func(_ int, loader Loader) bool { return CoerceLoader(loader) != UnknownLoader }
	polyenvironment.Loaders = utility.FilterFuncSlice(polyenvironment.Loaders, loaderFilter)
	polyenvironment.Loaders = utility.CompactSlice(polyenvironment.Loaders)
	polyenvironment.Loaders = utility.EnsureSlice(polyenvironment.Loaders, NoLoader)

	mcversionFilter := func(_ int, mcversion MCVersion) bool { return CoerceMCVersion(mcversion) != UnknownMCVersion }
	polyenvironment.MCVersions = utility.FilterFuncSlice(polyenvironment.MCVersions, mcversionFilter)
	polyenvironment.MCVersions = utility.CompactSlice(polyenvironment.MCVersions)
	polyenvironment.MCVersions = utility.EnsureSlice(polyenvironment.MCVersions, LatestMCVersion)

	shaderFilter := func(_ int, shader Shader) bool { return CoerceShader(shader) != UnknownShader }
	polyenvironment.Shaders = utility.FilterFuncSlice(polyenvironment.Shaders, shaderFilter)
	polyenvironment.Shaders = utility.CompactSlice(polyenvironment.Shaders)
	polyenvironment.Shaders = utility.EnsureSlice(polyenvironment.Shaders, NoShader)

	return polyenvironment
}
