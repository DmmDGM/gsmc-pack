package gsmcp

import (
	"fmt"
	"regexp"
)

type Upstream struct {
	Id       string   `json:"id"`
	Registry Registry `json:"registry"`
	Tag      string   `json:"tag"`
	Url      string   `json:"url"`
}

func MarshalUpstream(upstream Upstream) []byte {
	registry, id, tag, url := upstream.Registry, upstream.Id, upstream.Tag, upstream.Url
	data := fmt.Appendf(nil, "%s:%s@%s~%s", registry, id, tag, url)
	return data
}

func UnmarshalUpstream(data []byte) Upstream {
	matches := regexp.MustCompile(`^(.+?):(.+?)@(.+?)~(.+?)$`).FindSubmatch(data)
	registry, id, tag, url := matches[1], matches[2], matches[3], matches[4]
	upstream := Upstream{Id: string(id), Registry: Registry(registry), Tag: string(tag), Url: string(url)}
	return upstream
}
