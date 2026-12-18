package gsmcp

import (
	"encoding/json"
	"os"
)

type Packfile1 struct {
	Authors     []string           `json:"authors"`
	Description string             `json:"description"`
	Environment Environment        `json:"environment"`
	ID          string             `json:"id"`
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
		ID:       "my-pack",
		Name:     "",
		Packages: map[string]Package{},
		Schema:   1,
		Version:  "v0.0.0",
	}
	return &packfile1
}

func MarshalPackfile1(packfile1 *Packfile1) ([]byte, error) {
	data, err := json.MarshalIndent(packfile1, "", "    ")
	if err != nil {
		return nil, err
	}

	return data, nil
}

func ReadPackfile1(srcpath string) (*Packfile1, error) {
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

func WritePackfile1(destpath string, packfile1 *Packfile1) error {
	data, err := MarshalPackfile1(packfile1)
	if err != nil {
		return err
	}

	err = os.WriteFile(destpath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
