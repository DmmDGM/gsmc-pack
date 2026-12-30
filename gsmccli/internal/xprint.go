package internal

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XprintIndexed(title string, index, total int, xxprints ...func()) {
	Hprintf("", 0, 0, "[%*d/%d] %s\n", 1+int(math.Log10(float64(total))), index+1, total, title)
	fmt.Print("\n")

	for _, xxprint := range xxprints {
		xxprint()
		fmt.Print("\n")
	}
}

func XprintUnindexed(title string, xxprints ...func()) {
	Hprintf("", 0, 0, "[::] %s\n", title)
	fmt.Print("\n")

	for _, xxprint := range xxprints {
		xxprint()
		fmt.Print("\n")
	}
}

func XxprintEntry(entry Entry) {
	if entry.Metadata != nil {
		name := entry.Metadata.Name
		if name == "" {
			if len(entry.Locations) > 0 {
				name = filepath.Base(entry.Locations[0])
			} else {
				name = "N/A"
			}
		}

		Hprintf("Name (ID):", 1, 15, "%s (%s)\n", name, xstrings.Or(entry.Metadata.ID, "n/a"))
	}

	Hprintf("File Found:", 1, 15, "%s\n", xstrings.Ternary(len(entry.Locations) > 0, "YES", "NO"))

	if len(entry.Locations) > 0 {
		HprintSlice("Locations:", 2, 11, entry.Locations, 1)
	}

	Hprintf("Tracked:", 1, 15, "%s\n", xstrings.Ternary(entry.Package != nil, "YES", "NO"))

	if entry.Package != nil {
		Hprintf("Upstream:", 2, 11, "%s\n", entry.Package.Upstream.URL)

		Hprintf("Installed:", 2, 11, "%s\n", xstrings.Ternary(entry.Installed, "YES", "NO"))
	}
}

func XxprintError(err string) {
	Hprintf("Error:", 1, 7, "%s\n", err)
}

func XxprintInstance(mcdir string, instance gsmclib.Instance) {
	datapacks := len(instance[gsmclib.DatapackType])
	mods := len(instance[gsmclib.ModType])
	plugins := len(instance[gsmclib.PluginType])
	resourcepacks := len(instance[gsmclib.ResourcepackType])
	shaderpacks := len(instance[gsmclib.ShaderpackType])

	Hprintf("Directory:", 1, 11, "%s\n", mcdir)

	Hprintf("Files:", 1, 11, "%d File(s)\n", datapacks+mods+plugins+resourcepacks+shaderpacks)
	Hprintf("      ", 1, 11, ":: %*s - %d File(s)\n", 14, gsmclib.InstanceDatapacksDirpath, datapacks)
	Hprintf("      ", 1, 11, ":: %*s - %d File(s)\n", 14, gsmclib.InstanceModsDirpath, mods)
	Hprintf("      ", 1, 11, ":: %*s - %d File(s)\n", 14, gsmclib.InstancePluginsDirpath, plugins)
	Hprintf("      ", 1, 11, ":: %*s - %d File(s)\n", 14, gsmclib.InstanceResourcepacksDirpath, resourcepacks)
	Hprintf("      ", 1, 11, ":: %*s - %d File(s)\n", 14, gsmclib.InstanceShaderpacksDirpath, shaderpacks)
}

func XxprintMetadata(hash string, tracked bool, metadata metadata.Metadata, file string, locations []string) {
	name := metadata.Name
	if name == "" {
		name = filepath.Base(file)
	}

	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", name, xstrings.Or(metadata.ID, "n/a"))

	HprintSlice("Authors:", 1, 13, metadata.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", metadata.Description)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", hash)

	HprintSlice("Locations:", 1, 13, locations, 1)

	Hprintf("Tracked:", 1, 13, "%s\n", xstrings.Ternary(tracked, "YES", "NO"))

	Hprintf("Version:", 1, 13, "%s\n", metadata.Version)
}

func XxprintPackage(hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	whichloader := environment.Loader.Which(pkg.Environment.Loaders)
	whichmcversion := environment.MCVersion.Which(pkg.Environment.MCVersions)
	whichshader := environment.Shader.Which(pkg.Environment.Shaders)

	pkgloader := whichloader.Or(xslices.Ensure(pkg.Environment.Loaders, gsmclib.NoLoader)[0])
	pkgmcversion := whichmcversion.Or(xslices.Ensure(pkg.Environment.MCVersions, gsmclib.LatestMCVersion)[0])
	pkgshader := whichshader.Or(xslices.Ensure(pkg.Environment.Shaders, gsmclib.NoShader)[0])

	loaderOK := whichloader != gsmclib.UnknownLoader
	mcversionOK := whichmcversion != gsmclib.UnknownMCVersion
	shaderOK := whichshader != gsmclib.UnknownShader

	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(loaderOK && mcversionOK && shaderOK, "COMPATIBLE", "INCOMPATIBLE"))

	Hprintf("Environment:", 1, 15, "running %s got %s (loader) [%s]\n", environment.Loader, pkgloader, xstrings.Ternary(loaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (shader) [%s]\n", environment.Shader, pkgshader, xstrings.Ternary(shaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (mcversion) [%s]\n", environment.MCVersion, pkgmcversion, xstrings.Ternary(mcversionOK, "OK", "ERR"))

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	HprintSlice("Supports:", 1, 15, pkg.Environment.Loaders, 10, whichloader)
	HprintSlice("         ", 1, 15, pkg.Environment.Shaders, 10, whichshader)
	HprintSlice("         ", 1, 15, pkg.Environment.MCVersions, 10, whichmcversion)

	HprintSlice("Types:", 1, 15, pkg.Types, 10)

	Hprintf("Upstream:", 1, 15, "%s:%s@%s\n", pkg.Upstream.API, pkg.Upstream.ID, pkg.Upstream.Tag)
	Hprintf("         ", 1, 15, "%s\n", pkg.Upstream.URL)
}

func XxprintPackfile(packfilepath string, packfile gsmclib.Packfile) {
	name := packfile.Name
	if name == "" {
		name = filepath.Base(packfilepath)
	}

	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", name, xstrings.Or(packfile.ID, "n/a"))

	HprintSlice("Authors:", 1, 13, packfile.Authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", packfile.Description)

	Hprintf("Environment:", 1, 13, "running %s (loader)\n", packfile.Environment.Loader)
	Hprintf("            ", 1, 13, "running %s (shader)\n", packfile.Environment.Shader)
	Hprintf("            ", 1, 13, "running %s (mcversion)\n", packfile.Environment.MCVersion)

	Hprintf("Location:", 1, 13, "%s\n", packfilepath)

	Hprintf("Packages:", 1, 13, "%d Package(s)\n", len(packfile.Packages))

	Hprintf("Version:", 1, 13, "%s\n", packfile.Version)
}
