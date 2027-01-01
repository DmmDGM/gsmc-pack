package internal

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintEntries(mcdir, srcpath string, instance gsmclib.Instance, packfile gsmclib.Packfile, entries map[string]Entry) {
	name, id := packfile.Name, xstrings.Or(packfile.ID, "n/a")
	if name == "" {
		name = xstrings.Or(filepath.Base(srcpath), "N/A")
	}
	Hprintf("Name:", 1, 13, "%s <%s>\n", name, id)

	authors := xslices.Ensure(packfile.Authors, "(no author)")
	HprintSlice("Authors:", 1, 13, authors, 10)

	description := xstrings.Or(packfile.Description, "(no description)")
	Hprintf("Description:", 1, 13, "%s\n", description)

	datapacks, mods, plugins, resourcepacks, shaderpacks := 0, 0, 0, 0, 0
	for _, dirs := range instance {
		for dirpath, filenames := range dirs {
			switch dirpath {
			case gsmclib.InstanceDatapacksDirpath:
				datapacks += len(filenames)
			case gsmclib.InstanceModsDirpath:
				mods += len(filenames)
			case gsmclib.InstancePluginsDirpath:
				plugins += len(filenames)
			case gsmclib.InstanceResourcepacksDirpath:
				resourcepacks += len(filenames)
			case gsmclib.InstanceShaderpacksDirpath:
				shaderpacks += len(filenames)
			}
		}
	}
	total := datapacks + mods + plugins + resourcepacks + shaderpacks
	Hprintf("Directory:", 1, 13, "%s :: %d File(s)\n", mcdir, total)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceDatapacksDirpath, datapacks)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceModsDirpath, mods)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstancePluginsDirpath, plugins)
	Hprintf("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceResourcepacksDirpath, resourcepacks)
	Hprintf("          ", 1, 13, "  └──  %*s :: %d File(s)\n", 14, gsmclib.InstanceShaderpacksDirpath, shaderpacks)

	Hprintf("Environment:", 1, 13, "running %s (loader)\n", packfile.Environment.Loader)
	Hprintf("            ", 1, 13, "running %s (shader)\n", packfile.Environment.MCVersion)
	Hprintf("            ", 1, 13, "running %s (mcversion)\n", packfile.Environment.Shader)

	compatible, installed := 0, 0
	for _, entry := range entries {
		if entry.Compatible {
			compatible += 1
		}

		if entry.Installed {
			installed += 1
		}
	}
	Hprintf("Packages:", 1, 13, "%d Package(s) :: %d Compatible :: %d Installed\n", len(packfile.Packages), compatible, installed)

	Hprintf("Packfile:", 1, 13, "%s\n", srcpath)

	version := xstrings.Or(packfile.Version, "(no version)")
	Hprintf("Version:", 1, 13, "%s\n", version)
}
