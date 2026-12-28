package metadata

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type PluginYAMLMetadata struct {
	Author      string   `yaml:"author"`
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

// https://bukkit.fandom.com/wiki/Plugin_YAML
func MapPluginYAMLMetadataToMetadata(srcpath string, metadata PluginYAMLMetadata) (Metadata, error) {
	authors := metadata.Authors
	if len(metadata.Author) > 0 {
		authors = append(authors, metadata.Author)
	}
	authors = utility.CompactSlice(authors)
	authors = utility.NonnilSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: metadata.Description,
		ID:          utility.OrStrings(metadata.Main, "unknown"),
		Name:        utility.OrStrings(metadata.Name, srcpath),
		Version:     metadata.Version,
	}, nil
}
