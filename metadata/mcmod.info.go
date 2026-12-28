package metadata

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type MCModInfoMetadata []struct {
	AuthorList  []string `json:"authorList"`
	Description string   `json:"description"`
	Name        string   `json:"name"`
	ModID       string   `json:"modid"`
	Version     string   `json:"version"`
}

// https://docs.minecraftforge.net/en/1.13.x/gettingstarted/structuring/
func MapMCModInfoMetadata(srcpath string, metadata MCModInfoMetadata) (Metadata, error) {
	if len(metadata) == 0 {
		return NewUnknownMetadata(srcpath), &BadMetadataError{}
	}
	mod := metadata[0]

	authors := mod.AuthorList
	authors = utility.CompactSlice(authors)
	authors = utility.NonnilSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: mod.Description,
		ID:          utility.OrStrings(mod.ModID, "unknown"),
		Name:        utility.OrStrings(mod.Name, srcpath),
		Version:     mod.Version,
	}, nil
}
