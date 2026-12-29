package metadata

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/utility"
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
func MapModsTOMLToMetadata(srcpath string, data ModsTOML) (Metadata, error) {
	if len(data.Mods) == 0 {
		return NewUnknownMetadata(srcpath), &BadMetadataError{}
	}
	mod := data.Mods[0]

	var authors []string
	if len(mod.Authors) > 0 {
		authors = append(authors, mod.Authors)
	}
	authors = utility.CompactSlice(authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: mod.Description,
		ID:          utility.OrStrings(mod.ModID, "n/a"),
		Name:        utility.OrStrings(mod.DisplayName, mod.ModID, filepath.Base(srcpath)),
		Version:     mod.Version,
	}, nil
}
