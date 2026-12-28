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

const (
	DefaultPackfileFilename string = "gsmc-pack.json"
)

func JoinPackfilepath(mcdir string, packfilename string) string {
	if filepath.IsAbs(packfilename) {
		return packfilename
	}

	return filepath.Join(mcdir, packfilename)
}

func NewPackfile() Packfile {
	return Packfile{
		Authors:     []string{},
		Description: "",
		Environment: NewMonoEnvironment(),
		ID:          "packfile",
		Name:        "",
		Packages:    map[string]Package{},
		Version:     "v0.0.0",
	}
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

func MarshalPackfile(packfile Packfile) ([]byte, error) {
	return json.MarshalIndent(packfile, "", "    ")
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
