package internal

import (
	"fmt"
	"math"
	"strings"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
)

func AskfYes(format string, args ...any) bool {
	fmt.Printf(fmt.Sprintf("%s [y/N] ", format), args...)

	var confirmation string
	switch fmt.Scanln(&confirmation); strings.ToUpper(confirmation) {
	case "Y", "YES":
		return true
	default:
		return false
	}
}

func Exitf(format string, args ...any) error {
	fmt.Printf(format, args...)
	return nil
}

func HprintSlice[T ~string](header string, indent, margin int, slice []T, wrap int, specials ...T) {
	Hprintf(header, indent, margin, "")

	for index, value := range slice {
		if index > 0 && index%wrap == 0 {
			Hprintf("", indent, margin, "")
		}

		fmt.Print(value)

		if utility.ContainsSlice(specials, value) {
			fmt.Print("*")
		}

		if index == len(slice)-1 {
			fmt.Print("\n")
		} else if index%wrap == wrap-1 {
			fmt.Print(",\n")
		} else {
			fmt.Print(", ")
		}
	}

	if len(slice) == 0 {
		fmt.Print("\n")
	}
}

func Hprintf(header string, indent, margin int, format string, args ...any) {
	fmt.Print(utility.Indent(indent) + utility.Margin(header, margin))
	fmt.Printf(format, args...)
}

func XprintBlock(title string, index, total int, xxprints ...func()) {
	Hprintf("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)
	fmt.Print("\n")

	for _, xxprint := range xxprints {
		xxprint()
		fmt.Print("\n")
	}
}

func XprintStat(mcdir, packfilepath string, packfile gsmclib.Packfile, instance gsmclib.Instance) {
	entries := ListEntries(packfile, instance)

	fmt.Print("\n")

	Hprintf("Minecraft Directory:", 1, 23, "%s\n", mcdir)
	Hprintf("Packfile Filepath:", 1, 23, "%s\n", packfilepath)

	fmt.Print("\n")

	found := utility.CountFuncMap(entries, func(_ string, entry Entry) bool { return entry.Found })

	Hprintf("Found Files:", 1, 13, "%d File(s) Total\n", found)
	Hprintf("-", 2, 2, "%d File(s) in '%s' Directory\n", len(instance[gsmclib.DatapackType]), gsmclib.InstanceDatapackDirpath)
	Hprintf("-", 2, 2, "%d File(s) in '%s' Directory\n", len(instance[gsmclib.ModType]), gsmclib.InstanceModsDirpath)
	Hprintf("-", 2, 2, "%d File(s) in '%s' Directory\n", len(instance[gsmclib.PluginType]), gsmclib.InstancePluginsDirpath)
	Hprintf("-", 2, 2, "%d File(s) in '%s' Directory\n", len(instance[gsmclib.ResourcepackType]), gsmclib.InstanceResourcepacksDirpath)
	Hprintf("-", 2, 2, "%d File(s) in '%s' Directory\n", len(instance[gsmclib.ShaderpackType]), gsmclib.InstanceShaderpacksDirpath)

	fmt.Print("\n")

	tracked := utility.CountFuncMap(entries, func(_ string, entry Entry) bool { return entry.Tracked })
	installed := utility.CountFuncMap(entries, func(_ string, entry Entry) bool { return entry.Installed })
	notinstalled := tracked - installed

	Hprintf("Tracked Packages:", 1, 18, "%d Package(s) Total\n", tracked)
	Hprintf("-", 2, 2, "%d Package(s) Installed\n", installed)
	Hprintf("-", 2, 2, "%d Package(s) Not Installed\n", notinstalled)

	fmt.Print("\n")

	untracked := len(entries) - tracked

	Hprintf("Untracked Packages:", 1, 20, "%d Package(s) Total\n", untracked)

	fmt.Print("\n")

	countPkgtype := func(pkgtype gsmclib.Type) int {
		return utility.CountFuncMap(entries, func(_ string, entry Entry) bool {
			return utility.ContainsSlice(entry.Package.Types, pkgtype)
		})
	}

	countLoader := func(loader gsmclib.Loader) int {
		return utility.CountFuncMap(entries, func(hash string, entry Entry) bool {
			return utility.ContainsSlice(entry.Package.Environment.Loaders, loader)
		})
	}

	countShader := func(shader gsmclib.Shader) int {
		return utility.CountFuncMap(entries, func(hash string, entry Entry) bool {
			return utility.ContainsSlice(entry.Package.Environment.Shaders, shader)
		})
	}

	Hprintf("Distribution:", 1, 14, "\n")

	Hprintf("-", 2, 2, "%d Datapacks\n", countPkgtype(gsmclib.DatapackType))

	Hprintf("-", 2, 2, "%d Mods\n", countPkgtype(gsmclib.ModType))
	Hprintf("-", 3, 2, "%d Fabric Mods\n", countLoader(gsmclib.FabricLoader))
	Hprintf("-", 3, 2, "%d Forge Mods\n", countLoader(gsmclib.ForgeLoader))
	Hprintf("-", 3, 2, "%d NeoForge Mods\n", countLoader(gsmclib.NeoForgeLoader))
	Hprintf("-", 3, 2, "%d Quilt Mods\n", countLoader(gsmclib.QuiltLoader))

	Hprintf("-", 2, 2, "%d Plugins\n", countPkgtype(gsmclib.PluginType))
	Hprintf("-", 3, 2, "%d Bukkit Plugins\n", countLoader(gsmclib.BukkitLoader))
	Hprintf("-", 3, 2, "%d Folia Plugins\n", countLoader(gsmclib.FoliaLoader))
	Hprintf("-", 3, 2, "%d Paper Plugins\n", countLoader(gsmclib.PaperLoader))
	Hprintf("-", 3, 2, "%d Purpur Plugins\n", countLoader(gsmclib.PurpurLoader))
	Hprintf("-", 3, 2, "%d Spigot Plugins\n", countLoader(gsmclib.SpigotLoader))

	Hprintf("-", 2, 2, "%d Resourcepacks\n", countPkgtype(gsmclib.ResourcepackType))

	Hprintf("-", 2, 2, "%d Shaderpacks\n", countPkgtype(gsmclib.ShaderpackType))
	Hprintf("-", 3, 2, "%d Iris Shaderpacks\n", countShader(gsmclib.IrisShader))
	Hprintf("-", 3, 2, "%d Optifine Shaderpacks\n", countShader(gsmclib.OptifineShader))

	Hprintf("-", 2, 2, "%d Any Types\n", countPkgtype(gsmclib.AnyType))

	Hprintf("-", 2, 2, "%d Unknown Types\n", countPkgtype(gsmclib.UnknownType))

	fmt.Print("\n")
}

func XxprintEntry(entry Entry) {
	if entry.Found {
		Hprintf("Name (ID):", 1, 15, "%s (%s)\n", entry.Metadata.Name, entry.Metadata.ID)
	}

	Hprintf("Found:", 1, 15, "%s\n", utility.Ternary(entry.Found, "YES", "NO"))

	if len(entry.Locations) > 0 {
		HprintSlice("Locations:", 2, 11, entry.Locations, 1)
	}

	Hprintf("Tracked:", 1, 15, "%s\n", utility.Ternary(entry.Tracked, "YES", "NO"))

	if entry.Tracked {
		Hprintf("Upstream:", 2, 11, "%s\n", entry.Package.Upstream.URL)
	}

	if entry.Tracked {
		Hprintf("Installed:", 2, 11, "%s\n", utility.Ternary(entry.Installed, "YES", "NO"))
	}
}

func XxprintError(err string) {
	Hprintf("Error:", 1, 7, "%s\n", err)
}

func XxprintMetadata(hash string, metadata metadata.Metadata, tracked bool, locations []string) {
	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", metadata.Name, metadata.ID)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	HprintSlice("Authors:", 1, 13, metadata.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", metadata.Description)

	Hprintf("Version:", 1, 13, "%s\n", metadata.Version)

	HprintSlice("Locations:", 1, 13, locations, 1)

	trackedStatus := utility.Ternary(tracked, "YES", "NO")

	Hprintf("Tracked:", 1, 13, "%s\n", trackedStatus)
}

