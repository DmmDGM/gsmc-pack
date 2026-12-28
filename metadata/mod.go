package metadata

func ReadFabricModMetadata(srcpath string) (Metadata, error) {
	var data FabricModJSON
	if err := DecodeJSONInArchive(srcpath, "fabric.mod.json", &data); err == nil {
		return MapFabricModJSONToMetadata(srcpath, data)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadForgeModMetadata(srcpath string) (Metadata, error) {
	var data ModsTOML
	if err := DecodeTOMLInArchive(srcpath, "META-INF/mods.toml", &data); err == nil {
		return MapModsTOMLToMetadata(srcpath, data)
	}

	var data2 MCModInfo
	if err := DecodeJSONInArchive(srcpath, "mcmod.info", &data2); err == nil {
		return MapMCModInfoToMetadata(srcpath, data2)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}

func ReadModMetadata(srcpath string) (Metadata, error) {
	readers := []func(string) (Metadata, error){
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
	var data ModsTOML
	if err := DecodeTOMLInArchive(srcpath, "META-INF/neoforge.mods.toml", &data); err == nil {
		return MapModsTOMLToMetadata(srcpath, data)
	}

	return ReadForgeModMetadata(srcpath)
}

func ReadQuiltModMetadata(srcpath string) (Metadata, error) {
	var data QuiltModJSON
	if err := DecodeJSONInArchive(srcpath, "quilt.mod.json", &data); err == nil {
		return MapQuiltModJSONToMetadata(srcpath, data)
	}

	return ReadFabricModMetadata(srcpath)
}
