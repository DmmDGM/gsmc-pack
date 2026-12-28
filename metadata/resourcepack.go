package metadata

func ReadResourcepackMetadata(srcpath string) (Metadata, error) {
	return ReadPackMCMetaMetadata(srcpath)
}
