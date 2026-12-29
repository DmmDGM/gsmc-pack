package metadata

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/utility"
)

type MCModInfo []struct {
	AuthorList  []string `json:"authorList"`
	Description string   `json:"description"`
	Name        string   `json:"name"`
	ModID       string   `json:"modid"`
	Version     string   `json:"version"`
}

// https://docs.minecraftforge.net/en/1.13.x/gettingstarted/structuring/
func MapMCModInfoToMetadata(srcpath string, data MCModInfo) (Metadata, error) {
	if len(data) == 0 {
		return NewUnknownMetadata(srcpath), &BadMetadataError{}
	}
	mod := data[0]

	authors := mod.AuthorList
	authors = utility.CompactSlice(authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: mod.Description,
		ID:          utility.OrStrings(mod.ModID, "n/a"),
		Name:        utility.OrStrings(mod.Name, filepath.Base(srcpath)),
		Version:     mod.Version,
	}, nil
}
