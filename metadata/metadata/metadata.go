package metadata

type Metadata struct {
	Authors     []string `json:"authors"`
	Description string   `json:"description"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
}

func NewMetadata() Metadata {
	return Metadata{
		Authors:     []string{},
		Description: "",
		ID:          "",
		Name:        "",
		Version:     "",
	}
}

func NewUnknownMetadata() Metadata {
	return Metadata{
		Authors:     []string{},
		Description: "",
		ID:          "",
		Name:        "",
		Version:     "",
	}
}
