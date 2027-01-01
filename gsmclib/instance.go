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
		if pkgs, err := os.ReadDir(filepath.Join(mcdir, dirpath)); err == nil {
			for _, pkg := range pkgs {
				srcpath := filepath.Join(mcdir, dirpath, pkg.Name())

				hash, err := HashPackage(srcpath)
				if err != nil {
					continue
				}

				if entry, ok := instance[hash]; ok {
					if filenames, ok := entry[dirpath]; ok {
						entry[dirpath] = append(filenames, pkg.Name())
					} else {
						entry[dirpath] = []string{pkg.Name()}
					}
					instance[hash] = entry
				} else {
					instance[hash] = map[string][]string{dirpath: {pkg.Name()}}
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
