package output

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func Overview(mcdir, srcpath string, instance gsmclib.Instance, packfile gsmclib.Packfile, entries map[string]auxiliary.Entry) {
	name, id := packfile.Name, xstrings.Or(packfile.ID, "n/a")
	if name == "" {
		name = xstrings.Or(filepath.Base(srcpath), "N/A")
	}

	Line("Name:", 1, 13, "%s <%s>\n", name, id)

	authors := xslices.Ensure(packfile.Authors, "(no author)")

	Slice("Authors:", 1, 13, authors, 10)

	description := xstrings.Or(packfile.Description, "(no description)")

	Line("Description:", 1, 13, "%s\n", description)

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

	Line("Directory:", 1, 13, "%s :: %d File(s)\n", mcdir, total)
	Line("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceDatapacksDirpath, datapacks)
	Line("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceModsDirpath, mods)
	Line("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstancePluginsDirpath, plugins)
	Line("          ", 1, 13, "  ├──  %*s :: %d File(s)\n", 14, gsmclib.InstanceResourcepacksDirpath, resourcepacks)
	Line("          ", 1, 13, "  └──  %*s :: %d File(s)\n", 14, gsmclib.InstanceShaderpacksDirpath, shaderpacks)

	Line("Environment:", 1, 13, "running %s (loader)\n", packfile.Environment.Loader)
	Line("            ", 1, 13, "running %s (shader)\n", packfile.Environment.MCVersion)
	Line("            ", 1, 13, "running %s (mcversion)\n", packfile.Environment.Shader)

	compatible, installed := 0, 0
	for _, entry := range entries {
		if entry.Compatible {
			compatible += 1
		}

		if entry.Installed {
			installed += 1
		}
	}

	Line("Packages:", 1, 13, "%d Package(s) :: %d Compatible :: %d Installed\n", len(packfile.Packages), compatible, installed)

	Line("Packfile:", 1, 13, "%s\n", srcpath)

	version := xstrings.Or(packfile.Version, "(no version)")

	Line("Version:", 1, 13, "%s\n", version)
}
