package gsmcp

import (
	"encoding/json"
	"os"
)

const (
	DefaultPackfileFilename string = "gsmc-pack.json"
	LatestPackfileSchema    int    = 1
)

func InitPackfile() *Packfile1 {
	return InitPackfile1()
}

func MarshalPackfile(packfile *Packfile1) ([]byte, error) {
	return MarshalPackfile1(packfile)
}

func ReadPackfile(srcpath string) (*Packfile1, error) {
	schema, err := ReadPackfileSchema(srcpath)
	if err != nil {
		return nil, err
	}

	var packfile1 *Packfile1
	switch schema {
	case 1:
		packfile1, err = ReadPackfile1(srcpath)
		if err != nil {
			return nil, err
		}
	}

	// upgrade logic here

	return packfile1, nil
}

func ReadPackfileSchema(srcpath string) (int, error) {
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

func UnmarshalPackfile(data []byte) (*Packfile1, error) {
	return UnmarshalPackfile1(data)
}

func WritePackfile(destpath string, packfile *Packfile1) error {
	return WritePackfile1(destpath, packfile)
}
