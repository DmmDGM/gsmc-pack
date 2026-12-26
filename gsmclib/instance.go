package gsmclib

import (
	"os"
	"path"
	"path/filepath"
)

const (
	ClientDatapackDirpath      string = "datapacks"
	ClientModsDirpath          string = "mods"
	ClientPluginsDirpath       string = "plugins"
	ClientResourcepacksDirpath string = "resourcepacks"
	ClientShaderpacksDirpath   string = "shaderpacks"
)

func ScanClientDatapacks(mcdir string) map[string]string {
	return ScanDirectory(path.Join(mcdir, ClientDatapackDirpath))
}

func ScanClientInstance(mcdir string) map[Type]map[string]string {
	return map[Type]map[string]string{
		DatapackType:     ScanClientDatapacks(mcdir),
		ModType:          ScanClientMods(mcdir),
		PluginType:       ScanClientPlugins(mcdir),
		ResourcepackType: ScanClientResourcepacks(mcdir),
		ShaderType:       ScanClientShaderpacks(mcdir),
	}
}

func ScanClientMods(mcdir string) map[string]string {
	return ScanDirectory(path.Join(mcdir, ClientModsDirpath))
}

func ScanClientPlugins(mcdir string) map[string]string {
	return ScanDirectory(path.Join(mcdir, ClientPluginsDirpath))
}

func ScanClientResourcepacks(mcdir string) map[string]string {
	return ScanDirectory(path.Join(mcdir, ClientResourcepacksDirpath))
}

func ScanClientShaderpacks(mcdir string) map[string]string {
	return ScanDirectory(path.Join(mcdir, ClientShaderpacksDirpath))
}

func ScanDirectory(dirpath string) map[string]string {
	entries, err := os.ReadDir(dirpath)
	if err != nil {
		return nil
	}

	directory := map[string]string{}
	for _, entry := range entries {
		entrypath := filepath.Join(dirpath, entry.Name())
		hash, err := HashFileSHA1(entrypath)
		if err != nil {
			continue
		}

		directory[entrypath] = hash
	}

	return directory
}
