package metadata

import (
	"fmt"
	"path/filepath"
)

type PackMCMeta struct {
	Pack struct {
		Description string `json:"description"`
	} `json:"pack"`
}

// https://minecraft.wiki/w/Pack.mcmeta
func MapPackMCMetaToMetadata(srcpath string, data PackMCMeta) (Metadata, error) {
	return Metadata{
		Authors:     []string{},
		Description: data.Pack.Description,
		ID:          "n/a",
		Name:        filepath.Base(srcpath),
		Version:     "v0.0.0",
	}, nil
}

func ReadPackMCMetaMetadata(srcpath string) (Metadata, error) {
	var data PackMCMeta
	if err := DecodeJSONInArchive(srcpath, "pack.mcmeta", &data); err == nil {
		return MapPackMCMetaToMetadata(srcpath, data)
	} else {
		fmt.Println(err)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}
