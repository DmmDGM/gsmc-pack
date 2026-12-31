package gsmclib

import "github.com/dmmdgm/gsmc-pack/utility/xslices"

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

func (monoenvironment MonoEnvironment) Initialize() MonoEnvironment {
	monoenvironment.Loader = CoerceLoader(monoenvironment.Loader).Or(NoLoader)
	monoenvironment.MCVersion = CoerceMCVersion(monoenvironment.MCVersion).Or(LatestMCVersion)
	monoenvironment.Shader = CoerceShader(monoenvironment.Shader).Or(NoShader)
	return monoenvironment
}

func (polyenvironment PolyEnvironment) Initialize() PolyEnvironment {
	loaderSelector := func(loader Loader) bool { return CoerceLoader(loader) != UnknownLoader }
	mcversionSelector := func(mcversion MCVersion) bool { return CoerceMCVersion(mcversion) != UnknownMCVersion }
	shaderSelector := func(shader Shader) bool { return CoerceShader(shader) != UnknownShader }
	polyenvironment.Loaders = xslices.Ensure(xslices.SelectFunc(polyenvironment.Loaders, loaderSelector), NoLoader)
	polyenvironment.MCVersions = xslices.Ensure(xslices.SelectFunc(polyenvironment.MCVersions, mcversionSelector), LatestMCVersion)
	polyenvironment.Shaders = xslices.Ensure(xslices.SelectFunc(polyenvironment.Shaders, shaderSelector), NoShader)
	return polyenvironment
}
