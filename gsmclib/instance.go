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
				pkgpath := filepath.Join(mcdir, dirpath, entry.Name())

				hash, err := HashPackage(pkgpath)
				if err != nil {
					continue
				}

				if dirs, ok := instance[hash]; ok {
					instance[hash][dirpath] = append(dirs[dirpath], pkgpath)
				} else {
					instance[hash] = map[string][]string{dirpath: {pkgpath}}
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
