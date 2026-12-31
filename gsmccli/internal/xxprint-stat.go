package internal

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintStat(mcdir, packfilepath string, packfile gsmclib.Packfile, instance gsmclib.Instance, entries map[string]Entry) {
	name, id := packfile.Name, xstrings.Or(packfile.ID, "n/a")
	if name == "" {
		name = xstrings.Or(filepath.Base(packfilepath), "N/A")
	}
	Hprintf("Name:", 1, 13, "%s <%s>\n", name, id)

	authors := xslices.Ensure(packfile.Authors, "(no author)")
	HprintSlice("Authors:", 1, 13, authors, 10)

	description := xstrings.Or(packfile.Description, "(no description)")
	Hprintf("Description:", 1, 13, "%s\n", description)

	datapacks := len(instance[gsmclib.DatapackType])
	mods := len(instance[gsmclib.ModType])
	plugins := len(instance[gsmclib.PluginType])
	resourcepacks := len(instance[gsmclib.ResourcepackType])
	shaderpacks := len(instance[gsmclib.ShaderpackType])
	total := datapacks + mods + plugins + resourcepacks + shaderpacks
	Hprintf("Directory:", 1, 13, "%s :: %d File(s)\n", mcdir, total)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceDatapacksDirpath, datapacks)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceModsDirpath, mods)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstancePluginsDirpath, plugins)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceResourcepacksDirpath, resourcepacks)
	Hprintf("          ", 1, 13, "  └──  %*s :: %d File(s)\n", 14, gsmclib.InstanceShaderpacksDirpath, shaderpacks)

	loader := packfile.Environment.Loader.Or(gsmclib.UnknownLoader)
	mcversion := packfile.Environment.MCVersion.Or(gsmclib.UnknownMCVersion)
	shader := packfile.Environment.Shader.Or(gsmclib.UnknownShader)
	Hprintf("Environment:", 1, 13, "running %s (loader)\n", loader)
	Hprintf("            ", 1, 13, "running %s (shader)\n", shader)
	Hprintf("            ", 1, 13, "running %s (mcversion)\n", mcversion)

	compatible, installed := 0, 0
	for _, entry := range entries {
		if entry.Package != nil {
			whichloader := packfile.Environment.Loader.Which(entry.Package.Environment.Loaders)
			whichmcversion := packfile.Environment.MCVersion.Which(entry.Package.Environment.MCVersions)
			whichshader := packfile.Environment.Shader.Which(entry.Package.Environment.Shaders)
			loaderOK := whichloader != gsmclib.UnknownLoader
			mcversionOK := whichmcversion != gsmclib.UnknownMCVersion
			shaderOK := whichshader != gsmclib.UnknownShader
			if loaderOK && mcversionOK && shaderOK {
				compatible++
			}
		}

		if entry.Installed {
			installed++
		}
	}
	Hprintf("Packages:", 1, 13, "%d Package(s) :: %d Compatible :: %d Installed\n", len(packfile.Packages), compatible, installed)

	Hprintf("Packfile:", 1, 13, "%s\n", packfilepath)

	version := xstrings.Or(packfile.Version, "(no version)")
	Hprintf("Version:", 1, 13, "%s\n", version)
}
