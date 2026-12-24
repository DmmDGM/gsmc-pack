package gsmcp

type Upstream struct {
	API API    `json:"api"`
	ID  string `json:"id"`
	Tag string `json:"tag"`
	URL string `json:"url"`
}
