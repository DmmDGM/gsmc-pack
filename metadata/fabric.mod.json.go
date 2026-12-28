package metadata

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type FabricModJSONMetadata struct {
	Authors     []any  `json:"authors"`
	Description string `json:"description"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

// https://wiki.fabricmc.net/documentation:fabric_mod_json
func MapFabricModJSONMetadataToMetadata(srcpath string, metadata FabricModJSONMetadata) (Metadata, error) {
	var authors []string
	for _, author := range metadata.Authors {
		switch value := author.(type) {
		case string:
			authors = append(authors, value)
		case map[string]any:
			authors = append(authors, value["name"].(string))
		}
	}

	authors = utility.CompactSlice(authors)
	authors = utility.NonnilSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: metadata.Description,
		ID:          utility.OrStrings(metadata.ID, metadata.Name, "unknown"),
		Name:        utility.OrStrings(metadata.Name, srcpath),
		Version:     metadata.Version,
	}, nil
}
