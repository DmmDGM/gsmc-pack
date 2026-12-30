package reader

import (
	"github.com/dmmdgm/gsmc-pack/metadata/datafile"
	"github.com/dmmdgm/gsmc-pack/metadata/decoder"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
)

var PluginMetadataReader PolyReader = []Reader{
	FoliaPluginMetadataReader,
	PurpurMetadataReader,
	PaperPluginMetadataReader,
	SpigotMetadataReader,
	BukkitPluginMetadataReader,
}

var BukkitPluginMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var pluginYAML datafile.PluginYAML
	if err := decoder.YAML.Decode(srcpath, "plugin.yml", &pluginYAML); err == nil {
		return pluginYAML.Metadata()
	}

	return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
}

var FoliaPluginMetadataReader MonoReader = PaperPluginMetadataReader

var PaperPluginMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var paperPluginYAML datafile.PaperPluginYAML
	if err := decoder.YAML.Decode(srcpath, "paper-plugin.yml", &paperPluginYAML); err == nil {
		return paperPluginYAML.Metadata()
	}

	return BukkitPluginMetadataReader.Read(srcpath)
}

var PurpurMetadataReader MonoReader = PaperPluginMetadataReader

var SpigotMetadataReader MonoReader = BukkitPluginMetadataReader
