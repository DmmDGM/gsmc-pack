package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
)

var (
	LoaderMapper map[string]gsmclib.Loader = map[string]gsmclib.Loader{
		"datapack": gsmclib.DatapackLoader,

		"fabric":   gsmclib.FabricLoader,
		"forge":    gsmclib.ForgeLoader,
		"neoforge": gsmclib.NeoForgeLoader,
		"quilt":    gsmclib.QuiltLoader,

		"bukkit": gsmclib.BukkitLoader,
		"folia":  gsmclib.FoliaLoader,
		"paper":  gsmclib.PaperLoader,
		"purpur": gsmclib.PurpurLoader,
		"spigot": gsmclib.SpigotLoader,
	}
	LoaderUnmapper  map[gsmclib.Loader]string              = utility.ReverseMap(LoaderMapper)
	MCVersionMapper func(string) (gsmclib.MCVersion, bool) = func(mversion string) (gsmclib.MCVersion, bool) {
		mcversion := gsmclib.CoerceMCVersion(mversion)
		return mcversion, mcversion != gsmclib.UnknownMCVersion
	}
	MCVersionUnmapper func(gsmclib.MCVersion) (string, bool) = func(mcversion gsmclib.MCVersion) (string, bool) {
		mversion := string(mcversion)
		return mversion, mcversion != gsmclib.UnknownMCVersion
	}
	ResourcepackMapper                           = "minecraft"
	ShaderMapper       map[string]gsmclib.Shader = map[string]gsmclib.Shader{
		"iris":     gsmclib.IrisShader,
		"optifine": gsmclib.OptifineShader,
	}
	ShaderUnmapper map[gsmclib.Shader]string = utility.ReverseMap(ShaderMapper)
)

func MapModrinthLoadersToLoaders(mloaders []string) []gsmclib.Loader {
	loaders := utility.MapperSlice(mloaders, LoaderMapper)
	loaders = utility.CompactSlice(loaders)
	loaders = utility.EnsureSlice(loaders, gsmclib.NoLoader)
	return loaders
}

func MapModrinthLoadersToShaders(mloaders []string) []gsmclib.Shader {
	shaders := utility.MapperSlice(mloaders, ShaderMapper)
	shaders = utility.CompactSlice(shaders)
	shaders = utility.EnsureSlice(shaders, gsmclib.NoShader)
	return shaders
}

func MapModrinthLoadersToTypes(mloaders []string) []gsmclib.Type {
	var pkgtypes []gsmclib.Type
	for _, mloader := range mloaders {
		if loader, ok := LoaderMapper[mloader]; ok {
			switch true {
			case loader.IsDatapackLoader():
				pkgtypes = append(pkgtypes, gsmclib.DatapackType)
			case loader.IsModLoader():
				pkgtypes = append(pkgtypes, gsmclib.ModType)
			case loader.IsPluginLoader():
				pkgtypes = append(pkgtypes, gsmclib.PluginType)
			}
		} else if _, ok := ShaderMapper[mloader]; ok {
			pkgtypes = append(pkgtypes, gsmclib.ShaderpackType)
		} else if mloader == ResourcepackMapper {
			pkgtypes = append(pkgtypes, gsmclib.ResourcepackType)
		}
	}
	pkgtypes = utility.CompactSlice(pkgtypes)
	pkgtypes = utility.EnsureSlice(pkgtypes, gsmclib.AnyType)
	return pkgtypes
}

func MapModrinthVersionsToMCVersions(mversions []string) []gsmclib.MCVersion {
	mcversions := utility.MapperFuncSlice(mversions, MCVersionMapper)
	mcversions = utility.CompactSlice(mcversions)
	mcversions = utility.EnsureSlice(mcversions, gsmclib.LatestMCVersion)
	return mcversions
}

func MapVersionObjectToPackage(version VersionObject, file FileObject) (string, gsmclib.Package) {
	return file.Hashes.SHA1, gsmclib.Package{
		Environment: gsmclib.PolyEnvironment{
			Loaders:    MapModrinthLoadersToLoaders(version.Loaders),
			MCVersions: MapModrinthVersionsToMCVersions(version.GameVersions),
			Shaders:    MapModrinthLoadersToShaders(version.Loaders),
		},
		Types: MapModrinthLoadersToTypes(version.Loaders),
		Upstream: gsmclib.Upstream{
			API: gsmclib.ModrinthAPI,
			ID:  version.ProjectID,
			Tag: version.ID,
			URL: file.URL,
		},
	}
}

func UnmapModrinthLoadersFromLoaders(loaders []gsmclib.Loader) []string {
	mloaders := utility.MapperSlice(loaders, LoaderUnmapper)
	mloaders = utility.CompactSlice(mloaders)
	return mloaders
}

func UnmapModrinthLoadersFromShaders(shaders []gsmclib.Shader) []string {
	mloaders := utility.MapperSlice(shaders, ShaderUnmapper)
	mloaders = utility.CompactSlice(mloaders)
	return mloaders
}

func UnmapModrinthVersionsFromMCVersions(mcversions []gsmclib.MCVersion) []string {
	mversions := utility.MapperFuncSlice(mcversions, MCVersionUnmapper)
	mversions = utility.CompactSlice(mversions)
	return mversions
}
