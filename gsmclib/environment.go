package gsmclib

type MonoEnvironment struct {
	Loader    Loader    `json:"loader"`
	MCVersion MCVersion `json:"mcversion"`
	Shader    Shader    `json:"shader"`
}

type PolyEnvironment struct {
	Loaders    []Loader    `json:"loaders"`
	MCVersions []MCVersion `json:"mcversions"`
	Shaders    []Shader    `json:"shaders"`
}
