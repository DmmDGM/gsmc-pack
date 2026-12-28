package metadata

func ReadBukkitPluginMetadata(srcpath string) (Metadata, error) {
	var data PluginYAML
	if err := DecodeYAMLInArchive(srcpath, "plugin.yml", &data); err == nil {
		return MapPluginYAMLToMetadata(srcpath, data)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadFoliaPluginMetadata(srcpath string) (Metadata, error) {
	return ReadPaperPluginMetadata(srcpath)
}

func ReadPaperPluginMetadata(srcpath string) (Metadata, error) {
	var data PaperPluginYAML
	if err := DecodeYAMLInArchive(srcpath, "paper-plugin.yml", &data); err == nil {
		return MapPaperPluginYAMLToMetadata(srcpath, data)
	}

	return ReadBukkitPluginMetadata(srcpath)
}

func ReadPluginMetadata(srcpath string) (Metadata, error) {
	readers := []func(string) (Metadata, error){
		ReadFoliaPluginMetadata,
		ReadPurpurMetadata,
		ReadPaperPluginMetadata,
		ReadSpigotMetadata,
		ReadBukkitPluginMetadata,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadPurpurMetadata(srcpath string) (Metadata, error) {
	return ReadPaperPluginMetadata(srcpath)
}

func ReadSpigotMetadata(srcpath string) (Metadata, error) {
	return ReadBukkitPluginMetadata(srcpath)
}
