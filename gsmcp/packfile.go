package gsmcp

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

const (
	DefaultPackfileFilename string = "gsmc-pack.json"
)

func InitPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: MonoEnvironment{
			Loader:  VanillaLoader,
			Shader:  VanillaShader,
			Version: "26.4",
		},
		ID:       "my-pack",
		Name:     "",
		Packages: map[string]Package{},
		Version:  "v0.0.0",
	}
}

func MarshalPackfile(packfile Packfile) ([]byte, error) {
	return json.MarshalIndent(packfile, "", "    ")
}

func ReadPackfile(srcpath string) (*Packfile, error) {
	data, err := os.ReadFile(srcpath)
	if err != nil {
		return nil, err
	}

	var packfile Packfile
	err = UnmarshalPackfile(data, &packfile)
	return &packfile, err
}

func ReinitPackfile(packfile Packfile) Packfile {
	// no-op as of right now :333333 (yuh hi this is human written)
	// could be used in the future for backwards-compatibility tho
	return packfile
}

func UnmarshalPackfile(data []byte, packfile *Packfile) error {
	return json.Unmarshal(data, packfile)
}

func WritePackfile(destpath string, packfile Packfile) error {
	data, err := MarshalPackfile(packfile)
	if err != nil {
		return err
	}

	return os.WriteFile(destpath, data, 0644)
}
