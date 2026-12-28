package metadata

func ReadIrisShaderpack(srcpath string) (Metadata, error) {
	return NewUnknownMetadata(srcpath), nil
}

func ReadOptifineShaderpack(srcpath string) (Metadata, error) {
	return NewUnknownMetadata(srcpath), nil
}

func ReadShaderpackMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
		ReadIrisShaderpack,
		ReadOptifineShaderpack,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}
