package metadata

import "path/filepath"

type Metadata struct {
	Authors     []string `json:"authors"`
	Description string   `json:"description"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
}

func NewMetadata(srcpath string) Metadata {
	return Metadata{
		Authors:     []string{},
		Description: "",
		ID:          "n/a",
		Name:        filepath.Base(srcpath),
		Version:     "v0.0.0",
	}
}

func NewUnknownMetadata(srcpath string) Metadata {
	return Metadata{
		Authors:     []string{},
		Description: "",
		ID:          "unknown",
		Name:        filepath.Base(srcpath),
		Version:     "v0.0.0",
	}
}

func ReadMetadata(srcpath string) (Metadata, error) {
	readers := []func(string) (Metadata, error){
		ReadModMetadata,
		ReadPluginMetadata,
		ReadShaderpackMetadata,
		ReadDatapackMetadata,
		ReadResourcepackMetadata,
	}

	for _, reader := range readers {
		if metadata, err := reader(srcpath); err == nil {
			return metadata, nil
		}
	}

	return NewUnknownMetadata(srcpath), &BadMetadataError{}
}
