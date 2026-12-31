package gsmclib

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Packfile struct {
	Authors     []string           `json:"authors"`
	Description string             `json:"description"`
	Environment MonoEnvironment    `json:"environment"`
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Packages    map[string]Package `json:"packages"`
	Version     string             `json:"version"`
}

const DefaultPackfileFilename string = "gsmc-pack.json"

func JoinPackfilepath(mcdir, pathfilename string) string {
	if filepath.IsAbs(pathfilename) {
		return pathfilename
	}

	return filepath.Join(mcdir, pathfilename)
}

func ReadPackfile(packfilepath string) (Packfile, error) {
	data, err := os.ReadFile(packfilepath)
	if err != nil {
		return Packfile{}, err
	}

	var packfile Packfile
	return packfile, json.Unmarshal(data, &packfile)
}

func WritePackfile(packfilepath string, packfile Packfile) error {
	data, err := json.MarshalIndent(packfile, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(packfilepath, data, 0644)
}

func (packfile Packfile) Initialize() Packfile {
	packfile.Environment = packfile.Environment.Initialize()
	for hash, pkg := range packfile.Packages {
		packfile.Packages[hash] = pkg.Initialize()
	}
	return packfile
}
