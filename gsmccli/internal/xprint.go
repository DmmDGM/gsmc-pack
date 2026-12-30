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

func XxprintLongList(entry Entry) {
	if entry.Metadata != nil {
		name := entry.Metadata.Name
		if name == "" {
			if len(entry.Locations) > 0 {
				name = filepath.Base(entry.Locations[0])
			} else {
				name = "(no name)"
			}
		}

		id := xstrings.Or(entry.Metadata.ID, "n/a")

		Hprintf("Name (ID):", 1, 15, "%s (%s)\n", name, id)
	}

	Hprintf("File Found:", 1, 15, "%s\n", xstrings.Ternary(len(entry.Locations) > 0, "YES", "NO"))

	if len(entry.Locations) > 0 {
		HprintSlice("Locations:", 2, 11, entry.Locations, 1)
	}

	Hprintf("Tracked:", 1, 15, "%s\n", xstrings.Ternary(entry.Package != nil, "YES", "NO"))

	if entry.Package != nil {
		url := xstrings.Or(entry.Package.Upstream.URL, "(no url)")

		Hprintf("Upstream:", 2, 11, "%s\n", url)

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
	total := datapacks + mods + plugins + resourcepacks + shaderpacks

	Hprintf("Directory:", 1, 11, "%s\n", mcdir)

	Hprintf("Files:", 1, 11, "%d File(s)\n", total)
	Hprintf("      ", 1, 11, "  %*s has %d File(s)\n", 14, gsmclib.InstanceDatapacksDirpath, datapacks)
	Hprintf("      ", 1, 11, "  %*s has %d File(s)\n", 14, gsmclib.InstanceModsDirpath, mods)
	Hprintf("      ", 1, 11, "  %*s has %d File(s)\n", 14, gsmclib.InstancePluginsDirpath, plugins)
	Hprintf("      ", 1, 11, "  %*s has %d File(s)\n", 14, gsmclib.InstanceResourcepacksDirpath, resourcepacks)
	Hprintf("      ", 1, 11, "  %*s has %d File(s)\n", 14, gsmclib.InstanceShaderpacksDirpath, shaderpacks)
}

func XxprintMetadata(hash string, tracked bool, metadata metadata.Metadata, file string, locations []string) {
	name := metadata.Name
	if name == "" {
		name = filepath.Base(file)
	}

	id := xstrings.Or(metadata.ID, "n/a")

	authors := xslices.Ensure(metadata.Authors, "(no author)")

	description := xstrings.Or(metadata.Description, "(no description)")

	xhash := xstrings.Or(hash, "(no hash)")

	xlocations := xslices.Ensure(locations, "(unexpected locations)")

	version := xstrings.Or(metadata.Version, "(no version)")

	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", name, id)

	HprintSlice("Authors:", 1, 13, authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", description)

	Hprintf("Hash:", 1, 13, "%s (SHA1)\n", xhash)

	HprintSlice("Locations:", 1, 13, xlocations, 1)

	Hprintf("Tracked:", 1, 13, "%s\n", xstrings.Ternary(tracked, "YES", "NO"))

	Hprintf("Version:", 1, 13, "%s\n", version)
}

func XxprintOverview(packfile gsmclib.Packfile, instance gsmclib.Instance, entries Entries) {
	tracked := entries.Tracked()
	installed := tracked.Installed()

	Hprintf("Entries:", 1, 11, "%d Package(s) \n", len(entries))

	Hprintf("Tracked:", 1, 11, "%d Package(s)\n", len(tracked))
	Hprintf("        ", 1, 11, "  dp\n")
	Hprintf("        ", 1, 11, "  md\n")
	Hprintf("        ", 1, 11, "  pl\n")
	Hprintf("        ", 1, 11, "  rs\n")
	Hprintf("        ", 1, 11, "  sd\n")

	Hprintf("Installed:", 1, 11, "%d Package(s)\n", len(installed))
	Hprintf("          ", 1, 11, "  dp\n")
	Hprintf("          ", 1, 11, "  md\n")
	Hprintf("          ", 1, 11, "  pl\n")
	Hprintf("          ", 1, 11, "  rs\n")
	Hprintf("          ", 1, 11, "  sd\n")
}

func XxprintPackage(hash string, pkg gsmclib.Package, environment gsmclib.MonoEnvironment) {
	whichloader := environment.Loader.Which(pkg.Environment.Loaders)
	whichmcversion := environment.MCVersion.Which(pkg.Environment.MCVersions)
	whichshader := environment.Shader.Which(pkg.Environment.Shaders)

	envloader := environment.Loader.Or(gsmclib.UnknownLoader)
	envmcversion := environment.MCVersion.Or(gsmclib.UnknownMCVersion)
	envshader := environment.Shader.Or(gsmclib.UnknownShader)

	pkgloader := whichloader.Or(xslices.Ensure(pkg.Environment.Loaders, gsmclib.NoLoader)[0])
	pkgmcversion := whichmcversion.Or(xslices.Ensure(pkg.Environment.MCVersions, gsmclib.LatestMCVersion)[0])
	pkgshader := whichshader.Or(xslices.Ensure(pkg.Environment.Shaders, gsmclib.NoShader)[0])

	loaderOK := whichloader != gsmclib.UnknownLoader
	mcversionOK := whichmcversion != gsmclib.UnknownMCVersion
	shaderOK := whichshader != gsmclib.UnknownShader
	envOK := loaderOK && mcversionOK && shaderOK

	pkgloaders := xslices.Ensure(pkg.Environment.Loaders, gsmclib.UnknownLoader)
	pkgmcversions := xslices.Ensure(pkg.Environment.MCVersions, gsmclib.UnknownMCVersion)
	pkgshaders := xslices.Ensure(pkg.Environment.Shaders, gsmclib.UnknownShader)
	pkgtypes := xslices.Ensure(pkg.Types, gsmclib.UnknownType)

	upstreamAPI := xstrings.Or(pkg.Upstream.API, gsmclib.UnknownAPI)
	upstreamID := xstrings.Or(pkg.Upstream.ID, "?")
	upstreamTag := xstrings.Or(pkg.Upstream.Tag, "?")
	upstreamURL := xstrings.Or(pkg.Upstream.URL, "(no url)")

	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(envOK, "COMPATIBLE", "INCOMPATIBLE"))

	Hprintf("Environment:", 1, 15, "running %s got %s (loader) [%s]\n", envloader, pkgloader, xstrings.Ternary(loaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (shader) [%s]\n", envshader, pkgshader, xstrings.Ternary(shaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (mcversion) [%s]\n", envmcversion, pkgmcversion, xstrings.Ternary(mcversionOK, "OK", "ERR"))

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	HprintSlice("Supports:", 1, 15, pkgloaders, 10, whichloader)
	HprintSlice("         ", 1, 15, pkgshaders, 10, whichshader)
	HprintSlice("         ", 1, 15, pkgmcversions, 10, whichmcversion)

	HprintSlice("Types:", 1, 15, pkgtypes, 10)

	Hprintf("Upstream:", 1, 15, "%s:%s@%s\n", upstreamAPI, upstreamID, upstreamTag)
	Hprintf("         ", 1, 15, "%s\n", upstreamURL)
}

func XxprintPackfile(packfilepath string, packfile gsmclib.Packfile) {
	name := packfile.Name
	if name == "" {
		name = filepath.Base(packfilepath)
	}

	id := xstrings.Or(packfile.ID, "n/a")

	authors := xslices.Ensure(packfile.Authors, "(no author)")

	description := xstrings.Or(packfile.Description, "(no description)")

	loader := packfile.Environment.Loader.Or(gsmclib.UnknownLoader)
	mcversion := packfile.Environment.MCVersion.Or(gsmclib.UnknownMCVersion)
	shader := packfile.Environment.Shader.Or(gsmclib.UnknownShader)

	version := xstrings.Or(packfile.Version, "(no version)")

	Hprintf("Name (ID):", 1, 13, "%s (%s)\n", name, id)

	HprintSlice("Authors:", 1, 13, authors, 10)

	Hprintf("Description:", 1, 13, "%s\n", description)

	Hprintf("Environment:", 1, 13, "running %s (loader)\n", loader)
	Hprintf("            ", 1, 13, "running %s (shader)\n", shader)
	Hprintf("            ", 1, 13, "running %s (mcversion)\n", mcversion)

	Hprintf("Location:", 1, 13, "%s\n", packfilepath)

	Hprintf("Packages:", 1, 13, "%d Package(s)\n", len(packfile.Packages))

	Hprintf("Version:", 1, 13, "%s\n", version)
}
