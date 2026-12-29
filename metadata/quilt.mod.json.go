package metadata

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/dmmdgm/gsmc-pack/utility"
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
func MapQuiltModJSONToMetadata(srcpath string, data QuiltModJSON) (Metadata, error) {
	authors := slices.Collect(maps.Keys(data.QuiltLoader.Metadata.Contributors))
	authors = utility.CompactSlice(authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: data.QuiltLoader.Metadata.Description,
		ID:          utility.OrStrings(data.QuiltLoader.ID, "n/a"),
		Name:        utility.OrStrings(data.QuiltLoader.Metadata.Name, filepath.Base(srcpath)),
		Version:     data.QuiltLoader.Version,
	}, nil
}
