package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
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
		return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
	}
	mod := data.Mods[0]

	var authors []string
	if len(mod.Authors) > 0 {
		authors = append(authors, mod.Authors)
	}

	return metadata.Metadata{
		Authors:     xslices.Ensure(authors),
		Description: mod.Description,
		ID:          mod.ModID,
		Name:        xstrings.Or(mod.DisplayName, mod.ModID),
		Version:     mod.Version,
	}, nil
}
