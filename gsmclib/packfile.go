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

const (
	DefaultPackfileFilename string = "gsmc-pack.json"
)

func InitPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: InitMonoEnvironment(),
		ID:          "packfile",
		Name:        "",
		Packages:    map[string]Package{},
		Version:     "v0.0.0",
	}
}

func MarshalPackfile(packfile Packfile) ([]byte, error) {
	return json.MarshalIndent(packfile, "", "    ")
}

func NewUnknownPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: NewUnknownMonoEnvironment(),
		ID:          "packfile",
		Name:        "",
		Packages:    map[string]Package{},
		Version:     "v0.0.0",
	}
}

func ReadPackfile(packfilepath string) (Packfile, error) {
	data, err := os.ReadFile(packfilepath)
	if err != nil {
		return NewUnknownPackfile(), err
	}

	return UnmarshalPackfile(data)
}

func ReinitPackfile(packfile Packfile) Packfile {
	packfile.Environment = ReinitMonoEnvironment(packfile.Environment)

	for hash, pkg := range packfile.Packages {
		packfile.Packages[hash] = ReinitPackage(pkg)
	}

	return packfile
}

func UnmarshalPackfile(data []byte) (Packfile, error) {
	var packfile Packfile
	err := json.Unmarshal(data, &packfile)
	return packfile, err
}

func WritePackfile(packfilepath string, packfile Packfile) error {
	data, err := MarshalPackfile(packfile)
	if err != nil {
		return err
	}

	return os.WriteFile(packfilepath, data, 0644)
}
