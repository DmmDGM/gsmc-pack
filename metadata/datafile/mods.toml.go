package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

type ModsTOML struct {
	Mods []struct {
		Authors     string `toml:"authors"`
		Description string `toml:"description"`
		DisplayName string `toml:"displayName"`
		ModID       string `toml:"modId"`
		Version     string `toml:"version"`
	} `toml:"mods"`
}

// https://docs.minecraftforge.net/en/latest/gettingstarted/modfiles/
func (data ModsTOML) Metadata() (metadata.Metadata, error) {
	if len(data.Mods) == 0 {
		return metadata.Metadata{}, &metadata.BadMetadataError{}
	}
	subdata := data.Mods[0]

	var authors []string
	if subdata.Authors != "" {
		authors = []string{subdata.Authors}
	}

	return metadata.Metadata{
		Authors:     authors,
		Description: subdata.Description,
		ID:          subdata.ModID,
		Name:        xstrings.Or(subdata.DisplayName, subdata.ModID),
		Version:     subdata.Version,
	}, nil
}
