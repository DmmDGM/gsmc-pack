package modrinth

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
)

var (
	LoaderMap map[string]gsmcp.Loader = map[string]gsmcp.Loader{
		"datapack": gsmcp.DatapackLoader,

		"fabric":   gsmcp.FabricLoader,
		"forge":    gsmcp.ForgeLoader,
		"neoforge": gsmcp.NeoForgeLoader,
		"quilt":    gsmcp.QuiltLoader,

		"bukkit": gsmcp.BukkitLoader,
		"paper":  gsmcp.PaperLoader,
		"purpur": gsmcp.PurpurLoader,
		"spigot": gsmcp.SpigotLoader,
	}
	ShaderMap map[string]gsmcp.Shader = map[string]gsmcp.Shader{
		"iris":      gsmcp.IrisShader,
		"minecraft": gsmcp.VanillaShader,
		"optifine":  gsmcp.OptifineShader,
	}
)

func MapModrinthLoadersToLoaders(mloaders []string) []gsmcp.Loader {
	var loaders []gsmcp.Loader

	for _, mloader := range mloaders {
		if loader, ok := LoaderMap[mloader]; ok {
			loaders = append(loaders, loader)
		}
	}

	slices.Sort(loaders)
	return slices.Compact(loaders)
}

func MapModrinthLoadersToShaders(mloaders []string) []gsmcp.Shader {
	var shaders []gsmcp.Shader

	for _, mloader := range mloaders {
		if shader, ok := ShaderMap[mloader]; ok {
			shaders = append(shaders, shader)
		}
	}

	slices.Sort(shaders)
	return slices.Compact(shaders)
}

func MapModrinthLoadersToTypes(mloaders []string) []gsmcp.Type {
	var types []gsmcp.Type

	for _, mloader := range mloaders {
		if loader, ok := LoaderMap[mloader]; ok {
			switch true {
			case loader.IsDatapackLoader():
				types = append(types, gsmcp.DatapackType)
			case loader.IsModLoader():
				types = append(types, gsmcp.ModType)
			case loader.IsPluginLoader():
				types = append(types, gsmcp.PluginType)
			}
		} else if _, ok := ShaderMap[mloader]; ok {
			types = append(types, gsmcp.ShaderType)
		} else if mloader == "minecraft" {
			types = append(types, gsmcp.ResourcepackType)
		}
	}

	slices.Sort(types)
	return slices.Compact(types)
}

func ParseRatelimitDuration(resp *http.Response) (time.Duration, error) {
	value := resp.Header.Get("X-Ratelimit-Reset")
	duration, err := strconv.ParseInt(value, 10, 0)
	return time.Duration(duration) * time.Second, err
}

func SHA1HashBinary(data []byte) string {
	hash := sha1.Sum(data)
	return hex.EncodeToString(hash[:])
}

func SHA1HashFile(srcpath string) (string, error) {
	file, err := os.Open(srcpath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha1.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), err
}

func SortMinecraftVersions(versions []string) []string {
	slices.Sort(versions)
	return slices.Compact(versions)
}
