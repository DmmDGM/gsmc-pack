package metadata

import (
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/utility"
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
func MapPluginYAMLToMetadata(srcpath string, data PluginYAML) (Metadata, error) {
	authors := data.Authors
	if len(data.Author) > 0 {
		authors = append(authors, data.Author)
	}
	authors = utility.CompactSlice(authors)
	authors = utility.EnsureSlice(authors)

	return Metadata{
		Authors:     authors,
		Description: data.Description,
		ID:          utility.OrStrings(data.Main, "n/a"),
		Name:        utility.OrStrings(data.Name, filepath.Base(srcpath)),
		Version:     data.Version,
	}, nil
}
