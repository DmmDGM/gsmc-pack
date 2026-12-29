package metadata

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type FabricModJSON struct {
	Authors     []any  `json:"authors"`
	Description string `json:"description"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

// https://wiki.fabricmc.net/documentation:fabric_mod_json
func MapFabricModJSONToMetadata(srcpath string, data FabricModJSON) (Metadata, error) {
	var authors []string
	for _, author := range data.Authors {
		switch value := author.(type) {
		case string:
			authors = append(authors, value)
		case map[string]any:
			authors = append(authors, value["name"].(string))
		}
	}
	authors = utility.CompactSlice(authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: data.Description,
		ID:          utility.OrStrings(data.ID, data.Name, "n/a"),
		Name:        utility.OrStrings(data.Name, filepath.Base(srcpath)),
		Version:     data.Version,
	}, nil
}
