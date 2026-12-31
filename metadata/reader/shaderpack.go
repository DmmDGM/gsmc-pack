package reader

import "github.com/dmmdgm/gsmc-pack/metadata/metadata"

var ShaderpackMetadataReader PolyReader = []Reader{
	IrisShaderpackReader,
	OptifineShaderpackReader,
}

var IrisShaderpackReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	return metadata.Metadata{}, nil
}

var OptifineShaderpackReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	return metadata.Metadata{}, nil
}
