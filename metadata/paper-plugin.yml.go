package metadata

import (
	"path/filepath"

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
	authors := utility.CompactSlice(data.Authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: data.Description,
		ID:          utility.OrStrings(data.Main, "n/a"),
		Name:        utility.OrStrings(data.Name, filepath.Base(srcpath)),
		Version:     data.Version,
	}, nil
}
