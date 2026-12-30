package datafile

import (
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
)

type PluginYAML struct {
	Author      string   `yaml:"author"`
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

// https://bukkit.fandom.com/wiki/Plugin_YAML
func (data PluginYAML) Metadata() (metadata.Metadata, error) {
	authors := data.Authors
	if len(data.Author) > 0 {
		authors = append(authors, data.Author)
	}

	return metadata.Metadata{
		Authors:     xslices.Ensure(authors),
		Description: data.Description,
		ID:          data.Main,
		Name:        data.Name,
		Version:     data.Version,
	}, nil
}
