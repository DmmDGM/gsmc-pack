package main

type Handle struct {
	Id     string `json:"id"`
	Origin Origin `json:"origin"`
	Tag    string `json:"tag"`
	Url    string `json:"url"`
}
