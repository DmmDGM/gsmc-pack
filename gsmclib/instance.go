package gsmclib

import (
	"path"
)

const (
	InstanceDatapackDirpath      string = "datapacks"
	InstanceModsDirpath          string = "mods"
	InstancePluginsDirpath       string = "plugins"
	InstanceResourcepacksDirpath string = "resourcepacks"
	InstanceShaderpacksDirpath   string = "shaderpacks"
)

func ScanInstance(mcdir string) map[Type]map[string]string {
	return map[Type]map[string]string{
		DatapackType:     ScanInstanceDatapacks(mcdir),
		ModType:          ScanInstanceMods(mcdir),
		PluginType:       ScanInstancePlugins(mcdir),
		ResourcepackType: ScanInstanceResourcepacks(mcdir),
		ShaderType:       ScanInstanceShaderpacks(mcdir),
	}
}

func ScanInstanceDatapacks(mcdir string) map[string]string {
	return ReadDirFileSHA1s(path.Join(mcdir, InstanceDatapackDirpath))
}

func ScanInstanceMods(mcdir string) map[string]string {
	return ReadDirFileSHA1s(path.Join(mcdir, InstanceModsDirpath))
}

func ScanInstancePlugins(mcdir string) map[string]string {
	return ReadDirFileSHA1s(path.Join(mcdir, InstancePluginsDirpath))
}

func ScanInstanceResourcepacks(mcdir string) map[string]string {
	return ReadDirFileSHA1s(path.Join(mcdir, InstanceResourcepacksDirpath))
}

func ScanInstanceShaderpacks(mcdir string) map[string]string {
	return ReadDirFileSHA1s(path.Join(mcdir, InstanceShaderpacksDirpath))
}
