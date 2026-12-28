package gsmclib

type Upstream struct {
	API API    `json:"api"`
	ID  string `json:"id"`
	Tag string `json:"tag"`
	URL string `json:"url"`
}

func InitUpstream() Upstream {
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
	if CoerceAPI(upstream.API) == UnknownAPI {
		upstream.API = AnyAPI
	}

	return upstream
}
