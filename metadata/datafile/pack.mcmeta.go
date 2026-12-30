package datafile

import "github.com/dmmdgm/gsmc-pack/metadata/metadata"

type PackMCMeta struct {
	Pack struct {
		Description string `json:"description"`
	} `json:"pack"`
}

// https://minecraft.wiki/w/Pack.mcmeta
func (data PackMCMeta) Metadata() (metadata.Metadata, error) {
	return metadata.Metadata{
		Authors:     []string{},
		Description: data.Pack.Description,
		ID:          "",
		Name:        "",
		Version:     "",
	}, nil
}
