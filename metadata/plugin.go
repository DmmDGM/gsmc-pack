package metadata

func ReadBukkitPluginMetadata(srcpath string) (Metadata, error) {
	var metadata PluginYAMLMetadata
	if err := DecodeYAMLInArchive(srcpath, "plugin.yml", &metadata); err == nil {
		return MapPluginYAMLMetadataToMetadata(srcpath, metadata)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadFoliaPluginMetadata(srcpath string) (Metadata, error) {
	return ReadPaperPluginMetadata(srcpath)
}

func ReadPaperPluginMetadata(srcpath string) (Metadata, error) {
	var metadata PaperPluginYAMLMetadata
	if err := DecodeYAMLInArchive(srcpath, "paper-plugin.yml", &metadata); err == nil {
		return MapPaperPluginYAMLMetadataToMetadata(srcpath, metadata)
	}

	return ReadBukkitPluginMetadata(srcpath)
}

func ReadPluginMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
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
