package main

type Packfile struct {
	Authors     []string          `json:"authors"`
	Description string            `json:"description"`
	Environment Environment       `json:"environment"`
	Packages    map[string]string `json:"packages"`
	Id          string            `json:"id"`
	Name        string            `json:"name"`
	Schema      int               `json:"schema"`
	Version     string            `json:"version"`
}
