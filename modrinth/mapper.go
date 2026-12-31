package modrinth

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xmaps"
)

var LoaderMapper = map[string]gsmclib.Loader{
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

var LoaderUnmapper = xmaps.Reverse(LoaderMapper)

var MCVersionMapper = func(mversion string) (gsmclib.MCVersion, bool) {
	return gsmclib.MCVersion(mversion), mversion != ""
}

var MCVersionUnmapper = func(mcversion gsmclib.MCVersion) (string, bool) {
	return string(mcversion), mcversion != gsmclib.UnknownMCVersion
}

var PkgtypeMapper = func(mloader string) (gsmclib.Type, bool) {
	if loader, ok := LoaderMapper[mloader]; ok {
		return gsmclib.LoaderType(loader), true
	}

	if _, ok := ShaderMapper[mloader]; ok {
		return gsmclib.ShaderpackType, true
	}

	if mloader == "minecraft" {
		return gsmclib.ResourcepackType, true
	}

	return gsmclib.UnknownType, false
}

var ShaderMapper = map[string]gsmclib.Shader{
	"iris":     gsmclib.IrisShader,
	"optifine": gsmclib.OptifineShader,
}

var ShaderUnmapper = xmaps.Reverse(ShaderMapper)
