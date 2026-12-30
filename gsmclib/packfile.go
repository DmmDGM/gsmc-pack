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

func JoinPackfilepath(mcdir, pathfilepath string) string {
	if filepath.IsAbs(pathfilepath) {
		return pathfilepath
	}

	return filepath.Join(mcdir, pathfilepath)
}

func MarshalPackfile(packfile Packfile) ([]byte, error) {
	return json.MarshalIndent(packfile, "", "    ")
}

func NewPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: NewMonoEnvironment(),
		ID:          "",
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
		ID:          "",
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
	packfile = packfile.WithoutUnknownEnvironment()
	packfile = packfile.WithoutUnknownPackages()
	return packfile
}

func (packfile Packfile) WithoutUnknownEnvironment() Packfile {
	packfile.Environment = packfile.Environment.WithoutUnknown()
	return packfile
}

func (packfile Packfile) WithoutUnknownPackages() Packfile {
	for hash, pkg := range packfile.Packages {
		packfile.Packages[hash] = pkg.WithoutUnknown()
	}
	return packfile
}
