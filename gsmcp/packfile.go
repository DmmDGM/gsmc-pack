package gsmcp

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	PackfileFilename     string = "gsmc-pack.json"
	PackfileSchemaLatest int    = 1
)

func InitPackfileLatest() *Packfile1 {
	return InitPackfile1()
}

func IsPackfileLatest(dirpath string) (bool, error) {
	schema, err := ReadPackfileSchema(dirpath)
	if err != nil {
		return false, err
	}

	return schema == PackfileSchemaLatest, nil
}

func MarshalPathfileLatest(packfile *Packfile1) ([]byte, error) {
	return MarshalPathfile1(packfile)
}

func ReadPackfileLatest(dirpath string) (*Packfile1, error) {
	schema, err := ReadPackfileSchema(dirpath)
	if err != nil {
		return nil, err
	}

	var packfile1 *Packfile1
	switch schema {
	case 1:
		packfile1, err = ReadPackfile1(dirpath)
		if err != nil {
			return nil, err
		}
	}

	// upgrade logic here

	return packfile1, nil
}

func ReadPackfileSchema(dirpath string) (int, error) {
	srcpath := filepath.Join(dirpath, PackfileFilename)
	data, err := os.ReadFile(srcpath)
	if err != nil {
		return 0, err
	}

	var packfile struct {
		Schema int `json:"schema"`
	}
	err = json.Unmarshal(data, &packfile)
	if err != nil {
		return 0, err
	}

	return packfile.Schema, nil
}

func UnmarshalPackfileLatest(data []byte) (*Packfile1, error) {
	return UnmarshalPackfile1(data)
}

func WritePackfileLatest(dirpath string, packfile *Packfile1) error {
	return WritePackfile1(dirpath, packfile)
}

// Packfile1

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

func MarshalPathfile1(packfile1 *Packfile1) ([]byte, error) {
	data, err := json.MarshalIndent(packfile1, "", "    ")
	if err != nil {
		return nil, err
	}

	return data, nil
}

func ReadPackfile1(dirpath string) (*Packfile1, error) {
	srcpath := filepath.Join(dirpath, PackfileFilename)
	data, err := os.ReadFile(srcpath)
	if err != nil {
		return nil, err
	}

	return UnmarshalPackfile1(data)
}

func UnmarshalPackfile1(data []byte) (*Packfile1, error) {
	var packfile1 Packfile1
	err := json.Unmarshal(data, &packfile1)
	if err != nil {
		return nil, err
	}

	return &packfile1, nil
}

func WritePackfile1(dirpath string, packfile1 *Packfile1) error {
	data, err := MarshalPathfile1(packfile1)
	if err != nil {
		return err
	}

	destpath := filepath.Join(dirpath, PackfileFilename)
	err = os.WriteFile(destpath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