func XxprintPackage(hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	Hprintf("Upstream:", 1, 13, "%s (%s@%s)\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("", 1, 13, "%s\n", pkg.Upstream.URL)

	isLoaderCompatible := environment.IsCompatibleWithLoaders(pkg.Environment.Loaders)
	loaderCompatibility := utility.Ternary(isLoaderCompatible, "OK", "ERR")
	compatibleLoader := environment.WhichCompatibleLoader(pkg.Environment.Loaders)

	isMCVersionCompatible := environment.IsCompatibleWithMCVersions(pkg.Environment.MCVersions)
	mcversionCompatibility := utility.Ternary(isMCVersionCompatible, "OK", "ERR")
	compatibleMCVersion := environment.WhichCompatibleMCVersion(pkg.Environment.MCVersions)

	isShaderCompatible := environment.IsCompatibleWithShaders(pkg.Environment.Shaders)
	shaderCompatibility := utility.Ternary(isShaderCompatible, "OK", "ERR")
	compatibleShader := environment.WhichCompatibleShader(pkg.Environment.Shaders)

	isEnvironmentCompatible := isLoaderCompatible && isMCVersionCompatible && isShaderCompatible
	environmentCompatibility := utility.Ternary(isEnvironmentCompatible, "COMPATIBLE", "INCOMPATIBLE")

	Hprintf("Environment:", 1, 13, "%s (running %s got %s [%s] | running %s got %s [%s] | running %s got %s [%s])\n",
		environmentCompatibility,
		environment.Loader, compatibleLoader, loaderCompatibility,
		environment.MCVersion, compatibleMCVersion, mcversionCompatibility,
		environment.Shader, compatibleShader, shaderCompatibility,
	)

	if len(pkg.Environment.Loaders) > 0 {
		HprintSlice("Supports:", 1, 13, pkg.Environment.Loaders, 10, compatibleLoader)
	} else {
		Hprintf("Supports:", 1, 13, "%s*\n", gsmclib.NoLoader)
	}

	if len(pkg.Environment.MCVersions) > 0 {
		HprintSlice("", 1, 13, pkg.Environment.MCVersions, 10, compatibleMCVersion)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.LatestMCVersion)
	}

	if len(pkg.Environment.Shaders) > 0 {
		HprintSlice("", 1, 13, pkg.Environment.Shaders, 10, compatibleShader)
	} else {
		Hprintf("", 1, 13, "%s*\n", gsmclib.NoShader)
	}

	HprintSlice("Types:", 1, 13, pkg.Types, 10, gsmclib.UnknownType)
}
