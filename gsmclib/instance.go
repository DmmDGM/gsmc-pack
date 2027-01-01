package gsmclib

import (
	"os"
	"path/filepath"
)

type Instance map[string]map[string][]string

const (
	InstanceDatapacksDirpath     string = "datapacks/"
	InstanceModsDirpath          string = "mods/"
	InstancePluginsDirpath       string = "plugins/"
	InstanceResourcepacksDirpath string = "resourcepacks/"
	InstanceShaderpacksDirpath   string = "shaderpacks/"
)

func ReadInstance(mcdir string) Instance {
	instance := Instance{}
	readdir := func(dirpath string) {
		if entries, err := os.ReadDir(filepath.Join(mcdir, dirpath)); err == nil {
			for _, entry := range entries {
				srcpath := filepath.Join(mcdir, dirpath, entry.Name())

				hash, err := HashPackage(srcpath)
				if err != nil {
					continue
				}

				if dirs, ok := instance[hash]; ok {
					dirs[dirpath] = append(dirs[dirpath], srcpath)
					instance[hash] = dirs
				} else {
					instance[hash] = map[string][]string{dirpath: {srcpath}}
				}
			}
		}
	}

	readdir(InstanceDatapacksDirpath)
	readdir(InstanceModsDirpath)
	readdir(InstancePluginsDirpath)
	readdir(InstanceResourcepacksDirpath)
	readdir(InstanceShaderpacksDirpath)

	return instance
}
