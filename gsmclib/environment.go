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

func NewMonoEnvironment() MonoEnvironment {
	return MonoEnvironment{
		Loader:    NoLoader,
		MCVersion: LatestMCVersion,
		Shader:    NoShader,
	}
}

func NewPolyEnvironment() PolyEnvironment {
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

func (monoenvironment MonoEnvironment) WithoutUnknown() MonoEnvironment {
	monoenvironment.Loader = CoerceLoader(monoenvironment.Loader).Or(NoLoader)
	monoenvironment.MCVersion = CoerceMCVersion(monoenvironment.MCVersion).Or(LatestMCVersion)
	monoenvironment.Shader = CoerceShader(monoenvironment.Shader).Or(NoShader)
	return monoenvironment
}

func (polyenvironment PolyEnvironment) WithoutUnknown() PolyEnvironment {
	polyenvironment = polyenvironment.WithoutUnknownLoaders()
	polyenvironment = polyenvironment.WithoutUnknownMCVersions()
	polyenvironment = polyenvironment.WithoutUnknownShaders()
	return polyenvironment
}

func (polyenvironment PolyEnvironment) WithoutUnknownLoaders() PolyEnvironment {
	selector := func(loader Loader) bool { return CoerceLoader(loader) != UnknownLoader }
	polyenvironment.Loaders = xslices.Ensure(xslices.SelectFunc(polyenvironment.Loaders, selector), NoLoader)
	return polyenvironment
}

func (polyenvironment PolyEnvironment) WithoutUnknownMCVersions() PolyEnvironment {
	selector := func(mcversion MCVersion) bool { return CoerceMCVersion(mcversion) != UnknownMCVersion }
	polyenvironment.MCVersions = xslices.Ensure(xslices.SelectFunc(polyenvironment.MCVersions, selector), LatestMCVersion)
	return polyenvironment
}

func (polyenvironment PolyEnvironment) WithoutUnknownShaders() PolyEnvironment {
	selector := func(shader Shader) bool { return CoerceShader(shader) != UnknownShader }
	polyenvironment.Shaders = xslices.Ensure(xslices.SelectFunc(polyenvironment.Shaders, selector), NoShader)
	return polyenvironment
}
