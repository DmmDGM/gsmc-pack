package main

type Environment struct {
	Loader  Loader `json:"loader"`
	Shader  Shader `json:"shader"`
	Version string `json:"version"`
}
