package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xmaps"
)

var LoaderMapper map[string]gsmclib.Loader = map[string]gsmclib.Loader{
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

var LoaderUnmapper map[gsmclib.Loader]string = xmaps.Reverse(LoaderMapper)

var MCVersionMapper func(string) (gsmclib.MCVersion, bool) = func(mversion string) (gsmclib.MCVersion, bool) {
	mcversion := gsmclib.CoerceMCVersion(mversion)
	return mcversion, mcversion != gsmclib.UnknownMCVersion
}

var MCVersionUnmapper func(gsmclib.MCVersion) (string, bool) = func(mcversion gsmclib.MCVersion) (string, bool) {
	return string(mcversion), mcversion != gsmclib.UnknownMCVersion
}

var PkgtypeMapper func(string) (gsmclib.Type, bool) = func(mloader string) (gsmclib.Type, bool) {
	if loader, ok := LoaderMapper[mloader]; ok {
		switch true {
		case loader.IsDatapackLoader():
			return gsmclib.DatapackType, true
		case loader.IsModLoader():
			return gsmclib.ModType, true
		case loader.IsPluginLoader():
			return gsmclib.PluginType, true
		}
	}

	if _, ok := ShaderMapper[mloader]; ok {
		return gsmclib.ShaderpackType, true
	}

	if mloader == "minecraft" {
		return gsmclib.ResourcepackType, true
	}

	return gsmclib.UnknownType, false
}

var ShaderMapper map[string]gsmclib.Shader = map[string]gsmclib.Shader{
	"iris":     gsmclib.IrisShader,
	"optifine": gsmclib.OptifineShader,
}

var ShaderUnmapper map[gsmclib.Shader]string = xmaps.Reverse(ShaderMapper)
