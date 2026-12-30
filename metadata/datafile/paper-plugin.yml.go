package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

type PaperPluginYAML struct {
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

// https://docs.papermc.io/paper/dev/getting-started/paper-plugins/
func (data PaperPluginYAML) Metadata() (metadata.Metadata, error) {
	return metadata.Metadata{
		Authors:     xslices.Ensure(data.Authors),
		Description: data.Description,
		ID:          data.Main,
		Name:        data.Name,
		Version:     data.Version,
	}, nil
}
