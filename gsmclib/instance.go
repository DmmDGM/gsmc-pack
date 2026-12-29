package gsmclib

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type Instance map[Type]map[string][]string

const (
	InstanceDatapackDirpath      string = "datapacks/"
	InstanceModsDirpath          string = "mods/"
	InstancePluginsDirpath       string = "plugins/"
	InstanceResourcepacksDirpath string = "resourcepacks/"
	InstanceShaderpacksDirpath   string = "shaderpacks/"
)

func ReadInstance(mcdir string) Instance {
	datapacks := utility.ReadDirSHA1(utility.JoinFilepaths(mcdir, InstanceDatapackDirpath))
	mods := utility.ReadDirSHA1(utility.JoinFilepaths(mcdir, InstanceModsDirpath))
	plugins := utility.ReadDirSHA1(utility.JoinFilepaths(mcdir, InstancePluginsDirpath))
	resourcepacks := utility.ReadDirSHA1(utility.JoinFilepaths(mcdir, InstanceResourcepacksDirpath))
	shaderpacks := utility.ReadDirSHA1(utility.JoinFilepaths(mcdir, InstanceShaderpacksDirpath))

	return Instance{
		DatapackType:     datapacks,
		ModType:          mods,
		PluginType:       plugins,
		ResourcepackType: resourcepacks,
		ShaderpackType:   shaderpacks,
	}
}
