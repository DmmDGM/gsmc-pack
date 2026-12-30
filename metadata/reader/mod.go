package reader

import (
	"github.com/dmmdgm/gsmc-pack/metadata/datafile"
	"github.com/dmmdgm/gsmc-pack/metadata/decoder"
	"github.com/dmmdgm/gsmc-pack/metadata/metadata"
)

var ModMetadataReader PolyReader = []Reader{
	QuiltModMetadataReader,
	FabricModMetadataReader,
	NeoForgeModMetadataReader,
	ForgeModMetadataReader,
}

var FabricModMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var fabricModJSON datafile.FabricModJSON
	if err := decoder.JSON.Decode(srcpath, "fabric.mod.json", &fabricModJSON); err == nil {
		return fabricModJSON.Metadata()
	}

	return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
}

var ForgeModMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var modsTOML datafile.ModsTOML
	if err := decoder.TOML.Decode(srcpath, "META-INF/mods.toml", &modsTOML); err == nil {
		return modsTOML.Metadata()
	}

	var mcmodInfo datafile.MCModInfo
	if err := decoder.JSON.Decode(srcpath, "mcmod.info", &mcmodInfo); err == nil {
		return mcmodInfo.Metadata()
	}

	return metadata.NewUnknownMetadata(), &metadata.BadMetadataError{}
}

var NeoForgeModMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var modsTOML datafile.ModsTOML
	if err := decoder.TOML.Decode(srcpath, "META-INF/neoforge.mods.toml", &modsTOML); err == nil {
		return modsTOML.Metadata()
	}

	return ForgeModMetadataReader.Read(srcpath)
}

var QuiltModMetadataReader MonoReader = func(srcpath string) (metadata.Metadata, error) {
	var quiltModJSON datafile.QuiltModJSON
	if err := decoder.JSON.Decode(srcpath, "quilt.mod.json", &quiltModJSON); err == nil {
		return quiltModJSON.Metadata()
	}

	return FabricModMetadataReader.Read(srcpath)
}
