package metadata

func ReadDatapackMetadata(srcpath string) (Metadata, error) {
	return ReadPackMCMetaMetadata(srcpath)
}
