package gsmclib

import (
	"encoding/json"
	"os"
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

func ReadPackfile(srcpath string) (Packfile, error) {
	data, err := os.ReadFile(srcpath)
	if err != nil {
		return Packfile{}, err
	}

	var packfile Packfile
	return packfile, json.Unmarshal(data, &packfile)
}

func WritePackfile(destpath string, packfile Packfile) error {
	data, err := json.MarshalIndent(packfile, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(destpath, data, 0644)
}
