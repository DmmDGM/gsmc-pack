package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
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
		return metadata.Metadata{}, &metadata.BadMetadataError{}
	}
	subdata := data[0]

	return metadata.Metadata{
		Authors:     subdata.AuthorList,
		Description: subdata.Description,
		ID:          subdata.ModID,
		Name:        subdata.Name,
		Version:     subdata.Version,
	}, nil
}
