package gsmclib

import (
	"os"
	"path/filepath"
)

type Instance map[Type]map[string][]string

const (
	InstanceDatapacksDirpath     string = "datapacks/"
	InstanceModsDirpath          string = "mods/"
	InstancePluginsDirpath       string = "plugins/"
	InstanceResourcepacksDirpath string = "resourcepacks/"
	InstanceShaderpacksDirpath   string = "shaderpacks/"
)

func ReadInstance(mcdir string) Instance {
	return Instance{
		DatapackType:     ReadInstanceDirpath(mcdir, InstanceDatapacksDirpath),
		ModType:          ReadInstanceDirpath(mcdir, InstanceModsDirpath),
		PluginType:       ReadInstanceDirpath(mcdir, InstancePluginsDirpath),
		ResourcepackType: ReadInstanceDirpath(mcdir, InstanceResourcepacksDirpath),
		ShaderpackType:   ReadInstanceDirpath(mcdir, InstanceShaderpacksDirpath),
	}
}

func ReadInstanceDirpath(mcdir string, dirpath string) map[string][]string {
	entries, err := os.ReadDir(filepath.Join(mcdir, dirpath))
	if err != nil {
		return nil
	}

	directory := map[string][]string{}
	for _, entry := range entries {
		entrypath := filepath.Join(mcdir, dirpath, entry.Name())
		hash, err := HashPackage(entrypath)
		if err != nil {
			continue
		}

		if entrypaths, ok := directory[hash]; ok {
			directory[hash] = append(entrypaths, entrypath)
		} else {
			directory[hash] = []string{entrypath}
		}
	}

	return directory
}
