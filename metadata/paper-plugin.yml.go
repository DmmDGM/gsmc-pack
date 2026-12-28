package metadata

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type PaperPluginYAML struct {
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

// https://docs.papermc.io/paper/dev/getting-started/paper-plugins/
func MapPaperPluginYAMLToMetadata(srcpath string, data PaperPluginYAML) (Metadata, error) {
	authors := data.Authors
	authors = utility.CompactSlice(authors)
	authors = utility.NonnilSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: data.Description,
		ID:          utility.OrStrings(data.Main, "unknown"),
		Name:        utility.OrStrings(data.Name, srcpath),
		Version:     data.Version,
	}, nil
}
