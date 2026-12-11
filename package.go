package main

type Package struct {
	Environment Environment `json:"environment"`
	Handle      Handle      `json:"handle"`
	Type        Type        `json:"type"`
}
