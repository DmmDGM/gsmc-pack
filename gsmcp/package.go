package gsmcp

type Package struct {
	Environment Environment `json:"environment"`
	Type        Type        `json:"type"`
	Upstream    Upstream    `json:"upstream"`
}
