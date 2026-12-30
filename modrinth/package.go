package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

func Package(version VersionObject, file FileObject) (string, gsmclib.Package) {
	return file.Hashes.SHA1, gsmclib.Package{
		Environment: gsmclib.PolyEnvironment{
			Loaders:    xslices.Ensure(xslices.Mapper(version.Loaders, LoaderMapper), gsmclib.AnyLoader),
			MCVersions: xslices.Ensure(xslices.MapperFunc(version.GameVersions, MCVersionMapper), gsmclib.AnyMCVersion),
			Shaders:    xslices.Ensure(xslices.Mapper(version.Loaders, ShaderMapper), gsmclib.AnyShader),
		},
		Types: xslices.Ensure(xslices.MapperFunc(version.Loaders, PkgtypeMapper), gsmclib.AnyType),
		Upstream: gsmclib.Upstream{
			API: gsmclib.ModrinthAPI,
			ID:  version.ProjectID,
			Tag: version.ID,
			URL: file.URL,
		},
	}
}
