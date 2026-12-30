package reader

import (
	"github.com/dmmdgm/gsmc-pack/metadata/datafile"
	"github.com/dmmdgm/gsmc-pack/metadata/decoder"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
)

var ResourcepackMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var packmcMeta datafile.PackMCMeta
	if err := decoder.JSON.Decode(srcpath, "pack.mcmeta", &packmcMeta); err == nil {
		return packmcMeta.Metadata()
	}

	return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
}
