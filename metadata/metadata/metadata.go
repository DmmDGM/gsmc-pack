package metadata

type Metadata struct {
	Authors     []string `json:"authors"`
	Description string   `json:"description"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
}
