package metadata

type PackMCMeta struct {
	Pack struct {
		Description string `json:"description"`
	} `json:"pack"`
}

// https://minecraft.wiki/w/Pack.mcmeta
func MapPackMCMetaToMetadata(srcpath string, data PackMCMeta) (Metadata, error) {
	return Metadata{
		Authors:     []string{},
		Description: data.Pack.Description,
		ID:          "unknown",
		Name:        srcpath,
		Version:     "",
	}, nil
}

func ReadPackMCMetaMetadata(srcpath string) (Metadata, error) {
	var data PackMCMeta
	if err := DecodeJSONInArchive(srcpath, "pack.mcmeta", &data); err == nil {
		return MapPackMCMetaToMetadata(srcpath, data)
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}
