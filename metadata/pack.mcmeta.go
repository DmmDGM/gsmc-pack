package metadata

type PackMCMetaMetadata struct {
	Pack struct {
		Description string `json:"description"`
	} `json:"pack"`
}

// https://minecraft.wiki/w/Pack.mcmeta
func MapPackMCMetaMetadataToMetadata(metadata PackMCMetaMetadata, srcpath string) (Metadata, error) {
	return Metadata{
		Authors:     []string{},
		Description: metadata.Pack.Description,
		ID:          "unknown",
		Name:        srcpath,
		Version:     "",
	}, nil
}

func ReadPackMCMetaMetadata(srcpath string) (Metadata, error) {
	var metadata PackMCMetaMetadata
	if err := DecodeJSONInArchive(srcpath, "pack.mcmeta", &metadata); err == nil {
		return MapPackMCMetaMetadataToMetadata(metadata, srcpath)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}
