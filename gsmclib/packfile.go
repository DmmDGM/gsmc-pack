package gsmclib

import (
	"encoding/json"
	"os"

	"github.com/dmmdgm/gsmc-pack/utility"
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

func MarshalPackfile(packfile Packfile) ([]byte, error) {
	return json.MarshalIndent(packfile, "", utility.Indent(1))
}

func NewPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: NewMonoEnvironment(),
		ID:          "n/a",
		Name:        "",
		Packages:    map[string]Package{},
		Version:     "",
	}
}

func NewUnknownPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: NewUnknownMonoEnvironment(),
		ID:          "unknown",
		Name:        "",
		Packages:    map[string]Package{},
		Version:     "",
	}
}

func ReadPackfile(packfilepath string) (Packfile, error) {
	data, err := os.ReadFile(packfilepath)
	if err != nil {
		return NewUnknownPackfile(), err
	}

	return UnmarshalPackfile(data)
}

func UnmarshalPackfile(data []byte) (Packfile, error) {
	packfile := NewUnknownPackfile()
	return packfile, json.Unmarshal(data, &packfile)
}

func WritePackfile(packfilepath string, packfile Packfile) error {
	data, err := MarshalPackfile(packfile)
	if err != nil {
		return err
	}

	return os.WriteFile(packfilepath, data, 0644)
}

func (packfile Packfile) WithoutUnknown() Packfile {
	packfile.Environment = packfile.Environment.WithoutUnknown()

	for hash, pkg := range packfile.Packages {
		packfile.Packages[hash] = pkg.WithoutUnknown()
	}

	return packfile
}
