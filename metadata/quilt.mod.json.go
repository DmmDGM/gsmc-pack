package metadata

import (
	"maps"
	"slices"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type QuiltModJSONMetadata struct {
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
func MapQuiltModJSONMetadataToMetadata(srcpath string, metadata QuiltModJSONMetadata) (Metadata, error) {
	authors := slices.Collect(maps.Keys(metadata.QuiltLoader.Metadata.Contributors))
	authors = utility.CompactSlice(authors)
	authors = utility.NonnilSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: metadata.QuiltLoader.Metadata.Description,
		ID:          utility.OrStrings(metadata.QuiltLoader.ID, "unknown"),
		Name:        utility.OrStrings(metadata.QuiltLoader.Metadata.Name, srcpath),
		Version:     metadata.QuiltLoader.Version,
	}, nil
}
