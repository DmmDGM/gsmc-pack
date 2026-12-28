package metadata

func ReadFabricModMetadata(srcpath string) (Metadata, error) {
	var metadata FabricModJSONMetadata
	if err := DecodeJSONInArchive(srcpath, "fabric.mod.json", &metadata); err == nil {
		return MapFabricModJSONMetadataToMetadata(srcpath, metadata)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadForgeModMetadata(srcpath string) (Metadata, error) {
	var metadata ModsTOMLMetadata
	if err := DecodeTOMLInArchive(srcpath, "META-INF/mods.toml", &metadata); err == nil {
		return MapModsTOMLMetadataToMetadata(srcpath, metadata)
	}

	var metadata2 MCModInfoMetadata
	if err := DecodeTOMLInArchive(srcpath, "mcmod.info", &metadata2); err == nil {
		return MapMCModInfoMetadata(srcpath, metadata2)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadModMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
		ReadNeoForgeModMetadata,
		ReadForgeModMetadata,
		ReadQuiltModMetadata,
		ReadFabricModMetadata,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadNeoForgeModMetadata(srcpath string) (Metadata, error) {
	var metadata ModsTOMLMetadata
	if err := DecodeTOMLInArchive(srcpath, "META-INF/neoforge.mods.toml", &metadata); err == nil {
		return MapModsTOMLMetadataToMetadata(srcpath, metadata)
	}

	return ReadForgeModMetadata(srcpath)
}

func ReadQuiltModMetadata(srcpath string) (Metadata, error) {
	var metadata QuiltModJSONMetadata
	if err := DecodeJSONInArchive(srcpath, "quilt.mod.json", &metadata); err == nil {
		return MapQuiltModJSONMetadataToMetadata(srcpath, metadata)
	}

	return ReadFabricModMetadata(srcpath)
}
