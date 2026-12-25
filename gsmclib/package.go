package gsmclib

type Package struct {
	Environment PolyEnvironment `json:"environment"`
	Types       []Type          `json:"types"`
	Upstream    Upstream        `json:"upstream"`
}
