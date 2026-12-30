package datafile

import (
	"maps"
	"slices"

	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

type QuiltModJSON struct {
	QuiltLoader struct {
		ID       string `json:"id"`
		Metadata struct {
			Contributors map[string]any `json:"contributors"`
			Description  string         `json:"description"`
			Name         string         `json:"name"`
		} `json:"metadata"`
		Version string `json:"version"`
	} `json:"quilt_loader"`
}

// https://github.com/QuiltMC/rfcs
func (data QuiltModJSON) Metadata() (metadata.Metadata, error) {
	return metadata.Metadata{
		Authors:     xslices.Ensure(slices.Collect(maps.Keys(data.QuiltLoader.Metadata.Contributors))),
		Description: data.QuiltLoader.Metadata.Description,
		ID:          data.QuiltLoader.ID,
		Name:        data.QuiltLoader.Metadata.Name,
		Version:     data.QuiltLoader.Version,
	}, nil
}
