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

func InitUnknownUpstream() Upstream {
	return Upstream{
		API: UnknownAPI,
		ID:  "",
		Tag: "",
		URL: "",
	}
}

func ReinitUpstream(upstream Upstream) Upstream {
	if MapStringToAPI(string(upstream.API)) == UnknownAPI {
		upstream.API = AnyAPI
	}

	return upstream
}
