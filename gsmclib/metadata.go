package gsmclib

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/BurntSushi/toml"
	"github.com/go-yaml/yaml"
)

type FabricModJSONMetadata struct {
	Authors     []any  `json:"authors"`
	Description string `json:"description"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

type MCModInfoMetadata []struct {
	AuthorList  []string `json:"authorList"`
	Description string   `json:"description"`
	Name        string   `json:"name"`
	ModID       string   `json:"modid"`
	Version     string   `json:"version"`
}

type Metadata struct {
	Authors     []string `json:"authors"`
	Description string   `json:"description"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
}

type ModsTOMLMetadata struct {
	Mods []struct {
		Authors     string `toml:"authors"`
		Description string `toml:"description"`
		DisplayName string `toml:"displayName"`
		ModID       string `toml:"modId"`
		Version     string `toml:"version"`
	} `toml:"mods"`
}

type PackMCMetaMetadata struct {
	Pack struct {
		Description string `json:"description"`
	} `json:"pack"`
}

type PaperPluginYAMLMetadata struct {
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

type PluginYAMLMetadata struct {
	Author      string   `yaml:"author"`
	Authors     []string `yaml:"authors"`
	Description string   `yaml:"description"`
	Main        string   `yaml:"main"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
}

type QuiltModJSONMetadata struct {
	QuiltLoader struct {
		ID       string `json:"id"`
		Metadata struct {
			Contributors map[string]any `json:"contributors"`
			Description  string         `json:"description"`
			Name         string         `json:"name"`
		} `json:"metadata"`
		Version string `json:"version"`
	} `json:"quilt_loader"`
}

func DecodeJSONInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewDecoder(file).Decode(data)
}

func DecodeTOMLInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = toml.NewDecoder(file).Decode(data)
	return err
}

func DecodeYAMLInArchive(srcpath string, subpath string, data any) error {
	archive, err := zip.OpenReader(srcpath)
	if err != nil {
		return err
	}
	defer archive.Close()

	file, err := archive.Open(subpath)
	if err != nil {
		return err
	}
	defer file.Close()

	return yaml.NewDecoder(file).Decode(data)
}

// https://wiki.fabricmc.net/documentation:fabric_mod_json
func MapFabricModJSONMetadataToMetadata(srcpath string, metadata FabricModJSONMetadata) (Metadata, error) {
	var authors []string
	for _, author := range metadata.Authors {
		switch value := author.(type) {
		case string:
			authors = append(authors, value)
		case map[string]any:
			authors = append(authors, value["name"].(string))
		}
	}

	slices.Sort(authors)
	authors = slices.Compact(authors)

	if len(authors) == 0 {
		authors = []string{}
	}

	id := metadata.ID
	if len(id) == 0 {
		id = metadata.Name
	}
	if len(id) == 0 {
		id = "unknown"
	}

	name := metadata.Name
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: metadata.Description,
		ID:          id,
		Name:        name,
		Version:     metadata.Version,
	}, nil
}

// https://docs.minecraftforge.net/en/1.13.x/gettingstarted/structuring/
func MapMCModInfoMetadata(srcpath string, metadata MCModInfoMetadata) (Metadata, error) {
	if len(metadata) == 0 {
		return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
	}

	mod := metadata[0]

	authors := mod.AuthorList

	slices.Sort(authors)
	authors = slices.Compact(authors)

	if len(authors) == 0 {
		authors = []string{}
	}

	id := mod.ModID
	if len(id) == 0 {
		id = "unknown"
	}

	name := mod.Name
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: mod.Description,
		ID:          id,
		Name:        name,
		Version:     mod.Version,
	}, nil
}

// https://docs.minecraftforge.net/en/latest/gettingstarted/modfiles/
func MapModsTOMLMetadataToMetadata(srcpath string, metadata ModsTOMLMetadata) (Metadata, error) {
	if len(metadata.Mods) == 0 {
		return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
	}

	mod := metadata.Mods[0]

	authors := []string{}
	if len(mod.Authors) > 0 {
		authors = []string{mod.Authors}
	}

	id := mod.ModID
	if len(id) == 0 {
		id = "unknown"
	}

	name := mod.DisplayName
	if len(name) == 0 {
		name = mod.ModID
	}
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: mod.Description,
		ID:          id,
		Name:        name,
		Version:     mod.Version,
	}, nil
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

// https://docs.papermc.io/paper/dev/getting-started/paper-plugins/
func MapPaperPluginYAMLMetadataToMetadata(srcpath string, metadata PaperPluginYAMLMetadata) (Metadata, error) {
	authors := metadata.Authors

	slices.Sort(authors)
	authors = slices.Compact(authors)

	if len(authors) == 0 {
		authors = []string{}
	}

	id := metadata.Main
	if len(id) == 0 {
		id = "unknown"
	}

	name := metadata.Name
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: metadata.Description,
		ID:          id,
		Name:        name,
		Version:     metadata.Version,
	}, nil
}

// https://bukkit.fandom.com/wiki/Plugin_YAML
func MapPluginYAMLMetadataToMetadata(srcpath string, metadata PluginYAMLMetadata) (Metadata, error) {
	authors := metadata.Authors

	if len(metadata.Author) > 0 {
		authors = append(authors, metadata.Author)
	}

	slices.Sort(authors)
	authors = slices.Compact(authors)

	if len(metadata.Authors) == 0 {
		authors = []string{}
	}

	id := metadata.Main
	if len(id) == 0 {
		id = "unknown"
	}

	name := metadata.Name
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: metadata.Description,
		ID:          id,
		Name:        name,
		Version:     metadata.Version,
	}, nil
}

// https://github.com/QuiltMC/rfcs
func MapQuiltModJSONMetadataToMetadata(srcpath string, metadata QuiltModJSONMetadata) (Metadata, error) {
	authors := []string{}

	for author := range metadata.QuiltLoader.Metadata.Contributors {
		authors = append(authors, author)
	}

	slices.Sort(authors)
	authors = slices.Compact(authors)

	if len(authors) == 0 {
		authors = []string{}
	}

	id := metadata.QuiltLoader.ID
	if len(id) == 0 {
		id = "unknown"
	}

	name := metadata.QuiltLoader.Metadata.Name
	if len(name) == 0 {
		name = srcpath
	}

	return Metadata{
		Authors:     authors,
		Description: metadata.QuiltLoader.Metadata.Description,
		ID:          id,
		Name:        name,
		Version:     metadata.QuiltLoader.Version,
	}, nil
}

func NewUnknownMetadata(srcpath string) Metadata {
	return Metadata{
		Authors:     []string{},
		Description: "",
		ID:          "unknown",
		Name:        srcpath,
		Version:     "v0.0.0",
	}
}

func ReadBukkitPluginMetadata(srcpath string) (Metadata, error) {
	var metadata PluginYAMLMetadata
	err := DecodeYAMLInArchive(srcpath, "plugin.yml", &metadata)
	if err == nil {
		return MapPluginYAMLMetadataToMetadata(srcpath, metadata)
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadDatapackMetadata(srcpath string) (Metadata, error) {
	return ReadPackMCMetaMetadata(srcpath)
}

func ReadFabricModMetadata(srcpath string) (Metadata, error) {
	var metadata FabricModJSONMetadata
	err := DecodeJSONInArchive(srcpath, "fabric.mod.json", &metadata)
	if err == nil {
		return MapFabricModJSONMetadataToMetadata(srcpath, metadata)
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadFoliaPluginMetadata(srcpath string) (Metadata, error) {
	return ReadPaperPluginMetadata(srcpath)
}

func ReadForgeModMetadata(srcpath string) (Metadata, error) {
	var metadata ModsTOMLMetadata
	err := DecodeTOMLInArchive(srcpath, "META-INF/mods.toml", &metadata)
	if err == nil {
		return MapModsTOMLMetadataToMetadata(srcpath, metadata)
	}

	var metadata2 MCModInfoMetadata
	err = DecodeTOMLInArchive(srcpath, "mcmod.info", &metadata2)
	if err == nil {
		return MapMCModInfoMetadata(srcpath, metadata2)
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadIrisShaderpack(srcpath string) (Metadata, error) {
	return NewUnknownMetadata(srcpath), nil
}

func ReadMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
		ReadDatapackMetadata,
		ReadModMetadata,
		ReadPluginMetadata,
		ReadResourcepackMetadata,
		ReadShaderpackMetadata,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadModMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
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

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadNeoForgeModMetadata(srcpath string) (Metadata, error) {
	var metadata ModsTOMLMetadata
	err := DecodeTOMLInArchive(srcpath, "META-INF/neoforge.mods.toml", &metadata)
	if err == nil {
		return MapModsTOMLMetadataToMetadata(srcpath, metadata)
	}

	return ReadForgeModMetadata(srcpath)
}

func ReadOptifineShaderpack(srcpath string) (Metadata, error) {
	return NewUnknownMetadata(srcpath), nil
}

func ReadPackMCMetaMetadata(srcpath string) (Metadata, error) {
	var metadata PackMCMetaMetadata
	err := DecodeJSONInArchive(srcpath, "pack.mcmeta", &metadata)
	if err == nil {
		return MapPackMCMetaMetadataToMetadata(metadata, srcpath)
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad package")
}

func ReadPaperPluginMetadata(srcpath string) (Metadata, error) {
	var metadata PaperPluginYAMLMetadata
	err := DecodeYAMLInArchive(srcpath, "paper-plugin.yml", &metadata)
	if err == nil {
		return MapPaperPluginYAMLMetadataToMetadata(srcpath, metadata)
	}

	return ReadBukkitPluginMetadata(srcpath)
}

func ReadPluginMetadata(srcpath string) (Metadata, error) {
	readers := []func(srcpath string) (Metadata, error){
		ReadFoliaPluginMetadata,
		ReadPurpurMetadata,
		ReadPaperPluginMetadata,
		ReadSpigotMetadata,
		ReadBukkitPluginMetadata,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadPurpurMetadata(srcpath string) (Metadata, error) {
	return ReadPaperPluginMetadata(srcpath)
}

func ReadQuiltModMetadata(srcpath string) (Metadata, error) {
	var metadata QuiltModJSONMetadata
	err := DecodeJSONInArchive(srcpath, "quilt.mod.json", &metadata)
	if err == nil {
		return MapQuiltModJSONMetadataToMetadata(srcpath, metadata)
	}

	return ReadFabricModMetadata(srcpath)
}

func ReadResourcepackMetadata(srcpath string) (Metadata, error) {
	return ReadPackMCMetaMetadata(srcpath)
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

	return NewUnknownMetadata(srcpath), fmt.Errorf("bad metadata")
}

func ReadSpigotMetadata(srcpath string) (Metadata, error) {
	return ReadBukkitPluginMetadata(srcpath)
}
