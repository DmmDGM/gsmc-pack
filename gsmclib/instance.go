package gsmclib

import (
	"path"
	"slices"
)

type Instance map[Type]map[string][]string

const (
	InstanceDatapackDirpath      string = "datapacks"
	InstanceModsDirpath          string = "mods"
	InstancePluginsDirpath       string = "plugins"
	InstanceResourcepacksDirpath string = "resourcepacks"
	InstanceShaderpacksDirpath   string = "shaderpacks"
)

func ReadInstance(mcdir string) Instance {
	datapacks := ReadDirFileSHA1s(path.Join(mcdir, InstanceDatapackDirpath))
	mods := ReadDirFileSHA1s(path.Join(mcdir, InstanceModsDirpath))
	plugins := ReadDirFileSHA1s(path.Join(mcdir, InstancePluginsDirpath))
	resourcepacks := ReadDirFileSHA1s(path.Join(mcdir, InstanceResourcepacksDirpath))
	shaderpacks := ReadDirFileSHA1s(path.Join(mcdir, InstanceShaderpacksDirpath))

	return Instance{
		DatapackType:     datapacks,
		ModType:          mods,
		PluginType:       plugins,
		ResourcepackType: resourcepacks,
		ShaderType:       shaderpacks,
	}
}

func (instance Instance) FileLocations(hash string) []string {
	var locations []string

	for _, directory := range instance {
		if files, ok := directory[hash]; ok {
			locations = slices.Concat(locations, files)
		}
	}

	return locations
}

func (instance Instance) PackageInstallations(hash string, pkg Package) []string {
	var installations []string

	for _, pkgtype := range pkg.Types {
		if directory, ok := instance[pkgtype]; ok {
			if files, ok := directory[hash]; ok {
				installations = slices.Concat(installations, files)
			}
		}
	}

	return installations
}
