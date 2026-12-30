package reader

import "github.com/dmmdgm/gsmc-pack/metadata/metadata"

type Reader interface {
	Read(string) (metadata.Metadata, error)
}

type MonoReader func(string) (metadata.Metadata, error)

type PolyReader []Reader

var MetadataReader PolyReader = []Reader{
	ModMetadataReader,
	PluginMetadataReader,
	ShaderpackMetadataReader,
	DatapackMetadataReader,
	ResourcepackMetadataReader,
}

func (monoreader MonoReader) Read(srcpath string) (metadata.Metadata, error) {
	return monoreader(srcpath)
}

func (polyreader PolyReader) Read(srcpath string) (metadata.Metadata, error) {
	for _, reader := range polyreader {
		if metadata, err := reader.Read(srcpath); err == nil {
			return metadata, nil
		}
	}

	return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
}
