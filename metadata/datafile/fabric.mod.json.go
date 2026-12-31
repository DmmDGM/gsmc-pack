package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

type FabricModJSON struct {
	Authors     []any  `json:"authors"`
	Description string `json:"description"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

// https://wiki.fabricmc.net/documentation:fabric_mod_json
func (data FabricModJSON) Metadata() (metadata.Metadata, error) {
	authors := make([]string, 0, len(data.Authors))
	for _, author := range data.Authors {
		switch value := author.(type) {
		case string:
			authors = append(authors, value)
		case map[string]any:
			authors = append(authors, value["name"].(string))
		}
	}

	return metadata.Metadata{
		Authors:     authors,
		Description: data.Description,
		ID:          xstrings.Or(data.ID, data.Name),
		Name:        data.Name,
		Version:     data.Version,
	}, nil
}
