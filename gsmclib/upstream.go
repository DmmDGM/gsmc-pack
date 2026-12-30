package gsmclib

type Upstream struct {
	API API    `json:"api"`
	ID  string `json:"id"`
	Tag string `json:"tag"`
	URL string `json:"url"`
}

func NewUpstream() Upstream {
	return Upstream{
		API: AnyAPI,
		ID:  "",
		Tag: "",
		URL: "",
	}
}

func NewUnknownUpstream() Upstream {
	return Upstream{
		API: UnknownAPI,
		ID:  "",
		Tag: "",
		URL: "",
	}
}

func (upstream Upstream) WithoutUnknown() Upstream {
	upstream = upstream.WithoutUnknownAPI()
	return upstream
}

func (upstream Upstream) WithoutUnknownAPI() Upstream {
	upstream.API = CoerceAPI(upstream.API).Or(AnyAPI)
	return upstream
}
