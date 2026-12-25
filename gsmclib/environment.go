package gsmclib

type MonoEnvironment struct {
	Loader  Loader `json:"loader"`
	Shader  Shader `json:"shader"`
	Version string `json:"version"`
}

type PolyEnvironment struct {
	Loaders  []Loader `json:"loaders"`
	Shaders  []Shader `json:"shaders"`
	Versions []string `json:"versions"`
}
