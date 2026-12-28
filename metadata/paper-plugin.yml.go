package metadata

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type PaperPluginYAMLMetadata struct {
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

// https://docs.papermc.io/paper/dev/getting-started/paper-plugins/
func MapPaperPluginYAMLMetadataToMetadata(srcpath string, metadata PaperPluginYAMLMetadata) (Metadata, error) {
	authors := metadata.Authors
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
