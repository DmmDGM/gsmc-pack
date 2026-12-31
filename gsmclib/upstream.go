package gsmclib

type Upstream struct {
	API API    `json:"api"`
	ID  string `json:"id"`
	Tag string `json:"tag"`
	URL string `json:"url"`
}

func (upstream Upstream) Initialize() Upstream {
	upstream.API = CoerceAPI(upstream.API).Or(AnyAPI)
	return upstream
}
