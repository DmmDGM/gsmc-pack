package gp

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Packfile0 struct {
	Schema int `json:"schema"`
}

type Packfile1 struct {
	Authors     []string           `json:"authors"`
	Description string             `json:"description"`
	Environment Environment        `json:"environment"`
	Id          string             `json:"id"`
	Name        string             `json:"name"`
	Packages    map[string]Package `json:"packages"`
	Schema      int                `json:"schema"`
	Version     string             `json:"version"`
}

const PackfileFilename string = "gsmc-pack.json"

func InitPackfile1() *Packfile1 {
	packfile1 := Packfile1{
		Authors:     []string{},
		Description: "",
		Environment: Environment{
			Loader:  DefaultLoader,
			Shader:  DefaultShader,
			Version: "26.4",
		},
		Id:       "my-pack",
		Name:     "",
		Packages: map[string]Package{},
		Schema:   1,
		Version:  "v0.0.0",
	}
	return &packfile1
}

func ReadPackfile1(dirpath string) (*Packfile1, error) {
	data, err := os.ReadFile(filepath.Join(dirpath, PackfileFilename))
	if err != nil {
		return nil, err
	}

	var packfile1 Packfile1
	err = json.Unmarshal(data, &packfile1)
	if err != nil {
		return nil, err
	}

	return &packfile1, nil
}

func ReadPackfileSchema(dirpath string) (int, error) {
	data, err := os.ReadFile(filepath.Join(dirpath, PackfileFilename))
	if err != nil {
		return 0, err
	}

	var packfile0 Packfile0
	err = json.Unmarshal(data, &packfile0)
	if err != nil {
		return 0, err
	}

	return packfile0.Schema, nil
}

func WritePackfile1(dirpath string, packfile1 *Packfile1) error {
	data, err := json.MarshalIndent(packfile1, "", "    ")
	if err != nil {
		return err
	}

	err = os.WriteFile(filepath.Join(dirpath, PackfileFilename), data, 0644)
	if err != nil {
		return err
	}

	return nil
}
