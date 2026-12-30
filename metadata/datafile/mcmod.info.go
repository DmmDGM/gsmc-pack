package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

type MCModInfo []struct {
	AuthorList  []string `json:"authorList"`
	Description string   `json:"description"`
	Name        string   `json:"name"`
	ModID       string   `json:"modid"`
	Version     string   `json:"version"`
}

// https://docs.minecraftforge.net/en/1.13.x/gettingstarted/structuring/
func (data MCModInfo) Metadata() (metadata.Metadata, error) {
	if len(data) == 0 {
		return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
	}
	mod := data[0]

	return metadata.Metadata{
		Authors:     xslices.Ensure(mod.AuthorList),
		Description: mod.Description,
		ID:          mod.ModID,
		Name:        mod.Name,
		Version:     mod.Version,
	}, nil
}
