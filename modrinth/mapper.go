package modrinth

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

const (
	ResourcepackType = "minecraft"
)

var (
	LoaderMap map[string]gsmclib.Loader = map[string]gsmclib.Loader{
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
	LoaderUnmap map[gsmclib.Loader]string = map[gsmclib.Loader]string{
		gsmclib.DatapackLoader: "datapack",

		gsmclib.FabricLoader:   "fabric",
		gsmclib.ForgeLoader:    "forge",
		gsmclib.NeoForgeLoader: "neoforge",
		gsmclib.QuiltLoader:    "quilt",

		gsmclib.BukkitLoader: "bukkit",
		gsmclib.FoliaLoader:  "folia",
		gsmclib.PaperLoader:  "paper",
		gsmclib.PurpurLoader: "purpur",
		gsmclib.SpigotLoader: "spigot",
	}
	ShaderMap map[string]gsmclib.Shader = map[string]gsmclib.Shader{
		"iris":     gsmclib.IrisShader,
		"optifine": gsmclib.OptifineShader,
	}
	ShaderUnmap map[gsmclib.Shader]string = map[gsmclib.Shader]string{
		gsmclib.IrisShader:     "iris",
		gsmclib.OptifineShader: "optifine",
	}
)

func MapModrinthLoadersToLoaders(mloaders []string) []gsmclib.Loader {
	var loaders []gsmclib.Loader

	for _, mloader := range mloaders {
		if loader, ok := LoaderMap[mloader]; ok {
			loaders = append(loaders, loader)
		}
	}

	slices.Sort(loaders)
	loaders = slices.Compact(loaders)

	if len(loaders) == 0 {
		return []gsmclib.Loader{gsmclib.NoLoader}
	}

	return loaders
}

func MapModrinthLoadersToShaders(mloaders []string) []gsmclib.Shader {
	var shaders []gsmclib.Shader

	for _, mloader := range mloaders {
		if shader, ok := ShaderMap[mloader]; ok {
			shaders = append(shaders, shader)
		}
	}

	slices.Sort(shaders)
	shaders = slices.Compact(shaders)

	if len(shaders) == 0 {
		return []gsmclib.Shader{gsmclib.NoShader}
	}

	return shaders
}

func MapModrinthLoadersToTypes(mloaders []string) []gsmclib.Type {
	var pkgtypes []gsmclib.Type

	for _, mloader := range mloaders {
		if loader, ok := LoaderMap[mloader]; ok {
			switch true {
			case loader.IsDatapackLoader():
				pkgtypes = append(pkgtypes, gsmclib.DatapackType)
			case loader.IsModLoader():
				pkgtypes = append(pkgtypes, gsmclib.ModType)
			case loader.IsPluginLoader():
				pkgtypes = append(pkgtypes, gsmclib.PluginType)
			}
		} else if _, ok := ShaderMap[mloader]; ok {
			pkgtypes = append(pkgtypes, gsmclib.ShaderType)
		} else if mloader == ResourcepackType {
			pkgtypes = append(pkgtypes, gsmclib.ResourcepackType)
		}
	}

	slices.Sort(pkgtypes)
	pkgtypes = slices.Compact(pkgtypes)

	if len(pkgtypes) == 0 {
		return []gsmclib.Type{gsmclib.AnyType}
	}

	return pkgtypes
}

func MapModrinthVersionsToMCVersions(mversions []string) []gsmclib.MCVersion {
	var mcversions []gsmclib.MCVersion

	for _, mversion := range mversions {
		if mcversion := gsmclib.MapStringToMCVersion(mversion); mcversion != gsmclib.UnknownMCVersion {
			mcversions = append(mcversions, mcversion)
		}
	}

	slices.Sort(mcversions)
	mcversions = slices.Compact(mcversions)

	if len(mcversions) == 0 {
		return []gsmclib.MCVersion{gsmclib.LatestMCVersion}
	}

	return mcversions
}

func MapVersionObjectToPackage(version VersionObject, file FileObject) (string, gsmclib.Package) {
	return file.Hashes.SHA1, gsmclib.Package{
		Environment: gsmclib.PolyEnvironment{
			Loaders:    MapModrinthLoadersToLoaders(version.Loaders),
			Shaders:    MapModrinthLoadersToShaders(version.Loaders),
			MCVersions: MapModrinthVersionsToMCVersions(version.GameVersions),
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
	var mloaders []string

	for _, loader := range loaders {
		if mloader, ok := LoaderUnmap[loader]; ok {
			mloaders = append(mloaders, mloader)
		}
	}

	slices.Sort(mloaders)
	return slices.Compact(mloaders)
}

func UnmapModrinthLoadersFromShaders(shaders []gsmclib.Shader) []string {
	var mloaders []string

	for _, shader := range shaders {
		if mloader, ok := ShaderUnmap[shader]; ok {
			mloaders = append(mloaders, mloader)
		}
	}

	slices.Sort(mloaders)
	return slices.Compact(mloaders)
}

func UnmapModrinthVersionsFromMCVersions(mcversions []gsmclib.MCVersion) []string {
	var mversions []string

	for _, mcversion := range mcversions {
		if mcversion != gsmclib.UnknownMCVersion {
			mversions = append(mversions, string(mcversion))
		}
	}

	slices.Sort(mversions)
	return slices.Compact(mversions)
}
