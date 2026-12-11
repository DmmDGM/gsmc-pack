package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Packfile struct {
	Authors     []string           `json:"authors"`
	Description string             `json:"description"`
	Environment Environment        `json:"environment"`
	Packages    map[string]Package `json:"packages"`
	Id          string             `json:"id"`
	Name        string             `json:"name"`
	Schema      int                `json:"schema"`
	Version     string             `json:"version"`
}

func ReadPackfile(dirpath string) Packfile {
	packpath := filepath.Join(dirpath, "gsmc-pack.json")

	data, err := os.ReadFile(packpath)
	if err != nil {
		panic(err)
	}

	var pathfile Packfile
	err = json.Unmarshal(data, &pathfile)
	if err != nil {
		panic(err)
	}

	return pathfile
}

func WritePackfile(dirpath string, packfile Packfile) {
	packpath := filepath.Join(dirpath, "gsmc-pack.json")

	data, err := json.MarshalIndent(&packfile, "", "    ")
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(packpath, data, 0644)
	if err != nil {
		panic(err)
	}
}
