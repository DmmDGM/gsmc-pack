package gsmcp

import (
	"fmt"
	"regexp"
)

type Upstream struct {
	ID       string   `json:"id"`
	Registry Registry `json:"registry"`
	Tag      string   `json:"tag"`
	URL      string   `json:"url"`
}

func MarshalUpstream(upstream Upstream) []byte {
	registry, id, tag, url := upstream.Registry, upstream.ID, upstream.Tag, upstream.URL
	data := fmt.Appendf(nil, "%s:%s@%s~%s", registry, id, tag, url)
	return data
}

func UnmarshalUpstream(data []byte) Upstream {
	matches := regexp.MustCompile(`^(.+?):(.+?)@(.+?)~(.+?)$`).FindSubmatch(data)
	registry, id, tag, url := matches[1], matches[2], matches[3], matches[4]
	upstream := Upstream{ID: string(id), Registry: Registry(registry), Tag: string(tag), URL: string(url)}
	return upstream
}
