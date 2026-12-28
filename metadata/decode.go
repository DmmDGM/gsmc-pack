package metadata

import (
	"archive/zip"
	"encoding/json"

	"github.com/BurntSushi/toml"
	"github.com/go-yaml/yaml"
)

func DecodeJSONInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewDecoder(file).Decode(data)
}

func DecodeTOMLInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = toml.NewDecoder(file).Decode(data)
	return err
}

func DecodeYAMLInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	return yaml.NewDecoder(file).Decode(data)
}
